package main

import (
	"fmt"
	"strings"
	"time"
)

// Actions faites à la souris dans les consoles.

func (j *Jeu) console(a string, q map[string]any) string {
	id, _ := q["id"].(string)
	j.mu.Lock()
	defer j.mu.Unlock()
	m := j.p.Monde
	switch a {
	case "rempart/supprimer":
		o := m.table("rempart_policy")[id]
		if o == nil {
			return "rule not found"
		}
		delete(m.table("rempart_policy"), id)
		m.trace("rempart", "you (console)", "deletion", o.s("name"))
	case "rempart/session":
		for i, s := range m.Sessions {
			if s.s("id") == id {
				m.Sessions = append(m.Sessions[:i], m.Sessions[i+1:]...)
				m.trace("rempart", "you (console)", "session closed", s.s("user"))
				return ""
			}
		}
		return "session not found"
	case "nova/redemarrer":
		o := m.table("nova_vm")[id]
		if o == nil {
			return "machine not found"
		}
		m.trace("nova", "you (console)", "restart", o.s("name"))
	case "azure/https":
		o := m.table("azurerm_linux_web_app")[id]
		if o == nil {
			return "application not found"
		}
		v, _ := o["https_only"].(bool)
		o["https_only"] = !v
		m.trace("azure", "you (portal)", "modification", o.s("name"))
	default:
		return "unknown action"
	}
	return ""
}

func (j *Jeu) actionHCP(a string, q map[string]any) (any, string) {
	s := func(k string) string { v, _ := q[k].(string); return strings.TrimSpace(v) }
	b := func(k string) bool { v, _ := q[k].(bool); return v }
	j.mu.Lock()
	defer j.mu.Unlock()
	h := j.p.HCP
	e := h.espace(s("espace"))
	besoin := func() bool { return e == nil }
	ok := jm{"ok": true}
	switch a {
	case "jeton/creer":
		t := "ormelis." + hasard(20)
		d := s("description")
		if d == "" {
			d = "terraform login"
		}
		h.Jetons[t] = d
		return jm{"jeton": t}, ""
	case "espace/creer":
		if s("nom") == "" || h.espace(s("nom")) != nil {
			return nil, "Give a name that does not exist yet."
		}
		h.cree(s("nom"), s("projet"))
	case "espace/projet":
		if besoin() || h.projet(s("projet")) == nil {
			return nil, "unknown workspace or project"
		}
		e.Projet = s("projet")
	case "espace/mode":
		if besoin() {
			return nil, "unknown workspace"
		}
		if s("mode") == "agent" && !contient(h.Pools, s("pool")) {
			return nil, "Agent mode needs an agent pool."
		}
		e.Mode, e.Pool = s("mode"), s("pool")
	case "espace/sante":
		if besoin() {
			return nil, "unknown workspace"
		}
		e.Sante.Actif = b("actif")
		if !e.Sante.Actif {
			e.Sante = Sante{}
		}
	case "espace/evaluer":
		if besoin() || !e.Sante.Actif {
			return nil, "Turn on health assessments first."
		}
		if e.Cv == "" || e.etat() == "" {
			return nil, "No applied configuration to assess."
		}
		go j.evalueSante(e)
	case "espace/source":
		src := h.espace(s("source"))
		if besoin() || src == nil || src == e {
			return nil, "Choose another workspace as the source."
		}
		if b("retire") {
			var l []string
			for _, x := range e.Source {
				if x != src.ID {
					l = append(l, x)
				}
			}
			e.Source = l
		} else if !contient(e.Source, src.ID) {
			e.Source = append(e.Source, src.ID)
		}
	case "projet/creer":
		if s("nom") == "" || h.projet(s("nom")) != nil {
			return nil, "Give a name that does not exist yet."
		}
		h.Projets = append(h.Projets, Projet{"prj-" + hasard(6), s("nom")})
	case "equipe/droit":
		for i := range h.Equipes {
			if h.Equipes[i].Nom == s("equipe") {
				if s("equipe") == "owners" {
					return nil, "The owners team always has every right."
				}
				if s("niveau") == "" {
					delete(h.Equipes[i].Droits, s("projet"))
				} else {
					h.Equipes[i].Droits[s("projet")] = s("niveau")
				}
				return ok, ""
			}
		}
		return nil, "unknown team"
	case "ensemble/creer":
		if s("nom") == "" {
			return nil, "Give it a name."
		}
		h.Ensembles = append(h.Ensembles, Ensemble{ID: "varset-" + hasard(6), Nom: s("nom"), Portee: s("portee")})
	case "ensemble/portee":
		for i := range h.Ensembles {
			if h.Ensembles[i].ID == s("ensemble") {
				h.Ensembles[i].Portee = s("portee")
				h.Ensembles[i].Prioritaire = b("prioritaire")
			}
		}
	case "var/poser":
		v := Var{ID: "var-" + hasard(6), Cle: s("cle"), Categorie: s("categorie"), HCL: b("hcl"), Sensible: b("sensible")}
		v.Valeur, _ = q["valeur"].(string)
		if v.Cle == "" || (v.Categorie != "terraform" && v.Categorie != "env") {
			return nil, "A name and a category are required."
		}
		var l *[]Var
		if e != nil {
			l = &e.Vars
		}
		for i := range h.Ensembles {
			if h.Ensembles[i].ID == s("ensemble") {
				l = &h.Ensembles[i].Vars
			}
		}
		if l == nil {
			return nil, "where should this variable go?"
		}
		for i := range *l {
			if (*l)[i].Cle == v.Cle && (*l)[i].Categorie == v.Categorie {
				(*l)[i] = v
				return ok, ""
			}
		}
		*l = append(*l, v)
	case "var/retirer":
		retire := func(l []Var) []Var {
			var o []Var
			for _, v := range l {
				if v.ID != s("id") {
					o = append(o, v)
				}
			}
			return o
		}
		if e != nil {
			e.Vars = retire(e.Vars)
		}
		for i := range h.Ensembles {
			h.Ensembles[i].Vars = retire(h.Ensembles[i].Vars)
		}
	case "run/creer":
		if besoin() {
			return nil, "unknown workspace"
		}
		cv := e.Cv
		if e.Depot != "" {
			if c, err := j.archive(j.maison+"/.forge/"+e.Depot+".git", e.Dossier); err == nil {
				cv = c
			}
		}
		if cv == "" {
			return nil, "This workspace has not received any configuration yet: start a first run from the terminal."
		}
		msg := s("message")
		if msg == "" {
			msg = "Triggered via UI"
		}
		j.lanceRun(e, &Run{Message: msg, Source: "tfe-ui", Cv: cv, PlanSeul: s("type") == "plan", Destruction: s("type") == "destroy", RefreshSeul: s("type") == "refresh"})
	case "run/confirmer", "run/abandonner", "run/outre":
		re, r := h.run(s("run"))
		if r == nil {
			return nil, "unknown run"
		}
		switch a {
		case "run/confirmer":
			if !j.confirme(re, r) {
				return nil, "This run cannot be confirmed (" + r.Statut + ")."
			}
		case "run/abandonner":
			if r.Statut != "planned" && r.Statut != "policy_checked" && r.Statut != "policy_override" {
				return nil, "This run can no longer be discarded."
			}
			r.Statut = "discarded"
		default:
			for i := range r.Controles {
				j.passeOutre(r, &r.Controles[i])
			}
		}
	default:
		return nil, "unknown action"
	}
	return ok, ""
}

