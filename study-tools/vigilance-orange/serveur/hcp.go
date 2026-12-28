package main

// Imitation locale de l'API HCP Terraform (TFE v2), suffisante pour que le vrai
// binaire terraform fonctionne avec un bloc cloud : login, workspaces, états,
// runs distants, politiques, déclencheurs, projets, équipes.

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/creack/pty"
)

const orga = "ormelis"

type Var struct {
	ID        string `json:"id"`
	Cle       string `json:"cle"`
	Valeur    string `json:"valeur"`
	Categorie string `json:"categorie"` // terraform | env
	HCL       bool   `json:"hcl"`
	Sensible  bool   `json:"sensible"`
}
type Projet struct {
	ID  string `json:"id"`
	Nom string `json:"nom"`
}
type Ensemble struct {
	ID          string `json:"id"`
	Nom         string `json:"nom"`
	Portee      string `json:"portee"` // "" = non affecté, "global", ID de projet, ID d'espace
	Prioritaire bool   `json:"prioritaire"`
	Vars        []Var  `json:"vars"`
}
type Politique struct {
	Nom    string `json:"nom"`
	Niveau string `json:"niveau"`
	Texte  string `json:"texte"`
	Projet string `json:"projet"` // vide = toute l'organisation
}
type Equipe struct {
	Nom     string            `json:"nom"`
	Membres []string          `json:"membres"`
	Droits  map[string]string `json:"droits"` // projet -> read|write|maintain|admin
}
type EtatV struct {
	ID     string `json:"id"`
	Serial int64  `json:"serial"`
	Brut   string `json:"brut"`
	Quand  string `json:"quand"`
}
type Controle struct {
	ID     string `json:"id"`
	Nom    string `json:"nom"`
	Niveau string `json:"niveau"`
	Statut string `json:"statut"`
	Sortie string `json:"sortie"`
}
type Run struct {
	ID          string      `json:"id"`
	Espace      string      `json:"espace"`
	Message     string      `json:"message"`
	Source      string      `json:"source"` // tfe-cli, tfe-configuration-version (Git), tfe-run-trigger, tfe-ui
	Statut      string      `json:"statut"`
	PlanSeul    bool        `json:"plan_seul"`
	Destruction bool        `json:"destruction"`
	RefreshSeul bool        `json:"refresh_seul"`
	Garde       bool        `json:"garde"`
	Cv          string      `json:"cv"`
	Cibles      []string    `json:"cibles"`
	Remplace    []string    `json:"remplace"`
	Vars        [][2]string `json:"vars"`
	LogPlan     string      `json:"log_plan"`
	LogApply    string      `json:"log_apply"`
	PlanFini    bool        `json:"plan_fini"`
	ApplyFini   bool        `json:"apply_fini"`
	Change      bool        `json:"change"`
	N           [3]int      `json:"n"`
	Controles   []Controle  `json:"controles"`
	Quand       string      `json:"quand"`
	AutoApply   bool        `json:"auto_apply"`
	luFin, rate bool        // la fin du journal a été lue par la ligne de commande
}
type Sante struct {
	Actif  bool   `json:"actif"`
	Statut string `json:"statut"` // "", sain, derive
	Detail string `json:"detail"`
}
type Espace struct {
	ID      string            `json:"id"`
	Nom     string            `json:"nom"`
	Projet  string            `json:"projet"`
	Mode    string            `json:"mode"` // remote | local | agent
	Pool    string            `json:"pool"`
	Vars    []Var             `json:"vars"`
	Etats   []EtatV           `json:"etats"`
	Runs    []*Run            `json:"runs"`
	Depot   string            `json:"depot"`   // dépôt git relié
	Dossier string            `json:"dossier"` // dossier de travail dans le dépôt
	Verrou  string            `json:"verrou"`
	Sante   Sante             `json:"sante"`
	Source  []string          `json:"sources"` // espaces dont un apply réussi déclenche un run ici
	Cv      string            `json:"cv"`
	Etiq    map[string]string `json:"etiq"`
}
type HCP struct {
	Jetons     map[string]string `json:"jetons"`
	Projets    []Projet          `json:"projets"`
	Espaces    []*Espace         `json:"espaces"`
	Ensembles  []Ensemble        `json:"ensembles"`
	Politiques []Politique       `json:"politiques"`
	Equipes    []Equipe          `json:"equipes"`
	Pools      []string          `json:"pools"`
}

