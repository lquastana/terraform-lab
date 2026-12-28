package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// Un seul binaire, plusieurs rôles selon le nom sous lequel on l'appelle :
//
//	vigilance                      le serveur du jeu
//	terraform-provider-<x>_v<y>    un fournisseur Terraform simulé
//	terraform                      témoin : lance le vrai terraform et note la commande
//	xdg-open                       ouvre l'adresse dans le navigateur du jeu
//	post-receive                   crochet git : prévient qu'un dépôt a reçu du code
func main() {
	nom := filepath.Base(os.Args[0])
	switch {
	case strings.HasPrefix(nom, "terraform-provider-"):
		lanceFournisseur(nom)
	case nom == "terraform":
		temoin()
	case nom == "xdg-open":
		if len(os.Args) > 1 {
			previens("ouvre", map[string]any{"url": os.Args[1]})
		}
	case nom == "post-receive":
		wd, _ := os.Getwd()
		previens("pousse", map[string]any{"depot": strings.TrimSuffix(filepath.Base(wd), ".git")})
	default:
		serveur()
	}
}

func previens(quoi string, m map[string]any) {
	b, _ := json.Marshal(m)
	req, _ := http.NewRequest("POST", os.Getenv("POSTE_API")+"/interne/"+quoi, bytes.NewReader(b))
	req.Header.Set("X-Jeton", os.Getenv("POSTE_JETON"))
	c := http.Client{Timeout: 20 * time.Second}
	if r, err := c.Do(req); err == nil {
		io.Copy(io.Discard, r.Body)
		r.Body.Close()
	}
}

func temoin() {
	c := exec.Command(os.Getenv("POSTE_TERRAFORM"), os.Args[1:]...)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	// Ctrl+C va au groupe entier : terraform s'arrête proprement, le témoin l'attend.
	signal.Ignore(os.Interrupt, syscall.SIGQUIT)
	code := 0
	debut := time.Now()
	if err := c.Run(); err != nil {
		code = 1
		if x, ok := err.(*exec.ExitError); ok {
			code = x.ExitCode()
		} else {
			fmt.Fprintln(os.Stderr, err)
		}
	}
	wd, _ := os.Getwd()
	env := map[string]string{}
	for _, e := range os.Environ() {
		if strings.HasPrefix(e, "TF_") {
			k, v, _ := strings.Cut(e, "=")
			env[k] = v
		}
	}
	previens("commande", map[string]any{"args": os.Args[1:], "code": code, "dossier": wd, "env": env, "ms": time.Since(debut).Milliseconds()})
	os.Exit(code)
}

func serveur() {
	port := flag.Int("port", 8794, "port local")
	donnees := flag.String("donnees", "", "dossier de la partie (par défaut ~/.local/share/vigilance-orange)")
	ecran := flag.String("ecran", "", "dossier des fichiers du jeu, à la place de ceux du binaire")
	jeton := flag.String("jeton", "", "jeton d'accès imposé")
	veille := flag.Int("veille", 0, "s'arrête après ce nombre de secondes sans fenêtre ouverte (0 = jamais)")
	dedans := flag.Bool("dedans", false, "interne : déjà dans l'espace isolé")
	flag.Parse()
	if *donnees == "" {
		h, _ := os.UserHomeDir()
		*donnees = filepath.Join(h, ".local", "share", "vigilance-orange")
	}
	if !*dedans {
		isole(*donnees) // ne revient que si l'isolement est impossible
	}
	j, err := nouveauJeu(*donnees, *port, *ecran, *jeton)
	if err != nil {
		fmt.Fprintln(os.Stderr, "The game could not start:", err)
		os.Exit(1)
	}
	j.veille = *veille
	if err := j.sert(); err != nil {
		fmt.Fprintln(os.Stderr, "The game could not start:", err)
		os.Exit(1)
	}
}

// isole relance le serveur dans un espace de montage à part, où seul le
// dossier de la partie est visible sous /home/ops : le terminal du jeu ne
// voit ni tes vrais dossiers, ni le disque Windows.
func isole(donnees string) {
	if os.Getenv("VIGILANCE_SANS_ISOLEMENT") != "" {
		return
	}
	moi, err := os.Executable()
	if err != nil {
		return
	}
	os.MkdirAll(filepath.Join(donnees, "outils"), 0o755)
	copie := filepath.Join(donnees, "outils", "vigilance")
	if moi != copie {
		b, err := os.ReadFile(moi)
		if err != nil {
			return
		}
		os.Remove(copie)
		if os.WriteFile(copie, b, 0o755) != nil {
			return
		}
	}
	script := `set -e
mount --bind "$1" /mnt
mount -t tmpfs tmpfs /home
mkdir /home/ops
mount --bind /mnt /home/ops
umount /mnt
mount -t tmpfs tmpfs /mnt
if [ -d /run/WSL ]; then mount -t tmpfs tmpfs /run/WSL; fi
cd /home/ops
shift
exec /home/ops/outils/vigilance -dedans -donnees /home/ops "$@"`
	args := []string{"-Urm", "--propagation", "private", "sh", "-c", script, "sh", donnees}
	flag.Visit(func(f *flag.Flag) {
		if f.Name != "donnees" && f.Name != "dedans" {
			args = append(args, "-"+f.Name+"="+f.Value.String())
		}
	})
	// Essai à blanc d'abord : si le noyau refuse, on s'arrête plutôt que d'exposer les vrais dossiers.
	if exec.Command("unshare", "-Urm", "true").Run() != nil {
		fmt.Fprintln(os.Stderr, "The game could not start: WSL refuses the isolation (unshare).\nTo play anyway, with the terminal open on your real folders: VIGILANCE_SANS_ISOLEMENT=1")
		os.Exit(1)
	}
	chemin, err := exec.LookPath("unshare")
	if err != nil {
		return
	}
	syscall.Exec(chemin, append([]string{"unshare"}, args...), os.Environ())
}
