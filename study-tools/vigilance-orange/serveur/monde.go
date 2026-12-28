package main

// Le monde simulé : objets Azure, pare-feu, hyperviseur, coffre à secrets.
// Les fournisseurs Terraform le modifient par /sim/…, les consoles du jeu par /api/console.

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"
)

type Objet map[string]any

func (o Objet) s(k string) string { v, _ := o[k].(string); return v }
func (o Objet) n(k string) float64 {
	switch v := o[k].(type) {
	case float64:
		return v
	case int:
		return float64(v)
	}
	return 0
}
func (o Objet) liste(k string) []string {
	var out []string
	switch v := o[k].(type) {
	case []any:
		for _, e := range v {
			out = append(out, fmt.Sprint(e))
		}
	case []string:
		out = v
	}
	return out
}
func (o Objet) carte(k string) map[string]any { m, _ := o[k].(map[string]any); return m }

type Trace struct {
	Heure   string `json:"heure"`
	Systeme string `json:"systeme"`
	Qui     string `json:"qui"`
	Quoi    string `json:"quoi"`
	Objet   string `json:"objet"`
}

type Monde struct {
	Objets   map[string]map[string]Objet `json:"objets"`
	Suivant  int                         `json:"suivant"`
	Traces   []Trace                     `json:"traces"`
	Secrets  map[string]Secret           `json:"secrets"`
	Sessions []Objet                     `json:"sessions"` // sessions ouvertes sur le pare-feu
	Hotes    map[string]string           `json:"hotes"`    // hôte -> état
}

type Secret struct {
	Version int               `json:"version"`
	Data    map[string]string `json:"data"`
}

func nouveauMonde() *Monde {
	return &Monde{Objets: map[string]map[string]Objet{}, Suivant: 2040, Secrets: map[string]Secret{},
		Hotes: map[string]string{"nova-01 (upstairs)": "ok", "nova-02 (upstairs)": "ok", "nova-03 (basement)": "ok"}}
}

func (m *Monde) table(t string) map[string]Objet {
	if m.Objets[t] == nil {
		m.Objets[t] = map[string]Objet{}
	}
	return m.Objets[t]
}

func (m *Monde) parNom(t, nom string) Objet {
	for _, o := range m.table(t) {
		if o.s("name") == nom {
			return o
		}
	}
	return nil
}

func (m *Monde) liste(t string) []Objet {
	var out []Objet
	for _, o := range m.table(t) {
		out = append(out, o)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].s("id") < out[j].s("id") })
	return out
}

func (m *Monde) trace(sys, qui, quoi, obj string) {
	m.Traces = append(m.Traces, Trace{heureHistoire(), sys, qui, quoi, obj})
	if len(m.Traces) > 300 {
		m.Traces = m.Traces[len(m.Traces)-300:]
	}
}

const abonnement = "/subscriptions/5c1e0000-0a0a-4b4b-8c8c-000000000042"

var cheminAzure = map[string]string{
	"azurerm_virtual_network": "Microsoft.Network/virtualNetworks", "azurerm_network_security_group": "Microsoft.Network/networkSecurityGroups",
	"azurerm_service_plan": "Microsoft.Web/serverFarms", "azurerm_linux_web_app": "Microsoft.Web/sites",
	"azurerm_storage_account": "Microsoft.Storage/storageAccounts", "azurerm_postgresql_flexible_server": "Microsoft.DBforPostgreSQL/flexibleServers",
}

func (m *Monde) identifiant(t string, o Objet, site string) string {
	switch {
	case t == "azurerm_resource_group":
		return abonnement + "/resourceGroups/" + o.s("name")
	case t == "azurerm_subnet":
		return abonnement + "/resourceGroups/" + o.s("resource_group_name") + "/providers/Microsoft.Network/virtualNetworks/" + o.s("virtual_network_name") + "/subnets/" + o.s("name")
	case strings.HasPrefix(t, "azurerm_"):
		return abonnement + "/resourceGroups/" + o.s("resource_group_name") + "/providers/" + cheminAzure[t] + "/" + o.s("name")
	case t == "rempart_policy":
		m.Suivant++
		return fmt.Sprintf("fw-%s-%d", site, m.Suivant)
	}
	m.Suivant++
	return fmt.Sprintf("vm-%d", m.Suivant)
}

