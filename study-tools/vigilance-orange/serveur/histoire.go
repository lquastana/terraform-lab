package main

// Moteur de l'histoire : chapitres, étapes, buts vérifiés sur le résultat réel
// (état Terraform, monde simulé, HCP), messages, conséquences.

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/hashicorp/hcl/v2/hclparse"
	"github.com/hashicorp/hcl/v2/hclsyntax"
)

type Replique struct {
	Qui   string `json:"qui"`
	Texte string `json:"texte"`
}
type Choix struct {
	ID    string `json:"id"`
	Texte string `json:"texte"`
	Suite string `json:"suite"` // réponse de l'interlocuteur
}
type Evt struct {
	ID        string     `json:"id"`
	Genre     string     `json:"genre"` // mail appel tchat visite
	De        string     `json:"de"`
	Objet     string     `json:"objet,omitempty"`
	Texte     string     `json:"texte,omitempty"`
	Repliques []Replique `json:"repliques,omitempty"`
	Choix     []Choix    `json:"choix,omitempty"`
	Reponse   string     `json:"reponse,omitempty"`
	Heure     string     `json:"heure"`
	Chapitre  int        `json:"chapitre"`
	Lu        bool       `json:"lu"`
}
type But struct {
	ID    string
	Texte string
	Verif func(c *Ctx) (bool, string)
}
type Etape struct {
	Titre     string
	Heure     string
	Dossier   string
	Consigne  string
	Debut     []Evt
	Avant     func(c *Ctx) // mise en place au début de l'étape
	Buts      []But
	Indices   []string // le dernier donne une solution complète
	Docs      []string
	Fin       []Evt
	Objectifs []string // objectifs officiels 004 pratiqués
}
type Chapitre struct {
	Titre  string
	Heure  string
	Resume string
	Duree  int // minutes estimées
	Seme   func(c *Ctx) error
	Veille func(c *Ctx) // conséquences, à chaque changement
	Etapes []Etape
	Meteo  int // 0 clair … 4 tempête
}

type Histoire struct {
	Commencee bool              `json:"commencee"`
	Chapitre  int               `json:"chapitre"` // 1..n ; 0 = pas commencé
	Etape     int               `json:"etape"`
	Heure     string            `json:"heure"`
	Buts      map[string]bool   `json:"buts"`    // "c.e.id"
	Raisons   map[string]string `json:"raisons"` // ce qui manque encore
	Notes     map[string]bool   `json:"notes"`
	Evts      []Evt             `json:"evts"`
	Indices   map[string]int    `json:"indices"`
	Finis     map[int]bool      `json:"finis"`
	Coupures  map[string]int    `json:"coupures"` // service -> secondes réelles
	Verifie   bool              `json:"-"`
	DebutCh   int64             `json:"debut_ch"`
	Memoire   map[string]string `json:"memoire"`
	Fini      bool              `json:"fini"`
}

func nouvelleHistoire() *Histoire {
	return &Histoire{Heure: "08:04", Buts: map[string]bool{}, Raisons: map[string]string{}, Notes: map[string]bool{}, Indices: map[string]int{}, Finis: map[int]bool{}, Coupures: map[string]int{}, Memoire: map[string]string{}}
}

// note suppose le verrou tenu.
func (j *Jeu) note(n string) { j.p.Histoire.Notes[n] = true }

// ---- contexte de vérification ----

type Ctx struct {
	j     *Jeu
	cache map[string]any
}

func (c *Ctx) dir(d string) string { return filepath.Join(c.j.infra(), d) }
func (c *Ctx) objets(t string) []Objet {
	c.j.mu.Lock()
	defer c.j.mu.Unlock()
	var out []Objet
	for _, o := range c.j.p.Monde.liste(t) {
		n := Objet{}
		for k, v := range o {
			n[k] = v
		}
		out = append(out, n)
	}
	return out
}
func (c *Ctx) objet(t, nom string) Objet {
	for _, o := range c.objets(t) {
		if o.s("name") == nom {
			return o
		}
	}
	return nil
}
func (c *Ctx) monde(f func(m *Monde)) { c.j.mu.Lock(); f(c.j.p.Monde); c.j.mu.Unlock() }
func (c *Ctx) hcp(f func(h *HCP))     { c.j.mu.Lock(); f(c.j.p.HCP); c.j.mu.Unlock() }
func (c *Ctx) a(n string) bool        { c.j.mu.Lock(); defer c.j.mu.Unlock(); return c.j.p.Histoire.Notes[n] }
func (c *Ctx) memo(k, v string)       { c.j.mu.Lock(); c.j.p.Histoire.Memoire[k] = v; c.j.mu.Unlock() }
func (c *Ctx) rappel(k string) string {
	c.j.mu.Lock()
	defer c.j.mu.Unlock()
	return c.j.p.Histoire.Memoire[k]
}

