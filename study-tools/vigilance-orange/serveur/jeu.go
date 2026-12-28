package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

//go:embed all:ecran
var fichiersEcran embed.FS

type Commande struct {
	Args     []string          `json:"args"`
	Code     int               `json:"code"`
	Dossier  string            `json:"dossier"`
	Env      map[string]string `json:"env"`
	Chapitre int               `json:"chapitre"`
	Quand    int64             `json:"quand"`
}

type Partie struct {
	Langue   string     `json:"langue"`
	Monde    *Monde     `json:"monde"`
	HCP      *HCP       `json:"hcp"`
	Coffre   *Coffre    `json:"coffre"`
	Histoire *Histoire  `json:"histoire"`
	Journal  []Commande `json:"journal"`
}

type Jeu struct {
	mu        sync.Mutex
	p         *Partie
	maison    string
	port      int
	jeton     string
	ecran     string
	binTF     string
	versionTF string
	flux      map[chan []byte]bool
	sauveMu   sync.Mutex
	veille    int // secondes sans fenêtre avant l'arrêt, 0 = jamais
	fluxMu    sync.Mutex
	terms     map[string]*Terminal
	alerte    chan bool // réveille la boucle de l'histoire
	sale      bool
	occupe    sync.RWMutex // écriture pendant un changement de chapitre
}

var leJeu *Jeu

func heureHistoire() string {
	if leJeu == nil || leJeu.p == nil || leJeu.p.Histoire == nil {
		return "08:00"
	}
	return leJeu.p.Histoire.Heure
}

func (j *Jeu) base() string  { return fmt.Sprintf("http://127.0.0.1:%d", j.port) }
func (j *Jeu) infra() string { return filepath.Join(j.maison, "infra") }

func nouveauJeu(maison string, port int, ecran, jeton string) (*Jeu, error) {
	j := &Jeu{maison: maison, port: port, ecran: ecran, jeton: jeton, flux: map[chan []byte]bool{}, terms: map[string]*Terminal{}, alerte: make(chan bool, 1)}
	leJeu = j
	if j.jeton == "" {
		j.jeton = hasard(16)
	}
	b, err := exec.LookPath("terraform")
	if err != nil {
		return nil, fmt.Errorf("terraform was not found in Linux (WSL). Install it: https://developer.hashicorp.com/terraform/install")
	}
	j.binTF = b
	c := exec.Command(b, "version", "-json")
	c.Env = append(os.Environ(), "CHECKPOINT_DISABLE=1", "HOME="+maison, "TF_CLI_CONFIG_FILE=/dev/null")
	out, _ := c.Output()
	var v struct {
		V string `json:"terraform_version"`
	}
	json.Unmarshal(out, &v)
	j.versionTF = v.V
	if v.V == "" {
		return nil, fmt.Errorf("terraform does not answer (%s)", b)
	}
	if err := j.installe(); err != nil {
		return nil, err
	}
	j.charge()
	return j, nil
}

