package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// ------------------------------------------------------------------ 4

const azVersions = `terraform {
  required_version = ">= 1.9"

  required_providers {
    azurerm = {
      source  = "hashicorp/azurerm"
      version = "~> 4.50"
    }
  }
}

provider "azurerm" {
  features {}
}
`

var ch4 = Chapitre{
	Titre: "The Lock", Heure: "11:50", Duree: 25, Meteo: 2,
	Resume: "The memory of the whole network sits in one file, on one disk. Time to put it somewhere safe.",
	Seme: func(c *Ctx) error {
		c.vide("-core")
		c.efface("core")
		c.j.mu.Lock()
		for _, k := range []string{"core", "core-v2"} {
			delete(c.j.p.Coffre.Etats, k)
			delete(c.j.p.Coffre.Verrous, k)
			delete(c.j.p.Coffre.Ferme, k)
		}
		c.j.mu.Unlock()
		c.pose("core", map[string]string{"versions.tf": azVersions, "main.tf": `resource "azurerm_resource_group" "core" {
  name     = "rg-core"
  location = "francecentral"
}

resource "azurerm_virtual_network" "core" {
  name                = "vnet-core"
  resource_group_name = azurerm_resource_group.core.name
  location            = azurerm_resource_group.core.location
  address_space       = ["10.62.0.0/16"]
}

resource "azurerm_subnet" "core" {
  for_each = {
    admin = "10.62.1.0/24"
    care  = "10.62.2.0/24"
  }

  name                 = "snet-${each.key}-core"
  resource_group_name  = azurerm_resource_group.core.name
  virtual_network_name = azurerm_virtual_network.core.name
  address_prefixes     = [each.value]
}
`})
		return c.applique("core")
	},
	Etapes: []Etape{
		{
			Titre: "Memory in the safe", Heure: "11:50", Dossier: "core", Objectifs: []string{"6a", "6c", "2d", "3b"},
			Consigne: "The state of the core network is a plain file in the core folder. Move it to the company state store, a backend of type http, without losing anything. The store addresses are in Solène's mail; locking must be active.",
			Debut: []Evt{
				mail("store", "Solène Drouard", "The core state, before noon", `
The network of the entire group sits in a terraform.tfstate file, on YOUR disk. If your workstation dies, Terraform will know nothing about what it has built. And Théo cannot work on it at the same time as you.

We have a state store. It is an "http" backend:

  address         {COFFRE}/core
  lock_address    {COFFRE}/core
  unlock_address  {COFFRE}/core

It locks during an apply, as long as you give it the lock addresses.

Octave preferred to keep these addresses in a separate file, passed to init, rather than in the code. Do it your way, but do it before noon.

Solène`),
			},
			Buts: []But{
				{"backend", "The folder uses the http backend", func(c *Ctx) (bool, string) {
					b := c.backend("core")
					if b.Type != "http" {
						return false, "The active backend is still \"" + b.Type + "\"."
					}
					return true, ""
				}},
				{"etat", "The store holds the state, with its four resources", func(c *Ctx) (bool, string) {
					if c.backend("core").Type != "http" {
						return false, "The store is still empty."
					}
					n := 0
					for _, e := range c.etats("core") {
						for _, r := range e.Resources {
							n += len(r.Instances)
						}
					}
					if n < 4 {
						if litEtat(c.texte("core/terraform.tfstate.backup")).Lineage != "" && c.texte("core/terraform.tfstate") == "" {
							return false, fmt.Sprintf("The store knows %d resource(s) out of 4 and the local state was emptied. Nothing is lost: terraform.tfstate.backup is still there, and terraform state push can send it to the store.", n)
						}
						return false, fmt.Sprintf("The store knows %d resource(s) out of 4. The local state was not copied over.", n)
					}
					return true, ""
				}},
				{"verrou", "Locking is configured", func(c *Ctx) (bool, string) {
					if s, _ := c.backend("core").Config["lock_address"].(string); s == "" {
						return false, "lock_address is not set: two people could write at the same time."
					}
					return true, ""
				}},
				butPlanVide("core", "The plan is empty: nothing was lost"),
			},
			Indices: []string{
				"The backend is declared in the terraform block, not in a provider. After every backend change, run init again.",
				"init notices that the state used to live somewhere else and asks what to do. One option copies the state, another starts over without copying anything. Here, you want to keep it.",
				"Partial configuration: backend \"http\" {} in the code, and the three addresses in a file called store.tfbackend, passed with -backend-config.",
				"In versions.tf, inside the terraform block:\n\n  backend \"http\" {}\n\nIn store.tfbackend:\n\naddress        = \"{COFFRE}/core\"\nlock_address   = \"{COFFRE}/core\"\nunlock_address = \"{COFFRE}/core\"\n\nterraform init -backend-config=store.tfbackend -migrate-state",
			},
			Docs: []string{"guide:etat"},
		},
		{
			Titre: "Théo's battery", Heure: "12:06", Dossier: "core", Objectifs: []string{"6b", "3e"},
			Consigne: "Add a subnet called snet-standby-core to the network, 10.62.9.0/24. The store refuses: someone holds the lock. Find out who, make sure they have stopped working, then release the lock cleanly.",
			Avant: func(c *Ctx) {
				c.j.mu.Lock()
				c.j.p.Coffre.Verrous["core"] = map[string]any{"ID": "7d1f0c52-3b6e-4e0b-9a41-5c0de0c0a512", "Operation": "OperationTypeApply", "Info": "", "Who": "theo@pc-apprentice", "Version": c.j.versionTF, "Created": time.Now().Add(-9 * time.Minute).UTC().Format(time.RFC3339), "Path": ""}
				c.j.mu.Unlock()
			},
			Debut: []Evt{
				mail("standby", "Idriss Vasseur", "A subnet for tonight", `
With what is coming tonight, I need a standby subnet in the core network: snet-standby-core, 10.62.9.0/24.

I could have done it in the Azure portal. I looked at the mouse, the mouse looked at me, and I wrote to you.

Idriss`),
				appel("theo-batterie", "Théo Lambrecht", "Um, it's Théo. I was applying something on the core network, and my laptop died. Out of battery.", "> Had the apply finished?", "It hadn't started, it was waiting for my \"yes\". I found the charger and closed everything. I'm not touching anything else, promise.", "Is that a problem?"),
			},
			Buts: []But{
				{"leve", "Théo's lock is released", func(c *Ctx) (bool, string) {
					c.j.mu.Lock()
					v := c.j.p.Coffre.Verrous["core"]
					c.j.mu.Unlock()
					if v != nil && v["Who"] == "theo@pc-apprentice" {
						return false, "The store is still locked by theo@pc-apprentice."
					}
					return true, ""
				}},
				{"subnet", "snet-standby-core exists and the state knows it", func(c *Ctx) (bool, string) {
					o := c.objet("azurerm_subnet", "snet-standby-core")
					if o == nil {
						return false, "snet-standby-core does not exist yet."
					}
					if !contient(o.liste("address_prefixes"), "10.62.9.0/24") {
						return false, "snet-standby-core is not 10.62.9.0/24."
					}
					if _, i := c.gere("core", "azurerm_subnet", "name", "snet-standby-core"); i == nil {
						return false, "The state does not know it."
					}
					return true, ""
				}},
			},
			Indices: []string{
				"Add a line to the for_each map, then run a plan. Read the whole error: it says who, when, and for which operation.",
				"The lock is a leftover: Théo confirmed that he is no longer applying. One terraform command releases a lock from its ID, shown on the ID line of the error.",
				"terraform force-unlock followed by the ID. Going around it with -lock=false fixes nothing: the lock stays in place for everyone.",
				"In main.tf, in the map:\n\n    standby = \"10.62.9.0/24\"\n\nterraform force-unlock 7d1f0c52-3b6e-4e0b-9a41-5c0de0c0a512\nterraform apply",
			},
			Docs: []string{"guide:etat"},
		},
		{
			Titre: "The store is moving", Heure: "12:21", Dossier: "core", Objectifs: []string{"6c", "7b"},
			Consigne: "First, make a copy of the current state in a file called backup-core.json. After that, the storage team will copy the state to a new address and close the old one: point the folder at it, without asking Terraform to copy anything.",
			Debut: []Evt{
				mail("demenage", "Storage team", "State store: change of address", `
Hello,

The "core" space of the state store is changing address at lunchtime:

  {COFFRE}/core-v2

(the same for address, lock_address and unlock_address)

As soon as we see your backup copy, we will copy the state ourselves and close the old address. So do NOT migrate it a second time.

The storage team`),
			},
			Buts: []But{
				{"copie", "The state is saved in backup-core.json", func(c *Ctx) (bool, string) {
					var ou string
					filepath.Walk(c.j.infra(), func(p string, i os.FileInfo, err error) error {
						if err == nil && !i.IsDir() && i.Name() == "backup-core.json" {
							ou = p
						}
						return nil
					})
					if ou == "" {
						return false, "No backup-core.json file yet."
					}
					b, _ := os.ReadFile(ou)
					e := litEtat(string(b))
					if e.Lineage == "" || len(e.Resources) < 3 {
						return false, "backup-core.json does not contain a complete state."
					}
					if c.fois("c4-store-demenage") {
						c.j.mu.Lock()
						k := c.j.p.Coffre
						k.Etats["core-v2"] = k.Etats["core"]
						delete(k.Verrous, "core")
						k.Ferme["core"] = "moved to core-v2"
						c.j.mu.Unlock()
						c.j.emet(tchat("stockage-fait", "Storage team", "Backup received, thank you. The state has been copied to core-v2 and the old address is closed. Over to you."))
					}
					return true, ""
				}},
				{"nouvelle", "The folder points at core-v2, locking included", func(c *Ctx) (bool, string) {
					b := c.backend("core")
					a, _ := b.Config["address"].(string)
					l, _ := b.Config["lock_address"].(string)
					if !strings.HasSuffix(a, "/core-v2") {
						return false, "The backend still points at " + a + "."
					}
					if !strings.HasSuffix(l, "/core-v2") {
						return false, "lock_address does not point at core-v2."
					}
					return true, ""
				}},
				butPlanVide("core", "The plan is empty at the new address"),
			},
			Indices: []string{
				"The state is remote: there is no file left to copy. One command in the terraform state family fetches it and prints it. Redirect its output with >.",
				"terraform state pull > backup-core.json. Wait for the message from the storage team, then change the addresses in your backend file.",
				"init offers two options after a backend change. -migrate-state copies: here the old address is closed, so it will fail. -reconfigure takes the new configuration as it is.",
				"terraform state pull > backup-core.json\n\nIn store.tfbackend, replace core with core-v2 on all three lines, then:\n\nterraform init -backend-config=store.tfbackend -reconfigure\nterraform plan",
			},
			Docs: []string{"guide:etat"},
			Fin:  []Evt{visite("theo-midi", "Théo Lambrecht", "Are you coming down to eat? It's starting to rain for real.", "> Two minutes.", "By the way, did you know Octave wrote a memo about the basement? Three pages. With photos of buckets.", "It never left Solène's drafts. Well, that's what they say at the coffee machine.")},
		},
	},
}