// evalueSante : comme une évaluation HCP, un plan -refresh-only qui signale sans corriger.
func (j *Jeu) evalueSante(e *Espace) {
	x := &Run{ID: "sante-" + hasard(6), Cv: e.Cv, RefreshSeul: true}
	j.mu.Lock()
	vars, etat, mode := j.varsDe(e), e.etat(), e.Mode
	e.Sante.Statut = "en cours"
	j.mu.Unlock()
	j.diffuse("hcp", nil)
	time.Sleep(600 * time.Millisecond)
	j.execute(e, x, vars, etat, mode, nil)
	env := j.envRun(vars, mode)
	var pl planJSON
	unjson(j.montre(j.dirRun(x), env), &pl)
	j.mu.Lock()
	e.Sante.Statut, e.Sante.Detail = "sain", "No drift: the infrastructure matches the state."
	if x.Statut == "errored" {
		e.Sante.Statut, e.Sante.Detail = "erreur", "The assessment failed:\n"+x.LogPlan
	}
	if x.Statut != "errored" {
		j.p.Histoire.Notes["evaluee-"+e.Nom] = true
	}
	var l []string
	for _, d := range pl.Drift {
		var ch []string
		for k, v := range d.Change.After {
			if fmt.Sprint(v) != fmt.Sprint(d.Change.Before[k]) {
				ch = append(ch, fmt.Sprintf("%s: %v → %v", k, d.Change.Before[k], v))
			}
		}
		if len(d.Change.After) == 0 {
			ch = append(ch, "deleted outside Terraform")
		}
		l = append(l, d.Address+" ("+strings.Join(ch, ", ")+")")
	}
	if len(l) > 0 {
		e.Sante.Statut, e.Sante.Detail = "derive", "Drift detected. HCP Terraform reports it, and fixes nothing.\n"+strings.Join(l, "\n")
		j.p.Histoire.Notes["derive-vue-"+e.Nom] = true
	}
	j.mu.Unlock()
	j.diffuse("hcp", nil)
	j.reveille()
}
