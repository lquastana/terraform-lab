package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var chapitres = []Chapitre{ch1, ch2, ch3, ch4, ch5, ch6, ch7, ch8, ch9}

// buts réutilisés
func butPlanVide(d, texte string) But {
	return But{"planvide", texte, func(c *Ctx) (bool, string) { return c.planVide(d) }}
}

func versionVerrou(c *Ctx, d, source string) string {
	m := regexp.MustCompile(`(?s)provider "registry\.terraform\.io/` + source + `" \{\s*version\s*=\s*"([^"]+)"`).FindStringSubmatch(c.texte(d + "/.terraform.lock.hcl"))
	if m == nil {
		return ""
	}
	return m[1]
}

// ------------------------------------------------------------------ 1

const portailVersions = `terraform {
  required_version = ">= 1.9"

  required_providers {
    azurerm = {
      source  = "hashicorp/azurerm"
      version = "~> 4.50"
    }
    rempart = {
      source = "hexaserve/rempart"
    }
  }
}

provider "azurerm" {
  features {}
}

provider "rempart" {
  site = "north"
}
`
const portailMain = `# Patient portal. Rebuilt by oa the day the previous one sprang a leak.
resource "azurerm_resource_group" "portal" {
name = "rg-portal-${var.environment}"
    location = var.region
}

resource "azurerm_service_plan" "portal" {
  name = "plan-portal-${var.environment}"
  resource_group_name = azurerm_resource_group.portal.name
  location = azurerm_resource_group.portal.location
  os_type = "Linux"
  sku_name = var.size
}

resource "azurerm_linux_web_app" "portal" {
  name = "app-portal-${var.environment}"
  resource_group_name = azurerm_resource_group.portal.name
  location = azurerm_resource_group.portal.location
  service_plan_id = azurerm_service_plan.portal.id
  https_only = true
  app_settings = {
      ENVIRONMENT = var.environment
      WELCOME = var.welcome_mesage
  }
  site_config {}
}

# Without this rule, the portal exists but nobody can see it from the sites.
resource "rempart_policy" "portal" {
     name = "portal-${var.environment}"
     source = ["10.20.0.0/16"]
     destination = "10.60.1.0/24"
     port = 443
     comment = "Patient portal, ${var.environment}"
}
`
const portailVars = `variable "environment" {
  description = "Short name, used in every resource name"
  type        = string
  default     = "dev"
}

variable "region" {
  type    = string
  default = "francecentral"
}

variable "size" {
  description = "Size of the service plan"
  type        = string
  default     = "B1"
}

variable "welcome_message" {
  type    = string
  default = "Welcome to your patient space"
}
`

