package main

// Coffre d'état (backend http) et registre de modules.

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

type Coffre struct {
	Etats   map[string]string         `json:"etats"`
	Verrous map[string]map[string]any `json:"verrous"`
	Ferme   map[string]string         `json:"ferme"` // adresses retirées -> message
}

func (j *Jeu) coffre(w http.ResponseWriter, r *http.Request) {
	nom := strings.TrimPrefix(r.URL.Path, "/etat/")
	corps, _ := io.ReadAll(r.Body)
	j.mu.Lock()
	defer func() { j.mu.Unlock(); j.reveille() }()
	c := j.p.Coffre
	if m := c.Ferme[nom]; m != "" {
		http.Error(w, m, 410)
		return
	}
	switch r.Method {
	case "GET":
		if s, ok := c.Etats[nom]; ok {
			io.WriteString(w, s)
			return
		}
		w.WriteHeader(404)
	case "POST":
		if v := c.Verrous[nom]; v != nil && r.URL.Query().Get("ID") != v["ID"] {
			w.WriteHeader(423)
			return
		}
		c.Etats[nom] = string(corps)
	case "DELETE":
		delete(c.Etats, nom)
	case "LOCK":
		if v := c.Verrous[nom]; v != nil {
			w.WriteHeader(423)
			json.NewEncoder(w).Encode(v)
			return
		}
		var v map[string]any
		json.Unmarshal(corps, &v)
		c.Verrous[nom] = v
	case "UNLOCK":
		var v map[string]any
		json.Unmarshal(corps, &v)
		if a := c.Verrous[nom]; a != nil && v["ID"] != nil && v["ID"] != "" && a["ID"] != v["ID"] {
			w.WriteHeader(409)
			return
		}
		delete(c.Verrous, nom)
	}
}

// ---- registre ----

type ModuleReg struct {
	Prive    bool // publié dans le registre privé app.terraform.io
	Desc     string
	Versions map[string]map[string]string // version -> fichier -> contenu
	Ordre    []string
	Cachees  map[string]string // version -> note qui la rend visible
}

func (j *Jeu) versionsVisibles(m *ModuleReg) []string {
	var out []string
	for _, v := range m.Ordre {
		if n := m.Cachees[v]; n == "" || j.p.Histoire.Notes[n] {
			out = append(out, v)
		}
	}
	return out
}

// /registre/{public|prive}/<ns>/<nom>/<fournisseur>/versions | /<version>/download | /<version>/archive.tgz
func (j *Jeu) registre(w http.ResponseWriter, r *http.Request) {
	p := strings.Split(strings.TrimPrefix(r.URL.Path, "/registre/"), "/")
	if len(p) < 5 {
		w.WriteHeader(404)
		return
	}
	cle := strings.Join(p[1:4], "/")
	m := modules[cle]
	if m == nil || m.Prive != (p[0] == "prive") {
		w.WriteHeader(404)
		return
	}
	j.mu.Lock()
	vis := j.versionsVisibles(m)
	ok := p[0] == "public" || j.p.HCP.Jetons[strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")] != "" || strings.HasSuffix(r.URL.Path, ".tgz")
	j.mu.Unlock()
	if !ok {
		w.WriteHeader(401)
		return
	}
	switch {
	case p[4] == "versions":
		var l []jm
		for _, v := range vis {
			l = append(l, jm{"version": v})
		}
		repond(w, 200, jm{"modules": []jm{{"source": cle, "versions": l}}})
	case len(p) == 6 && p[5] == "download" && contient(vis, p[4]):
		w.Header().Set("X-Terraform-Get", j.base()+"/registre/"+p[0]+"/"+cle+"/"+p[4]+"/archive.tgz?archive=tar.gz")
		w.WriteHeader(204)
	case len(p) == 6 && p[5] == "archive.tgz" && m.Versions[p[4]] != nil:
		var b bytes.Buffer
		z := gzip.NewWriter(&b)
		t := tar.NewWriter(z)
		for f, c := range m.Versions[p[4]] {
			t.WriteHeader(&tar.Header{Name: f, Mode: 0o644, Size: int64(len(c))})
			t.Write([]byte(c))
		}
		t.Close()
		z.Close()
		w.Write(b.Bytes())
	default:
		w.WriteHeader(404)
	}
}