// installe prépare les outils : témoins, miroir des fournisseurs, réglages.
func (j *Jeu) installe() error {
	moi, err := os.Executable()
	if err != nil {
		return err
	}
	outils := filepath.Join(j.maison, "outils")
	for _, d := range []string{outils, filepath.Join(j.maison, ".distant"), j.infra(), filepath.Join(j.maison, ".terraform.d"), filepath.Join(j.maison, ".forge")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	lie := func(dest string) error {
		os.MkdirAll(filepath.Dir(dest), 0o755)
		os.Remove(dest)
		if os.Link(moi, dest) == nil {
			return nil
		}
		b, err := os.ReadFile(moi)
		if err != nil {
			return err
		}
		return os.WriteFile(dest, b, 0o755)
	}
	for _, n := range []string{"terraform", "xdg-open", "post-receive"} {
		if err := lie(filepath.Join(outils, n)); err != nil {
			return err
		}
	}
	miroir := filepath.Join(j.maison, ".miroir")
	os.RemoveAll(miroir)
	for _, f := range fournisseurs {
		for _, v := range f.Versions {
			if err := lie(filepath.Join(miroir, "registry.terraform.io", f.Source, v, "linux_amd64", "terraform-provider-"+f.Nom+"_v"+v)); err != nil {
				return err
			}
		}
	}
	rc := fmt.Sprintf(`# Workstation settings (written by the game at every start).
# Providers come from a local mirror; remote services are simulated on your machine.
provider_installation {
  filesystem_mirror {
    path = %q
  }
}
host "app.terraform.io" {
  services = {
    "tfe.v2"     = "%[2]s/tfe/api/v2/"
    "modules.v1" = "%[2]s/registre/prive/"
  }
}
host "registry.terraform.io" {
  services = {
    "modules.v1"   = "%[2]s/registre/public/"
    "providers.v1" = "%[2]s/registre/aucun/"
  }
}
`, miroir, j.base())
	os.WriteFile(filepath.Join(j.maison, ".terraformrc"), []byte(rc), 0o644)
	// Le registre privé est lisible par les runs distants.
	os.WriteFile(filepath.Join(j.maison, ".distant", "terraformrc"), []byte(rc+"credentials \"app.terraform.io\" {\n  token = \"interne\"\n}\n"), 0o600)
	os.WriteFile(filepath.Join(j.maison, ".bashrc"), []byte(bashrc), 0o644)
	return nil
}

const bashrc = `PS1='\[\e[38;5;215m\]ops@ormelis\[\e[0m\]:\[\e[38;5;110m\]\w\[\e[0m\]$ '
HISTFILE=~/.bash_history; HISTSIZE=2000; HISTCONTROL=ignoredups; shopt -s histappend checkwinsize
PROMPT_COMMAND='history -a'
alias ls='ls --color=auto' ll='ls -la --color=auto' grep='grep --color=auto'
bind 'set bell-style none' 2>/dev/null
bind 'set show-all-if-ambiguous on' 2>/dev/null
complete -C ~/outils/terraform terraform
export LESS=-R PAGER=cat GIT_PAGER=cat EDITOR=nano
`

func (j *Jeu) env() []string {
	return []string{"HOME=" + j.maison, "PATH=" + filepath.Join(j.maison, "outils") + ":/usr/local/bin:/usr/bin:/bin", "TERM=xterm-256color", "LANG=C.UTF-8", "USER=ops", "SHELL=/bin/bash",
		"CHECKPOINT_DISABLE=1", "POSTE_API=" + j.base(), "POSTE_JETON=" + j.jeton, "POSTE_TERRAFORM=" + j.binTF, "POSTE_ATELIER=poste",
		"ARM_SUBSCRIPTION_ID=5c1e0000-0a0a-4b4b-8c8c-000000000042", "VAULT_ADDR=https://vault.ormelis.example:8200", "VAULT_TOKEN=hvs.poste-ops",
		"GIT_AUTHOR_NAME=ops", "GIT_AUTHOR_EMAIL=ops@ormelis.example", "GIT_COMMITTER_NAME=ops", "GIT_COMMITTER_EMAIL=ops@ormelis.example", "GIT_CONFIG_NOSYSTEM=1", "GIT_TERMINAL_PROMPT=0"}
}

// ---- sauvegarde ----

func (j *Jeu) fichierPartie() string { return filepath.Join(j.maison, "partie.json") }

func (j *Jeu) charge() {
	for _, f := range []string{j.fichierPartie(), j.fichierPartie() + ".avant"} {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		p := &Partie{}
		if json.Unmarshal(b, p) == nil && p.Monde != nil && p.HCP != nil && p.Coffre != nil && p.Histoire != nil {
			if p.Langue != langue {
				// Partie d'avant la version anglaise : ses fichiers ne correspondent plus au récit.
				fmt.Println("Your previous game was in French: it is kept in " + j.range_() + " and a new one begins.")
				break
			}
			j.p = p
			p.HCP.Jetons["interne"] = "worker"
			// Un run interrompu par l'arrêt du jeu ne finira jamais : on le clôt.
			for _, e := range p.HCP.Espaces {
				for _, r := range e.Runs {
					if r.Statut == "planning" || r.Statut == "applying" {
						r.Statut, r.PlanFini, r.ApplyFini = "errored", true, true
						r.LogPlan += "\n(run interrupted: the game was closed while it was running)\n"
					}
				}
			}
			return
		}
	}
	j.p = partieNeuve()
}

// range_ met la partie de côté, sans rien supprimer, et prépare des dossiers neufs.
func (j *Jeu) range_() string {
	cote := filepath.Join(j.maison, ".parties", time.Now().Format("2006-01-02_15h04m05"))
	os.MkdirAll(cote, 0o755)
	for de, vers := range map[string]string{j.infra(): "infra", j.fichierPartie(): "partie.json", j.fichierPartie() + ".avant": "partie.json.avant", filepath.Join(j.maison, ".forge"): "forge", filepath.Join(j.maison, ".terraform.d", "credentials.tfrc.json"): "credentials.tfrc.json"} {
		os.Rename(de, filepath.Join(cote, vers))
	}
	os.MkdirAll(j.infra(), 0o755)
	os.MkdirAll(filepath.Join(j.maison, ".forge"), 0o755)
	return cote
}

const langue = "en"

func partieNeuve() *Partie {
	p := &Partie{Langue: langue, Monde: nouveauMonde(), HCP: nouveauHCP(), Coffre: &Coffre{map[string]string{}, map[string]map[string]any{}, map[string]string{}}, Histoire: nouvelleHistoire()}
	p.HCP.Jetons["interne"] = "worker"
	return p
}

func (j *Jeu) sauve() {
	j.sauveMu.Lock()
	defer j.sauveMu.Unlock()
	j.mu.Lock()
	b, _ := json.Marshal(j.p)
	j.sale = false
	j.mu.Unlock()
	f := j.fichierPartie()
	if os.WriteFile(f+".tmp", b, 0o600) != nil {
		return
	}
	os.Rename(f, f+".avant")
	os.Rename(f+".tmp", f)
}

// ---- diffusion ----

func (j *Jeu) diffuse(genre string, v any) {
	b, _ := json.Marshal(map[string]any{"genre": genre, "v": v})
	j.fluxMu.Lock()
	defer j.fluxMu.Unlock()
	for c := range j.flux {
		select {
		case c <- b:
		default:
		}
	}
}

func (j *Jeu) reveille() {
	select {
	case j.alerte <- true:
	default:
	}
}

func (j *Jeu) mondeChange() {
	j.diffuse("monde", nil)
	j.reveille()
}

// ---- HTTP ----

func (j *Jeu) sert() error {
	l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", j.port))
	if err != nil {
		return fmt.Errorf("port %d is already in use (the game may already be running)", j.port)
	}
	mux := http.NewServeMux()
	interne := func(f http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-Jeton") != j.jeton {
				w.WriteHeader(403)
				return
			}
			f(w, r)
		}
	}
	// Appelés par terraform : jeton interne, ou jeton HCP pour /tfe.
	mux.HandleFunc("/sim/", interne(j.sim))
	mux.HandleFunc("/interne/", interne(j.interne))
	mux.HandleFunc("/tfe/", j.tfe)
	mux.HandleFunc("/registre/", j.registre)
	mux.HandleFunc("/etat/", j.coffre)
	// Appelés par la page : cookie posé par l'adresse de lancement, même origine.
	page := func(f http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			c, err := r.Cookie("vigilance")
			o := r.Header.Get("Origin")
			if err != nil || c.Value != j.jeton || (o != "" && o != "http://"+r.Host) {
				w.WriteHeader(403)
				fmt.Fprint(w, `{"erreur":"access denied: start the game again with Jouer.cmd"}`)
				return
			}
			f(w, r)
		}
	}
	mux.HandleFunc("/api/flux", page(j.apiFlux))
	mux.HandleFunc("/api/", page(j.api))
	var racine http.FileSystem
	if j.ecran != "" {
		racine = http.Dir(j.ecran)
	} else {
		sous, _ := fs.Sub(fichiersEcran, "ecran")
		racine = http.FS(sous)
	}
	statique := http.FileServer(racine)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if q := r.URL.Query().Get("jeton"); q != "" {
			if q == j.jeton {
				http.SetCookie(w, &http.Cookie{Name: "vigilance", Value: q, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
			}
			http.Redirect(w, r, "/", 302)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Content-Security-Policy", "frame-ancestors 'none'")
		statique.ServeHTTP(w, r)
	})
	srv := &http.Server{Handler: hoteLocal(mux)}
	fmt.Printf("PRET http://localhost:%d/?jeton=%s\n", j.port, j.jeton)
	os.WriteFile(filepath.Join(j.maison, "adresse.txt"), []byte(fmt.Sprintf("http://localhost:%d/?jeton=%s", j.port, j.jeton)), 0o600)
	j.rattrape()
	go j.boucle()
	if j.veille > 0 {
		go j.surveilleFenetre()
	}
	return srv.Serve(l)
}