var ch1 = Chapitre{
	Titre: "Octave's Chair", Heure: "08:04", Duree: 25, Meteo: 1,
	Resume: "First morning at this desk. The demo portal vanished overnight, and all that is left is a folder of code.",
	Seme: func(c *Ctx) error {
		c.vide("portal")
		c.efface("portal")
		c.pose("portal", map[string]string{
			"versions.tf": portailVersions, "main.tf": portailMain, "variables.tf": portailVars,
			"terraform.tfvars":  "environment = \"staging\"\nsize        = \"B1\"\n",
			"zz-oa.auto.tfvars": "# load tests from the 14th, to be removed. oa\nsize = \"P2v3\"\n",
			"outputs.tf":        "output \"address\" {\n  value = \"https://${azurerm_linux_web_app.portal.default_hostname}\"\n}\n",
			"README.txt":        "Patient portal, staging environment.\n\nEverything is in the code. If someone tells you it takes two days to rebuild,\nthey are still thinking with the mouse.\n\noa\n",
		})
		return nil
	},
	Veille: func(c *Ctx) {
		p := c.objet("azurerm_linux_web_app", "app-portal-staging")
		if p != nil && c.fois("suivi-portal") {
			return
		}
		if p == nil && c.a("suivi-portal") && c.fois("c1-portal-coupe") {
			c.j.emet(appel("coupe", "Solène Drouard", "So, the portal just went down. In the middle of the demo.", "I told them it was planned, to show them the error page.", "> The plan replaced it instead of adding a second one.", "Then bring it back, and read the plan properly before you say yes. It always warns you."))
		}
	},
	Etapes: []Etape{
		{
			Titre: "Get the folder working again", Heure: "08:04", Dossier: "portal", Objectifs: []string{"1a", "2a", "2b", "3a", "3b", "3c", "3g"},
			Consigne: "The portal folder has everything needed to rebuild the staging portal, but it does not pass validation. Initialize it, fix what is blocking, and format the code. The firewall appliance at the North site only works with version 1 of its provider.",
			Debut: []Evt{
				mail("bienvenue", "Solène Drouard", "Your desk, and something urgent (sorry)", `
Hello,

Welcome to Ormélis Health Group. You are taking over the desk of Octave Anselme, who left on Friday. The chair creaks. Nobody ever found out why.

I wanted to give you a quiet morning. Too bad: an automatic cleanup deleted the staging environment of the patient portal last night, and I am showing it to the head of nursing at nine. Octave's code is in the "portal" folder. He used to say that was enough to rebuild everything.

Start by getting the folder working again. Your current task is always on the right of the screen, with what is still missing.

Solène`),
				mail("idriss-fw", "Idriss Vasseur", "About the firewall, one detail", `
Hi there,

Before you touch the Rempart at the North site: the appliance runs firmware 9.1. It only understands version 1.x of the Terraform provider. 2.0 came out last week, and it will not work here until the appliance is upgraded, so not any time soon.

I do everything with the mouse myself, don't worry.

Idriss, network team`),
				tchat("theo-1", "Théo Lambrecht", "Hi! Théo, the apprentice. I'm behind the plant. If you need commands: the browser on your workstation has the provider docs and a Terraform guide."),
			},
			Buts: []But{
				{"init", "The folder is initialized", func(c *Ctx) (bool, string) {
					if !c.pret("portal") {
						return false, "Run terraform init in ~/infra/portal."
					}
					return true, ""
				}},
				{"version", "The rempart provider is held at version 1.x", func(c *Ctx) (bool, string) {
					v := versionVerrou(c, "portal", "hexaserve/rempart")
					if v == "" {
						return false, "No version of rempart is recorded in .terraform.lock.hcl yet."
					}
					if !strings.HasPrefix(v, "1.") {
						return false, "The lock file has rempart " + v + "."
					}
					for _, t := range c.blocs("portal", "terraform") {
						for _, r := range sousBlocs(t.Body, "required_providers") {
							if a := r.Body.Attributes["rempart"]; a != nil {
								x, d := a.Expr.Value(nil)
								if !d.HasErrors() && x.Type().IsObjectType() && x.Type().HasAttribute("version") {
									return true, ""
								}
							}
						}
					}
					return false, "Nothing in the code stops a future upgrade from moving to 2.x."
				}},
				{"valide", "terraform validate reports no errors", func(c *Ctx) (bool, string) { return c.valide("portal") }},
				{"forme", "The code follows the standard format", func(c *Ctx) (bool, string) {
					if s, n := c.essai("portal", "fmt", "-check", "-recursive"); n != 0 {
						return false, "Not formatted yet: " + strings.Join(strings.Fields(s), ", ")
					}
					return true, ""
				}},
			},
			Indices: []string{
				"The usual order: init, then validate, then fix what it reports. Read the messages to the end, they give you the file and the line.",
				"With no constraint, init takes the latest published version. A constraint goes in required_providers. Once you have added it, the lock file keeps the old choice until you ask init to choose again.",
				"Two fixes: a version line under source for rempart (~> lets only the last number you wrote move), and a misspelled variable name in main.tf. Then init -upgrade, validate, fmt.",
				"In versions.tf:\n\n    rempart = {\n      source  = \"hexaserve/rempart\"\n      version = \"~> 1.4\"\n    }\n\nIn main.tf, replace var.welcome_mesage with var.welcome_message.\n\nThen:\n\nterraform init -upgrade\nterraform validate\nterraform fmt",
			},
			Docs: []string{"guide:versions", "guide:flows", "rempart"},
		},
		{
			Titre: "A plan, then exactly that plan", Heure: "08:31", Dossier: "portal", Objectifs: []string{"3d", "3e", "4b", "4c", "2d"},
			Consigne: "Save a plan to a file, read it, then apply that exact file. Solène only has the budget for a B1 size: check what the plan really says before you apply.",
			Debut: []Evt{
				appel("solene-budget", "Solène Drouard", "It's Solène. Have you got to the plan yet?", "> Almost there.", "Two things. Save your plan. I want what we apply to be what we read, not a surprise worked out in between.", "And stay on size B1. Last month Octave ran some tests on a big machine and accounting sent me flowers. Dead ones."),
			},
			Buts: []But{
				{"planfichier", "A plan was saved with -out", func(c *Ctx) (bool, string) {
					if c.commandes("portal", func(a []string, k Commande) bool { return a[0] == "plan" && k.Code == 0 && aOption(a, "-out") }) {
						return true, ""
					}
					return false, "No plan has been saved to a file yet."
				}},
				{"appliquefichier", "That plan file was applied", func(c *Ctx) (bool, string) {
					if c.commandes("portal", func(a []string, k Commande) bool {
						if a[0] != "apply" || k.Code != 0 {
							return false
						}
						for _, x := range a[1:] {
							if !strings.HasPrefix(x, "-") {
								return true
							}
						}
						return false
					}) {
						return true, ""
					}
					return false, "terraform apply accepts the name of a plan file; this has not been done yet."
				}},
				{"portal", "The staging portal exists, in size B1", func(c *Ctx) (bool, string) {
					a := c.objet("azurerm_linux_web_app", "app-portal-staging")
					if a == nil {
						return false, "app-portal-staging does not exist in Azure yet."
					}
					for _, p := range c.objets("azurerm_service_plan") {
						if p.s("id") == a.s("service_plan_id") {
							if p.s("sku_name") != "B1" {
								return false, "The service plan is " + p.s("sku_name") + ", not B1."
							}
							return true, ""
						}
					}
					return false, "The service plan cannot be found."
				}},
				{"regle", "The firewall rule for the portal is in place", func(c *Ctx) (bool, string) {
					if c.objet("rempart_policy", "portal-staging") == nil {
						return false, "There is no portal-staging rule on the North appliance."
					}
					return true, ""
				}},
			},
			Indices: []string{
				"In the plan output, find the sku_name line. Is that really what terraform.tfvars says?",
				"A variable can get its value from several places, and they do not all carry the same weight. Look at every .tfvars file in the folder.",
				"An *.auto.tfvars file is read after terraform.tfvars, so it wins. Octave's file says itself that it should be removed. You can also override it with -var.",
				"rm zz-oa.auto.tfvars\nterraform plan -out=portal.tfplan\nterraform apply portal.tfplan",
			},
			Docs: []string{"guide:variables", "guide:flows"},
			Fin:  []Evt{tchat("theo-2", "Théo Lambrecht", "Four resources in under a minute. Idriss just put his coffee down.")},
		},
		{
			Titre: "The same one, next to it", Heure: "08:52", Dossier: "portal", Objectifs: []string{"1b", "2d", "4c", "6a"},
			Consigne: "The training team wants its own copy of the portal, named training, without touching the staging one. Same code, separate state. Both portals must exist at the same time.",
			Debut: []Evt{
				appel("solene-copie", "Solène Drouard", "Management loves it. They want the same one to train the medical secretaries.", "Idriss says he would need until Thursday.", "> With the same code, I need a few minutes.", "I said the same thing, with less confidence. But be careful: staging has to stay up, they are using it."),
				tchat("idriss-2", "Idriss Vasseur", "Thursday was optimistic. I said Thursday to make a good impression."),
			},
			Buts: []But{
				{"training", "The training portal exists", func(c *Ctx) (bool, string) {
					if c.objet("azurerm_linux_web_app", "app-portal-training") == nil {
						return false, "app-portal-training does not exist yet."
					}
					return true, ""
				}},
				{"staging", "The staging one is still there", func(c *Ctx) (bool, string) {
					if c.objet("azurerm_linux_web_app", "app-portal-staging") == nil {
						return false, "app-portal-staging is gone. You need to bring it back next to the other one."
					}
					return true, ""
				}},
				{"etats", "Each one has its own Terraform state", func(c *Ctx) (bool, string) {
					noms := map[string]int{}
					dossiers, _ := os.ReadDir(c.j.infra())
					for _, d := range dossiers {
						if !d.IsDir() {
							continue
						}
						for i, e := range c.etats(d.Name()) {
							for _, r := range e.Resources {
								if r.Type == "azurerm_linux_web_app" && r.Mode == "managed" {
									for _, x := range r.Instances {
										noms[fmt.Sprint(x.Attrs["name"])] = i*1000 + len(d.Name()) + 1
									}
								}
							}
						}
					}
					if noms["app-portal-training"] == 0 || noms["app-portal-staging"] == 0 {
						return false, "One of the two portals is missing from the Terraform states."
					}
					if noms["app-portal-training"] == noms["app-portal-staging"] {
						return false, "Both portals are in the same state."
					}
					return true, ""
				}},
			},
			Indices: []string{
				"If you only change environment, the plan announces a replacement: Terraform thinks you are renaming what already exists. It needs a separate memory.",
				"terraform workspace creates a second, empty state for the same code. The first one is called default.",
				"terraform workspace new training puts you inside it. Then give the environment variable another value: -var on the command line, or TF_VAR_environment=training right before the command. If a .tfvars file also sets that variable, -var wins and TF_VAR_ loses.",
				"terraform workspace new training\nterraform apply -var environment=training\n\nIf staging went down along the way:\n\nterraform workspace select default\nterraform apply",
			},
			Docs: []string{"guide:variables", "guide:etat"},
			Fin: []Evt{
				visite("theo-visite", "Théo Lambrecht", "Can I ask you something? Octave wrote everything like this. He said a server built by hand is a story nobody will ever be able to read again.", "He said something else too. That the basement would win in the end.", "> The basement?", "The server room downstairs. Anyway. There's a meeting, I have to run."),
			},
		},
	},
}