// une fois : vrai la première fois seulement.
func (c *Ctx) fois(n string) bool {
	c.j.mu.Lock()
	defer c.j.mu.Unlock()
	if c.j.p.Histoire.Notes[n] {
		return false
	}
	c.j.p.Histoire.Notes[n] = true
	return true
}

// commandes du chapitre en cours, réussies ou non.
func (c *Ctx) commandes(dossier string, f func(a []string, k Commande) bool) bool {
	c.j.mu.Lock()
	defer c.j.mu.Unlock()
	h := c.j.p.Histoire
	for _, k := range c.j.p.Journal {
		if k.Chapitre != h.Chapitre || k.Quand < h.DebutCh {
			continue
		}
		if dossier != "" {
			r := k.Dossier
			for _, a := range k.Args {
				if strings.HasPrefix(a, "-chdir=") {
					r = filepath.Join(r, strings.TrimPrefix(a, "-chdir="))
				}
			}
			if r != c.dir(dossier) {
				continue
			}
		}
		var a []string
		for _, x := range k.Args {
			if !strings.HasPrefix(x, "-chdir=") {
				a = append(a, x)
			}
		}
		if len(a) > 0 && f(a, k) {
			return true
		}
	}
	return false
}
func aOption(a []string, noms ...string) bool {
	for _, x := range a {
		x = "-" + strings.TrimLeft(x, "-")
		for _, n := range noms {
			if x == n || strings.HasPrefix(x, n+"=") {
				return true
			}
		}
	}
	return false
}

type Instance struct {
	Cle   any            `json:"index_key"`
	Attrs map[string]any `json:"attributes"`
}
type ResEtat struct {
	Module    string     `json:"module"`
	Mode      string     `json:"mode"`
	Type      string     `json:"type"`
	Name      string     `json:"name"`
	Provider  string     `json:"provider"`
	Instances []Instance `json:"instances"`
}
type EtatTF struct {
	Serial    int       `json:"serial"`
	Lineage   string    `json:"lineage"`
	Resources []ResEtat `json:"resources"`
	Outputs   map[string]struct {
		Value     any  `json:"value"`
		Sensitive bool `json:"sensitive"`
	} `json:"outputs"`
	Brut string `json:"-"`
}

func litEtat(b string) *EtatTF {
	e := &EtatTF{Brut: b}
	json.Unmarshal([]byte(b), e)
	return e
}

type Backend struct {
	Type   string
	Config map[string]any
}

func (c *Ctx) backend(d string) Backend {
	b, err := os.ReadFile(filepath.Join(c.dir(d), ".terraform", "terraform.tfstate"))
	if err != nil {
		return Backend{Type: "local"}
	}
	var x struct {
		Backend struct {
			Type   string         `json:"type"`
			Config map[string]any `json:"config"`
		} `json:"backend"`
	}
	json.Unmarshal(b, &x)
	if x.Backend.Type == "" {
		return Backend{Type: "local"}
	}
	return Backend{x.Backend.Type, x.Backend.Config}
}

// etats renvoie tous les états d'un dossier (workspaces CLI compris).
func (c *Ctx) etats(d string) []*EtatTF {
	b := c.backend(d)
	var out []*EtatTF
	switch b.Type {
	case "http":
		a, _ := b.Config["address"].(string)
		_, nom, _ := strings.Cut(a, "/etat/")
		c.j.mu.Lock()
		s := c.j.p.Coffre.Etats[nom]
		c.j.mu.Unlock()
		if s != "" {
			out = append(out, litEtat(s))
		}
	case "cloud":
		w, _ := b.Config["workspaces"].(map[string]any)
		n, _ := w["name"].(string)
		c.j.mu.Lock()
		if e := c.j.p.HCP.espace(n); e != nil && e.etat() != "" {
			out = append(out, litEtat(e.etat()))
		}
		c.j.mu.Unlock()
	default:
		l, _ := filepath.Glob(filepath.Join(c.dir(d), "terraform.tfstate.d", "*", "terraform.tfstate"))
		p := "terraform.tfstate"
		if x, ok := b.Config["path"].(string); ok && x != "" {
			p = x
		}
		if !filepath.IsAbs(p) {
			p = filepath.Join(c.dir(d), p)
		}
		for _, f := range append([]string{p}, l...) {
			if s, err := os.ReadFile(f); err == nil && len(s) > 0 {
				out = append(out, litEtat(string(s)))
			}
		}
	}
	return out
}