func ech(statut int, titre, detail string, a ...any) *erreurAPI {
	return &erreurAPI{Statut: statut, Titre: titre, Detail: fmt.Sprintf(detail, a...)}
}

var regions = map[string]bool{"francecentral": true, "francesouth": true, "westeurope": true, "northeurope": true, "france central": true, "france south": true, "west europe": true}
var reStockage = regexp.MustCompile(`^[a-z0-9]{3,24}$`)

func dedans(petit, grand string) bool {
	ip, p, e1 := net.ParseCIDR(petit)
	_, g, e2 := net.ParseCIDR(grand)
	if e1 != nil || e2 != nil {
		return false
	}
	a, _ := p.Mask.Size()
	b, _ := g.Mask.Size()
	return a >= b && g.Contains(ip)
}

// flux dit si une règle « accept » du pare-feu laisse passer source -> port sur ce site.
func (m *Monde) flux(site, source string, port float64) bool {
	for _, o := range m.table("rempart_policy") {
		if o.s("site") != site || o.s("action") != "accept" {
			continue
		}
		okPort := o.n("port") == port
		for _, p := range o.liste("ports") {
			okPort = okPort || p == fmt.Sprint(port)
		}
		if !okPort {
			continue
		}
		for _, s := range o.liste("source") {
			if dedans(source, s) {
				return true
			}
		}
	}
	return false
}