// ------------------------------------------------------------------ 2

const urgBornes = `variable "kiosks" {
  description = "Kiosks where patients check in"
  type        = list(string)
  default     = ["reception", "pediatrics", "adults"]
}

resource "nova_vm" "kiosk" {
  count = length(var.kiosks)

  name      = "kiosk-${var.kiosks[count.index]}"
  cluster   = "upstairs"
  vcpus     = 2
  memory_gb = 4
  network   = "vlan-30"
}
`
const urgVersions = `terraform {
  required_version = ">= 1.9"

  required_providers {
    azurerm = {
      source  = "hashicorp/azurerm"
      version = "~> 4.50"
    }
    nova = {
      source  = "hexaserve/nova"
      version = "~> 3.1"
    }
  }
}

provider "azurerm" {
  features {}
}

provider "nova" {}
`

var ecransVoulus = map[string]string{"screen-room-1": "upstairs", "screen-room-2": "basement", "screen-bay": "upstairs", "screen-corridor": "basement"}

var ch2 = Chapitre{
	Titre: "The Kiosks", Heure: "09:20", Duree: 45, Meteo: 1,
	Resume: "The emergency department is closing one kiosk and asking for a tracking board. The patients are not waiting for the plan to finish.",
	Seme: func(c *Ctx) error {
		c.vide("emergency", "kiosk-", "screen-", "nsg-board")
		c.efface("emergency")
		c.cree("azurerm_resource_group", "", "core team", Objet{"name": "rg-emergency-prod", "location": "francecentral", "tags": map[string]any{"service": "emergency"}})
		c.cree("azurerm_virtual_network", "", "core team", Objet{"name": "vnet-emergency", "resource_group_name": "rg-emergency-prod", "location": "francecentral", "address_space": []any{"10.50.0.0/16"}})
		c.cree("azurerm_subnet", "", "core team", Objet{"name": "snet-board", "resource_group_name": "rg-emergency-prod", "virtual_network_name": "vnet-emergency", "address_prefixes": []any{"10.50.1.0/24"}})
		c.pose("emergency", map[string]string{"versions.tf": urgVersions, "kiosks.tf": urgBornes})
		if err := c.applique("emergency"); err != nil {
			return err
		}
		var ids []string
		for _, n := range []string{"kiosk-pediatrics", "kiosk-adults"} {
			ids = append(ids, c.objet("nova_vm", n).s("id"))
		}
		c.memo("kiosks", strings.Join(ids, ","))
		c.fois("suivi-kiosks")
		return nil
	},
	Veille: func(c *Ctx) {
		ids := strings.Split(c.rappel("kiosks"), ",")
		p, a := c.objet("nova_vm", "kiosk-pediatrics"), c.objet("nova_vm", "kiosk-adults")
		if len(ids) == 2 && (p == nil || a == nil || p.s("id") != ids[0] || a.s("id") != ids[1]) && c.fois("c2-kiosks-recreees") {
			c.j.emet(appel("kiosks-tombees", "Edwige Tessier", "Edwige, emergency department. Both kiosks just switched off together. I had eleven people in line.", "> I only meant to remove the one at reception.", "That one is gone too, if it helps. We are writing names on a notepad for now.", "Tell me when I can put the notepad away."))
		}
	},
	Etapes: []Etape{
		{
			Titre: "One kiosk fewer", Heure: "09:20", Dossier: "emergency", Objectifs: []string{"4d", "4e", "6d", "7b", "3d"},
			Consigne: "The reception kiosk has to go. The ones in pediatrics and adult care are in use: they must not be destroyed or recreated. Right now the code tells them apart by position; make it tell them apart by name.",
			Debut: []Evt{
				appel("edwige-1", "Edwige Tessier", "Edwige Tessier, head nurse in the emergency department. I hear you are replacing Octave.", "> For about an hour now.", "Welcome, then. Reception is being renovated, it is raining inside the ceiling. The kiosk there has to go.", "But only that one. In pediatrics and adult care, people are checking in on them right now. If they restart, those people lose their place in line."),
				tchat("theo-3", "Théo Lambrecht", "Last time I removed the first name from the list, the plan wanted to replace two and destroy one. I closed the terminal and went to lunch."),
			},
			Buts: []But{
				{"reception", "The reception kiosk no longer exists", func(c *Ctx) (bool, string) {
					if c.objet("nova_vm", "kiosk-reception") != nil {
						return false, "kiosk-reception is still running."
					}
					return true, ""
				}},
				{"autres", "Pediatrics and adults are running, identified by a key", func(c *Ctx) (bool, string) {
					for _, n := range []string{"kiosk-pediatrics", "kiosk-adults"} {
						if c.objet("nova_vm", n) == nil {
							return false, n + " is not running."
						}
						_, i := c.gere("emergency", "nova_vm", "name", n)
						if i == nil {
							return false, n + " is no longer in the Terraform state."
						}
						if _, ok := i.Cle.(string); !ok {
							return false, fmt.Sprintf("In the state, %s is still identified by a position (%v).", n, i.Cle)
						}
					}
					return true, ""
				}},
				butPlanVide("emergency", "A new plan reports nothing left to do"),
			},
			Indices: []string{
				"Try removing reception from the list and read the plan, without applying it. With count, the names shift by one position.",
				"for_each identifies each instance by a key. It wants a set or a map; toset() converts your list. In the resource, each.key replaces var.kiosks[count.index].",
				"After that change, the plan wants to destroy and recreate everything: to Terraform, kiosk[1] and kiosk[\"pediatrics\"] are two different addresses. A moved block (or terraform state mv) tells it they are the same object.",
				"In kiosks.tf, remove \"reception\" from the list, then:\n\nresource \"nova_vm\" \"kiosk\" {\n  for_each = toset(var.kiosks)\n\n  name      = \"kiosk-${each.key}\"\n  cluster   = \"upstairs\"\n  vcpus     = 2\n  memory_gb = 4\n  network   = \"vlan-30\"\n}\n\nmoved {\n  from = nova_vm.kiosk[1]\n  to   = nova_vm.kiosk[\"pediatrics\"]\n}\n\nmoved {\n  from = nova_vm.kiosk[2]\n  to   = nova_vm.kiosk[\"adults\"]\n}\n\nThe plan must say 0 to add and 1 to destroy. Only then: terraform apply",
			},
			Docs: []string{"guide:repeter", "guide:deplacer", "nova"},
		},
		{
			Titre: "Four screens, two rooms", Heure: "09:48", Dossier: "emergency", Objectifs: []string{"4c", "4d", "4e", "4b"},
			Consigne: "Write the four wall screen machines from scratch: screen-room-1, screen-room-2, screen-bay and screen-corridor. Alternate them between the upstairs and basement clusters, in that order, so that a failure only takes out half of them. Also publish an output called screen_addresses that gives the IP of each machine by name.",
			Debut: []Evt{
				mail("edwige-screens", "Edwige Tessier", "The screens, as promised", `
Thank you for the kiosk.

Next: four wall screens, so that we can see who is waiting and for how long. In order: room 1, room 2, bay, corridor.

Solène asks me to say "split between the two server rooms". I am saying it. I do not know what it means.

I will need the addresses of all four for the technician.

Edwige`),
			},
			Buts: []But{
				{"screens", "The four screens are running, alternating upstairs / basement", func(c *Ctx) (bool, string) {
					for _, n := range []string{"screen-room-1", "screen-room-2", "screen-bay", "screen-corridor"} {
						o := c.objet("nova_vm", n)
						if o == nil {
							return false, n + " does not exist yet."
						}
						if o.s("cluster") != ecransVoulus[n] {
							return false, n + " is on " + o.s("cluster") + ", it should be on " + ecransVoulus[n] + "."
						}
					}
					return true, ""
				}},
				{"une", "They come from a single resource block", func(c *Ctx) (bool, string) {
					vu := map[string]bool{}
					for n := range ecransVoulus {
						r, i := c.gere("emergency", "nova_vm", "name", n)
						if i == nil {
							return false, n + " is not in the Terraform state."
						}
						vu[r.Module+r.Name] = true
					}
					if len(vu) > 1 {
						return false, "The screens are described by several blocks. One repeated block is enough."
					}
					return true, ""
				}},
				{"sortie", "The screen_addresses output gives each IP by name", func(c *Ctx) (bool, string) {
					for _, e := range c.etats("emergency") {
						o, ok := e.Outputs["screen_addresses"]
						if !ok {
							continue
						}
						m, ok := o.Value.(map[string]any)
						if !ok {
							return false, "screen_addresses exists, but it is not a name → IP map."
						}
						vues := 0
						for _, x := range c.objets("nova_vm") {
							if ecransVoulus[x.s("name")] == "" {
								continue
							}
							court := strings.TrimPrefix(x.s("name"), "screen-")
							if m[court] == x.s("ip") || m[x.s("name")] == x.s("ip") {
								vues++
							}
						}
						if vues == 4 {
							return true, ""
						}
						return false, fmt.Sprintf("screen_addresses gives %d of the 4 expected addresses.", vues)
					}
					return false, "There is no screen_addresses output in the state yet."
				}},
			},
			Indices: []string{
				"You need a list of names, a list of clusters, one repeated nova_vm block and an output. Look at the nova_vm example in the docs.",
				"The question is how to give each name the cluster at its position, going back to the start of the cluster list when it runs out. One function does exactly that: element. Try it in terraform console.",
				"A for expression builds the map that for_each needs: { for i, n in var.screens : n => element(var.clusters, i) }. The key becomes each.key, the cluster each.value. The output is another for expression, over nova_vm.screen.",
				"In screens.tf:\n\nvariable \"screens\" {\n  type    = list(string)\n  default = [\"room-1\", \"room-2\", \"bay\", \"corridor\"]\n}\n\nvariable \"clusters\" {\n  type    = list(string)\n  default = [\"upstairs\", \"basement\"]\n}\n\nresource \"nova_vm\" \"screen\" {\n  for_each = { for i, n in var.screens : n => element(var.clusters, i) }\n\n  name    = \"screen-${each.key}\"\n  cluster = each.value\n  network = \"vlan-30\"\n}\n\noutput \"screen_addresses\" {\n  value = { for n, vm in nova_vm.screen : n => vm.ip }\n}\n\nThen terraform apply.",
			},
			Docs: []string{"guide:expressions", "guide:repeter", "nova"},
			Fin:  []Evt{tchat("theo-basement", "Théo Lambrecht", "Two screens in the basement… Octave would not have liked that. But fine, that's what the split asks for.")},
		},
		{
			Titre: "The Board", Heure: "10:02", Dossier: "emergency", Objectifs: []string{"4a", "4b", "4d", "4e", "4c"},
			Consigne: "Build the app-emergency-board application in Azure, HTTPS only, and its security group nsg-board. The rg-emergency-prod resource group belongs to the core team: read it, do not create it. The network rules must come from the flows variable that Idriss left in flows.auto.tfvars: if someone adds a flow to that file, a rule is added. Finish with a board_url output.",
			Avant: func(c *Ctx) {
				c.pose("emergency", map[string]string{"flows.auto.tfvars": `# Left here by Idriss. Declaring the variable is up to you.
flows = {
  caregivers = {
    priority = 100
    port     = "443"
    source   = "10.20.0.0/16"
  }
  screens = {
    priority = 110
    port     = "8443"
    source   = "10.30.0.0/24"
  }
  monitoring = {
    priority = 120
    port     = "9100"
    source   = "10.99.0.0/24"
  }
}
`})
			},
			Debut: []Evt{
				mail("idriss-flows", "Idriss Vasseur", "The flows for the board", `
I put the three flows for the board in flows.auto.tfvars, next to your code. Destination port, source network, priority.

I wrote them in your format. I would appreciate it if you told nobody.

There will be more. If I have to call you for every new line, we will still be at it by Easter: make it follow the file.

Idriss

PS: the rg-emergency-prod resource group is managed by the core team, with their own Terraform. If you create it as well, we will have two owners and nobody in charge.`),
			},
			Buts: []But{
				{"data", "rg-emergency-prod is read, not managed", func(c *Ctx) (bool, string) {
					if _, i := c.gere("emergency", "azurerm_resource_group", "name", "rg-emergency-prod"); i != nil {
						return false, "Your state manages rg-emergency-prod. It belongs to another team."
					}
					for _, e := range c.etats("emergency") {
						for _, r := range e.Resources {
							if r.Mode == "data" && r.Type == "azurerm_resource_group" {
								return true, ""
							}
						}
					}
					return false, "No data source reads the resource group yet."
				}},
				{"app", "app-emergency-board is running, HTTPS only", func(c *Ctx) (bool, string) {
					o := c.objet("azurerm_linux_web_app", "app-emergency-board")
					if o == nil {
						return false, "app-emergency-board does not exist yet."
					}
					if o.s("resource_group_name") != "rg-emergency-prod" {
						return false, "The application is not in rg-emergency-prod."
					}
					if v, _ := o["https_only"].(bool); !v {
						return false, "The application still answers over plain HTTP."
					}
					return true, ""
				}},
				{"nsg", "nsg-board carries Idriss's three rules", func(c *Ctx) (bool, string) {
					o := c.objet("azurerm_network_security_group", "nsg-board")
					if o == nil {
						return false, "nsg-board does not exist yet."
					}
					rs, _ := o["security_rule"].([]any)
					for nom, v := range map[string][3]string{"caregivers": {"100", "443", "10.20.0.0/16"}, "screens": {"110", "8443", "10.30.0.0/24"}, "monitoring": {"120", "9100", "10.99.0.0/24"}} {
						ok := false
						for _, r := range rs {
							x := Objet(r.(map[string]any))
							ok = ok || (fmt.Sprint(x.n("priority")) == v[0] && x.s("destination_port_range") == v[1] && x.s("source_address_prefix") == v[2] && x.s("access") == "Allow" && x.s("direction") == "Inbound")
						}
						if !ok {
							return false, "No matching inbound \"Allow\" rule for " + nom + " (priority " + v[0] + ", port " + v[1] + ", source " + v[2] + ")."
						}
					}
					return true, ""
				}},
				{"suit", "One more line in flows gives one more rule", func(c *Ctx) (bool, string) {
					if len(c.blocs("emergency", "variable", "flows")) == 0 {
						return false, "The flows variable is not declared yet."
					}
					_, js, ok := c.planAvec("emergency", `-var=flows={test={priority=200,port="7777",source="10.88.0.0/24"}}`)
					if !ok {
						return false, "With a test flow, the plan fails: " + premiereErreur(js)
					}
					if strings.Contains(js, "7777") && strings.Contains(js, "10.88.0.0/24") {
						return true, ""
					}
					return false, "I tried with another flow: no rule followed."
				}},
				{"url", "The board_url output gives the https address", func(c *Ctx) (bool, string) {
					for _, e := range c.etats("emergency") {
						if o, ok := e.Outputs["board_url"]; ok {
							if strings.HasPrefix(fmt.Sprint(o.Value), "https://app-emergency-board") {
								return true, ""
							}
							return false, "board_url is \"" + fmt.Sprint(o.Value) + "\"."
						}
					}
					return false, "There is no board_url output yet."
				}},
			},
			Indices: []string{
				"Four pieces: a data block for the resource group, the declaration of the flows variable, an NSG, a service plan with its application. The docs in the browser have an example of each.",
				"flows is a map where each value is an object: map(object({ priority = number, port = string, source = string })). Repeated security_rule blocks are written with dynamic.",
				"In a dynamic \"security_rule\" block, the iterator is called security_rule: security_rule.key gives the name, security_rule.value.port the port. The group is read with data.azurerm_resource_group.emergency.name.",
				"In board.tf:\n\ndata \"azurerm_resource_group\" \"emergency\" {\n  name = \"rg-emergency-prod\"\n}\n\nvariable \"flows\" {\n  type = map(object({\n    priority = number\n    port     = string\n    source   = string\n  }))\n}\n\nresource \"azurerm_network_security_group\" \"board\" {\n  name                = \"nsg-board\"\n  resource_group_name = data.azurerm_resource_group.emergency.name\n  location            = data.azurerm_resource_group.emergency.location\n\n  dynamic \"security_rule\" {\n    for_each = var.flows\n    content {\n      name                       = security_rule.key\n      priority                   = security_rule.value.priority\n      direction                  = \"Inbound\"\n      access                     = \"Allow\"\n      protocol                   = \"Tcp\"\n      source_port_range          = \"*\"\n      destination_port_range     = security_rule.value.port\n      source_address_prefix      = security_rule.value.source\n      destination_address_prefix = \"*\"\n    }\n  }\n}\n\nresource \"azurerm_service_plan\" \"board\" {\n  name                = \"plan-board\"\n  resource_group_name = data.azurerm_resource_group.emergency.name\n  location            = data.azurerm_resource_group.emergency.location\n  os_type             = \"Linux\"\n  sku_name            = \"B1\"\n}\n\nresource \"azurerm_linux_web_app\" \"board\" {\n  name                = \"app-emergency-board\"\n  resource_group_name = data.azurerm_resource_group.emergency.name\n  location            = data.azurerm_resource_group.emergency.location\n  service_plan_id     = azurerm_service_plan.board.id\n  https_only          = true\n\n  site_config {}\n}\n\noutput \"board_url\" {\n  value = \"https://${azurerm_linux_web_app.board.default_hostname}\"\n}\n\nThen terraform apply.",
			},
			Docs: []string{"guide:repeter", "guide:expressions", "azurerm"},
		},
		{
			Titre: "Guardrails for Théo", Heure: "10:24", Dossier: "emergency", Objectifs: []string{"4g"},
			Consigne: "Add three protections. A tier variable (prod by default) that only accepts prod or staging. A plan that fails if a flow is open to the whole Internet, meaning source 0.0.0.0/0. And a check block that watches the board and only warns. One of the protections must be a precondition or a postcondition.",
			Debut: []Evt{
				visite("theo-pord", "Théo Lambrecht", "I did something stupid. Well, almost. I wanted to deploy to prod and I typed \"pord\".", "> And Terraform said yes.", "It was about to create a whole pord environment. I hit Ctrl+C and took a staircase I had never seen before.", "Could you teach it to say no?"),
			},
			Buts: []But{
				{"tier", "tier=pord is refused, prod and staging pass", func(c *Ctx) (bool, string) {
					if len(c.blocs("emergency", "variable", "tier")) == 0 {
						return false, "The tier variable does not exist yet."
					}
					if _, s, ok := c.planAvec("emergency", "-var=tier=pord"); ok {
						return false, "A plan with tier=pord still goes through."
					} else if !strings.Contains(s, "Invalid value for variable") {
						return false, "The plan fails, but not because of tier: " + premiereErreur(s)
					}
					for _, v := range []string{"prod", "staging"} {
						if _, s, ok := c.planAvec("emergency", "-var=tier="+v); !ok {
							return false, "tier=" + v + " should pass: " + premiereErreur(s)
						}
					}
					return true, ""
				}},
				{"ouvert", "A flow open to 0.0.0.0/0 makes the plan fail", func(c *Ctx) (bool, string) {
					if _, s, ok := c.planAvec("emergency", `-var=flows={test={priority=200,port="7777",source="0.0.0.0/0"}}`); ok {
						return false, "A plan with a 0.0.0.0/0 source still goes through."
					} else if strings.Contains(s, "Invalid value for variable") || strings.Contains(s, "condition failed") {
						return true, ""
					} else {
						return false, "The plan fails, but for another reason: " + premiereErreur(s)
					}
				}},
				{"cond", "A precondition or a postcondition is in place", func(c *Ctx) (bool, string) {
					for _, t := range []string{"resource", "data"} {
						for _, b := range c.blocs("emergency", t) {
							for _, l := range sousBlocs(b.Body, "lifecycle") {
								if len(sousBlocs(l.Body, "precondition"))+len(sousBlocs(l.Body, "postcondition")) > 0 {
									return c.valide("emergency")
								}
							}
						}
					}
					return false, "No lifecycle block contains a precondition or a postcondition."
				}},
				{"check", "A check block watches the board", func(c *Ctx) (bool, string) {
					for _, b := range c.blocs("emergency", "check") {
						if len(sousBlocs(b.Body, "assert")) > 0 {
							return c.valide("emergency")
						}
					}
					return false, "No check block with an assert yet, at the root of a file."
				}},
				butPlanVide("emergency", "Everything is applied and the plan is empty"),
			},
			Indices: []string{
				"Three different places: a validation lives in a variable block, a precondition or postcondition in the lifecycle of a resource, a check at the root of the file. The guide has an example of each.",
				"For tier: contains([\"prod\", \"staging\"], var.tier). For the flows: alltrue([for f in var.flows : f.source != \"0.0.0.0/0\"]).",
				"The rule on the flows can be a precondition of the NSG: Terraform checks it before touching the resource. The check can make sure the application is https_only.",
				"variable \"tier\" {\n  type    = string\n  default = \"prod\"\n\n  validation {\n    condition     = contains([\"prod\", \"staging\"], var.tier)\n    error_message = \"tier must be prod or staging.\"\n  }\n}\n\nIn the nsg-board resource:\n\n  lifecycle {\n    precondition {\n      condition     = alltrue([for f in var.flows : f.source != \"0.0.0.0/0\"])\n      error_message = \"No flow may be open to the whole Internet.\"\n    }\n  }\n\nAt the root:\n\ncheck \"board_https\" {\n  assert {\n    condition     = azurerm_linux_web_app.board.https_only\n    error_message = \"The board answers over plain HTTP.\"\n  }\n}\n\nThen terraform apply.",
			},
			Docs: []string{"guide:conditions"},
			Fin:  []Evt{appel("edwige-merci", "Edwige Tessier", "The board is on. Everyone stopped to look, even the surgeon.", "> Does it show the right waiting times?", "Mostly it shows that the surgeon is late. We love you.")},
		},
	},
}