// ------------------------------------------------------------------ 5

const mdpAncien = "Springtime2026!"
const mdpVault = "k7-Orvet-Lune-92"
const mdpVault2 = "m3-Brume-Tilde-40"

var ch5 = Chapitre{
	Titre: "Left in Plain Sight", Heure: "13:30", Duree: 30, Meteo: 2,
	Resume: "Noémie, from security, found a password somewhere it should not be. There are three more.",
	Seme: func(c *Ctx) error {
		c.vide("records")
		c.efface("records")
		c.monde(func(m *Monde) {
			m.Secrets["records/postgres"] = Secret{1, map[string]string{"username": "adm_records", "password": mdpVault}}
		})
		c.pose("records", map[string]string{"versions.tf": azVersions, "main.tf": `resource "azurerm_resource_group" "records" {
  name     = "rg-records"
  location = "francecentral"
}

variable "db_password" {
  description = "Password of the records database"
  type        = string
}

resource "azurerm_postgresql_flexible_server" "records" {
  name                = "psql-records"
  resource_group_name = azurerm_resource_group.records.name
  location            = azurerm_resource_group.records.location

  administrator_login    = "adm_records"
  administrator_password = var.db_password
}

output "connection" {
  value = "postgres://adm_records:${nonsensitive(var.db_password)}@${azurerm_postgresql_flexible_server.records.fqdn}/records"
}
`, "secrets.auto.tfvars": "# temporary. oa\ndb_password = \"" + mdpAncien + "\"\n"})
		return c.applique("records")
	},
	Etapes: []Etape{
		{
			Titre: "Masked is not hidden", Heure: "13:30", Dossier: "records", Objectifs: []string{"4h", "7b", "4c"},
			Consigne: "Make sure the database password no longer appears in what Terraform prints: neither the variable nor the connection output, which must stay. Then show Noémie what that does not protect. First, ask Terraform for the connection output alone: it prints in full. Then find the line in the state where the password can be read, and copy it into evidence.txt.",
			Debut: []Evt{
				mail("noemie-1", "Noémie Ostrowski", "A password in a screenshot", `
Hello,

Noémie Ostrowski, security. This morning Théo posted a screenshot of his terminal, proud of his first plan. You can read the password of the patient records database in it. All of it.

Two things, in this order:

1. Terraform must stop printing it. The variable and the "connection" output have to be marked properly.

2. Do not tell me afterwards that it is solved. I hear that a masked output can still be read with one command: check that. And I would like proof of the place where the password is still written in clear text. The exact line, in evidence.txt. I will use it in a meeting.

Noémie`),
				tchat("theo-capture", "Théo Lambrecht", "I deleted the screenshot. Then I deleted the message where I said I had deleted the screenshot."),
			},
			Buts: []But{
				{"variable", "The variable is masked on screen", func(c *Ctx) (bool, string) {
					for _, b := range c.blocs("records", "variable") {
						if vraiLitteral(b, "sensitive") || vraiLitteral(b, "ephemeral") {
							return true, ""
						}
					}
					return false, "No variable is marked as sensitive."
				}},
				{"sortie", "The connection output is masked in the state", func(c *Ctx) (bool, string) {
					for _, e := range c.etats("records") {
						if o, ok := e.Outputs["connection"]; ok {
							if o.Sensitive {
								return true, ""
							}
							return false, "terraform output still prints connection in clear text."
						}
					}
					return false, "The connection output is gone, Noémie wanted to keep it."
				}},
				{"relue", "You read the masked output again, in clear text, with a command", func(c *Ctx) (bool, string) {
					masque := false
					for _, e := range c.etats("records") {
						masque = masque || e.Outputs["connection"].Sensitive
					}
					if masque && c.commandes("records", func(a []string, k Commande) bool {
						return a[0] == "output" && k.Code == 0 && (contient(a, "connection") || contient(a, "-json") || contient(a, "--json"))
					}) {
						return true, ""
					}
					return false, "terraform output on its own prints <sensitive>. Ask for the raw value, or for JSON."
				}},
				{"evidence", "evidence.txt shows where the secret can still be read", func(c *Ctx) (bool, string) {
					t := c.texte("records/evidence.txt")
					if t == "" {
						return false, "No evidence.txt in the records folder yet."
					}
					if !strings.Contains(t, mdpAncien) || !strings.Contains(t, "\"") {
						return false, "evidence.txt does not contain the line of the state where the password is."
					}
					return true, ""
				}},
			},
			Indices: []string{
				"The same argument exists for variable and for output. It changes the display, nothing else.",
				"sensitive = true in both blocks. nonsensitive() in the output cancels the protection, so remove it. Do not forget to apply: the output is only updated in the state at that point.",
				"terraform output -raw connection returns the raw value, made for scripts; -json returns all of them, with their type. Neither one masks. The local state is readable JSON: terraform.tfstate. grep finds a line in a file, > sends the result to another one.",
				"In main.tf: sensitive = true in variable \"db_password\" and in output \"connection\", and replace nonsensitive(var.db_password) with var.db_password.\n\nterraform apply\nterraform output -raw connection\ngrep administrator_password terraform.tfstate > evidence.txt",
			},
			Docs: []string{"guide:secrets"},
		},
		{
			Titre: "The secret that leaves no trace", Heure: "13:52", Dossier: "records", Objectifs: []string{"4h", "2c"},
			Consigne: "The password now lives in Vault, at the path records/postgres, under the key password. Give it to the database without writing it anywhere, neither in the plan nor in the state. At the end, no file in the folder may contain the old password or the new one, including backup copies and your evidence file.",
			Debut: []Evt{
				appel("noemie-2", "Noémie Ostrowski", "I have your evidence. It did its job: the room stayed silent for quite a while.", "> And now?", "I have put a new password in Vault. Your code has to fetch it, give it to the database, and forget it.", "When I say forget: I will search for both of them in all your files. I do not forget."),
			},
			Buts: []But{
				{"base", "The database uses the password from Vault", func(c *Ctx) (bool, string) {
					o := c.objet("azurerm_postgresql_flexible_server", "psql-records")
					if o == nil {
						return false, "The psql-records database is gone."
					}
					if o.s("_motdepasse") != mdpVault {
						return false, "The database still has the old password."
					}
					return true, ""
				}},
				{"ephemere", "It is read ephemerally", func(c *Ctx) (bool, string) {
					if len(c.blocs("records", "ephemeral", "vault_kv_secret_v2")) == 0 {
						return false, "No ephemeral block reads Vault. A data block would keep the value in the state."
					}
					return true, ""
				}},
				{"traces", "No file in the folder contains either password", func(c *Ctx) (bool, string) {
					for n, m := range map[string]string{"the old password": mdpAncien, "the new password": mdpVault} {
						if f := contientFichiers(c.dir("records"), m); f != "" {
							return false, "You can still read " + n + " in " + f + "."
						}
					}
					return true, ""
				}},
				butPlanVide("records", "The plan is empty"),
			},
			Indices: []string{
				"There are two ways to read a secret: data and ephemeral. Only one writes nothing. Also look in the docs for azurerm_postgresql_flexible_server, at the password argument that ends in _wo.",
				"An ephemeral value may only go into a write-only argument, a provider block or another ephemeral value. So the connection output can no longer contain the password.",
				"Add vault to required_providers, provider \"vault\" {}, an ephemeral \"vault_kv_secret_v2\" block, then administrator_password_wo and administrator_password_wo_version. Remove the variable and its file. After the apply, look for leftovers: terraform.tfstate.backup, evidence.txt.",
				"In versions.tf, under azurerm:\n\n    vault = {\n      source  = \"hashicorp/vault\"\n      version = \"~> 5.0\"\n    }\n\nIn main.tf, delete the db_password variable and write:\n\nprovider \"vault\" {}\n\nephemeral \"vault_kv_secret_v2\" \"postgres\" {\n  mount = \"secret\"\n  name  = \"records/postgres\"\n}\n\nIn the database, instead of administrator_password:\n\n  administrator_password_wo         = ephemeral.vault_kv_secret_v2.postgres.data[\"password\"]\n  administrator_password_wo_version = 1\n\nThe output:\n\noutput \"connection\" {\n  value = \"postgres://adm_records@${azurerm_postgresql_flexible_server.records.fqdn}/records\"\n}\n\nrm secrets.auto.tfvars evidence.txt\nterraform init\nterraform apply\nrm terraform.tfstate.backup",
			},
			Docs: []string{"guide:secrets", "vault", "azurerm"},
		},
		{
			Titre: "A key that rotates", Heure: "14:15", Dossier: "records", Objectifs: []string{"4h", "3d"},
			Consigne: "Noémie has just changed the password in Vault. Terraform sees no change at all. Get the new one to the database.",
			Avant: func(c *Ctx) {
				c.monde(func(m *Monde) {
					m.Secrets["records/postgres"] = Secret{2, map[string]string{"username": "adm_records", "password": mdpVault2}}
				})
			},
			Debut: []Evt{
				tchat("noemie-3", "Noémie Ostrowski", "Rotation done: records/postgres is at version 2 in Vault. Your database still has the old one. I am timing you, but kindly."),
			},
			Buts: []But{
				{"base2", "The database uses the new password", func(c *Ctx) (bool, string) {
					o := c.objet("azurerm_postgresql_flexible_server", "psql-records")
					if o == nil || o.s("_motdepasse") != mdpVault2 {
						return false, "The database still refuses the new password."
					}
					return true, ""
				}},
				{"traces2", "Still no trace in the files", func(c *Ctx) (bool, string) {
					for _, m := range []string{mdpAncien, mdpVault, mdpVault2} {
						if f := contientFichiers(c.dir("records"), m); f != "" {
							return false, "A password can be read in " + f + "."
						}
					}
					return true, ""
				}},
			},
			Indices: []string{
				"Run a plan: No changes. That is normal, Terraform does not keep the value, so it has nothing to compare it with.",
				"It needs a signal that is written in the state. You have already put it next to the password.",
				"Increase administrator_password_wo_version.",
				"administrator_password_wo_version = 2\n\nterraform apply",
			},
			Docs: []string{"guide:secrets"},
			Fin:  []Evt{mail("noemie-fin", "Noémie Ostrowski", "Nothing found", "I searched. I found nothing.\n\nThat is the nicest sentence I get to write in this job.\n\nNoémie")},
		},
	},
}