// gere trouve dans l'état la ressource d'un type portant cet attribut.
func (c *Ctx) gere(d, typ, attr, val string) (ResEtat, *Instance) {
	for _, e := range c.etats(d) {
		for _, r := range e.Resources {
			if r.Mode != "managed" || r.Type != typ {
				continue
			}
			for i := range r.Instances {
				if fmt.Sprint(r.Instances[i].Attrs[attr]) == val {
					return r, &r.Instances[i]
				}
			}
		}
	}
	return ResEtat{}, nil
}

func adresse(r ResEtat, i Instance) string {
	a := r.Type + "." + r.Name
	if r.Module != "" {
		a = r.Module + "." + a
	}
	switch k := i.Cle.(type) {
	case string:
		a += fmt.Sprintf("[%q]", k)
	case float64:
		a += fmt.Sprintf("[%d]", int(k))
	}
	return a
}

func (c *Ctx) empreinte(d string) string {
	h := sha256.New()
	filepath.Walk(c.dir(d), func(p string, i os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if i.IsDir() && (i.Name() == ".git" || i.Name() == "providers") {
			return filepath.SkipDir
		}
		if !i.IsDir() && i.Size() < 1<<20 {
			b, _ := os.ReadFile(p)
			fmt.Fprintf(h, "%s:%d:", p, len(b))
			h.Write(b)
		}
		return nil
	})
	c.j.mu.Lock()
	b, _ := json.Marshal([]any{c.j.p.Monde.Objets, c.j.p.Monde.Secrets, c.j.p.Coffre.Etats})
	c.j.mu.Unlock()
	h.Write(b)
	return fmt.Sprintf("%x", h.Sum(nil))
}

var cacheEssais = map[string][2]any{}

// essai lance le vrai terraform dans le dossier, sans rien modifier ni verrouiller.
func (c *Ctx) essai(d string, args ...string) (string, int) {
	k := c.empreinte(d) + strings.Join(args, "\x00")
	if v, ok := cacheEssais[k]; ok {
		return v[0].(string), v[1].(int)
	}
	if len(cacheEssais) > 400 {
		cacheEssais = map[string][2]any{}
	}
	env := append(c.j.env(), "TF_IN_AUTOMATION=1")
	s, n := c.j.lance(c.dir(d), env, args...)
	cacheEssais[k] = [2]any{s, n}
	return s, n
}

func (c *Ctx) pret(d string) bool {
	_, err := os.Stat(filepath.Join(c.dir(d), ".terraform"))
	return err == nil
}

func (c *Ctx) valide(d string) (bool, string) {
	if !c.pret(d) {
		return false, "The folder is not initialized yet."
	}
	s, n := c.essai(d, "validate", "-no-color")
	if n != 0 {
		return false, "terraform validate still reports: " + premiereErreur(s)
	}
	return true, ""
}

var reErreur = regexp.MustCompile(`(?m)^[│╷ ]*Error: (.+)$`)

func premiereErreur(s string) string {
	if m := reErreur.FindStringSubmatch(s); m != nil {
		return "\"" + strings.TrimSpace(m[1]) + "\""
	}
	return "an error"
}

func (c *Ctx) planVide(d string) (bool, string) {
	if !c.pret(d) {
		return false, "The folder is not initialized yet."
	}
	s, n := c.essai(d, "plan", "-no-color", "-input=false", "-lock=false")
	if n != 0 {
		return false, "The plan fails: " + premiereErreur(s)
	}
	if strings.Contains(s, "No changes.") {
		return true, ""
	}
	// Relire une donnée pour un bloc check ne change rien : ce n'est pas un écart.
	if strings.Contains(s, "Plan: 0 to add, 0 to change, 0 to destroy.") && !strings.Contains(s, "has moved to") && !strings.Contains(s, "no longer be managed") && !strings.Contains(s, "Changes to Outputs") && !strings.Contains(s, "will be imported") {
		return true, ""
	}
	if i := strings.Index(s, "Plan: "); i >= 0 {
		return false, "The plan still wants to make changes (" + strings.SplitN(s[i+6:], "\n", 2)[0] + ")"
	}
	return false, "The plan still wants to make changes."
}