// ------------------------------------------------------------------ 3

const passVersions = `terraform {
  required_version = ">= 1.9"

  required_providers {
    rempart = {
      source  = "hexaserve/rempart"
      version = "~> 1.4"
    }
  }
}

provider "rempart" {
  site = "north"
}
`
const passImagerie = `# Scanner images to the archive.
resource "rempart_policy" "imaging" {
  name        = "imaging-dicom"
  source      = ["10.20.8.0/24"]
  destination = "10.60.4.0/24"
  port        = 11112
  comment     = "Scanner A to the imaging archive"
}
`

func poseTmpOa(c *Ctx, par string) {
	c.cree("rempart_policy", "north", par, Objet{"name": "tmp-oa", "source": []any{"10.77.0.0/24"}, "destination": "10.50.1.0/24", "port": 8443.0, "protocol": "tcp", "action": "accept", "_hits": 1204.0})
}

var ch3 = Chapitre{
	Titre: "Idriss's Wall", Heure: "10:40", Duree: 40, Meteo: 2,
	Resume: "The firewall has lived its life without Terraform. One rule on it carries Octave's initials, and nobody knows what it is for.",
	Seme: func(c *Ctx) error {
		c.vide("imaging-dicom", "tmp-oa", "ambulance-relay", "netboot", "strelaylogs", "rg-logs")
		c.efface("gateway")
		c.pose("gateway", map[string]string{"versions.tf": passVersions, "imaging.tf": passImagerie})
		if err := c.applique("gateway"); err != nil {
			return err
		}
		c.monde(func(m *Monde) {
			o := m.parNom("rempart_policy", "imaging-dicom")
			o["source"] = []any{"10.20.8.0/24", "10.20.9.0/24"}
			o["comment"] = "Scanners A and B to the imaging archive"
			o["_hits"] = 311.0
			m.trace("rempart", "ivasseur (console)", "modification", "imaging-dicom")
		})
		poseTmpOa(c, "oanselme")
		c.fois("suivi-imaging")
		c.fois("suivi-ambulances")
		return nil
	},
	Veille: func(c *Ctx) {
		var im, amb bool
		c.monde(func(m *Monde) {
			im, amb = m.flux("north", "10.20.9.0/24", 11112), m.flux("north", "10.77.0.0/24", 8443)
		})
		if !im && c.fois("c3-imaging-coupee") {
			c.j.emet(appel("imaging-coupee", "Idriss Vasseur", "Scanner B is not sending anything. Did last night's change of mine just disappear?", "> The code did not know about it. The apply put the rule back the way it was.", "So your tool is right against me, and the patient is wrong against everyone. Write it in your code this time. The scanner B network is 10.20.9.0/24."))
		}
		if c.objet("rempart_policy", "tmp-oa") == nil && !amb && c.fois("c3-tmpoa-perdue") {
			c.j.emet(appel("ambulances", "Edwige Tessier", "The ambulances have stopped sending their patient records. Three crews just called the switchboard.", "> Since when?", "Two minutes. Their tablets go through your network, don't they?", "Look at what you changed two minutes ago."))
			c.j.apres(9*time.Second, func() {
				if c.objet("rempart_policy", "tmp-oa") == nil {
					poseTmpOa(c, "ivasseur (backup)")
					c.j.mondeChange()
				}
				c.j.emet(tchat("idriss-restaure", "Idriss Vasseur", "I restored tmp-oa from the appliance backup. It has a new number. This time, we give it a name and an owner before we touch it."))
			})
		}
	},
	Etapes: []Etape{
		{
			Titre: "What moved in the night", Heure: "10:40", Dossier: "gateway", Objectifs: []string{"6d", "3d", "2d"},
			Consigne: "Idriss changed the imaging-dicom rule by hand last night, for a good reason. Accept his change: bring it into the state with an operation that touches nothing else, then make the code agree with it.",
			Debut: []Evt{
				appel("idriss-nuit", "Idriss Vasseur", "Before you run your thing on my firewall. I added scanner B last night, at two in the morning, straight in the console.", "> So the code does not know.", "The code was asleep. I was in my slippers with a radiologist on the phone.", "Don't overwrite it, that's all I ask. There is a patient under it at eleven."),
			},
			Buts: []But{
				{"refresh", "The drift is accepted into the state, with nothing changed on the appliance", func(c *Ctx) (bool, string) {
					if c.commandes("gateway", func(a []string, k Commande) bool {
						return (a[0] == "apply" && aOption(a, "-refresh-only") || a[0] == "refresh") && k.Code == 0
					}) {
						return true, ""
					}
					return false, "One mode of plan and apply only updates the state. It has not been applied yet."
				}},
				{"scanner", "Scanner B still gets through", func(c *Ctx) (bool, string) {
					ok := false
					c.monde(func(m *Monde) { ok = m.flux("north", "10.20.9.0/24", 11112) && m.flux("north", "10.20.8.0/24", 11112) })
					if !ok {
						return false, "The North appliance is blocking one of the two scanners (10.20.8.0/24 and 10.20.9.0/24, port 11112)."
					}
					return true, ""
				}},
				butPlanVide("gateway", "The code says the same thing as the appliance"),
			},
			Indices: []string{
				"Start with terraform plan: it shows the gap between the code and the appliance, and which way it would go if you applied.",
				"-refresh-only, with plan and then with apply, makes the state agree with reality without touching the infrastructure. After that, the code still has to be fixed.",
				"The next plan would still like to remove 10.20.9.0/24, because your file does not contain it. Copy the exact values from the console into imaging.tf: the source and the comment.",
				"terraform apply -refresh-only\n\nThen in imaging.tf:\n\n  source  = [\"10.20.8.0/24\", \"10.20.9.0/24\"]\n  comment = \"Scanners A and B to the imaging archive\"\n\nterraform plan must answer No changes.",
			},
			Docs: []string{"guide:etat", "rempart"},
		},
		{
			Titre: "The tmp-oa rule", Heure: "11:02", Dossier: "gateway", Objectifs: []string{"7a", "7b"},
			Consigne: "There is a tmp-oa rule on the North appliance, with no comment and no owner. Look in the firewall console at what goes through it. If it is in use, bring it into Terraform without recreating it, and give it a comment that says what it is for.",
			Debut: []Evt{
				tchat("idriss-tmp", "Idriss Vasseur", "Question. On North I have a rule called \"tmp-oa\". oa as in Octave. No comment. Noémie wants me to delete it, she says a rule without an owner is a door without a lock."),
				tchat("idriss-tmp2", "Idriss Vasseur", "I say that behind a door without a lock, there is sometimes somebody. Can you take a look?"),
			},
			Buts: []But{
				{"importee", "The tmp-oa rule on the appliance is managed by Terraform", func(c *Ctx) (bool, string) {
					o := c.objet("rempart_policy", "tmp-oa")
					for _, x := range c.objets("rempart_policy") {
						if x.s("site") == "north" && x.n("port") == 8443 && x["_hits"] != nil {
							o = x
						}
					}
					if o == nil {
						return false, "There is no tmp-oa rule on the appliance right now."
					}
					if o["_hits"] == nil {
						return false, "This rule was recreated. The original, with its number and its counter, still has to be imported."
					}
					if _, i := c.gere("gateway", "rempart_policy", "id", o.s("id")); i == nil {
						return false, "The state does not know about this one yet: " + o.s("id") + "."
					}
					return true, ""
				}},
				{"nom", "It has a comment that explains it", func(c *Ctx) (bool, string) {
					for _, o := range c.objets("rempart_policy") {
						if o["_hits"] != nil && o.n("port") == 8443 {
							if len([]rune(strings.TrimSpace(o.s("comment")))) >= 8 {
								return true, ""
							}
							return false, "The comment is empty or too short on the appliance."
						}
					}
					return false, "The rule is not there."
				}},
				{"amb", "The traffic it carried still goes through", func(c *Ctx) (bool, string) {
					ok := false
					c.monde(func(m *Monde) { ok = m.flux("north", "10.77.0.0/24", 8443) })
					return ok, "Traffic from 10.77.0.0/24 to port 8443 is blocked."
				}},
				butPlanVide("gateway", "The plan is empty after the import"),
			},
			Indices: []string{
				"In the Rempart console, the traffic log shows who uses the rule, and the list gives its ID (fw-north-…).",
				"Two ways to import. An import block with to and id, visible in the plan, and Terraform can even write the resource block for you. Or the terraform import command, which needs the resource block to exist already.",
				"With the import block: terraform plan -generate-config-out=ambulances.tf writes the resource. Read the file again, fill in comment, then apply.",
				"In import.tf, with the ID shown in the console:\n\nimport {\n  to = rempart_policy.ambulances\n  id = \"fw-north-XXXX\"\n}\n\nterraform plan -generate-config-out=ambulances.tf\n\nIn ambulances.tf, replace the comment line:\n\n  comment = \"Ambulance tablets to the emergency board\"\n\nterraform apply",
			},
			Docs: []string{"guide:deplacer", "rempart"},
			Fin: []Evt{
				appel("idriss-ambul", "Idriss Vasseur", "Ambulances. He opened that for the ambulances and he wrote nothing down.", "> He left his initials.", "He did tell me about it, now that I think of it. I told him to open a ticket.", "Right. I said nothing, okay?"),
			},
		},
		{
			Titre: "Two sites, three providers", Heure: "11:20", Dossier: "gateway", Objectifs: []string{"1c", "2b", "2c", "4f"},
			Consigne: "Prepare the ambulance relay. You need an ambulance-relay rule (source 10.77.0.0/24, destination 10.40.0.0/24, port 8444) on both appliances, north and south. You need a netboot rule on North (source 10.40.0.0/24, destination 10.20.0.5/32, port 4011), then a VM called ambulance-relay in the upstairs cluster, network vlan-40: it boots from the network and needs that rule before it is born. Finally, an Azure group rg-logs and a storage account strelaylogs. Everything must be buildable in a single apply.",
			Debut: []Evt{
				mail("solene-relay", "Solène Drouard", "A relay for the ambulances", `
Since the ambulances exist (I am finding out at the same time as you), let's do this properly: a real relay, with a rule on each of the two appliances, a small machine upstairs and an Azure storage account for the logs.

Idriss has his firewall, the virtualization team has its hypervisor, and Azure has its portal. You have a folder. Put everything in it.

And I want to be able to rebuild it in one go, on a day when we have no time to think. The weather service is going to orange alert tonight.

Solène`),
				tchat("idriss-pxe", "Idriss Vasseur", "vlan-40 is brand new: machines there boot from the network, port 4011. No rule, no boot. And Terraform has no way to guess that on its own."),
			},
			Buts: []But{
				{"deux", "ambulance-relay is on the north and south appliances", func(c *Ctx) (bool, string) {
					vu := map[string]bool{}
					for _, o := range c.objets("rempart_policy") {
						if o.s("name") == "ambulance-relay" && o.n("port") == 8444 {
							vu[o.s("site")] = true
						}
					}
					if !vu["north"] || !vu["south"] {
						return false, fmt.Sprintf("North: %s, south: %s.", ouiNon(vu["north"]), ouiNon(vu["south"]))
					}
					return true, ""
				}},
				{"vm", "The ambulance-relay VM is running in vlan-40", func(c *Ctx) (bool, string) {
					o := c.objet("nova_vm", "ambulance-relay")
					if o == nil {
						return false, "The VM does not exist yet."
					}
					if o.s("network") != "vlan-40" || o.s("cluster") != "upstairs" {
						return false, "The VM is running on " + o.s("cluster") + ", network " + o.s("network") + "."
					}
					return true, ""
				}},
				{"dep", "Terraform knows that the VM waits for the netboot rule", func(c *Ctx) (bool, string) {
					r, i := c.gere("gateway", "rempart_policy", "name", "netboot")
					if i == nil {
						return false, "The netboot rule is not in the state."
					}
					v, k := c.gere("gateway", "nova_vm", "name", "ambulance-relay")
					if k == nil {
						return false, "The VM is not in the state."
					}
					g, n := c.essai("gateway", "graph")
					if n != 0 {
						return false, "terraform graph fails: " + premiereErreur(g)
					}
					if dependDe(g, v.Type+"."+v.Name, r.Type+"."+r.Name) {
						return true, ""
					}
					return false, "In terraform graph, nothing links the VM to the rule. A full apply could start it too early."
				}},
				{"stock", "The storage account strelaylogs exists", func(c *Ctx) (bool, string) {
					if c.objet("azurerm_storage_account", "strelaylogs") == nil {
						return false, "No strelaylogs account yet."
					}
					return true, ""
				}},
				butPlanVide("gateway", "The plan is empty"),
			},
			Indices: []string{
				"Add nova and azurerm to required_providers, one provider block for each, and run init again. A rempart provider targets a single appliance: for South, you need a second one.",
				"A second provider block of the same type carries an alias. A resource picks it with provider = rempart.south. Without that line, it uses the block with no alias.",
				"The VM does not mention any value of the rule, so Terraform creates both in parallel and the VM fails. depends_on declares the link that the code does not show.",
				"In versions.tf, under rempart:\n\n    nova = {\n      source  = \"hexaserve/nova\"\n      version = \"~> 3.1\"\n    }\n    azurerm = {\n      source  = \"hashicorp/azurerm\"\n      version = \"~> 4.50\"\n    }\n\nIn relay.tf:\n\nprovider \"rempart\" {\n  alias = \"south\"\n  site  = \"south\"\n}\n\nprovider \"nova\" {}\n\nprovider \"azurerm\" {\n  features {}\n}\n\nresource \"rempart_policy\" \"relay_north\" {\n  name        = \"ambulance-relay\"\n  source      = [\"10.77.0.0/24\"]\n  destination = \"10.40.0.0/24\"\n  port        = 8444\n}\n\nresource \"rempart_policy\" \"relay_south\" {\n  provider    = rempart.south\n  name        = \"ambulance-relay\"\n  source      = [\"10.77.0.0/24\"]\n  destination = \"10.40.0.0/24\"\n  port        = 8444\n}\n\nresource \"rempart_policy\" \"netboot\" {\n  name        = \"netboot\"\n  source      = [\"10.40.0.0/24\"]\n  destination = \"10.20.0.5/32\"\n  port        = 4011\n}\n\nresource \"nova_vm\" \"relay\" {\n  name       = \"ambulance-relay\"\n  cluster    = \"upstairs\"\n  network    = \"vlan-40\"\n  depends_on = [rempart_policy.netboot]\n}\n\nresource \"azurerm_resource_group\" \"logs\" {\n  name     = \"rg-logs\"\n  location = \"francecentral\"\n}\n\nresource \"azurerm_storage_account\" \"logs\" {\n  name                     = \"strelaylogs\"\n  resource_group_name      = azurerm_resource_group.logs.name\n  location                 = azurerm_resource_group.logs.location\n  account_tier             = \"Standard\"\n  account_replication_type = \"LRS\"\n}\n\nterraform init\nterraform apply",
			},
			Docs: []string{"guide:dependances", "rempart", "nova", "azurerm"},
			Fin:  []Evt{tchat("idriss-fin3", "Idriss Vasseur", "Three consoles I did not open. I don't know whether to thank you or update my CV.")},
		},
	},
}