// ------------------------------------------------------------------ 6

var sitesCli = map[string]string{"tilleuls": "10.71.0.0/16", "verger": "10.72.0.0/16", "canal": "10.73.0.0/16"}

var ch6 = Chapitre{
	Titre: "Three Clinics, One Plan", Heure: "14:45", Duree: 45, Meteo: 3,
	Resume: "Two clinics are joining the group and want the same network as Les Tilleuls. Copy and paste, or write it once.",
	Seme: func(c *Ctx) error {
		c.vide("clinic-", "stbackup", "stbkp")
		c.efface("clinics")
		c.pose("clinics", map[string]string{"versions.tf": azVersions, "main.tf": `# Clinic Les Tilleuls
resource "azurerm_resource_group" "tilleuls" {
  name     = "rg-clinic-tilleuls"
  location = var.region
}

resource "azurerm_virtual_network" "tilleuls" {
  name                = "vnet-clinic-tilleuls"
  resource_group_name = azurerm_resource_group.tilleuls.name
  location            = azurerm_resource_group.tilleuls.location
  address_space       = ["10.71.0.0/16"]
}

resource "azurerm_subnet" "tilleuls" {
  name                 = "snet-desktops"
  resource_group_name  = azurerm_resource_group.tilleuls.name
  virtual_network_name = azurerm_virtual_network.tilleuls.name
  address_prefixes     = ["10.71.1.0/24"]
}
`, "variables.tf": "variable \"region\" {\n  type    = string\n  default = \"francecentral\"\n}\n"})
		if err := c.applique("clinics"); err != nil {
			return err
		}
		c.memo("tilleuls", fmt.Sprint(c.naissance("azurerm_virtual_network", "vnet-clinic-tilleuls")))
		c.fois("suivi-tilleuls")
		return nil
	},
	Veille: func(c *Ctx) {
		if n := c.naissance("azurerm_virtual_network", "vnet-clinic-tilleuls"); fmt.Sprint(n) != c.rappel("tilleuls") && c.fois("c6-tilleuls-coupee") {
			c.j.emet(appel("tilleuls-coupee", "Solène Drouard", "Les Tilleuls has no network. No phones either, they are calling me on a mobile from the yard.", "> Terraform destroyed the old network to build the same one somewhere else in the code.", "So it knocked the house down because we changed the street number.", "Next time, tell it that it is the same house."))
		}
	},
	Etapes: []Etape{
		{
			Titre: "Write it once", Heure: "14:45", Dossier: "clinics", Objectifs: []string{"5a", "5b", "5c", "4e", "6d"},
			Consigne: "Put the Tilleuls code into a local module, then call it for the three clinics: tilleuls (10.71.0.0/16), verger (10.72.0.0/16) and canal (10.73.0.0/16). Each one has a group rg-clinic-<name>, a network vnet-clinic-<name> and a subnet snet-desktops, the first /24 after zero. Les Tilleuls is working: its network must not be recreated. Publish a networks output that gives the network ID of each clinic.",
			Debut: []Evt{
				mail("solene-clinics", "Solène Drouard", "Two more clinics", `
It is signed: Le Verger and Le Canal are joining the group. They want "exactly the same as Les Tilleuls".

  Tilleuls   10.71.0.0/16   (in use, no interruption)
  Verger     10.72.0.0/16
  Canal      10.73.0.0/16

There will be four more in the spring. If I see you copying and pasting the Tilleuls file, I am coming to sit next to you.

Solène`),
				tchat("theo-module", "Théo Lambrecht", "I tried a module once. It told me my region variable didn't exist, when it was right there, in the folder above."),
			},
			Buts: []But{
				{"trois", "All three clinics have their network", func(c *Ctx) (bool, string) {
					for _, n := range []string{"tilleuls", "verger", "canal"} {
						v := c.objet("azurerm_virtual_network", "vnet-clinic-"+n)
						if v == nil {
							return false, "vnet-clinic-" + n + " does not exist."
						}
						if !contient(v.liste("address_space"), sitesCli[n]) {
							return false, "vnet-clinic-" + n + " is not " + sitesCli[n] + "."
						}
						ok := false
						for _, s := range c.objets("azurerm_subnet") {
							ok = ok || (s.s("virtual_network_name") == v.s("name") && s.s("name") == "snet-desktops" && contient(s.liste("address_prefixes"), strings.Replace(sitesCli[n], ".0.0/16", ".1.0/24", 1)))
						}
						if !ok {
							return false, "No snet-desktops with " + strings.Replace(sitesCli[n], ".0.0/16", ".1.0/24", 1) + " at " + n + "."
						}
					}
					return true, ""
				}},
				{"module", "They all come from the same local module", func(c *Ctx) (bool, string) {
					src := map[string]bool{}
					for _, b := range c.blocs("clinics", "module") {
						if a := b.Body.Attributes["source"]; a != nil {
							v, d := a.Expr.Value(nil)
							if !d.HasErrors() && (strings.HasPrefix(v.AsString(), "./") || strings.HasPrefix(v.AsString(), "../")) {
								src[v.AsString()] = true
							}
						}
					}
					if len(src) == 0 {
						return false, "No module block calls a local folder."
					}
					for n := range sitesCli {
						r, i := c.gere("clinics", "azurerm_virtual_network", "name", "vnet-clinic-"+n)
						if i == nil {
							return false, "The state does not know the network of " + n + "."
						}
						if r.Module == "" {
							return false, "The network of " + n + " is still described outside the module."
						}
					}
					return true, ""
				}},
				{"sortie", "The networks output gives the ID of each network", func(c *Ctx) (bool, string) {
					for _, e := range c.etats("clinics") {
						if o, ok := e.Outputs["networks"]; ok {
							b, _ := json.Marshal(o.Value)
							for n := range sitesCli {
								if !strings.Contains(string(b), "virtualNetworks/vnet-clinic-"+n) {
									return false, "The network ID is missing for " + n + " in networks."
								}
							}
							return true, ""
						}
					}
					return false, "No networks output yet."
				}},
				butPlanVide("clinics", "The plan is empty"),
			},
			Indices: []string{
				"A module is a folder with .tf files, for example modules/clinic. It cannot see any variable of the parent folder: everything it needs is passed to it in the module block.",
				"The module receives name, cidr and region, and publishes network_id through an output. The parent calls it with for_each over a name → range map. For the subnet: cidrsubnet(var.cidr, 8, 1).",
				"Before you apply, read the plan: it wants to destroy Les Tilleuls and rebuild it. Three moved blocks connect the old addresses to the new ones, for example from azurerm_virtual_network.tilleuls to module.clinic[\"tilleuls\"].azurerm_virtual_network.this.",
				"modules/clinic/main.tf:\n\nvariable \"name\" {\n  type = string\n}\n\nvariable \"cidr\" {\n  type = string\n}\n\nvariable \"region\" {\n  type = string\n}\n\nresource \"azurerm_resource_group\" \"this\" {\n  name     = \"rg-clinic-${var.name}\"\n  location = var.region\n}\n\nresource \"azurerm_virtual_network\" \"this\" {\n  name                = \"vnet-clinic-${var.name}\"\n  resource_group_name = azurerm_resource_group.this.name\n  location            = azurerm_resource_group.this.location\n  address_space       = [var.cidr]\n}\n\nresource \"azurerm_subnet\" \"this\" {\n  name                 = \"snet-desktops\"\n  resource_group_name  = azurerm_resource_group.this.name\n  virtual_network_name = azurerm_virtual_network.this.name\n  address_prefixes     = [cidrsubnet(var.cidr, 8, 1)]\n}\n\noutput \"network_id\" {\n  value = azurerm_virtual_network.this.id\n}\n\noutput \"group\" {\n  value = azurerm_resource_group.this.name\n}\n\nmain.tf (replace everything):\n\nlocals {\n  clinics = {\n    tilleuls = \"10.71.0.0/16\"\n    verger   = \"10.72.0.0/16\"\n    canal    = \"10.73.0.0/16\"\n  }\n}\n\nmodule \"clinic\" {\n  source   = \"./modules/clinic\"\n  for_each = local.clinics\n\n  name   = each.key\n  cidr   = each.value\n  region = var.region\n}\n\nmoved {\n  from = azurerm_resource_group.tilleuls\n  to   = module.clinic[\"tilleuls\"].azurerm_resource_group.this\n}\n\nmoved {\n  from = azurerm_virtual_network.tilleuls\n  to   = module.clinic[\"tilleuls\"].azurerm_virtual_network.this\n}\n\nmoved {\n  from = azurerm_subnet.tilleuls\n  to   = module.clinic[\"tilleuls\"].azurerm_subnet.this\n}\n\noutput \"networks\" {\n  value = { for n, c in module.clinic : n => c.network_id }\n}\n\nterraform init\nterraform plan   (6 to add, 0 to destroy)\nterraform apply",
			},
			Docs: []string{"guide:modules", "guide:deplacer", "azurerm"},
		},
		{
			Titre: "Someone else's module", Heure: "15:12", Dossier: "clinics", Objectifs: []string{"5a", "5c", "5d"},
			Consigne: "Each clinic needs a backup account, using the ormelis/backup/azurerm module from the registry. Stay on the 1.x line, from 1.2 up: 2.0 renames the accounts. The accounts will be called stbackuptilleuls, stbackupverger and stbackupcanal, each in the group of its clinic.",
			Debut: []Evt{
				mail("solene-sauv", "Solène Drouard", "And the backups", `
The backups for the three sites are missing. Do not rewrite anything: the storage team publishes a module in the registry.

  ormelis/backup/azurerm

Read its page in the browser, especially what it says about 2.0. They changed the name of the accounts. We will discover that another day, not on a stormy evening.

Solène`),
			},
			Buts: []But{
				{"comptes", "The three backup accounts exist", func(c *Ctx) (bool, string) {
					for _, n := range []string{"tilleuls", "verger", "canal"} {
						o := c.objet("azurerm_storage_account", "stbackup"+n)
						if o == nil {
							return false, "stbackup" + n + " does not exist."
						}
						if o.s("resource_group_name") != "rg-clinic-"+n {
							return false, "stbackup" + n + " is not in rg-clinic-" + n + "."
						}
					}
					return true, ""
				}},
				{"registre", "The module comes from the registry, version 1.x", func(c *Ctx) (bool, string) {
					v := c.versionModule("clinics", "ormelis/backup/azurerm")
					if v == "" {
						return false, "The registry module is not installed."
					}
					if !strings.HasPrefix(v, "1.") {
						return false, "Installed version: " + v + "."
					}
					return true, ""
				}},
				{"contrainte", "A constraint keeps 2.0 out and lets patches in", func(c *Ctx) (bool, string) {
					for _, b := range c.blocs("clinics", "module") {
						s, a := b.Body.Attributes["source"], b.Body.Attributes["version"]
						if s == nil {
							continue
						}
						if v, _ := s.Expr.Value(nil); !strings.Contains(v.AsString(), "ormelis/backup/azurerm") {
							continue
						}
						if a == nil {
							return false, "The module block has no version argument."
						}
						v, _ := a.Expr.Value(nil)
						t := v.AsString()
						if strings.Contains(t, "~>") || strings.Contains(t, "<") {
							return true, ""
						}
						return false, "\"" + t + "\" pins an exact version or lets 2.0 through."
					}
					return false, "No module block calls ormelis/backup/azurerm."
				}},
				butPlanVide("clinics", "The plan is empty"),
			},
			Indices: []string{
				"A registry source is written NAMESPACE/NAME/PROVIDER, and it is the only kind that accepts the version argument. The module page lists its inputs.",
				"~> 1.2 allows 1.2, 1.3 and so on, but never 2.0. Call the module with the same for_each as the other one.",
				"The module needs the name of the group. Take it from an output of your clinic module rather than typing it again: the dependency then takes care of itself.",
				"module \"backup\" {\n  source   = \"ormelis/backup/azurerm\"\n  version  = \"~> 1.2\"\n  for_each = local.clinics\n\n  site  = each.key\n  group = module.clinic[each.key].group\n}\n\n(if your module has no group output, add it: value = azurerm_resource_group.this.name)\n\nterraform init\nterraform apply",
			},
			Docs: []string{"guide:modules", "module:ormelis/backup/azurerm"},
		},
		{
			Titre: "The patch", Heure: "15:31", Dossier: "clinics", Objectifs: []string{"5d", "2a"},
			Consigne: "Version 1.3.0 of the module accepts old TLS 1.0 connections by mistake. 1.3.1 has just come out. Move the three accounts to the patch, without leaving the 1.x line.",
			Avant:    func(c *Ctx) { c.fois("module-131") },
			Debut: []Evt{
				tchat("noemie-tls", "Noémie Ostrowski", "Your three backup accounts accept TLS 1.0. It is a bug in version 1.3.0 of the module. The authors published 1.3.1 ten minutes ago."),
				tchat("theo-init", "Théo Lambrecht", "I ran init again to see. It keeps 1.3.0. But your constraint allows 1.3.1, doesn't it?"),
			},
			Buts: []But{
				{"v131", "The module is at 1.3.1", func(c *Ctx) (bool, string) {
					v := c.versionModule("clinics", "ormelis/backup/azurerm")
					if v != "1.3.1" {
						return false, "Installed version: " + v + "."
					}
					return true, ""
				}},
				{"tls", "All three accounts require TLS 1.2", func(c *Ctx) (bool, string) {
					for n := range sitesCli {
						o := c.objet("azurerm_storage_account", "stbackup"+n)
						if o == nil {
							return false, "stbackup" + n + " is gone."
						}
						if o.s("min_tls_version") != "TLS1_2" {
							return false, "stbackup" + n + " still accepts " + o.s("min_tls_version") + "."
						}
					}
					return true, ""
				}},
			},
			Indices: []string{
				"init does not download again what is already there and matches the constraint. You have to ask it to look for something newer.",
				"The .terraform.lock.hcl file only covers providers. For a module, what counts is the upgrade option of init (or of terraform get).",
				"terraform init -upgrade, then a plan: three changes in place.",
				"terraform init -upgrade\nterraform apply",
			},
			Docs: []string{"guide:modules", "guide:versions"},
			Fin:  []Evt{appel("solene-basement", "Solène Drouard", "Do you have two minutes? The town hall has just closed the riverside road.", "> Because of the river?", "It has risen forty centimetres since noon. The crisis page was supposed to go live next week.", "We are putting it live now.")},
		},
	},
}