// planAvec : JSON d'un plan calculé avec des valeurs d'essai.
func (c *Ctx) planAvec(d string, args ...string) (*planJSON, string, bool) {
	f := filepath.Join(os.TempDir(), "test-"+hasard(5))
	defer os.Remove(f)
	k := "J" + c.empreinte(d) + strings.Join(args, "\x00")
	if v, ok := cacheEssais[k]; ok {
		p := &planJSON{}
		json.Unmarshal([]byte(v[0].(string)), p)
		return p, v[0].(string), v[1].(int) == 0
	}
	s, n := c.j.lance(c.dir(d), append(c.j.env(), "TF_IN_AUTOMATION=1"), append([]string{"plan", "-no-color", "-input=false", "-lock=false", "-out=" + f}, args...)...)
	if n != 0 {
		cacheEssais[k] = [2]any{s, 1}
		return nil, s, false
	}
	js, _ := c.j.lance(c.dir(d), c.j.env(), "show", "-json", f)
	cacheEssais[k] = [2]any{js, 0}
	p := &planJSON{}
	json.Unmarshal([]byte(js), p)
	return p, js, true
}

// ---- lecture statique de la configuration ----

func (c *Ctx) blocs(d, typ string, etiq ...string) []*hclsyntax.Block {
	var out []*hclsyntax.Block
	l, _ := filepath.Glob(filepath.Join(c.dir(d), "*.tf"))
	p := hclparse.NewParser()
	for _, f := range l {
		h, _ := p.ParseHCLFile(f)
		if h == nil {
			continue
		}
		b, ok := h.Body.(*hclsyntax.Body)
		if !ok {
			continue
		}
		out = append(out, sousBlocs(b, typ, etiq...)...)
	}
	return out
}
func sousBlocs(b *hclsyntax.Body, typ string, etiq ...string) []*hclsyntax.Block {
	var out []*hclsyntax.Block
	for _, x := range b.Blocks {
		if x.Type != typ {
			continue
		}
		ok := true
		for i, e := range etiq {
			ok = ok && (e == "" || (i < len(x.Labels) && x.Labels[i] == e))
		}
		if ok {
			out = append(out, x)
		}
	}
	return out
}
func vraiLitteral(b *hclsyntax.Block, nom string) bool {
	a := b.Body.Attributes[nom]
	if a == nil {
		return false
	}
	v, d := a.Expr.Value(nil)
	return !d.HasErrors() && v.IsKnown() && !v.IsNull() && v.Type().FriendlyName() == "bool" && v.True()
}

func (c *Ctx) texte(rel string) string {
	b, _ := os.ReadFile(c.dir(rel))
	return string(b)
}

// ---- écriture (mise en place) ----

func (c *Ctx) pose(d string, fichiers map[string]string) {
	for f, t := range fichiers {
		p := filepath.Join(c.dir(d), f)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(c.remplit(t)), 0o644)
	}
}
func (c *Ctx) remplit(t string) string {
	return strings.ReplaceAll(t, "{COFFRE}", fmt.Sprintf("http://127.0.0.1:%d/etat", c.j.port))
}

// applique : mise en place d'un existant avec le vrai terraform.
func (c *Ctx) applique(d string, args ...string) error {
	if s, n := c.j.lance(c.dir(d), c.j.env(), "init", "-input=false", "-no-color"); n != 0 {
		return fmt.Errorf("init of %s: %s", d, s)
	}
	if s, n := c.j.lance(c.dir(d), c.j.env(), append([]string{"apply", "-auto-approve", "-input=false", "-no-color"}, args...)...); n != 0 {
		return fmt.Errorf("apply of %s: %s", d, s)
	}
	return nil
}