func hasard(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func nouveauHCP() *HCP {
	return &HCP{Jetons: map[string]string{}, Projets: []Projet{{"prj-defaut", "Default Project"}},
		Equipes: []Equipe{{Nom: "owners", Membres: []string{"Solène Drouard", "you"}, Droits: map[string]string{}}, {Nom: "apprentices", Membres: []string{"Théo Lambrecht"}, Droits: map[string]string{}}},
		Pools:   []string{"basement-agents"}}
}

func (h *HCP) espace(cle string) *Espace {
	for _, e := range h.Espaces {
		if e.ID == cle || e.Nom == cle {
			return e
		}
	}
	return nil
}
func (h *HCP) run(id string) (*Espace, *Run) {
	for _, e := range h.Espaces {
		for _, r := range e.Runs {
			if r.ID == id {
				return e, r
			}
		}
	}
	return nil, nil
}
func (h *HCP) projet(cle string) *Projet {
	for i := range h.Projets {
		if h.Projets[i].ID == cle || h.Projets[i].Nom == cle {
			return &h.Projets[i]
		}
	}
	return nil
}
func (h *HCP) cree(nom, projet string) *Espace {
	if projet == "" {
		projet = "prj-defaut"
	}
	e := &Espace{ID: "ws-" + hasard(8), Nom: nom, Projet: projet, Mode: "remote", Etiq: map[string]string{}}
	h.Espaces = append(h.Espaces, e)
	return e
}
func (e *Espace) etat() string {
	if len(e.Etats) == 0 {
		return ""
	}
	return e.Etats[len(e.Etats)-1].Brut
}
func (e *Espace) pose(brut string) {
	var s struct {
		Serial int64 `json:"serial"`
	}
	json.Unmarshal([]byte(brut), &s)
	e.Etats = append(e.Etats, EtatV{ID: "sv-" + hasard(8), Serial: s.Serial, Brut: brut, Quand: heureHistoire()})
}

// ---- JSON:API ----

type jm = map[string]any

func doc(t, id string, attrs jm, rels jm) jm {
	d := jm{"type": t, "id": id, "attributes": attrs}
	if rels != nil {
		d["relationships"] = rels
	}
	return d
}
func rel(t, id string) jm {
	if id == "" {
		return jm{"data": nil}
	}
	return jm{"data": jm{"type": t, "id": id}}
}

const vieux = "2026-01-05T08:00:00.000Z"

func (j *Jeu) docEspace(e *Espace) jm {
	var vcs any
	if e.Depot != "" {
		vcs = jm{"branch": "main", "identifier": orga + "/" + e.Depot, "display-identifier": orga + "/" + e.Depot, "service-provider": "github"}
	}
	rels := jm{"organization": rel("organizations", orga), "project": rel("projects", e.Projet)}
	if len(e.Runs) > 0 {
		rels["current-run"] = rel("runs", e.Runs[len(e.Runs)-1].ID)
	}
	return doc("workspaces", e.ID, jm{"name": e.Nom, "operations": e.Mode != "local", "execution-mode": e.Mode, "locked": e.Verrou != "", "terraform-version": j.versionTF,
		"vcs-repo": vcs, "working-directory": "", "created-at": vieux, "updated-at": vieux, "structured-run-output-enabled": false, "speculative-enabled": true, "auto-apply": false,
		"global-remote-state": true, "queue-all-runs": false, "resource-count": 0, "tag-names": []string{}, "actions": jm{"is-destroyable": true},
		"permissions": jm{"can-destroy": true, "can-force-unlock": true, "can-lock": true, "can-queue-apply": true, "can-queue-destroy": true, "can-queue-run": true, "can-read-settings": true, "can-read-state-versions": true, "can-read-variable": true, "can-unlock": true, "can-update": true, "can-update-variable": true, "can-force-delete": true}}, rels)
}

func (j *Jeu) docRun(r *Run) jm {
	var pcs []jm
	for _, c := range r.Controles {
		pcs = append(pcs, jm{"type": "policy-checks", "id": c.ID})
	}
	if pcs == nil {
		pcs = []jm{}
	}
	conf := r.Statut == "planned" || r.Statut == "policy_checked" || r.Statut == "planned_and_saved"
	return doc("runs", r.ID, jm{"status": r.Statut, "message": r.Message, "has-changes": r.Change, "is-destroy": r.Destruction, "plan-only": r.PlanSeul, "refresh": true, "refresh-only": r.RefreshSeul, "save-plan": r.Garde, "source": r.Source, "created-at": vieux, "terraform-version": j.versionTF, "auto-apply": r.AutoApply,
		"actions":     jm{"is-cancelable": false, "is-confirmable": conf && r.Change, "is-discardable": conf, "is-force-cancelable": false},
		"permissions": jm{"can-apply": true, "can-cancel": true, "can-discard": true, "can-force-cancel": true, "can-force-execute": true}},
		jm{"workspace": rel("workspaces", r.Espace), "plan": rel("plans", "plan-"+r.ID), "apply": rel("applies", "apply-"+r.ID), "configuration-version": rel("configuration-versions", r.Cv), "policy-checks": jm{"data": pcs}, "task-stages": jm{"data": []jm{}}})
}

func docsAPI(w http.ResponseWriter, statut int, data any, inclus ...jm) {
	w.Header().Set("Content-Type", "application/vnd.api+json")
	w.WriteHeader(statut)
	d := jm{"data": data}
	if len(inclus) > 0 {
		d["included"] = inclus
	}
	if l, ok := data.([]jm); ok {
		d["meta"] = jm{"pagination": jm{"current-page": 1, "prev-page": nil, "next-page": nil, "total-pages": 1, "total-count": len(l)}}
	}
	json.NewEncoder(w).Encode(d)
}

func (j *Jeu) tfe(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("TFP-API-Version", "2.6")
	w.Header().Set("TFP-AppName", "HCP Terraform")
	chemin := strings.Trim(strings.TrimPrefix(r.URL.Path, "/tfe/api/v2"), "/")
	p := strings.Split(chemin, "/")
	if chemin == "ping" {
		w.WriteHeader(204)
		return
	}
	corps, _ := io.ReadAll(r.Body)
	j.mu.Lock()
	h := j.p.HCP
	libere := false
	fin := func() {
		if !libere {
			libere = true
			j.mu.Unlock()
		}
	}
	defer fin()
	nonTrouve := func() {
		w.Header().Set("Content-Type", "application/vnd.api+json")
		w.WriteHeader(404)
		fmt.Fprint(w, `{"errors":[{"status":"404","title":"not found"}]}`)
	}
	// Adresses signées : pas d'en-tête d'autorisation.
	if p[0] == "televersement" && r.Method == "PUT" {
		os.MkdirAll(j.dirCV(), 0o755)
		os.WriteFile(filepath.Join(j.dirCV(), filepath.Base(p[1])+".tgz"), corps, 0o644)
		w.WriteHeader(200)
		return
	}
	if p[0] == "etat-brut" {
		e := h.espace(p[1])
		if e == nil {
			nonTrouve()
			return
		}
		if r.Method == "PUT" {
			for i := range e.Etats {
				if e.Etats[i].ID == p[2] {
					e.Etats[i].Brut = string(corps)
				}
			}
			fin()
			j.reveille()
			return
		}
		for _, s := range e.Etats {
			if s.ID == p[2] {
				fmt.Fprint(w, s.Brut)
			}
		}
		return
	}
	if p[0] == "journal" {
		_, x := h.run(p[2])
		if x == nil {
			nonTrouve()
			return
		}
		txt, fini := x.LogPlan, x.PlanFini
		if p[1] == "apply" {
			txt, fini = x.LogApply, x.ApplyFini
		}
		var lim, off int
		fmt.Sscan(r.URL.Query().Get("limit"), &lim)
		fmt.Sscan(r.URL.Query().Get("offset"), &off)
		if txt != "" {
			txt = "\x02" + txt
		}
		if fini {
			txt += "\x03"
		}
		if off < len(txt) {
			f := min(len(txt), off+lim)
			if p[1] == "apply" && fini && f == len(txt) {
				x.luFin = true
				if x.rate { // terraform relit le statut aussitôt après le journal
					x.Statut = "errored"
				}
				if x.rate { // terraform relit le statut aussitôt après le journal
					x.Statut = "errored"
				}
			}
			io.WriteString(w, txt[off:f])
		}
		return
	}
	jeton := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if h.Jetons[jeton] == "" {
		w.Header().Set("Content-Type", "application/vnd.api+json")
		w.WriteHeader(401)
		fmt.Fprint(w, `{"errors":[{"status":"401","title":"unauthorized"}]}`)
		return
	}
	var env struct {
		Data struct {
			Attributes    jm `json:"attributes"`
			Relationships map[string]struct {
				Data any `json:"data"`
			} `json:"relationships"`
		} `json:"data"`
	}
	json.Unmarshal(corps, &env)
	at := env.Data.Attributes
	relID := func(k string) string {
		if m, ok := env.Data.Relationships[k].Data.(map[string]any); ok {
			s, _ := m["id"].(string)
			return s
		}
		return ""
	}
	as := func(k string) string { s, _ := at[k].(string); return s }
	ab := func(k string) bool { b, _ := at[k].(bool); return b }

	switch {
	case chemin == "account/details":
		docsAPI(w, 200, doc("users", "user-ops", jm{"username": "ops-ormelis", "email": "ops@ormelis.example"}, nil))
	case p[0] == "organizations" && (len(p) < 2 || p[1] != orga):
		nonTrouve()
	case p[0] == "organizations" && len(p) == 2:
		docsAPI(w, 200, doc("organizations", orga, jm{"name": orga, "permissions": jm{}}, nil))
	case p[0] == "organizations" && p[2] == "entitlement-set":
		docsAPI(w, 200, doc("entitlement-sets", "org-ormelis", jm{"agents": true, "operations": true, "private-module-registry": true, "sentinel": true, "state-storage": true, "teams": true, "vcs-integrations": true, "run-tasks": true}, nil))
	case p[0] == "organizations" && p[2] == "projects":
		if r.Method == "POST" {
			pr := Projet{"prj-" + hasard(6), as("name")}
			h.Projets = append(h.Projets, pr)
			docsAPI(w, 201, doc("projects", pr.ID, jm{"name": pr.Nom}, nil))
			return
		}
		l := []jm{}
		filtre := r.URL.Query().Get("filter[names]")
		for _, pr := range h.Projets {
			if filtre == "" || strings.EqualFold(filtre, pr.Nom) {
				l = append(l, doc("projects", pr.ID, jm{"name": pr.Nom}, nil))
			}
		}
		docsAPI(w, 200, l)
	case p[0] == "organizations" && p[2] == "workspaces" && len(p) == 3 && r.Method == "GET":
		l := []jm{}
		q := r.URL.Query()
		for _, e := range h.Espaces {
			if n := q.Get("search[name]"); n != "" && !strings.Contains(e.Nom, n) {
				continue
			}
			if n := q.Get("filter[project][id]"); n != "" && e.Projet != n {
				continue
			}
			ok := true
			for i := 0; ; i++ {
				k := q.Get(fmt.Sprintf("filter[tagged][%d][key]", i))
				if k == "" {
					break
				}
				v, a := e.Etiq[k]
				ok = ok && a && v == q.Get(fmt.Sprintf("filter[tagged][%d][value]", i))
			}
			if t := q.Get("search[tags]"); t != "" {
				for _, k := range strings.Split(t, ",") {
					_, a := e.Etiq[k]
					ok = ok && a
				}
			}
			if ok {
				l = append(l, j.docEspace(e))
			}
		}
		docsAPI(w, 200, l)
	case p[0] == "organizations" && p[2] == "workspaces" && len(p) == 3 && r.Method == "POST":
		if h.espace(as("name")) != nil {
			w.WriteHeader(422)
			return
		}
		e := h.cree(as("name"), relID("project"))
		if tb, ok := env.Data.Relationships["tag-bindings"].Data.([]any); ok {
			_ = tb
		}
		fin()
		j.reveille()
		docsAPI(w, 201, j.docEspace(e))
	case p[0] == "organizations" && p[2] == "workspaces" && len(p) == 4:
		e := h.espace(p[3])
		if e == nil {
			nonTrouve()
			return
		}
		docsAPI(w, 200, j.docEspace(e))
	case p[0] == "organizations" && p[2] == "runs":
		docsAPI(w, 200, []jm{})
	case p[0] == "organizations" && p[2] == "capacity":
		docsAPI(w, 200, doc("organization-capacity", orga, jm{"pending": 0, "running": 0}, nil))
	case p[0] == "workspaces" && len(p) >= 2:
		e := h.espace(p[1])
		if e == nil {
			nonTrouve()
			return
		}
		reste := strings.Join(p[2:], "/")
		switch {
		case reste == "" && (r.Method == "GET" || r.Method == "PATCH"):
			docsAPI(w, 200, j.docEspace(e))
		case reste == "actions/lock":
			if e.Verrou != "" {
				w.Header().Set("Content-Type", "application/vnd.api+json")
				w.WriteHeader(409)
				fmt.Fprint(w, `{"errors":[{"status":"409","title":"conflict","detail":"workspace already locked"}]}`)
				return
			}
			e.Verrou = "terraform"
			docsAPI(w, 200, j.docEspace(e))
		case reste == "actions/unlock" || reste == "actions/force-unlock":
			e.Verrou = ""
			docsAPI(w, 200, j.docEspace(e))
		case reste == "actions/safe-delete" || (reste == "" && r.Method == "DELETE"):
			for i, x := range h.Espaces {
				if x == e {
					h.Espaces = append(h.Espaces[:i], h.Espaces[i+1:]...)
					break
				}
			}
			w.WriteHeader(204)
		case strings.HasSuffix(reste, "tag-bindings"):
			if d, ok := env.Data.Relationships["tag-bindings"].Data.([]any); ok {
				_ = d
			}
			var liste struct {
				Data []struct {
					Attributes struct{ Key, Value string } `json:"attributes"`
				} `json:"data"`
			}
			json.Unmarshal(corps, &liste)
			for _, t := range liste.Data {
				e.Etiq[t.Attributes.Key] = t.Attributes.Value
			}
			l := []jm{}
			for k, v := range e.Etiq {
				l = append(l, doc("tag-bindings", "tb-"+k, jm{"key": k, "value": v}, nil))
			}
			docsAPI(w, 200, l)
		case reste == "relationships/tags":
			var liste struct {
				Data []struct {
					Attributes struct{ Name string } `json:"attributes"`
				} `json:"data"`
			}
			json.Unmarshal(corps, &liste)
			for _, t := range liste.Data {
				e.Etiq[t.Attributes.Name] = ""
			}
			w.WriteHeader(204)
		case reste == "current-state-version":
			if len(e.Etats) == 0 {
				nonTrouve()
				return
			}
			docsAPI(w, 200, j.docEtat(e, e.Etats[len(e.Etats)-1]))
		case reste == "current-state-version-outputs":
			docsAPI(w, 200, sorties(e))
		case reste == "state-versions" && r.Method == "POST":
			ser, _ := at["serial"].(float64)
			b, _ := base64.StdEncoding.DecodeString(as("state"))
			s := EtatV{ID: "sv-" + hasard(8), Serial: int64(ser), Brut: string(b), Quand: heureHistoire()}
			e.Etats = append(e.Etats, s)
			docsAPI(w, 201, j.docEtat(e, s))
		case reste == "configuration-versions":
			// Une configuration spéculative (terraform plan) se reconnaît à son identifiant : son run ne s'applique jamais.
			id := "cv-" + hasard(8)
			if ab("speculative") {
				id = "cv-s" + hasard(8)
			}
			docsAPI(w, 201, j.docCV(id, ab("speculative")))
		case reste == "vars" || reste == "all-vars":
			l := []jm{}
			for _, v := range j.varsDe(e) {
				val := v.Valeur
				if v.Sensible {
					val = ""
				}
				l = append(l, doc("vars", v.ID, jm{"key": v.Cle, "value": val, "category": v.Categorie, "hcl": v.HCL, "sensitive": v.Sensible}, nil))
			}
			docsAPI(w, 200, l)
		case reste == "runs":
			l := []jm{}
			for _, x := range e.Runs {
				l = append(l, j.docRun(x))
			}
			docsAPI(w, 200, l)
		default:
			nonTrouve()
		}
	case p[0] == "configuration-versions" && len(p) == 2:
		docsAPI(w, 200, j.docCV(p[1], strings.HasPrefix(p[1], "cv-s")))
	case p[0] == "runs" && len(p) == 1:
		e := h.espace(relID("workspace"))
		if e == nil {
			nonTrouve()
			return
		}
		x := &Run{Message: as("message"), Source: "tfe-cli", PlanSeul: ab("plan-only"), Destruction: ab("is-destroy"), RefreshSeul: ab("refresh-only"), Garde: ab("save-plan"), Cv: relID("configuration-version"), AutoApply: ab("auto-apply")}
		x.PlanSeul = x.PlanSeul || strings.HasPrefix(x.Cv, "cv-s")
		if x.Message == "" {
			x.Message = "Queued manually using Terraform"
		}
		for k, dst := range map[string]*[]string{"target-addrs": &x.Cibles, "replace-addrs": &x.Remplace} {
			if l, ok := at[k].([]any); ok {
				for _, s := range l {
					*dst = append(*dst, fmt.Sprint(s))
				}
			}
		}
		if l, ok := at["variables"].([]any); ok {
			for _, v := range l {
				m, _ := v.(map[string]any)
				g := func(a, b string) string {
					if s, ok := m[a].(string); ok {
						return s
					}
					s, _ := m[b].(string)
					return s
				}
				x.Vars = append(x.Vars, [2]string{g("key", "Key"), g("value", "Value")})
			}
		}
		j.lanceRun(e, x)
		docsAPI(w, 201, j.docRun(x))
	case p[0] == "runs" && len(p) >= 2:
		e, x := h.run(p[1])
		if x == nil {
			nonTrouve()
			return
		}
		if len(p) == 4 && p[2] == "actions" {
			ok := true
			switch p[3] {
			case "apply":
				ok = j.confirme(e, x)
			case "discard":
				x.Statut = "discarded"
			case "cancel":
				x.Statut = "canceled"
			}
			if !ok {
				w.WriteHeader(409)
				return
			}
			w.WriteHeader(202)
			return
		}
		if len(p) == 3 { // run-events et autres listes que le jeu ne remplit pas
			docsAPI(w, 200, []jm{})
			return
		}
		docsAPI(w, 200, j.docRun(x), j.docEspace(e), j.docPlan(x))
	case p[0] == "plans" && len(p) == 2:
		_, x := h.run(strings.TrimPrefix(p[1], "plan-"))
		if x == nil {
			nonTrouve()
			return
		}
		docsAPI(w, 200, j.docPlan(x))
	case p[0] == "applies" && len(p) == 2:
		_, x := h.run(strings.TrimPrefix(p[1], "apply-"))
		if x == nil {
			nonTrouve()
			return
		}
		st := "running"
		if x.ApplyFini {
			st = "finished"
		}
		docsAPI(w, 200, doc("applies", p[1], jm{"status": st, "log-read-url": j.base() + "/tfe/api/v2/journal/apply/" + x.ID}, nil))
	case p[0] == "policy-checks" && len(p) >= 2:
		for _, e := range h.Espaces {
			for _, x := range e.Runs {
				for i := range x.Controles {
					c := &x.Controles[i]
					if c.ID != p[1] {
						continue
					}
					if len(p) == 3 && p[2] == "output" {
						fmt.Fprint(w, c.Sortie)
						return
					}
					if len(p) == 4 && p[3] == "override" {
						j.passeOutre(x, c)
					}
					docsAPI(w, 200, doc("policy-checks", c.ID, jm{"status": c.Statut, "scope": "organization", "actions": jm{"is-overridable": c.Statut == "soft_failed"}, "permissions": jm{"can-override": true}, "result": jm{"result": c.Statut == "passed"}}, nil))
					return
				}
			}
		}
		nonTrouve()
	case p[0] == "state-versions" && len(p) >= 2:
		for _, e := range h.Espaces {
			for _, s := range e.Etats {
				if s.ID == p[1] {
					if len(p) == 3 {
						docsAPI(w, 200, sorties(e))
					} else {
						docsAPI(w, 200, j.docEtat(e, s))
					}
					return
				}
			}
		}
		nonTrouve()
	case p[0] == "state-version-outputs" && len(p) == 2:
		for _, e := range h.Espaces {
			for _, s := range sortiesBrutes(e) {
				if s["id"] == p[1] {
					docsAPI(w, 200, s)
					return
				}
			}
		}
		nonTrouve()
	default:
		nonTrouve()
	}
}

func (j *Jeu) docPlan(x *Run) jm {
	st := "running"
	if x.PlanFini {
		st = "finished"
	}
	return doc("plans", "plan-"+x.ID, jm{"status": st, "has-changes": x.Change, "log-read-url": j.base() + "/tfe/api/v2/journal/plan/" + x.ID, "resource-additions": x.N[0], "resource-changes": x.N[1], "resource-destructions": x.N[2]}, nil)
}
func (j *Jeu) docCV(id string, spec bool) jm {
	st := "pending"
	if _, e := os.Stat(filepath.Join(j.dirCV(), id+".tgz")); e == nil {
		st = "uploaded"
	}
	return doc("configuration-versions", id, jm{"status": st, "speculative": spec, "auto-queue-runs": false, "source": "tfe-api", "upload-url": j.base() + "/tfe/api/v2/televersement/" + id}, nil)
}
func (j *Jeu) docEtat(e *Espace, s EtatV) jm {
	u := j.base() + "/tfe/api/v2/etat-brut/" + e.ID + "/" + s.ID
	return doc("state-versions", s.ID, jm{"created-at": vieux, "serial": s.Serial, "status": "finalized", "hosted-state-download-url": u, "hosted-state-upload-url": u, "hosted-json-state-upload-url": j.base() + "/tfe/api/v2/televersement/json-ignore", "resources-processed": true, "terraform-version": j.versionTF}, nil)
}
func sortiesBrutes(e *Espace) []jm {
	var s struct {
		Outputs map[string]struct {
			Value     any  `json:"value"`
			Type      any  `json:"type"`
			Sensitive bool `json:"sensitive"`
		} `json:"outputs"`
	}
	json.Unmarshal([]byte(e.etat()), &s)
	l := []jm{}
	for k, o := range s.Outputs {
		l = append(l, doc("state-version-outputs", "wsout-"+e.ID+"-"+k, jm{"name": k, "value": o.Value, "sensitive": o.Sensitive, "type": "string", "detailed-type": o.Type}, nil))
	}
	sort.Slice(l, func(i, k int) bool { return fmt.Sprint(l[i]["id"]) < fmt.Sprint(l[k]["id"]) })
	return l
}
func sorties(e *Espace) []jm {
	l := sortiesBrutes(e)
	for _, o := range l {
		a := o["attributes"].(jm)
		if a["sensitive"] == true {
			a["value"] = nil
		}
	}
	return l
}

// varsDe : variables effectives, l'espace l'emporte sur un ensemble non prioritaire.
func (j *Jeu) varsDe(e *Espace) []Var {
	h := j.p.HCP
	m := map[string]Var{}
	pose := func(l []Var) {
		for _, v := range l {
			m[v.Categorie+"/"+v.Cle] = v
		}
	}
	passe := func(prio bool) {
		for _, portee := range []string{"global", e.Projet, e.ID} {
			for _, s := range h.Ensembles {
				if s.Portee == portee && s.Prioritaire == prio {
					pose(s.Vars)
				}
			}
		}
	}
	passe(false)
	pose(e.Vars)
	passe(true)
	var out []Var
	for _, v := range m {
		out = append(out, v)
	}
	sort.Slice(out, func(i, k int) bool { return out[i].Cle < out[k].Cle })
	return out
}

func (j *Jeu) dirCV() string { return filepath.Join(j.maison, ".distant", "configurations") }

// ---- exécution des runs ----

func detar(fichier, dest string) error {
	f, err := os.Open(fichier)
	if err != nil {
		return err
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	t := tar.NewReader(z)
	for {
		h, err := t.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		c := filepath.Join(dest, filepath.Clean("/"+h.Name))
		if strings.Contains(c, "/.terraform/") {
			continue
		}
		switch h.Typeflag {
		case tar.TypeDir:
			os.MkdirAll(c, 0o755)
		case tar.TypeReg:
			os.MkdirAll(filepath.Dir(c), 0o755)
			b, _ := io.ReadAll(t)
			os.WriteFile(c, b, 0o644)
		}
	}
}

// lanceRun suppose le verrou j.mu tenu.
func (j *Jeu) lanceRun(e *Espace, x *Run) {
	x.ID, x.Espace, x.Statut, x.Quand = "run-"+hasard(8), e.ID, "planning", heureHistoire()
	e.Runs = append(e.Runs, x)
	if x.Source != "tfe-cli" || !x.PlanSeul {
		e.Cv = x.Cv
	}
	vars, etat, mode := j.varsDe(e), e.etat(), e.Mode
	var pols []Politique
	for _, p := range j.p.HCP.Politiques {
		if p.Projet == "" || p.Projet == e.Projet {
			pols = append(pols, p)
		}
	}
	go j.execute(e, x, vars, etat, mode, pols)
}

func (j *Jeu) dirRun(x *Run) string { return filepath.Join(j.maison, ".distant", x.ID) }

func (j *Jeu) envRun(vars []Var, mode string) []string {
	atelier := "distant"
	if mode == "agent" {
		atelier = "agent"
	}
	env := []string{"HOME=" + filepath.Join(j.maison, ".distant"), "PATH=/usr/bin:/bin", "TF_CLI_CONFIG_FILE=" + filepath.Join(j.maison, ".distant", "terraformrc"), "CHECKPOINT_DISABLE=1", "TF_IN_AUTOMATION=1", "TF_INPUT=0", "TERM=xterm-256color",
		"POSTE_API=" + j.base(), "POSTE_JETON=" + j.jeton, "POSTE_ATELIER=" + atelier, "ARM_SUBSCRIPTION_ID=5c1e0000-0a0a-4b4b-8c8c-000000000042"}
	for _, v := range vars {
		if v.Categorie == "env" {
			env = append(env, v.Cle+"="+v.Valeur)
		}
	}
	return env
}

func (j *Jeu) tf(dir string, env []string, sortie func(string), args ...string) int {
	ctx, stop := context.WithTimeout(context.Background(), 3*time.Minute)
	defer stop()
	c := exec.CommandContext(ctx, j.binTF, args...)
	c.Dir, c.Env = dir, env
	f, err := pty.StartWithSize(c, &pty.Winsize{Rows: 50, Cols: 120})
	if err != nil {
		sortie(err.Error())
		return 1
	}
	b := make([]byte, 8192)
	for {
		n, e := f.Read(b)
		if n > 0 {
			sortie(strings.ReplaceAll(string(b[:n]), "\r\n", "\n"))
		}
		if e != nil {
			break
		}
	}
	err = c.Wait()
	f.Close()
	if err != nil {
		return 1
	}
	return 0
}

func citeHCL(v Var) string {
	if v.HCL {
		return v.Cle + " = " + v.Valeur + "\n"
	}
	b, _ := json.Marshal(v.Valeur)
	return v.Cle + " = " + strings.ReplaceAll(string(b), "${", "$${") + "\n"
}

func (j *Jeu) execute(e *Espace, x *Run, vars []Var, etat, mode string, pols []Politique) {
	dir := j.dirRun(x)
	os.MkdirAll(dir, 0o755)
	ecrit := func(s string) { j.mu.Lock(); x.LogPlan += s; j.mu.Unlock(); j.diffuse("hcp", nil) }
	finit := func(statut string) {
		j.mu.Lock()
		x.Statut, x.PlanFini = statut, true
		j.mu.Unlock()
		j.diffuse("hcp", nil)
		j.reveille()
	}
	ecrit("Terraform v" + j.versionTF + "\non linux_amd64\nInitializing plugins and modules...\n")
	if err := detar(filepath.Join(j.dirCV(), x.Cv+".tgz"), dir); err != nil {
		ecrit("\nError: configuration version could not be read: " + err.Error() + "\n")
		finit("errored")
		return
	}
	os.WriteFile(filepath.Join(dir, "zz_distant_override.tf"), []byte("terraform {\n  backend \"local\" {}\n}\n"), 0o644)
	if etat != "" {
		os.WriteFile(filepath.Join(dir, "terraform.tfstate"), []byte(etat), 0o600)
	}
	tv := ""
	for _, v := range vars {
		if v.Categorie == "terraform" {
			tv += citeHCL(v)
		}
	}
	if tv != "" {
		os.WriteFile(filepath.Join(dir, "zz_espace.auto.tfvars"), []byte(tv), 0o600)
	}
	env := j.envRun(vars, mode)
	var init bytes.Buffer
	if j.tf(dir, env, func(s string) { init.WriteString(s) }, "init", "-input=false") != 0 {
		ecrit(init.String())
		finit("errored")
		return
	}
	args := []string{"plan", "-input=false", "-out=tfplan"}
	if x.Destruction {
		args = append(args, "-destroy")
	}
	if x.RefreshSeul {
		args = append(args, "-refresh-only")
	}
	for _, c := range x.Cibles {
		args = append(args, "-target="+c)
	}
	for _, c := range x.Remplace {
		args = append(args, "-replace="+c)
	}
	for _, v := range x.Vars {
		os.WriteFile(filepath.Join(dir, "zzz_"+v[0]+".auto.tfvars"), []byte(v[0]+" = "+v[1]+"\n"), 0o600)
	}
	// Les dernières lignes « Saved the plan to… » n'existent pas dans un run distant.
	filtre := func(s string) {
		if i := strings.Index(s, "Saved the plan to:"); i >= 0 {
			s = reLigneFin.ReplaceAllString(s[:i], "")
		}
		if strings.Contains(s, "terraform apply \"tfplan\"") {
			return
		}
		ecrit(s)
	}
	if j.tf(dir, env, filtre, args...) != 0 {
		finit("errored")
		return
	}
	js := j.montre(dir, env)
	var pl planJSON
	json.Unmarshal(js, &pl)
	j.mu.Lock()
	x.Change, x.N = pl.bilan()
	var pires string
	for _, p := range pols {
		if x.RefreshSeul {
			break
		}
		c := evalue(p, pl)
		x.Controles = append(x.Controles, c)
		if c.Statut == "hard_failed" || (c.Statut == "soft_failed" && pires == "") {
			pires = c.Statut
		}
	}
	x.PlanFini = true
	switch {
	case pires == "hard_failed":
		x.Statut = "errored"
	case !x.Change || x.PlanSeul:
		x.Statut = "planned_and_finished"
	case pires == "soft_failed":
		x.Statut = "policy_override"
	case x.Garde:
		x.Statut = "planned_and_saved"
	case len(x.Controles) > 0:
		x.Statut = "policy_checked"
	default:
		x.Statut = "planned"
	}
	if x.AutoApply && (x.Statut == "planned" || x.Statut == "policy_checked") {
		j.confirme(e, x)
	}
	j.mu.Unlock()
	j.diffuse("hcp", nil)
	j.reveille()
}

var reLigneFin = regexp.MustCompile(`(\x1b\[[0-9;]*m)*[─\-]{20,}\s*$`)

func (j *Jeu) montre(dir string, env []string) []byte {
	c := exec.Command(j.binTF, "show", "-json", "tfplan")
	c.Dir, c.Env = dir, env
	b, _ := c.Output()
	return b
}

func (j *Jeu) passeOutre(x *Run, c *Controle) {
	if c.Statut == "soft_failed" {
		c.Statut = "overridden"
		x.Statut = "policy_checked"
		j.note("politique-outre")
	}
}

// confirme suppose le verrou tenu.
func (j *Jeu) confirme(e *Espace, x *Run) bool {
	switch x.Statut {
	case "planned", "policy_checked", "planned_and_saved":
	default:
		return false
	}
	if !x.Change {
		return false
	}
	x.Statut = "applying"
	vars, mode := j.varsDe(e), e.Mode
	go func() {
		dir := j.dirRun(x)
		env := j.envRun(vars, mode)
		ecrit := func(s string) { j.mu.Lock(); x.LogApply += s; j.mu.Unlock(); j.diffuse("hcp", nil) }
		ecrit("Terraform v" + j.versionTF + "\non linux_amd64\nInitializing plugins and modules...\n")
		code := j.tf(dir, env, ecrit, "apply", "-input=false", "tfplan")
		j.mu.Lock()
		if b, err := os.ReadFile(filepath.Join(dir, "terraform.tfstate")); err == nil && len(b) > 0 {
			e.pose(string(b))
		}
		x.ApplyFini, x.rate = true, code != 0
		// Si le run passe en erreur avant que terraform ait lu le journal, il sort sans afficher la cause.
		for i := 0; code != 0 && x.Source == "tfe-cli" && !x.luFin && i < 60; i++ {
			j.mu.Unlock()
			time.Sleep(200 * time.Millisecond)
			j.mu.Lock()
		}
		x.Statut = "applied"
		if code != 0 {
			x.Statut = "errored"
		} else {
			for _, y := range j.p.HCP.Espaces {
				if contient(y.Source, e.ID) && y.Cv != "" {
					j.lanceRun(y, &Run{Message: "Triggered by successful apply in " + e.Nom, Source: "tfe-run-trigger", Cv: y.Cv})
				}
			}
		}
		j.mu.Unlock()
		os.RemoveAll(filepath.Join(dir, ".terraform"))
		j.diffuse("hcp", nil)
		j.mondeChange()
	}()
	return true
}

// ---- lecture d'un plan JSON et politiques ----

type changement struct {
	Address string `json:"address"`
	Type    string `json:"type"`
	Mode    string `json:"mode"`
	Change  struct {
		Actions   []string       `json:"actions"`
		After     map[string]any `json:"after"`
		Before    map[string]any `json:"before"`
		Importing any            `json:"importing"`
	} `json:"change"`
}
type planJSON struct {
	Changes []changement `json:"resource_changes"`
	Drift   []changement `json:"resource_drift"`
	Outputs map[string]struct {
		Actions []string `json:"actions"`
	} `json:"output_changes"`
}

func (p planJSON) bilan() (bool, [3]int) {
	var n [3]int
	ch := false
	for _, c := range p.Changes {
		if c.Mode == "data" {
			continue
		}
		for _, a := range c.Change.Actions {
			switch a {
			case "create":
				n[0]++
				ch = true
			case "update":
				n[1]++
				ch = true
			case "delete":
				n[2]++
				ch = true
			case "forget":
				ch = true
			}
		}
		if c.Change.Importing != nil {
			ch = true
		}
	}
	for _, o := range p.Outputs {
		if len(o.Actions) > 0 && o.Actions[0] != "no-op" {
			ch = true
		}
	}
	return ch, n
}

func evalue(p Politique, pl planJSON) Controle {
	c := Controle{ID: "polchk-" + hasard(6), Nom: p.Nom, Niveau: p.Niveau, Statut: "passed"}
	var fautes []string
	for _, r := range pl.Changes {
		if r.Mode == "data" || r.Change.After == nil {
			continue
		}
		switch p.Nom {
		case "required-tags":
			t := trouveType(r.Type)
			if t == nil {
				continue
			}
			for _, ch := range t.Champs {
				if ch.Nom != "tags" {
					continue
				}
				tg, _ := r.Change.After["tags"].(map[string]any)
				for _, k := range []string{"service", "owner"} {
					if s, _ := tg[k].(string); s == "" {
						fautes = append(fautes, fmt.Sprintf("%s: tag \"%s\" is missing", r.Address, k))
					}
				}
			}
		case "controlled-sizes":
			if s, _ := r.Change.After["sku_name"].(string); strings.HasPrefix(s, "P") {
				fautes = append(fautes, fmt.Sprintf("%s: size %s is reserved for approved emergencies", r.Address, s))
			}
		}
	}
	res := "true"
	if len(fautes) > 0 {
		res = "false"
		c.Statut = map[string]string{"hard-mandatory": "hard_failed", "soft-mandatory": "soft_failed"}[p.Niveau]
		if c.Statut == "" {
			c.Statut = "passed"
		}
	}
	c.Sortie = fmt.Sprintf("Sentinel Result: %s\n\n1 policies evaluated.\n\n## Policy 1: %s (%s)\n\nResult: %s\n", res, p.Nom, p.Niveau, res)
	if len(fautes) > 0 {
		c.Sortie += "\nDescription: " + p.Texte + "\n\nprint() output:\n\n  " + strings.Join(fautes, "\n  ") + "\n"
	}
	return c
}