func ouiNon(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

// dependDe suit les flèches de terraform graph.
func dependDe(g, de, vers string) bool {
	re := regexp.MustCompile(`"([^"]+)" -> "([^"]+)"`)
	nette := func(s string) string {
		s = strings.TrimPrefix(s, "[root] ")
		s = strings.TrimSuffix(s, " (expand)")
		return s
	}
	ar := map[string][]string{}
	for _, m := range re.FindAllStringSubmatch(g, -1) {
		ar[nette(m[1])] = append(ar[nette(m[1])], nette(m[2]))
	}
	vu := map[string]bool{}
	var suit func(x string) bool
	suit = func(x string) bool {
		if x == vers {
			return true
		}
		if vu[x] {
			return false
		}
		vu[x] = true
		for _, y := range ar[x] {
			if suit(y) {
				return true
			}
		}
		return false
	}
	return suit(de)
}

func contientFichiers(dir, motif string) string {
	var ou string
	filepath.Walk(dir, func(p string, i os.FileInfo, err error) error {
		if err != nil || ou != "" {
			return nil
		}
		if i.IsDir() && i.Name() == ".terraform" {
			return filepath.SkipDir
		}
		if !i.IsDir() && i.Size() < 5<<20 {
			b, _ := os.ReadFile(p)
			if strings.Contains(string(b), motif) {
				ou, _ = filepath.Rel(dir, p)
			}
		}
		return nil
	})
	return ou
}