// cree un objet « fait à la main » dans une console.
func (c *Ctx) cree(t, site, par string, o Objet) Objet {
	c.j.mu.Lock()
	defer c.j.mu.Unlock()
	m := c.j.p.Monde
	for i, x := range m.table(t) {
		if x.s("name") == o.s("name") && (t != "rempart_policy" || x.s("site") == site) {
			delete(m.table(t), i)
		}
	}
	for _, ch := range trouveType(t).Champs {
		if o[ch.Nom] == nil && ch.Def != nil {
			if n, ok := ch.Def.(int); ok {
				o[ch.Nom] = float64(n)
			} else {
				o[ch.Nom] = ch.Def
			}
		}
	}
	o["id"] = m.identifiant(t, o, site)
	m.complete(t, o, site)
	o["_par"] = par
	m.table(t)[o.s("id")] = o
	m.trace(systemeDe(t), par, "creation", o.s("name"))
	return o
}

// vide efface du monde les objets dont le nom contient un des morceaux.
func (c *Ctx) vide(morceaux ...string) {
	c.j.mu.Lock()
	defer c.j.mu.Unlock()
	for _, objs := range c.j.p.Monde.Objets {
		for i, o := range objs {
			for _, x := range morceaux {
				if strings.Contains(i+" "+o.s("name"), x) {
					delete(objs, i)
				}
			}
		}
	}
}

func (c *Ctx) efface(d string) { os.RemoveAll(c.dir(d)) }

// ---- messages ----

func (j *Jeu) emet(e Evt) {
	j.mu.Lock()
	h := j.p.Histoire
	for _, x := range h.Evts {
		if x.ID == e.ID && x.Chapitre == h.Chapitre {
			j.mu.Unlock()
			return
		}
	}
	e.Heure, e.Chapitre = h.Heure, h.Chapitre
	e.Texte = (&Ctx{j: j}).remplit(e.Texte)
	h.Evts = append(h.Evts, e)
	j.sale = true
	j.mu.Unlock()
	j.sauve()
	j.diffuse("evt", e)
}

// rattrape livre les messages du chapitre que l'arrêt du jeu a coupés en route.
func (j *Jeu) rattrape() {
	h := j.p.Histoire
	if h.Chapitre == 0 || h.Fini {
		return
	}
	for i, e := range chapitres[h.Chapitre-1].Etapes {
		if i > h.Etape {
			return
		}
		for _, x := range e.Debut {
			j.emet(x)
		}
	}
}

// apres émet plus tard, si le chapitre n'a pas changé entre-temps.
func (j *Jeu) apres(d time.Duration, f func()) {
	j.mu.Lock()
	ch := j.p.Histoire.Chapitre
	deb := j.p.Histoire.DebutCh
	j.mu.Unlock()
	time.AfterFunc(d, func() {
		j.mu.Lock()
		ok := j.p.Histoire.Chapitre == ch && j.p.Histoire.DebutCh == deb
		j.mu.Unlock()
		if ok {
			f()
		}
	})
}

func mail(id, de, objet, texte string) Evt {
	return Evt{ID: id, Genre: "mail", De: de, Objet: objet, Texte: strings.TrimSpace(texte)}
}
func tchat(id, de, texte string) Evt { return Evt{ID: id, Genre: "tchat", De: de, Texte: texte} }
func appel(id, de string, r ...string) Evt {
	e := Evt{ID: id, Genre: "appel", De: de}
	for _, t := range r {
		q := de
		if strings.HasPrefix(t, "> ") {
			q, t = "toi", t[2:]
		}
		e.Repliques = append(e.Repliques, Replique{q, t})
	}
	return e
}
func visite(id, de string, r ...string) Evt { e := appel(id, de, r...); e.Genre = "visite"; return e }
func (e Evt) avec(ch ...Choix) Evt          { e.Choix = ch; return e }

// ---- services surveillés ----

type Service struct {
	ID, Nom string
	Depuis  string // note qui met le service sous surveillance
	Marche  func(m *Monde) bool
}

type Panne struct {
	ID    string `json:"id"`
	Nom   string `json:"nom"`
	OK    bool   `json:"ok"`
	Total int    `json:"total"`
}

func (j *Jeu) services() []Panne {
	h := j.p.Histoire
	out := []Panne{}
	for _, s := range services {
		if s.Depuis != "" && !h.Notes[s.Depuis] {
			continue
		}
		out = append(out, Panne{s.ID, s.Nom, s.Marche(j.p.Monde), h.Coupures[s.ID]})
	}
	return out
}

// ---- boucle ----