func (c *Ctx) naissance(t, nom string) float64 {
	o := c.objet(t, nom)
	if o == nil {
		return 0
	}
	return o.n("_ne")
}

func (c *Ctx) versionModule(d, source string) string {
	var m struct {
		Modules []struct {
			Key, Source, Version string
		}
	}
	json.Unmarshal([]byte(c.texte(d+"/.terraform/modules/modules.json")), &m)
	for _, x := range m.Modules {
		if strings.HasSuffix(x.Source, source) {
			return x.Version
		}
	}
	return ""
}

// ------------------------------------------------------------------ 7

const basculeMain = `# Crisis page: what the teams see when everything else is down.
variable "crisis_unit" {
  description = "Name of the crisis unit shown on the page"
  type        = string
}

resource "azurerm_resource_group" "failover" {
  name     = "rg-failover"
  location = "francecentral"

  tags = {
    service = "crisis-unit"
  }
}

resource "azurerm_service_plan" "failover" {
  name                = "plan-failover"
  resource_group_name = azurerm_resource_group.failover.name
  location            = azurerm_resource_group.failover.location
  os_type             = "Linux"
  sku_name            = "P1v3"

  tags = {
    service = "crisis-unit"
  }
}

resource "azurerm_linux_web_app" "failover" {
  name                = "app-failover"
  resource_group_name = azurerm_resource_group.failover.name
  location            = azurerm_resource_group.failover.location
  service_plan_id     = azurerm_service_plan.failover.id
  https_only          = true

  app_settings = {
    CRISIS_UNIT = var.crisis_unit
  }

  tags = {
    service = "crisis-unit"
  }

  site_config {}
}

output "address" {
  value = "https://${azurerm_linux_web_app.failover.default_hostname}"
}
`

const reseauCriseMain = `resource "azurerm_resource_group" "crisis" {
  name     = "rg-crisis-network"
  location = "francecentral"

  tags = {
    service = "network"
    owner   = "operations"
  }
}

resource "azurerm_virtual_network" "crisis" {
  name                = "vnet-crisis-network"
  resource_group_name = azurerm_resource_group.crisis.name
  location            = azurerm_resource_group.crisis.location
  address_space       = ["10.90.0.0/16"]

  tags = {
    service = "network"
    owner   = "operations"
  }
}

resource "azurerm_subnet" "crisis" {
  for_each = {
    standard = "10.90.1.0/24"
  }

  name                 = "snet-${each.key}-crisis"
  resource_group_name  = azurerm_resource_group.crisis.name
  virtual_network_name = azurerm_virtual_network.crisis.name
  address_prefixes     = [each.value]
}
`

func (c *Ctx) git(d string, args ...string) error {
	x := exec.Command("git", args...)
	x.Dir, x.Env = c.dir(d), c.j.env()
	b, err := x.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git %s: %s", strings.Join(args, " "), b)
	}
	return nil
}