// surveilleFenetre arrête le serveur quand la fenêtre du jeu est fermée depuis un moment.
func (j *Jeu) surveilleFenetre() {
	seul := 0
	for range time.Tick(time.Second) {
		j.fluxMu.Lock()
		n := len(j.flux)
		j.fluxMu.Unlock()
		if seul++; n > 0 {
			seul = 0
		}
		if seul > j.veille {
			j.sauve()
			fmt.Println("Window closed: the game is stopping. Your progress is saved.")
			os.Exit(0)
		}
	}
}

// hoteLocal refuse tout nom d'hôte étranger (parade au détournement DNS).
func hoteLocal(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			n = r.Host
		}
		if n != "localhost" && n != "127.0.0.1" {
			w.WriteHeader(403)
			return
		}
		h.ServeHTTP(w, r)
	})
}

func (j *Jeu) apiFlux(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	c := make(chan []byte, 4096)
	j.fluxMu.Lock()
	j.flux[c] = true
	j.fluxMu.Unlock()
	defer func() {
		j.fluxMu.Lock()
		delete(j.flux, c)
		j.fluxMu.Unlock()
	}()
	f := w.(http.Flusher)
	fmt.Fprint(w, ": bonjour\n\n")
	f.Flush()
	bat := time.NewTicker(15 * time.Second)
	defer bat.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case b := <-c:
			w.Write([]byte("data: "))
			w.Write(b)
			w.Write([]byte("\n\n"))
			f.Flush()
		case <-bat.C:
			fmt.Fprint(w, ": \n\n")
			f.Flush()
		}
	}
}