// traceFichiers résume le dossier de travail : ce que le terminal y change (grep > f, rm, git) doit se voir aussi.
func (j *Jeu) traceFichiers() (trace string, occupe bool) {
	var b strings.Builder
	filepath.WalkDir(j.infra(), func(c string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && (d.Name() == ".terraform" || d.Name() == ".git") {
			return filepath.SkipDir
		}
		if i, err := d.Info(); err == nil {
			if d.Name() == ".terraform.tfstate.lock.info" && time.Since(i.ModTime()) < time.Minute {
				occupe = true // un terraform écrit : on regardera après lui
			}
			if d.IsDir() {
				fmt.Fprintf(&b, "%s\n", c)
			} else {
				fmt.Fprintf(&b, "%s %d %d\n", c, i.Size(), i.ModTime().UnixNano())
			}
		}
		return nil
	})
	return b.String(), occupe
}

func (j *Jeu) boucle() {
	tic := time.NewTicker(time.Second)
	n := 0
	vue, _ := j.traceFichiers()
	for {
		select {
		case <-j.alerte:
			time.Sleep(120 * time.Millisecond)
			select {
			case <-j.alerte:
			default:
			}
			j.verifie()
			j.sauve()
		case <-tic.C:
			n++
			if t, occupe := j.traceFichiers(); t != vue && !occupe {
				vue = t
				j.diffuse("fichiers", nil)
				j.reveille()
			}
			j.mu.Lock()
			change, sale := false, j.sale
			if j.p.Histoire.Chapitre > 0 && !j.p.Histoire.Fini {
				for _, s := range j.services() {
					if !s.OK {
						j.p.Histoire.Coupures[s.ID]++
						change = true
					}
				}
			}
			j.mu.Unlock()
			if change && n%5 == 0 {
				j.diffuse("monde", nil)
			}
			if sale || n%20 == 0 {
				j.sauve()
			}
		}
	}
}

func cleBut(ch, et int, id string) string { return fmt.Sprintf("%d.%d.%s", ch, et, id) }

func (j *Jeu) verifie() {
	j.occupe.RLock()
	defer j.occupe.RUnlock()
	for tour := 0; tour < 12; tour++ {
		j.mu.Lock()
		h := j.p.Histoire
		ch, et := h.Chapitre, h.Etape
		fini := h.Fini
		j.mu.Unlock()
		if ch == 0 || fini {
			return
		}
		c := &Ctx{j: j}
		chap := chapitres[ch-1]
		if chap.Veille != nil {
			chap.Veille(c)
		}
		if et >= len(chap.Etapes) {
			j.diffuse("etat", nil)
			return
		}
		e := chap.Etapes[et]
		tous, nouveau := true, false
		j.diffuse("verif", true)
		for _, b := range e.Buts {
			k := cleBut(ch, et, b.ID)
			j.mu.Lock()
			deja := h.Buts[k]
			j.mu.Unlock()
			// Tout est relu à chaque fois : un but défait redevient à faire.
			ok, pourquoi := b.Verif(c)
			j.mu.Lock()
			if ok {
				h.Buts[k] = true
				delete(h.Raisons, k)
				nouveau = nouveau || !deja
			} else {
				delete(h.Buts, k)
				h.Raisons[k] = pourquoi
				tous = false
			}
			j.mu.Unlock()
		}
		j.diffuse("verif", false)
		if nouveau {
			j.diffuse("but", nil)
		}
		if !tous {
			j.diffuse("etat", nil)
			return
		}
		for _, x := range e.Fin {
			j.emet(x)
		}
		j.mu.Lock()
		h.Etape++
		reste := h.Etape < len(chap.Etapes)
		if !reste {
			h.Finis[ch] = true
		}
		j.mu.Unlock()
		if reste {
			j.ouvreEtape()
		} else {
			j.diffuse("chapitre-fini", ch)
			if ch == len(chapitres) {
				j.mu.Lock()
				h.Fini = true
				j.mu.Unlock()
				j.diffuse("epilogue", nil)
			}
		}
		j.diffuse("etat", nil)
	}
}

func (j *Jeu) ouvreEtape() {
	j.mu.Lock()
	h := j.p.Histoire
	e := chapitres[h.Chapitre-1].Etapes[h.Etape]
	h.Heure = e.Heure
	j.mu.Unlock()
	c := &Ctx{j: j}
	if e.Avant != nil {
		e.Avant(c)
		j.mondeChange()
	}
	for i, x := range e.Debut {
		if i == 0 {
			j.emet(x)
		} else {
			j.apres(time.Duration(i)*2500*time.Millisecond, func() { j.emet(x) })
		}
	}
	j.diffuse("etat", nil)
	j.reveille()
}