// controle applique les règles des plateformes. avant est nil à la création.
func (m *Monde) controle(t string, o, avant Objet, site, version string) *erreurAPI {
	nom := o.s("name")
	if avant == nil {
		if t == "rempart_policy" {
			for _, x := range m.table(t) {
				if x.s("name") == nom && x.s("site") == site {
					return ech(409, "Policy already exists", "The appliance %q already has a policy named %q (id %s). To manage it with Terraform, import it.", site, nom, x.s("id"))
				}
			}
		} else if strings.HasPrefix(t, "azurerm_") {
			i := m.identifiant(t, o, site)
			if m.table(t)[i] != nil {
				return ech(409, "", "a resource with the ID %q already exists - to be managed via Terraform this resource needs to be imported into the State. Please see the resource documentation for %q for more information.", i, t)
			}
		} else if x := m.parNom(t, nom); x != nil {
			return ech(409, "VM name already in use", "A virtual machine named %q already exists (id %s, host %s).", nom, x.s("id"), x.s("host"))
		}
	}
	if l := o.s("location"); strings.HasPrefix(t, "azurerm_") && l != "" && !regions[strings.ToLower(l)] {
		return ech(400, "", "LocationNotAvailableForResourceType: The provided location %q is not available for this subscription. Available locations are: francecentral, francesouth, westeurope, northeurope.", l)
	}
	if g := o.s("resource_group_name"); g != "" && m.parNom("azurerm_resource_group", g) == nil {
		return ech(404, "", "unexpected status 404 (404 Not Found) with error: ResourceGroupNotFound: Resource group '%s' could not be found.", g)
	}
	switch t {
	case "azurerm_virtual_network":
		for _, c := range o.liste("address_space") {
			if _, _, e := net.ParseCIDR(c); e != nil {
				return ech(400, "", "InvalidAddressPrefixFormat: Address prefix %s of virtual network %s is not formatted correctly. It should follow CIDR notation.", c, nom)
			}
		}
	case "azurerm_subnet":
		v := m.parNom("azurerm_virtual_network", o.s("virtual_network_name"))
		if v == nil {
			return ech(404, "", "ParentResourceNotFound: Failed to perform 'write' on resource of type 'virtualNetworks/subnets', because the parent resource '%s' could not be found.", o.s("virtual_network_name"))
		}
		for _, c := range o.liste("address_prefixes") {
			ok := false
			for _, g := range v.liste("address_space") {
				ok = ok || dedans(c, g)
			}
			if !ok {
				return ech(400, "", "NetcfgSubnetRangeOutsideVnet: Subnet '%s' is not valid because its IP address range is outside the IP address range of virtual network '%s'.", nom, v.s("name"))
			}
			for _, x := range m.table(t) {
				if x.s("name") != nom && x.s("virtual_network_name") == v.s("name") {
					for _, y := range x.liste("address_prefixes") {
						if dedans(c, y) || dedans(y, c) {
							return ech(400, "", "NetcfgSubnetRangesOverlap: Subnet '%s' is not valid because its IP address range overlaps with that of an existing subnet in virtual network '%s'.", nom, v.s("name"))
						}
					}
				}
			}
		}
	case "azurerm_network_security_group":
		vu := map[string]string{}
		rs, _ := o["security_rule"].([]any)
		for _, r := range rs {
			x := Objet(r.(map[string]any))
			p := x.n("priority")
			if p < 100 || p > 4096 {
				return ech(400, "", "SecurityRuleInvalidPriority: Security rule %s has invalid priority. Value provided: %v Allowed range 100-4096.", x.s("name"), p)
			}
			k := x.s("direction") + fmt.Sprint(p)
			if vu[k] != "" {
				return ech(400, "", "SecurityRuleConflict: Security rule %s conflicts with rule %s. Rules cannot have the same Priority and Direction.", x.s("name"), vu[k])
			}
			vu[k] = x.s("name")
		}
	case "azurerm_linux_web_app":
		if m.table("azurerm_service_plan")[o.s("service_plan_id")] == nil {
			return ech(404, "", "unexpected status 404: Cannot find serverFarm with id %s.", o.s("service_plan_id"))
		}
	case "azurerm_storage_account":
		if !reStockage.MatchString(nom) {
			return ech(400, "", "name (%q) can only consist of lowercase letters and numbers, and must be between 3 and 24 characters long", nom)
		}
	case "azurerm_postgresql_flexible_server":
		if avant == nil && o["administrator_password"] == nil && o["administrator_password_wo"] == nil {
			return ech(400, "", "`administrator_password_wo` or `administrator_password` is required when `create_mode` is `Default`")
		}
	case "rempart_policy":
		if strings.HasPrefix(version, "2.") {
			return ech(426, "Unsupported API version", "The appliance %q runs firmware 9.1, which only speaks API v1. Provider hexaserve/rempart 2.x requires API v2 (firmware 10 or later).\n\nUse a 1.x release of the provider for this appliance.", site)
		}
		for _, c := range append(o.liste("source"), o.s("destination")) {
			if _, _, e := net.ParseCIDR(c); e != nil {
				return ech(400, "Invalid policy", "%q is not a valid CIDR block (example: 10.20.0.0/24).", c)
			}
		}
		if p := o.n("port"); p < 1 || p > 65535 {
			return ech(400, "Invalid policy", "Port %v is out of range (1-65535).", p)
		}
		for _, s := range m.Sessions {
			if s.s("site") == site && s.s("verrou") == "yes" {
				return &erreurAPI{Statut: 409, Titre: fmt.Sprintf("applying rempart_policy (%s): unexpected status 409", nom), Detail: "The appliance refused the change. The provider has no further detail at this log level.",
					Cache: fmt.Sprintf("{\"code\":\"CONFIG_LOCKED\",\"reason\":\"candidate configuration locked by admin session %s (user %s, idle)\",\"action\":\"close the session from the Rempart console > Sessions\"}", s.s("id"), s.s("user"))}
			}
		}
	case "nova_vm":
		c := o.s("cluster")
		if c != "basement" && c != "upstairs" {
			return ech(400, "Unknown cluster", "No Nova cluster is named %q. Available clusters: basement, upstairs.", c)
		}
		if c == "basement" && avant == nil && m.Hotes["nova-03 (basement)"] != "ok" {
			return ech(503, "No host available", "Cluster \"basement\" has no healthy host: nova-03 is %s.", m.Hotes["nova-03 (basement)"])
		}
		if o.s("network") == "vlan-40" && avant == nil && !m.flux("north", "10.40.0.0/24", 4011) {
			return ech(504, "Timeout waiting for the guest agent", "VM %q was powered on in vlan-40 but never finished its network boot: no answer on tcp/4011 from 10.40.0.0/24. The VM was rolled back.\n\nCheck that the firewall lets the boot traffic through BEFORE the VM starts.", nom)
		}
	}
	return nil
}