var ch7 = Chapitre{
	Titre: "The Control Room", Heure: "15:50", Duree: 60, Meteo: 3,
	Resume: "The crisis page is a team effort, built from HCP Terraform: tokens, remote runs, policies, a Git repository, agents.",
	Seme: func(c *Ctx) error {
		c.vide("failover", "-crisis", "water-sensor")
		for _, d := range []string{"failover", "crisis-network", "sensors"} {
			c.efface(d)
		}
		os.Remove(filepath.Join(c.j.maison, ".terraform.d", "credentials.tfrc.json"))
		c.hcp(func(h *HCP) {
			n := nouveauHCP()
			*h = *n
			h.Jetons["interne"] = "worker"
			h.Projets = append(h.Projets, Projet{"prj-storm", "Storm"})
			h.Politiques = []Politique{
				{"required-tags", "hard-mandatory", "Every Azure resource carries the service and owner tags.", "prj-storm"},
				{"controlled-sizes", "soft-mandatory", "P sizes are reserved for emergencies approved by a manager.", "prj-storm"},
			}
		})
		c.pose("failover", map[string]string{"versions.tf": azVersions, "main.tf": basculeMain})
		// Dépôt Git relié à un espace.
		nu := filepath.Join(c.j.maison, ".forge", "crisis-network.git")
		os.RemoveAll(nu)
		if b, err := exec.Command("git", "init", "-q", "--bare", "-b", "main", nu).CombinedOutput(); err != nil {
			return fmt.Errorf("git: %s", b)
		}
		os.MkdirAll(filepath.Join(nu, "hooks"), 0o755)
		c.pose("crisis-network", map[string]string{"versions.tf": strings.Replace(azVersions, "terraform {\n", "terraform {\n  cloud {\n    organization = \"ormelis\"\n\n    workspaces {\n      name = \"crisis-network\"\n    }\n  }\n\n", 1), "main.tf": reseauCriseMain, ".gitignore": ".terraform/\n*.tfstate*\n"})
		for _, a := range [][]string{{"init", "-q", "-b", "main"}, {"add", "-A"}, {"commit", "-q", "-m", "Crisis unit network"}, {"remote", "add", "origin", nu}, {"push", "-q", "-u", "origin", "main"}} {
			if err := c.git("crisis-network", a...); err != nil {
				return err
			}
		}
		// Le premier apply du réseau a eu lieu avant toi : on le rejoue pour de vrai.
		prov := "_seme-network"
		c.efface(prov)
		c.pose(prov, map[string]string{"versions.tf": azVersions, "main.tf": reseauCriseMain})
		if err := c.applique(prov); err != nil {
			return err
		}
		etat := c.texte(prov + "/terraform.tfstate")
		c.efface(prov)
		os.Symlink(filepath.Join(c.j.maison, "outils", "post-receive"), filepath.Join(nu, "hooks", "post-receive"))
		cv, err := c.j.archive(nu, "")
		if err != nil {
			return err
		}
		c.hcp(func(h *HCP) {
			e := h.cree("crisis-network", "prj-storm")
			e.Depot, e.Cv = "crisis-network", cv
			e.pose(etat)
			k := h.cree("basement-sensors", "prj-storm")
			k.Vars = []Var{{ID: "var-" + hasard(6), Cle: "threshold_cm", Valeur: "3", Categorie: "terraform"}}
		})
		c.pose("sensors", map[string]string{"versions.tf": `terraform {
  cloud {
    organization = "ormelis"

    workspaces {
      name = "basement-sensors"
    }
  }

  required_providers {
    nova = {
      source  = "hexaserve/nova"
      version = "~> 3.1"
    }
  }
}

provider "nova" {}
`, "main.tf": `variable "threshold_cm" {
  description = "Water level that triggers the alert"
  type        = string
}

resource "nova_vm" "sensor" {
  name    = "water-sensor"
  cluster = "basement"
  network = "vlan-20"
  notes   = "Alert at ${var.threshold_cm} cm"
}
`})
		return nil
	},
	Etapes: []Etape{
		{
			Titre: "Prove who you are", Heure: "15:50", Dossier: "failover", Objectifs: []string{"8a", "8c", "8d"},
			Consigne: "Connect the failover folder to HCP Terraform. You need a token, stored by the login command, then a cloud block that targets the ormelis organization and a workspace called failover-prod in the Storm project.",
			Debut: []Evt{
				mail("solene-hcp", "Solène Drouard", "The crisis page", `
Tonight, nobody works alone on their own machine. Everything goes through HCP Terraform, organization "ormelis": the state, the runs, the rules, and who clicked on what.

The "failover" folder contains the crisis page. Connect it to a workspace called failover-prod, in the Storm project. The workspace does not exist yet, it will be created when you initialize.

To log in, you need a token. The HCP console is in your browser.

Solène`),
				tchat("theo-hcp", "Théo Lambrecht", "The token doesn't show when you paste it in the terminal. I pasted mine eleven times before I understood."),
			},
			Buts: []But{
				{"jeton", "The workstation is logged in to app.terraform.io", func(c *Ctx) (bool, string) {
					b, _ := os.ReadFile(filepath.Join(c.j.maison, ".terraform.d", "credentials.tfrc.json"))
					ok := false
					c.hcp(func(h *HCP) {
						for t := range h.Jetons {
							ok = ok || (t != "interne" && strings.Contains(string(b), t))
						}
						ok = ok || h.espace("failover-prod") != nil && c.j.p.Histoire.Chapitre == 7
					})
					if !ok {
						return false, "No valid token is stored on the workstation."
					}
					return true, ""
				}},
				{"espace", "The failover-prod workspace exists, in the Storm project", func(c *Ctx) (bool, string) {
					r, ok := "The failover-prod workspace does not exist yet.", false
					c.hcp(func(h *HCP) {
						if e := h.espace("failover-prod"); e != nil {
							ok = e.Projet == "prj-storm"
							r = "failover-prod is in a project other than Storm."
						}
					})
					return ok, r
				}},
				{"cloud", "The failover folder uses it", func(c *Ctx) (bool, string) {
					b := c.backend("failover")
					w, _ := b.Config["workspaces"].(map[string]any)
					if b.Type != "cloud" {
						return false, "The failover folder is not initialized with a cloud block yet."
					}
					if w["name"] != "failover-prod" {
						return false, fmt.Sprintf("The cloud block targets workspace %v.", w["name"])
					}
					return true, ""
				}},
			},
			Indices: []string{
				"The order matters: log in first, then init. The login command opens the tokens page in your browser by itself.",
				"terraform login asks for yes, then for the token. Create it in the HCP console, Tokens page, copy it, and paste it in the terminal (Ctrl+V). It stays invisible, on purpose.",
				"The cloud block goes inside the terraform block, with organization and a workspaces block that contains name and project.",
				"terraform login\n\nIn versions.tf, in the terraform block:\n\n  cloud {\n    organization = \"ormelis\"\n\n    workspaces {\n      name    = \"failover-prod\"\n      project = \"Storm\"\n    }\n  }\n\nterraform init",
			},
			Docs: []string{"guide:hcp"},
		},
		{
			Titre: "The run and its judges", Heure: "16:10", Dossier: "failover", Objectifs: []string{"8a", "8b", "8d", "4c"},
			Consigne: "Put the crisis page live with a remote run. One value is missing: the crisis unit is called crisis-north, and that value must live in HCP Terraform, not in your folder. Two policies will judge your plan; read what they object to.",
			Debut: []Evt{
				appel("solene-run", "Solène Drouard", "The crisis unit opens in twenty minutes. It is called crisis-north, with a hyphen.", "> Do I put that in a variables file?", "No. Put it in HCP, on the workspace or in a variable set of the project. Whoever takes over your keyboard at midnight should find everything in the same place.", "And if a policy blocks you, it is probably right. Except the one about sizes: tonight, if you want to override it, you override it. I will sign."),
			},
			Buts: []But{
				{"var", "crisis_unit = crisis-north is defined in HCP Terraform", func(c *Ctx) (bool, string) {
					ok := false
					c.hcp(func(h *HCP) {
						if e := h.espace("failover-prod"); e != nil {
							for _, v := range c.j.varsDe(e) {
								ok = ok || (v.Cle == "crisis_unit" && v.Categorie == "terraform" && strings.Trim(v.Valeur, "\"") == "crisis-north")
							}
						}
					})
					if !ok {
						return false, "Neither the failover-prod workspace nor a variable set that covers it gives crisis_unit = crisis-north (terraform category)."
					}
					return true, ""
				}},
				{"run", "A remote run was applied", func(c *Ctx) (bool, string) {
					r, ok := "No run started in failover-prod.", false
					c.hcp(func(h *HCP) {
						if e := h.espace("failover-prod"); e != nil {
							for _, x := range e.Runs {
								if x.Statut == "applied" {
									ok = true
								} else {
									r = "Last run: " + statutFR(x.Statut) + "."
									for _, k := range x.Controles {
										if k.Statut == "hard_failed" || k.Statut == "soft_failed" {
											r += " Policy refused: " + k.Nom + "."
											break
										}
									}
								}
							}
						}
					})
					return ok, r
				}},
				{"page", "The crisis page is live, with its tags", func(c *Ctx) (bool, string) {
					o := c.objet("azurerm_linux_web_app", "app-failover")
					if o == nil {
						return false, "app-failover does not exist yet."
					}
					if o.carte("tags")["owner"] == nil {
						return false, "app-failover has no owner tag."
					}
					if fmt.Sprint(o.carte("app_settings")["CRISIS_UNIT"]) != "crisis-north" {
						return false, "The page does not show the right crisis unit."
					}
					return true, ""
				}},
			},
			Indices: []string{
				"Run terraform apply: everything shows in your terminal, but the work happens elsewhere. First read what is missing.",
				"In the HCP console, workspace failover-prod, Variables tab: terraform category, key crisis_unit, value crisis-north. Then run it again.",
				"required-tags is hard-mandatory: nobody can override it, you have to add owner to the three resources. controlled-sizes is soft-mandatory: you can answer override, or bring the size down to S1.",
				"In HCP: crisis_unit = crisis-north (terraform category).\n\nIn main.tf, in each of the three tags blocks:\n\n    owner = \"operations\"\n\nterraform apply\n\nWhen asked about the policy, answer override (or set sku_name = \"S1\" first). Then yes.",
			},
			Docs: []string{"guide:hcp"},
			Fin:  []Evt{tchat("noemie-pol", "Noémie Ostrowski", "I saw your run go by. Policies evaluated after the plan, before the apply, and everything in writing. I am going to print the page and frame it.")},
		},
		{
			Titre: "The one who pushes", Heure: "16:28", Dossier: "crisis-network", Objectifs: []string{"8a", "8b", "8d"},
			Consigne: "The crisis-network workspace is connected to a Git repository. Add a subnet called snet-unit-crisis to the network, 10.90.2.0/24. An apply from your terminal will be refused: the repository is in charge. Get the change onto the main branch, then review and confirm the run in the HCP console.",
			Debut: []Evt{
				mail("solene-vcs", "Solène Drouard", "A subnet for the crisis unit", `
The crisis unit needs its subnet in crisis-network:

  snet-unit-crisis   10.90.2.0/24

Careful, this workspace is connected to the Git repository. I asked for that after the story with the intern and the Friday evening. You can run a plan from your machine, to see. But only what reaches main can be applied, and someone confirms it.

Tonight, someone is you.

Solène`),
			},
			Buts: []But{
				{"commit", "The change is on the main branch of the repository", func(c *Ctx) (bool, string) {
					b, _ := exec.Command("git", "-C", filepath.Join(c.j.maison, ".forge", "crisis-network.git"), "grep", "-h", "10.90.2.0", "main", "--", "*.tf").Output()
					if len(b) == 0 {
						return false, "The main branch of the repository does not contain 10.90.2.0/24 yet."
					}
					return true, ""
				}},
				{"run", "The run started by the repository is confirmed and applied", func(c *Ctx) (bool, string) {
					r, ok := "No run from the repository yet.", false
					c.hcp(func(h *HCP) {
						if e := h.espace("crisis-network"); e != nil {
							for _, x := range e.Runs {
								if x.Source != "tfe-cli" && x.Statut == "applied" {
									ok = true
								} else if x.Source == "tfe-configuration-version" {
									r = "Run from the repository: " + statutFR(x.Statut) + "."
								}
							}
						}
					})
					return ok, r
				}},
				{"subnet", "snet-unit-crisis exists", func(c *Ctx) (bool, string) {
					o := c.objet("azurerm_subnet", "snet-unit-crisis")
					if o == nil || !contient(o.liste("address_prefixes"), "10.90.2.0/24") {
						return false, "No snet-unit-crisis with 10.90.2.0/24 yet."
					}
					return true, ""
				}},
			},
			Indices: []string{
				"Add the line to the for_each map. A terraform plan (after init) works and stays speculative: nobody can apply it.",
				"The normal way goes through Git: add, commit, push. A push to main triggers a run in the workspace.",
				"In the HCP console, workspace crisis-network, Runs tab: open the run, read the plan, then Confirm and apply.",
				"In main.tf, in the map:\n\n    unit     = \"10.90.2.0/24\"\n\ngit add main.tf\ngit commit -m \"Subnet for the crisis unit\"\ngit push\n\nThen in the HCP console: crisis-network, Runs, the latest run, Confirm and apply.",
			},
			Docs: []string{"guide:hcp"},
		},
		{
			Titre: "Who may, who triggers, who watches", Heure: "16:42", Dossier: "failover", Objectifs: []string{"8b", "8c", "6d"},
			Consigne: "Four settings in the HCP console. The apprentices team can read the Storm project, nothing more. A successful apply of crisis-network must start a run in failover-prod. Health assessments are on for failover-prod, and one assessment has run. It will find something: fix it with a run.",
			Avant: func(c *Ctx) {
				c.monde(func(m *Monde) {
					if o := m.parNom("azurerm_linux_web_app", "app-failover"); o != nil {
						o["https_only"] = false
						m.trace("azure", "ivasseur (portal)", "modification", "app-failover")
					}
				})
			},
			Debut: []Evt{
				mail("solene-droits", "Solène Drouard", "Before nightfall", `
Four things, all in the HCP console:

1. Théo wants to follow what is going on. His team, "apprentices", may READ the Storm project. Not touch it.

2. When the crisis network changes, the crisis page must be recalculated on its own. A run trigger from crisis-network to failover-prod.

3. Turn on health assessments for failover-prod and run one. I want to know if somebody edits the page by hand.

4. I say "somebody", I have a specific person in mind.

Solène`),
				tchat("idriss-https", "Idriss Vasseur", "Small question, nothing to do with anything. If you untick \"HTTPS only\" in the Azure portal to test something, does it show anywhere?"),
			},
			Buts: []But{
				{"equipe", "apprentices can read Storm, and no more", func(c *Ctx) (bool, string) {
					n := ""
					c.hcp(func(h *HCP) {
						for _, e := range h.Equipes {
							if e.Nom == "apprentices" {
								n = e.Droits["prj-storm"]
							}
						}
					})
					if n == "" {
						return false, "The apprentices team has no rights on Storm."
					}
					return n == "read", "The apprentices team has the \"" + n + "\" right, that is too much."
				}},
				{"declencheur", "crisis-network triggers failover-prod", func(c *Ctx) (bool, string) {
					ok, inv := false, false
					c.hcp(func(h *HCP) {
						a, b := h.espace("crisis-network"), h.espace("failover-prod")
						if a != nil && b != nil {
							ok, inv = contient(b.Source, a.ID), contient(a.Source, b.ID)
						}
					})
					if !ok && inv {
						return false, "The trigger is backwards: failover-prod is starting crisis-network."
					}
					return ok, "No trigger goes from crisis-network to failover-prod."
				}},
				{"sante", "A health assessment has checked failover-prod", func(c *Ctx) (bool, string) {
					if c.a("derive-vue-failover-prod") {
						return true, ""
					}
					// Dérive déjà corrigée par un apply trop rapide : une évaluation « sain » suffit, sinon l'étape serait sans issue.
					if o := c.objet("azurerm_linux_web_app", "app-failover"); o != nil && o["https_only"] == true && c.a("evaluee-failover-prod") {
						return true, ""
					}
					r := "Health assessments are not on for failover-prod."
					c.hcp(func(h *HCP) {
						if e := h.espace("failover-prod"); e != nil && e.Sante.Actif {
							r = "They are on. Run an assessment."
						}
					})
					return false, r
				}},
				{"https", "The crisis page is back on HTTPS, through a run", func(c *Ctx) (bool, string) {
					o := c.objet("azurerm_linux_web_app", "app-failover")
					if o == nil {
						return false, "app-failover is gone."
					}
					if v, _ := o["https_only"].(bool); !v {
						return false, "app-failover still answers over plain HTTP. The assessment reports, it does not fix."
					}
					return true, ""
				}},
			},
			Indices: []string{
				"The rights are in Teams, the trigger and the health in the failover-prod workspace.",
				"A run trigger is set on the workspace that RECEIVES: in failover-prod, choose crisis-network as the source. Do not confuse it with run tasks, which call an external tool.",
				"The assessment shows https_only changed to false. The code still says true. So an ordinary apply puts things back in place.",
				"HCP console:\n- Teams, apprentices, project Storm, Read.\n- failover-prod, Settings, run triggers: source crisis-network.\n- failover-prod, Health: turn on, then Run an assessment.\n\nThen, in ~/infra/failover:\n\nterraform apply",
			},
			Docs: []string{"guide:hcp"},
			Fin:  []Evt{tchat("idriss-vu", "Idriss Vasseur", "All right, it shows.")},
		},
		{
			Titre: "A run that cannot get through the door", Heure: "16:55", Dossier: "sensors", Objectifs: []string{"8a", "8c", "8d"},
			Consigne: "The sensors folder installs a water sensor in the basement. Its HCP workspace exists, but the remote run cannot reach the hypervisor, which is not on the Internet. Find the right execution mode and get the water-sensor VM running, with an alert threshold of 3 cm.",
			Debut: []Evt{
				appel("idriss-sensor", "Idriss Vasseur", "Théo wrote what we need to put a sensor in the basement. The code is fine. The run crashes after one second.", "> What does the error say?", "That nobody answers at 10.20.0.5. Obviously. That is our hypervisor, it is behind my firewall, and I am not opening the door to California.", "I hear we have an agent, in a machine, in the basement. It goes out to HCP by itself to ask for work. That suits me: it is the one going out."),
			},
			Buts: []But{
				{"mode", "The basement-sensors workspace runs in the right place", func(c *Ctx) (bool, string) {
					m := ""
					c.hcp(func(h *HCP) {
						if e := h.espace("basement-sensors"); e != nil {
							m = e.Mode
						}
					})
					if m == "remote" {
						return false, "The basement-sensors runs still start at HCP."
					}
					return m != "", "The basement-sensors workspace is gone."
				}},
				{"vm", "water-sensor is running, alert at 3 cm", func(c *Ctx) (bool, string) {
					o := c.objet("nova_vm", "water-sensor")
					if o == nil {
						return false, "The water-sensor VM does not exist yet."
					}
					if !strings.Contains(o.s("notes"), "3 cm") {
						return false, "VM notes: \"" + o.s("notes") + "\"."
					}
					return true, ""
				}},
				{"etat", "The state stayed in HCP Terraform", func(c *Ctx) (bool, string) {
					ok := false
					c.hcp(func(h *HCP) {
						if e := h.espace("basement-sensors"); e != nil {
							ok = strings.Contains(e.etat(), "water-sensor")
						}
					})
					return ok, "The basement-sensors state does not know the VM."
				}},
			},
			Indices: []string{
				"First run init and apply in sensors, to read the error. The run executes on an HCP machine, which has no route to the site network.",
				"Three modes: Remote, at HCP. Local, on your machine, HCP only keeps the state. Agent, on your side, with an agent that polls HCP from the inside.",
				"In the HCP console, workspace basement-sensors, Settings, execution mode: Agent, pool basement-agents. Local mode works too, but the workspace variables are no longer passed: you have to supply threshold_cm yourself.",
				"HCP console: basement-sensors, Settings, Agent mode, pool basement-agents.\n\nIn ~/infra/sensors:\n\nterraform init\nterraform apply",
			},
			Docs: []string{"guide:hcp"},
			Fin:  []Evt{tchat("sensor", "water-sensor", "Level: 1 cm. Threshold: 3 cm.")},
		},
	},
}