// ouvreChapitre met en place un chapitre ; tout ce qui est propre au chapitre repart de zéro.
func (j *Jeu) ouvreChapitre(n int) error {
	j.occupe.Lock()
	j.mu.Lock()
	h := j.p.Histoire
	h.Commencee, h.Fini = true, false
	h.Chapitre, h.Etape, h.Heure = n, 0, chapitres[n-1].Heure
	h.DebutCh = time.Now().UnixMilli()
	pre := fmt.Sprintf("%d.", n)
	for k := range h.Buts {
		if strings.HasPrefix(k, pre) {
			delete(h.Buts, k)
		}
	}
	for k := range h.Raisons {
		delete(h.Raisons, k)
	}
	for k := range h.Indices {
		if strings.HasPrefix(k, pre) {
			delete(h.Indices, k)
		}
	}
	for k := range h.Notes {
		if strings.HasPrefix(k, fmt.Sprintf("c%d-", n)) {
			delete(h.Notes, k)
		}
	}
	var garde []Evt
	for _, e := range h.Evts {
		if e.Chapitre != n {
			garde = append(garde, e)
		}
	}
	h.Evts = garde
	j.mu.Unlock()
	j.diffuse("preparation", true)
	err := chapitres[n-1].Seme(&Ctx{j: j})
	// Les terminaux repartent dans le dossier du chapitre.
	j.mu.Lock()
	var ids []string
	for k := range j.terms {
		ids = append(ids, k)
	}
	j.mu.Unlock()
	for _, k := range ids {
		j.fermeTerminal(k)
	}
	j.occupe.Unlock()
	j.diffuse("preparation", false)
	if err != nil {
		return err
	}
	j.diffuse("chapitre", n)
	j.diffuse("fichiers", nil)
	j.diffuse("hcp", nil)
	j.ouvreEtape()
	j.mondeChange()
	j.sauve()
	return nil
}

func (j *Jeu) dossierCourant() string {
	h := j.p.Histoire
	d := j.infra()
	if h.Chapitre > 0 {
		c := chapitres[h.Chapitre-1]
		e := c.Etapes[min(h.Etape, len(c.Etapes)-1)]
		if i, err := os.Stat(filepath.Join(d, e.Dossier)); err == nil && i.IsDir() {
			return filepath.Join(d, e.Dossier)
		}
	}
	return d
}

func (j *Jeu) actionHistoire(a string, q map[string]any) string {
	id, _ := q["id"].(string)
	switch a {
	case "chapitre":
		n := int(nombre(q["n"]))
		if n < 1 || n > len(chapitres) {
			return "this chapter does not exist"
		}
		if err := j.ouvreChapitre(n); err != nil {
			return "The setup failed: " + err.Error()
		}
	case "effacer":
		// Nouvelle partie : l'ancienne est mise de côté, pas supprimée.
		j.occupe.Lock()
		j.sauve()
		j.range_()
		j.mu.Lock()
		j.p = partieNeuve()
		j.mu.Unlock()
		j.occupe.Unlock()
		j.sauve()
		j.diffuse("etat", nil)
	case "lu":
		j.mu.Lock()
		for i := range j.p.Histoire.Evts {
			if e := &j.p.Histoire.Evts[i]; e.ID == id && (q["chapitre"] == nil || e.Chapitre == int(nombre(q["chapitre"]))) {
				e.Lu = true
				if r, ok := q["reponse"].(string); ok && r != "" {
					e.Reponse = r
					j.p.Histoire.Notes[fmt.Sprintf("c%d-choix-%s-%s", e.Chapitre, id, r)] = true
				}
			}
		}
		j.sale = true
		j.mu.Unlock()
		j.diffuse("etat", nil)
		j.reveille()
	case "indice":
		j.mu.Lock()
		h := j.p.Histoire
		if h.Chapitre > 0 {
			c := chapitres[h.Chapitre-1]
			if h.Etape < len(c.Etapes) {
				k := fmt.Sprintf("%d.%d", h.Chapitre, h.Etape)
				h.Indices[k] = min(h.Indices[k]+1, len(c.Etapes[h.Etape].Indices))
			}
		}
		j.mu.Unlock()
		j.diffuse("etat", nil)
	default:
		return "unknown action"
	}
	return ""
}