func (m *Monde) complete(t string, o Objet, site string) {
	switch t {
	case "azurerm_linux_web_app":
		o["default_hostname"] = o.s("name") + ".azurewebsites.net"
	case "azurerm_storage_account":
		o["primary_blob_endpoint"] = "https://" + o.s("name") + ".blob.core.windows.net/"
	case "azurerm_postgresql_flexible_server":
		o["fqdn"] = o.s("name") + ".postgres.database.azure.com"
		if v, ok := o["administrator_password_wo"].(string); ok && v != "" {
			o["_motdepasse"] = v
		} else if v, ok := o["administrator_password"].(string); ok && v != "" {
			o["_motdepasse"] = v
		}
		delete(o, "administrator_password_wo")
	case "rempart_policy":
		if o["site"] == nil {
			o["site"] = site
		}
	case "nova_vm":
		if o["ip"] == nil {
			var n int
			fmt.Sscanf(o.s("id"), "vm-%d", &n)
			res := map[string]string{"vlan-20": "10.20.0.", "vlan-30": "10.30.0.", "vlan-40": "10.40.0."}[o.s("network")]
			if res == "" {
				res = "10.20.0."
			}
			o["ip"] = res + fmt.Sprint(10+n%200)
			if o.s("cluster") == "basement" {
				o["host"] = "nova-03"
			} else {
				o["host"] = fmt.Sprintf("nova-0%d", 1+n%2)
			}
			o["_marche"] = true
		}
	}
}

func (m *Monde) retire(t, id string) *erreurAPI {
	o := m.table(t)[id]
	if o == nil {
		return ech(404, "", "not found")
	}
	if t == "azurerm_resource_group" {
		var reste []string
		for tt, objs := range m.Objets {
			for i, x := range objs {
				if strings.HasPrefix(tt, "azurerm_") && x.s("resource_group_name") == o.s("name") {
					reste = append(reste, "* `"+i+"`")
				}
			}
		}
		if len(reste) > 0 {
			sort.Strings(reste)
			return ech(409, "", "the Resource Group %q still contains Resources.\n\nTerraform is configured to check for Resources within the Resource Group when deleting the Resource Group - and raise an error if nested Resources still exist to avoid unintentionally deleting these Resources.\n\nTerraform has detected that the following Resources still exist within the Resource Group:\n\n%s", o.s("name"), strings.Join(reste, "\n"))
		}
	}
	if t == "azurerm_service_plan" {
		for _, a := range m.table("azurerm_linux_web_app") {
			if a.s("service_plan_id") == id {
				return ech(409, "", "Conflict: Server farm '%s' cannot be deleted because it has web app(s) %s assigned to it.", o.s("name"), a.s("name"))
			}
		}
	}
	if t == "azurerm_virtual_network" {
		for i, s := range m.table("azurerm_subnet") {
			if s.s("virtual_network_name") == o.s("name") {
				delete(m.table("azurerm_subnet"), i)
			}
		}
	}
	delete(m.table(t), id)
	return nil
}

func publicObjet(o Objet) Objet {
	c := Objet{}
	for k, v := range o {
		if !strings.HasPrefix(k, "_") {
			c[k] = v
		}
	}
	return c
}

func systemeDe(t string) string {
	switch {
	case strings.HasPrefix(t, "azurerm_"):
		return "azure"
	case strings.HasPrefix(t, "rempart_"):
		return "rempart"
	case strings.HasPrefix(t, "nova_"):
		return "nova"
	}
	return "vault"
}

func repond(w http.ResponseWriter, statut int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statut)
	json.NewEncoder(w).Encode(v)
}