func (j *Jeu) interne(w http.ResponseWriter, r *http.Request) {
	var m map[string]any
	b, _ := io.ReadAll(r.Body)
	json.Unmarshal(b, &m)
	switch strings.TrimPrefix(r.URL.Path, "/interne/") {
	case "commande":
		var c Commande
		json.Unmarshal(b, &c)
		c.Quand = time.Now().UnixMilli()
		j.mu.Lock()
		c.Chapitre = j.p.Histoire.Chapitre
		j.p.Journal = append(j.p.Journal, c)
		j.mu.Unlock()
		j.diffuse("fichiers", nil)
		j.reveille()
	case "ouvre":
		u, _ := m["url"].(string)
		if strings.HasPrefix(u, j.base()+"/app/settings/tokens") {
			u = "hcp:jetons"
		}
		j.diffuse("navigue", u)
	case "pousse":
		d, _ := m["depot"].(string)
		j.poussee(d)
	}
	w.WriteHeader(200)
}

// poussee : du code est arrivé sur main ; les espaces reliés lancent un run.
func (j *Jeu) poussee(depot string) {
	nu := filepath.Join(j.maison, ".forge", depot+".git")
	msg, _ := exec.Command("git", "-C", nu, "log", "-1", "--format=%s", "main").Output()
	j.mu.Lock()
	defer j.mu.Unlock()
	for _, e := range j.p.HCP.Espaces {
		if e.Depot != depot {
			continue
		}
		cv, err := j.archive(nu, e.Dossier)
		if err != nil {
			continue
		}
		j.lanceRun(e, &Run{Message: strings.TrimSpace(string(msg)), Source: "tfe-configuration-version", Cv: cv})
	}
}

func (j *Jeu) archive(nu, dossier string) (string, error) {
	cv := "cv-" + hasard(8)
	os.MkdirAll(j.dirCV(), 0o755)
	ref := "main"
	if dossier != "" {
		ref += ":" + dossier
	}
	c := exec.Command("git", "-C", nu, "archive", "--format=tar.gz", "-o", filepath.Join(j.dirCV(), cv+".tgz"), ref)
	return cv, c.Run()
}

var reNomFichier = regexp.MustCompile(`^[\p{L}0-9._/-]+$`)

func (j *Jeu) chemin(rel string) (string, bool) {
	if rel == "" || !reNomFichier.MatchString(rel) || strings.Contains(rel, "..") {
		return "", false
	}
	return filepath.Join(j.infra(), filepath.Clean("/"+rel)), true
}

type Fichier struct {
	Chemin  string `json:"chemin"`
	Dossier bool   `json:"dossier"`
	Taille  int64  `json:"taille"`
	Date    int64  `json:"date"`
}