// ---- vues envoyées à la page ----

func (j *Jeu) vue() any {
	j.mu.Lock()
	defer j.mu.Unlock()
	h := j.p.Histoire
	c := &Ctx{j: j}
	var chs []jm
	for i, x := range chapitres {
		var ob []string
		vu := map[string]bool{}
		for _, e := range x.Etapes {
			for _, o := range e.Objectifs {
				if !vu[o] {
					vu[o] = true
					ob = append(ob, o)
				}
			}
		}
		sort.Strings(ob)
		chs = append(chs, jm{"n": i + 1, "titre": x.Titre, "heure": x.Heure, "resume": x.Resume, "duree": x.Duree, "fini": h.Finis[i+1], "etapes": len(x.Etapes), "objectifs": ob, "meteo": x.Meteo})
	}
	out := jm{"commencee": h.Commencee, "chapitre": h.Chapitre, "etape": h.Etape, "heure": h.Heure, "evts": h.Evts, "chapitres": chs, "fini": h.Fini, "version_tf": j.versionTF, "services": j.services(), "notes": h.Notes, "objectifs": objectifs004}
	if h.Evts == nil {
		out["evts"] = []Evt{}
	}
	if h.Chapitre > 0 {
		x := chapitres[h.Chapitre-1]
		if h.Etape < len(x.Etapes) {
			e := x.Etapes[h.Etape]
			var bs []jm
			for _, b := range e.Buts {
				k := cleBut(h.Chapitre, h.Etape, b.ID)
				bs = append(bs, jm{"texte": b.Texte, "fait": h.Buts[k], "manque": h.Raisons[k]})
			}
			n := h.Indices[fmt.Sprintf("%d.%d", h.Chapitre, h.Etape)]
			var ind []string
			for i := 0; i < n && i < len(e.Indices); i++ {
				ind = append(ind, c.remplit(e.Indices[i]))
			}
			out["mission"] = jm{"titre": e.Titre, "consigne": c.remplit(e.Consigne), "dossier": e.Dossier, "buts": bs, "indices": ind, "indices_total": len(e.Indices), "docs": e.Docs}
		}
	}
	if h.Fini {
		out["bilan"] = j.bilan()
	}
	return out
}

func (j *Jeu) vueMonde() any {
	m := j.p.Monde
	o := map[string][]Objet{}
	for t := range m.Objets {
		for _, x := range m.liste(t) {
			y := publicObjet(x)
			y["_par"] = x["_par"]
			y["_hits"] = x["_hits"]
			o[t] = append(o[t], y)
		}
	}
	sec := map[string]any{}
	for k, s := range m.Secrets {
		cles := []string{}
		for c := range s.Data {
			cles = append(cles, c)
		}
		sort.Strings(cles)
		sec[k] = jm{"version": s.Version, "cles": cles}
	}
	ses := m.Sessions
	if ses == nil {
		ses = []Objet{}
	}
	tr := m.Traces
	if tr == nil {
		tr = []Trace{}
	}
	return jm{"objets": o, "traces": tr, "secrets": sec, "sessions": ses, "hotes": m.Hotes, "journal_fw": journalPareFeu(m), "services": j.services()}
}

func (j *Jeu) vueHCP() any {
	h := j.p.HCP
	b, _ := json.Marshal(h)
	var c HCP
	json.Unmarshal(b, &c)
	c.Jetons = map[string]string{}
	for i := range h.Jetons {
		if i != "interne" {
			c.Jetons[i[:min(8, len(i))]+"…"] = h.Jetons[i]
		}
	}
	for _, e := range c.Espaces {
		for i := range e.Etats {
			e.Etats[i].Brut = ""
		}
		for i := range e.Vars {
			if e.Vars[i].Sensible {
				e.Vars[i].Valeur = ""
			}
		}
	}
	for s := range c.Ensembles {
		for i := range c.Ensembles[s].Vars {
			if c.Ensembles[s].Vars[i].Sensible {
				c.Ensembles[s].Vars[i].Valeur = ""
			}
		}
	}
	return jm{"organisation": orga, "projets": c.Projets, "espaces": c.Espaces, "ensembles": c.Ensembles, "politiques": c.Politiques, "equipes": c.Equipes, "pools": c.Pools, "jetons": c.Jetons, "modules": j.vueModulesPrives()}
}