// sim : l'API appelée par les fournisseurs.
func (j *Jeu) sim(w http.ResponseWriter, r *http.Request) {
	t := strings.TrimPrefix(r.URL.Path, "/sim/")
	lecture := strings.HasSuffix(t, "/lecture")
	t = strings.TrimSuffix(t, "/lecture")
	o := Objet{}
	json.NewDecoder(r.Body).Decode(&o)
	site, version := r.Header.Get("X-Site"), r.Header.Get("X-Version")
	atelier := r.Header.Get("X-Atelier")
	rate := func(e *erreurAPI) { repond(w, e.Statut, e) }

	// Les runs distants n'atteignent pas le réseau local de la salle du sous-sol.
	if atelier == "distant" && (systemeDe(t) == "nova" || systemeDe(t) == "rempart") {
		rate(ech(502, "API unreachable", "dial tcp 10.20.0.5:443: i/o timeout\n\nThis run executes on an HCP Terraform worker, which has no route to the private network of the site."))
		return
	}
	j.mu.Lock()
	m := j.p.Monde
	if lecture {
		defer j.mu.Unlock()
		if t == "vault_kv_secret_v2" {
			s, ok := m.Secrets[o.s("name")]
			if !ok || o.s("mount") != "secret" {
				rate(ech(404, "no secret found at \""+o.s("mount")+"/data/"+o.s("name")+"\"", "Check the mount and the name in the Vault console."))
				return
			}
			d := map[string]any{}
			for k, v := range s.Data {
				d[k] = v
			}
			repond(w, 200, Objet{"id": o.s("mount") + "/data/" + o.s("name"), "mount": o["mount"], "name": o["name"], "data": d, "version": s.Version})
			return
		}
		for _, x := range m.table(t) {
			ok := x.s("name") == o.s("name")
			for _, k := range []string{"resource_group_name", "virtual_network_name"} {
				ok = ok && (o.s(k) == "" || x.s(k) == o.s(k))
			}
			if ok {
				repond(w, 200, publicObjet(x))
				return
			}
		}
		rate(ech(404, "", "%s with name %q was not found", t, o.s("name")))
		return
	}
	idq := r.URL.Query().Get("id")
	switch r.Method {
	case "GET":
		x := m.table(t)[idq]
		j.mu.Unlock()
		if x == nil {
			rate(ech(404, "", "not found"))
			return
		}
		repond(w, 200, publicObjet(x))
		return
	case "POST":
		if e := m.controle(t, o, nil, site, version); e != nil {
			j.mu.Unlock()
			time.Sleep(400 * time.Millisecond)
			rate(e)
			return
		}
		j.mu.Unlock()
		time.Sleep(delai(t))
		j.mu.Lock()
		if e := m.controle(t, o, nil, site, version); e != nil {
			j.mu.Unlock()
			rate(e)
			return
		}
		o["id"] = m.identifiant(t, o, site)
		m.complete(t, o, site)
		o["_par"] = "Terraform"
		m.Suivant++
		o["_ne"] = float64(m.Suivant)
		m.table(t)[o.s("id")] = o
		m.trace(systemeDe(t), "terraform", "creation", o.s("name"))
	case "PUT":
		x := m.table(t)[o.s("id")]
		if x == nil {
			j.mu.Unlock()
			rate(ech(404, "", "not found"))
			return
		}
		if t == "rempart_policy" {
			o["site"] = x["site"]
		}
		if e := m.controle(t, o, x, site, version); e != nil {
			j.mu.Unlock()
			rate(e)
			return
		}
		for k, v := range x {
			if strings.HasPrefix(k, "_") || (o[k] == nil && (k == "ip" || k == "host" || k == "fqdn" || k == "default_hostname")) {
				o[k] = v
			}
		}
		// Un argument write-only n'est renvoyé que si sa version change.
		if t == "azurerm_postgresql_flexible_server" && x["administrator_password_wo_version"] != nil && o.n("administrator_password_wo_version") == x.n("administrator_password_wo_version") {
			delete(o, "administrator_password_wo")
		}
		m.complete(t, o, site)
		m.table(t)[o.s("id")] = o
		m.trace(systemeDe(t), "terraform", "modification", o.s("name"))
	case "DELETE":
		x := m.table(t)[idq]
		e := m.retire(t, idq)
		if e != nil {
			j.mu.Unlock()
			rate(e)
			return
		}
		m.trace(systemeDe(t), "terraform", "deletion", x.s("name"))
		o = x
	}
	rep := publicObjet(o)
	j.mu.Unlock()
	j.mondeChange()
	if r.Method == "DELETE" {
		time.Sleep(300 * time.Millisecond)
	}
	repond(w, 200, rep)
}

func delai(t string) time.Duration {
	switch t {
	case "nova_vm":
		return 1200 * time.Millisecond
	case "azurerm_postgresql_flexible_server":
		return 1800 * time.Millisecond
	case "rempart_policy":
		return 700 * time.Millisecond
	}
	return 500 * time.Millisecond
}