func statutFR(s string) string {
	m := map[string]string{"planning": "planning", "planned": "plan ready, to be confirmed", "policy_checked": "policies passed, to be confirmed", "policy_override": "a policy is waiting for an override", "planned_and_finished": "plan finished, nothing to apply", "planned_and_saved": "plan saved", "applying": "applying", "applied": "applied", "errored": "errored", "discarded": "discarded", "canceled": "canceled"}
	if m[s] != "" {
		return m[s]
	}
	return s
}

// ------------------------------------------------------------------ 8

var ch8 = Chapitre{
	Titre: "The Water Rises", Heure: "17:05", Duree: 40, Meteo: 4,
	Resume: "Three centimetres in the basement room, with machines in it. We need to know which ones, fast, and move them upstairs.",
	Seme: func(c *Ctx) error {
		c.vide("board-relay", "directory-", "timeclock", "print-", "boiler-probe", "live-move")
		c.efface("standby")
		c.monde(func(m *Monde) { m.Hotes["nova-03 (basement)"] = "ok"; m.Sessions = nil })
		c.pose("standby", map[string]string{"versions.tf": `terraform {
  required_version = ">= 1.9"

  required_providers {
    nova = {
      source  = "hexaserve/nova"
      version = "~> 3.1"
    }
    rempart = {
      source  = "hexaserve/rempart"
      version = "~> 1.4"
    }
  }
}

provider "nova" {}

provider "rempart" {
  site = "north"
}
`, "main.tf": `# Standby machines. oa
locals {
  room = {
    a = "basement"
    b = "upstairs"
  }
}

variable "relay_room" {
  description = "Room of the emergency board relay"
  type        = string
  default     = "a"
}

resource "nova_vm" "relay" {
  name    = "board-relay-${local.room[var.relay_room]}"
  cluster = local.room[var.relay_room]
}

resource "nova_vm" "directory" {
  for_each = { primary = "b", standby = "a" }

  name    = "directory-${each.key}"
  cluster = local.room[each.value]
}

resource "nova_vm" "print" {
  count = 2

  name    = "print-${count.index + 1}"
  cluster = local.room["b"]
}

resource "nova_vm" "timeclock" {
  name    = "timeclock"
  cluster = local.room["b"]
}

resource "nova_vm" "probe" {
  name    = "boiler-probe"
  cluster = local.room["a"]
  notes   = "Owned by building services"
}
`})
		if err := c.applique("standby"); err != nil {
			return err
		}
		c.fois("suivi-relay")
		return nil
	},
	Veille: func(c *Ctx) {
		ok := false
		c.monde(func(m *Monde) { ok = vmDe(m, "board-relay") })
		if !ok && c.fois("c8-relay-coupe") {
			c.j.emet(appel("relay-coupe", "Edwige Tessier", "The board is black. I have six ambulances coming in and not one name on the screen.", "> The relay is changing rooms.", "We are writing with a marker on the window of the entrance. It works, but hurry, the window is not big."))
		}
	},
	Etapes: []Etape{
		{
			Titre: "Who is down there?", Heure: "17:05", Dossier: "standby", Objectifs: []string{"7b", "2d"},
			Consigne: "List the machines of this folder that are in the basement, according to the Terraform state. Write their resource addresses in basement.txt, one per line, like nova_vm.timeclock or nova_vm.x[\"key\"]. The code speaks in \"a\" and \"b\": go and read the state.",
			Debut: []Evt{
				tchat("sensor-3", "water-sensor", "Level: 3 cm. Threshold: 3 cm. ALERT."),
				appel("solene-eau", "Solène Drouard", "There is water in the basement room. Three centimetres, and it is not stopping.", "> What is running down there?", "That is exactly my question. Octave wrote it down somewhere, in his own language. Make me the list, with the Terraform addresses, so that nobody gets the wrong machine.", "And I am telling you before someone else does: his memo about the basement, I found it. It was in my drafts after all."),
			},
			Buts: []But{
				{"liste", "basement.txt lists exactly the machines in the basement", func(c *Ctx) (bool, string) {
					t := c.texte("standby/basement.txt")
					if strings.TrimSpace(t) == "" {
						return false, "No basement.txt in the standby folder yet."
					}
					vus := map[string]bool{}
					for _, l := range strings.Split(t, "\n") {
						l = strings.TrimSpace(l)
						if l != "" && !strings.HasPrefix(l, "#") {
							vus[strings.ReplaceAll(l, "'", "\"")] = true
						}
					}
					manque, trop := 0, 0
					n := 0
					for _, e := range c.etats("standby") {
						for _, r := range e.Resources {
							if r.Type != "nova_vm" {
								continue
							}
							for _, i := range r.Instances {
								a := adresse(r, i)
								if i.Attrs["cluster"] == "basement" {
									n++
									if !vus[a] {
										manque++
									}
								}
								if vus[a] && i.Attrs["cluster"] != "basement" {
									trop++
								}
								delete(vus, a)
							}
						}
					}
					if trop > 0 {
						return false, fmt.Sprintf("%d machine(s) on the list are upstairs.", trop)
					}
					if len(vus) > 0 {
						for k := range vus {
							return false, "\"" + k + "\" is not an address the state knows."
						}
					}
					if manque > 0 {
						return false, fmt.Sprintf("%d machine(s) missing out of %d.", manque, n)
					}
					return true, ""
				}},
			},
			Indices: []string{
				"One command lists all the addresses in the state, another shows every attribute of a single one. The attribute that matters is cluster.",
				"terraform state list, then terraform state show 'nova_vm.directory[\"standby\"]': the single quotes protect the double quotes from the shell. terraform show prints everything at once.",
				"terraform show | grep -E '^# |cluster' puts the addresses and the rooms side by side.",
				"basement.txt:\n\nnova_vm.directory[\"standby\"]\nnova_vm.relay\nnova_vm.probe",
			},
			Docs: []string{"guide:etat"},
		},
		{
			Titre: "The silent refusal", Heure: "17:18", Dossier: "standby", Objectifs: []string{"7c", "2b"},
			Consigne: "Before you move the machines, add a rule called live-move on the North firewall (source 10.20.0.0/24, destination 10.20.0.0/24, port 9000). The appliance refuses it without saying why. Make the provider talk: record detailed logs in a file, find the reason and solve the problem.",
			Avant: func(c *Ctx) {
				c.monde(func(m *Monde) {
					m.Sessions = []Objet{{"id": "s-314", "site": "south", "user": "ivasseur", "depuis": "16:58", "verrou": "no"}, {"id": "s-881", "site": "north", "user": "oanselme", "depuis": "Friday, 18:02", "verrou": "yes"}, {"id": "s-902", "site": "north", "user": "monitoring", "depuis": "08:00", "verrou": "no"}}
				})
			},
			Debut: []Evt{
				tchat("idriss-regle", "Idriss Vasseur", "To move the machines live, we need a live-move rule on North: 10.20.0.0/24 to 10.20.0.0/24, port 9000. I tried by hand, the appliance tells me \"no\". Just \"no\"."),
			},
			Buts: []But{
				{"log", "Detailed logs are recorded in a file", func(c *Ctx) (bool, string) {
					var ou string
					if c.commandes("standby", func(a []string, k Commande) bool {
						niv := strings.ToUpper(k.Env["TF_LOG"] + k.Env["TF_LOG_PROVIDER"])
						if strings.Contains(niv, "DEBUG") || strings.Contains(niv, "TRACE") || strings.Contains(niv, "JSON") {
							ou = k.Env["TF_LOG_PATH"]
							if ou == "" {
								ou = "?"
							}
							return true
						}
						return false
					}); ou == "" {
						return false, "No terraform command has run with logs at DEBUG or TRACE level yet."
					}
					trouve := false
					filepath.Walk(c.dir("standby"), func(p string, i os.FileInfo, err error) error {
						if err == nil && !i.IsDir() && !strings.Contains(p, ".terraform") {
							b, _ := os.ReadFile(p)
							trouve = trouve || strings.Contains(string(b), "CONFIG_LOCKED")
						}
						return nil
					})
					if !trouve {
						return false, "No file in the standby folder contains the detailed answer of the firewall yet."
					}
					return true, ""
				}},
				{"regle", "The live-move rule is on the North appliance", func(c *Ctx) (bool, string) {
					o := c.objet("rempart_policy", "live-move")
					if o == nil || o.n("port") != 9000 {
						return false, "The North appliance does not have the live-move rule on port 9000 yet."
					}
					return true, ""
				}},
			},
			Indices: []string{
				"The error says it: the provider has nothing more at this log level. Terraform has an environment variable that sets that level.",
				"TF_LOG chooses the level, TF_LOG_PATH the file. You need both: without TF_LOG, nothing is written. Then look for http_body or reason in the file.",
				"The body of the response mentions an admin session that locks the configuration. You can close it in the Rempart console, Sessions tab.",
				"In firewall.tf:\n\nresource \"rempart_policy\" \"failover\" {\n  name        = \"live-move\"\n  source      = [\"10.20.0.0/24\"]\n  destination = \"10.20.0.0/24\"\n  port        = 9000\n}\n\nTF_LOG=DEBUG TF_LOG_PATH=debug.log terraform apply\ngrep reason debug.log\n\nRempart console, Sessions: close s-881 (oanselme). Then terraform apply.",
			},
			Docs: []string{"guide:logs", "rempart"},
			Fin:  []Evt{tchat("idriss-session", "Idriss Vasseur", "One of Octave's sessions, open since six on Friday evening. He locked the door on his way out. I can't tell whether it is an oversight or a message.")},
		},
		{
			Titre: "Moving up without letting go", Heure: "17:34", Dossier: "standby", Objectifs: []string{"4f", "3d", "3e"},
			Consigne: "Move the board relay and the standby directory from the basement to upstairs. The emergency board depends on the relay: the new one must be running before the old one stops. The directory can be interrupted for a moment.",
			Debut: []Evt{
				appel("edwige-relay", "Edwige Tessier", "They tell me you are about to move the machine behind the board. The one that shows the incoming ambulances.", "> Yes, it is in the basement.", "I have a coach accident on the ring road. I am not asking how you do it. I am asking that the screen does not go dark."),
			},
			Buts: []But{
				{"relay", "A relay is running upstairs, none left in the basement", func(c *Ctx) (bool, string) {
					et, ca := false, false
					for _, o := range c.objets("nova_vm") {
						if strings.HasPrefix(o.s("name"), "board-relay") {
							et = et || o.s("cluster") == "upstairs"
							ca = ca || o.s("cluster") == "basement"
						}
					}
					if !et {
						return false, "No board-relay upstairs."
					}
					return !ca, "The old relay is still in the basement."
				}},
				{"cbd", "The code says to create the replacement first", func(c *Ctx) (bool, string) {
					for _, b := range c.blocs("standby", "resource", "nova_vm") {
						for _, l := range sousBlocs(b.Body, "lifecycle") {
							if vraiLitteral(l, "create_before_destroy") {
								return true, ""
							}
						}
					}
					return false, "By default, Terraform destroys, then creates. Nothing in the code changes that order yet."
				}},
				{"directory", "directory-standby is upstairs", func(c *Ctx) (bool, string) {
					o := c.objet("nova_vm", "directory-standby")
					if o == nil {
						return false, "directory-standby no longer exists."
					}
					return o.s("cluster") == "upstairs", "directory-standby is still in the basement."
				}},
				butPlanVide("standby", "The plan is empty"),
			},
			Indices: []string{
				"Change the room and read the plan without applying it: -/+ means destroy then create. For the relay, you want the opposite, written +/-.",
				"The order is set in the lifecycle block of the resource. For the directory, the usual order is fine: two machines cannot have the same name, whereas the relay's name changes with the room.",
				"lifecycle { create_before_destroy = true } in nova_vm.relay, relay_room set to \"b\", and standby = \"b\" in the for_each of the directory.",
				"In main.tf:\n\nvariable \"relay_room\": default = \"b\"\n\nresource \"nova_vm\" \"relay\" {\n  name    = \"board-relay-${local.room[var.relay_room]}\"\n  cluster = local.room[var.relay_room]\n\n  lifecycle {\n    create_before_destroy = true\n  }\n}\n\nAnd for the directory:\n\n  for_each = { primary = \"b\", standby = \"b\" }\n\nterraform plan   (check for +/- on the relay)\nterraform apply",
			},
			Docs: []string{"guide:dependances", "nova"},
		},
		{
			Titre: "Giving back what is not yours", Heure: "17:49", Dossier: "standby", Objectifs: []string{"6d", "7b"},
			Consigne: "The boiler probe belongs to building services, who are taking it back into their own tools. Terraform must stop managing it without switching it off.",
			Debut: []Evt{
				tchat("solene-probe", "Solène Drouard", "Building services are taking back the boiler probe. From now on they manage it themselves. Take it out of our code, but whatever you do, do not switch it off: it is watching the pumps."),
			},
			Buts: []But{
				{"etat", "The state no longer knows boiler-probe", func(c *Ctx) (bool, string) {
					if _, i := c.gere("standby", "nova_vm", "name", "boiler-probe"); i != nil {
						return false, "boiler-probe is still in the state."
					}
					return true, ""
				}},
				{"vit", "The probe is still running", func(c *Ctx) (bool, string) {
					if c.objet("nova_vm", "boiler-probe") == nil {
						c.cree("nova_vm", "", "building services", Objet{"name": "boiler-probe", "cluster": "basement", "notes": "Owned by building services"})
						c.j.emet(tchat("probe-morte", "Solène Drouard", "The probe went off and the pumps with it, for three minutes. Building services restarted it themselves. They were polite about it, which is a bad sign."))
					}
					return true, ""
				}},
				butPlanVide("standby", "The plan is empty"),
			},
			Indices: []string{
				"If you only delete the resource block, Terraform understands \"destroy it\". There is a block to say something else.",
				"The removed block takes the place of the resource block, with destroy = false in its lifecycle. The command equivalent is terraform state rm, followed by removing the block.",
				"The plan must say that the resource will no longer be managed by Terraform, but will not be destroyed.",
				"In main.tf, delete the resource \"nova_vm\" \"probe\" block and write:\n\nremoved {\n  from = nova_vm.probe\n\n  lifecycle {\n    destroy = false\n  }\n}\n\nterraform apply",
			},
			Docs: []string{"guide:deplacer"},
			Fin: []Evt{
				appel("octave", "Unknown number", "Good evening. This is Octave. Octave Anselme. I saw the weather forecast.", "> The relay is upstairs. The directory too.", "Already? I had asked for six months. They told me the basement had been dry since 1994.", "I left the rule for the ambulances, I hope someone saw it. I never found a way to explain it in a ticket, so I left it open.", "Good luck. And about the chair: it's the left screw."),
			},
		},
	},
}