func (j *Jeu) fichiers() []Fichier {
	out := []Fichier{}
	filepath.WalkDir(j.infra(), func(p string, d fs.DirEntry, err error) error {
		if err != nil || p == j.infra() {
			return nil
		}
		if d.Name() == ".git" || d.Name() == ".terraform" {
			return filepath.SkipDir
		}
		i, e := d.Info()
		if e != nil {
			return nil
		}
		r, _ := filepath.Rel(j.infra(), p)
		out = append(out, Fichier{r, d.IsDir(), i.Size(), i.ModTime().UnixMilli()})
		return nil
	})
	sort.Slice(out, func(a, b int) bool { return out[a].Chemin < out[b].Chemin })
	return out
}

func (j *Jeu) api(w http.ResponseWriter, r *http.Request) {
	route := strings.TrimPrefix(r.URL.Path, "/api/")
	var q map[string]any
	if r.Method == "POST" {
		json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&q)
	}
	s := func(k string) string { v, _ := q[k].(string); return v }
	ok := func() { repond(w, 200, jm{"ok": true}) }
	non := func(msg string) { repond(w, 200, jm{"erreur": msg}) }
	switch route {
	case "etat":
		repond(w, 200, j.vue())
	case "monde":
		j.mu.Lock()
		b, _ := json.Marshal(j.vueMonde())
		j.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.Write(b)
	case "hcp":
		j.mu.Lock()
		b, _ := json.Marshal(j.vueHCP())
		j.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.Write(b)
	case "catalogue":
		repond(w, 200, jm{"fournisseurs": vueCatalogue(), "modules": j.vueModules(), "guide": guide})
	case "fichiers":
		repond(w, 200, j.fichiers())
	case "lire":
		c, bon := j.chemin(s("chemin"))
		if !bon {
			non("path refused")
			return
		}
		b, err := os.ReadFile(c)
		if err != nil {
			non("file not found")
			return
		}
		if len(b) > 2<<20 || bytes.IndexByte(b, 0) >= 0 {
			non("this file is not text")
			return
		}
		repond(w, 200, jm{"texte": string(b)})
	case "ecrire":
		c, bon := j.chemin(s("chemin"))
		if !bon {
			non("Name refused: letters, digits, dots, hyphens and / only.")
			return
		}
		if d, err := os.Stat(c); err == nil && d.IsDir() {
			non("a folder already has that name")
			return
		}
		os.MkdirAll(filepath.Dir(c), 0o755)
		if err := os.WriteFile(c, []byte(s("texte")), 0o644); err != nil {
			non(err.Error())
			return
		}
		j.reveille()
		ok()
	case "supprimer":
		c, bon := j.chemin(s("chemin"))
		if !bon || c == j.infra() {
			non("path refused")
			return
		}
		os.RemoveAll(c)
		j.diffuse("fichiers", nil)
		j.reveille()
		ok()
	case "terminal/ouvrir":
		b, n := j.terminal(s("id"), int(nombre(q["cols"])), int(nombre(q["rows"]))).relit()
		repond(w, 200, jm{"passe": b, "n": n})
	case "terminal/frappe":
		j.terminal(s("id"), 0, 0).ecrit(s("texte"))
		ok()
	case "terminal/taille":
		j.terminal(s("id"), int(nombre(q["cols"])), int(nombre(q["rows"])))
		ok()
	case "terminal/relance":
		j.fermeTerminal(s("id"))
		ok()
	case "console":
		if e := j.console(s("action"), q); e != "" {
			non(e)
			return
		}
		j.mondeChange()
		ok()
	case "hcp/action":
		rep, e := j.actionHCP(s("action"), q)
		if e != "" {
			non(e)
			return
		}
		j.diffuse("hcp", nil)
		j.reveille()
		repond(w, 200, rep)
	case "histoire":
		if e := j.actionHistoire(s("action"), q); e != "" {
			non(e)
			return
		}
		ok()
	default:
		w.WriteHeader(404)
	}
}

func nombre(v any) float64 { f, _ := v.(float64); return f }

func (j *Jeu) lance(dir string, env []string, args ...string) (string, int) {
	ctx, stop := context.WithTimeout(context.Background(), 90*time.Second)
	defer stop()
	c := exec.CommandContext(ctx, j.binTF, args...)
	c.Dir, c.Env = dir, env
	b, err := c.CombinedOutput()
	if err != nil {
		return string(b), 1
	}
	return string(b), 0
}