// ------------------------------------------------------------------ 9

var ch9 = Chapitre{
	Titre: "Lights Out", Heure: "18:40", Duree: 15, Meteo: 4,
	Resume: "The basement is flooded, the machines are upstairs. What is left is a demo room to switch off, and one thing you must not destroy.",
	Seme: func(c *Ctx) error {
		c.vide("-demo", "stdutyreg", "rg-registers")
		c.efface("demo")
		c.monde(func(m *Monde) { m.Hotes["nova-03 (basement)"] = "flooded, out of service" })
		// Ce qui était resté en bas est perdu.
		c.monde(func(m *Monde) {
			n := 0
			for i, o := range m.table("nova_vm") {
				if o.s("cluster") == "basement" {
					if strings.HasPrefix(o.s("name"), "screen-") {
						n++
					}
					m.trace("nova", "nova-03", "sudden stop", o.s("name"))
					delete(m.table("nova_vm"), i)
				}
			}
			c.j.p.Histoire.Memoire["screens-perdus"] = fmt.Sprint(n)
		})
		c.cree("azurerm_resource_group", "", "core team", Objet{"name": "rg-registers", "location": "francecentral"})
		c.pose("demo", map[string]string{"versions.tf": azVersions, "main.tf": `# Demo room. Everything here is disposable, except the registers.
resource "azurerm_resource_group" "demo" {
  name     = "rg-demo-room"
  location = "francecentral"
}

resource "azurerm_service_plan" "demo" {
  name                = "plan-demo-room"
  resource_group_name = azurerm_resource_group.demo.name
  location            = azurerm_resource_group.demo.location
  os_type             = "Linux"
  sku_name            = "B1"
}

resource "azurerm_linux_web_app" "demo" {
  for_each = toset(["reception", "planning"])

  name                = "app-${each.key}-demo"
  resource_group_name = azurerm_resource_group.demo.name
  location            = azurerm_resource_group.demo.location
  service_plan_id     = azurerm_service_plan.demo.id

  site_config {}
}

# Duty registers. Legal obligation, twenty years. oa
resource "azurerm_storage_account" "registers" {
  name                     = "stdutyregisters"
  resource_group_name      = "rg-registers"
  location                 = "francecentral"
  account_tier             = "Standard"
  account_replication_type = "GRS"

  lifecycle {
    prevent_destroy = true
  }
}
`})
		if err := c.applique("demo"); err != nil {
			return err
		}
		c.memo("registers", fmt.Sprint(c.naissance("azurerm_storage_account", "stdutyregisters")))
		return nil
	},
	Veille: func(c *Ctx) {
		if n := c.rappel("screens-perdus"); n != "" && n != "0" && c.fois("c9-screens") {
			c.j.emet(tchat("screens-perdus", "Edwige Tessier", "Two screens out of four went dark when the basement gave up. The ones upstairs are holding. They tell me that is thanks to the split. I take back what I thought of the split."))
		}
		if c.objet("azurerm_storage_account", "stdutyregisters") == nil && c.fois("c9-registers") {
			c.cree("azurerm_storage_account", "", "storage team (restore)", Objet{"name": "stdutyregisters", "resource_group_name": "rg-registers", "location": "francecentral", "account_tier": "Standard", "account_replication_type": "GRS"})
			c.j.emet(appel("registers-perdus", "Solène Drouard", "The duty registers are gone. Twenty years of legal obligation.", "> I removed the protection so that destroy would go through.", "The storage team restored them. There is a recycle bin, and the recycle bin has a very patient person.", "When Octave wrote \"do not destroy\", he was not talking to the machine. He was talking to us."))
		}
	},
	Etapes: []Etape{
		{
			Titre: "Everything except the registers", Heure: "18:40", Dossier: "demo", Objectifs: []string{"3f", "4f", "6d", "3d"},
			Consigne: "Destroy the demo room with Terraform: its group, its plan and its two applications. The stdutyregisters account contains the duty registers and must survive. At the end, the state of the demo folder is empty.",
			Debut: []Evt{
				mail("solene-fin", "Solène Drouard", "One last thing and you go home", `
The basement is lost. One metre ten of water, the host down there will not start again. Upstairs, everything is running.

To make room for the machines we moved up, switch off the demo room (the "demo" folder). Everything can go, except one storage account: the duty registers. Octave put them there because he had nowhere else that day.

Look carefully at what will be destroyed before you say yes.

After that, you turn off the screen and you go home. Leave the corridor light on.

Solène`),
			},
			Buts: []But{
				{"demo", "Nothing left of the demo room", func(c *Ctx) (bool, string) {
					var r []string
					for _, t := range []string{"azurerm_resource_group", "azurerm_service_plan", "azurerm_linux_web_app"} {
						for _, o := range c.objets(t) {
							if strings.HasSuffix(o.s("name"), "-demo") {
								r = append(r, o.s("name"))
							}
						}
					}
					sort.Strings(r)
					return len(r) == 0, "Still in place: " + strings.Join(r, ", ") + "."
				}},
				{"registers", "The duty registers are still there", func(c *Ctx) (bool, string) {
					return c.objet("azurerm_storage_account", "stdutyregisters") != nil, "stdutyregisters is gone."
				}},
				{"vide", "The state of the demo folder is empty", func(c *Ctx) (bool, string) {
					for _, e := range c.etats("demo") {
						for _, r := range e.Resources {
							if r.Mode == "managed" && len(r.Instances) > 0 {
								return false, "The state still knows " + adresse(r, r.Instances[0]) + "."
							}
						}
					}
					return true, ""
				}},
			},
			Indices: []string{
				"terraform plan -destroy shows what would go. The error you get is a protection someone put there on purpose.",
				"Removing prevent_destroy would let the registers go. Instead, Terraform has to stop managing them before the destruction.",
				"A removed block with destroy = false in place of the resource block, or terraform state rm. Only then, terraform destroy.",
				"terraform state rm azurerm_storage_account.registers\n\nDelete the resource \"azurerm_storage_account\" \"registers\" block from main.tf, then:\n\nterraform plan -destroy\nterraform destroy",
			},
			Docs: []string{"guide:flows", "guide:deplacer", "guide:dependances"},
			Fin: []Evt{
				visite("theo-fin", "Théo Lambrecht", "Is it over? Is everything standing?", "> Everything that had to be.", "I read the portal folder again earlier. I understood about half of it. This morning I would have said a quarter.", "Will you show me, tomorrow? I mean, from the beginning."),
			},
		},
	},
}
