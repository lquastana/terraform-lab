package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

func unjson(b []byte, v any) { json.Unmarshal(b, v) }

// Liste officielle, relevée le 23/12/2026 sur
// developer.hashicorp.com/terraform/tutorials/certification-004/associate-review-004
var objectifs004 = [][2]string{
	{"1a", "Explain what IaC is"}, {"1b", "Describe the advantages of IaC patterns"}, {"1c", "Explain how Terraform manages multi-cloud, hybrid cloud, and service-agnostic workflows"},
	{"2a", "Install and version Terraform providers"}, {"2b", "Describe how Terraform uses providers"}, {"2c", "Write Terraform configuration using multiple providers"}, {"2d", "Explain how Terraform uses and manages state"},
	{"3a", "Describe the Terraform workflow"}, {"3b", "Initialize a Terraform working directory"}, {"3c", "Validate a Terraform configuration"}, {"3d", "Generate and review an execution plan for Terraform"}, {"3e", "Apply changes to infrastructure with Terraform"}, {"3f", "Destroy Terraform-managed infrastructure"}, {"3g", "Apply formatting and style adjustments to a configuration"},
	{"4a", "Use and differentiate resource and data blocks"}, {"4b", "Refer to resource attributes and create cross-resource references"}, {"4c", "Use variables and outputs"}, {"4d", "Understand and use complex types"}, {"4e", "Write dynamic configuration using expressions and functions"}, {"4f", "Define resource dependencies in configuration"}, {"4g", "Validate configuration using custom conditions"}, {"4h", "Understand best practices for managing sensitive data, including secrets management with Vault"},
	{"5a", "Explain how Terraform sources modules"}, {"5b", "Describe variable scope within modules"}, {"5c", "Use modules in configuration"}, {"5d", "Manage module versions"},
	{"6a", "Describe the local backend"}, {"6b", "Describe state locking"}, {"6c", "Configure remote state using the backend block"}, {"6d", "Manage resource drift and Terraform state"},
	{"7a", "Import existing infrastructure into your Terraform workspace"}, {"7b", "Use the CLI to inspect state"}, {"7c", "Describe when and how to use verbose logging"},
	{"8a", "Use HCP Terraform to create infrastructure"}, {"8b", "Describe HCP Terraform collaboration and governance features"}, {"8c", "Describe how to organize and use HCP Terraform workspaces and projects"}, {"8d", "Configure and use HCP Terraform integration"},
}

func vmDe(m *Monde, prefixe string) bool {
	for _, o := range m.table("nova_vm") {
		if strings.HasPrefix(o.s("name"), prefixe) {
			return true
		}
	}
	return false
}

var services = []Service{
	{"portal", "Patient portal (staging)", "suivi-portal", func(m *Monde) bool { return m.parNom("azurerm_linux_web_app", "app-portal-staging") != nil }},
	{"kiosks", "Check-in kiosks", "suivi-kiosks", func(m *Monde) bool { return vmDe(m, "kiosk-pediatrics") && vmDe(m, "kiosk-adults") }},
	{"imaging", "Imaging, scanner B", "suivi-imaging", func(m *Monde) bool { return m.flux("north", "10.20.9.0/24", 11112) }},
	{"ambulances", "Ambulance tablets", "suivi-ambulances", func(m *Monde) bool { return m.flux("north", "10.77.0.0/24", 8443) }},
	{"tilleuls", "Clinic Les Tilleuls", "suivi-tilleuls", func(m *Monde) bool { return m.parNom("azurerm_virtual_network", "vnet-clinic-tilleuls") != nil }},
	{"relay", "Emergency board relay", "suivi-relay", func(m *Monde) bool { return vmDe(m, "board-relay") }},
}

// journalPareFeu fabrique les dernières lignes vues par les boîtiers.
func journalPareFeu(m *Monde) []jm {
	flux := []struct {
		src, res, dst, quoi string
		port                float64
	}{
		{"10.77.0.14", "10.77.0.0/24", "10.50.1.10", "tab-amb-03", 8443}, {"10.77.0.21", "10.77.0.0/24", "10.50.1.10", "tab-amb-07", 8443},
		{"10.20.9.31", "10.20.9.0/24", "10.60.4.20", "scanner-b", 11112}, {"10.20.8.12", "10.20.8.0/24", "10.60.4.20", "scanner-a", 11112},
		{"10.40.0.52", "10.40.0.0/24", "10.20.0.5", "network boot", 4011}, {"10.77.0.9", "10.77.0.0/24", "10.50.1.10", "tab-amb-01", 8443},
	}
	var out []jm
	for i, f := range flux {
		regle := ""
		for _, o := range m.liste("rempart_policy") {
			if o.s("site") != "north" || o.n("port") != f.port || o.s("action") != "accept" {
				continue
			}
			for _, s := range o.liste("source") {
				if dedans(f.res, s) {
					regle = o.s("name")
				}
			}
		}
		ac := "accept"
		if regle == "" {
			ac = "deny"
			regle = "default rule"
		}
		out = append(out, jm{"heure": fmt.Sprintf("%s:%02d", heureHistoire(), 57-i*7), "source": f.src, "nom": f.quoi, "dest": f.dst, "port": f.port, "action": ac, "regle": regle})
	}
	return out
}

func vueCatalogue() []jm {
	var out []jm
	for _, f := range fournisseurs {
		var ts []jm
		for _, t := range f.Types {
			var ch []jm
			for _, c := range t.Champs {
				var s []jm
				for _, x := range c.Bloc {
					s = append(s, jm{"nom": x.Nom, "type": x.T, "mode": x.Mode, "desc": x.Desc})
				}
				ch = append(ch, jm{"nom": c.Nom, "type": c.T, "mode": c.Mode, "force": c.Force, "sensible": c.Sens, "wo": c.WO, "defaut": c.Def, "desc": c.Desc, "sous": s, "v": c.V, "max": c.Max})
			}
			g := []string{}
			if !t.SansRessource {
				g = append(g, "resource")
			}
			if len(t.Data) > 0 {
				g = append(g, "data")
			}
			if len(t.Eph) > 0 {
				g = append(g, "ephemeral")
			}
			ts = append(ts, jm{"nom": t.Nom, "desc": t.Desc, "champs": ch, "exemple": t.Exemple, "genres": g, "cles_data": t.Data})
		}
		out = append(out, jm{"nom": f.Nom, "source": f.Source, "versions": f.Versions, "desc": f.Desc, "exemple": f.Exemple, "types": ts, "config": f.Config})
	}
	return out
}

func (j *Jeu) vueModules() []jm {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.modulesDe(false)
}
func (j *Jeu) vueModulesPrives() []jm { return j.modulesDe(true) }
func (j *Jeu) modulesDe(prive bool) []jm {
	out := []jm{}
	var cles []string
	for k, m := range modules {
		if m.Prive == prive {
			cles = append(cles, k)
		}
	}
	sort.Strings(cles)
	for _, k := range cles {
		m := modules[k]
		v := j.versionsVisibles(m)
		out = append(out, jm{"source": k, "desc": m.Desc, "versions": v, "lisezmoi": m.Versions[v[len(v)-1]]["README.md"]})
	}
	return out
}

func moduleSauvegarde(v, corps, vars, notes string) map[string]string {
	return map[string]string{
		"main.tf": corps, "variables.tf": vars,
		"outputs.tf":  "output \"account\" {\n  description = \"Name of the storage account\"\n  value       = azurerm_storage_account.backup.name\n}\n\noutput \"address\" {\n  value = azurerm_storage_account.backup.primary_blob_endpoint\n}\n",
		"versions.tf": "terraform {\n  required_providers {\n    azurerm = {\n      source  = \"hashicorp/azurerm\"\n      version = \">= 4.40, < 5.0\"\n    }\n  }\n}\n",
		"README.md":   "A storage account for the backups of one site.\n\nInputs:\n- site (string, required): short name, lowercase, no hyphen\n- group (string, required): existing resource group\n- region (string, francecentral by default)\n" + notes + "\nOutputs: account, address\n\nVersion " + v,
	}
}

const varsSauv = "variable \"site\" {\n  type = string\n}\n\nvariable \"group\" {\n  type = string\n}\n\nvariable \"region\" {\n  type    = string\n  default = \"francecentral\"\n}\n"

func corpsSauv(nom, tls, repl string) string {
	return fmt.Sprintf("resource \"azurerm_storage_account\" \"backup\" {\n  name                     = \"%s\"\n  resource_group_name      = var.group\n  location                 = var.region\n  account_tier             = \"Standard\"\n  account_replication_type = \"%s\"\n  min_tls_version          = \"%s\"\n}\n", nom, repl, tls)
}

var modules = map[string]*ModuleReg{
	"ormelis/backup/azurerm": {
		Desc: "Backup storage account for one site.", Ordre: []string{"1.2.0", "1.3.0", "1.3.1", "2.0.0"}, Cachees: map[string]string{"1.3.1": "module-131"},
		Versions: map[string]map[string]string{
			"1.2.0": moduleSauvegarde("1.2.0", corpsSauv("stbackup${var.site}", "TLS1_2", "LRS"), varsSauv, ""),
			"1.3.0": moduleSauvegarde("1.3.0", corpsSauv("stbackup${var.site}", "TLS1_0", "GRS"), varsSauv, "\n1.3.0: geo-redundant copy (GRS)."),
			"1.3.1": moduleSauvegarde("1.3.1", corpsSauv("stbackup${var.site}", "TLS1_2", "GRS"), varsSauv, "\n1.3.1: fixes the minimum TLS version, lowered by mistake in 1.3.0."),
			"2.0.0": moduleSauvegarde("2.0.0", corpsSauv("stbkp${var.site}", "TLS1_2", "GRS"), varsSauv+"\nvariable \"retention_days\" {\n  type = number\n}\n", "- retention_days (number, required since 2.0)\n\n2.0.0: BREAKING. The accounts change name, so they are recreated."),
		},
	},
}

// ---- petit guide consultable dans le navigateur du jeu ----

var guide = []jm{
	{"id": "flows", "titre": "The core workflow", "texte": "terraform init         prepares the folder: providers, modules, backend\nterraform fmt          formats the code (-recursive, -check)\nterraform validate     checks consistency, without calling the platforms\nterraform plan         shows what will change (-out=file to keep it)\nterraform apply        applies (apply file: exactly that plan, no question asked)\nterraform destroy      destroys what the state knows\n\nRun init again when a provider, a module or the backend changes."},
	{"id": "versions", "titre": "Versions and the lock file", "texte": "version = \"~> 1.4\"      1.4 or later, but below 2.0\nversion = \"~> 1.4.0\"    1.4.x only\n\n.terraform.lock.hcl records the version selected for each PROVIDER (never for modules). init reuses that selection; init -upgrade selects again within the limits of the constraints."},
	{"id": "variables", "titre": "Where a variable gets its value", "texte": "From weakest to strongest:\n  1. default in the variable block\n  2. TF_VAR_name in the environment\n  3. terraform.tfvars\n  4. terraform.tfvars.json\n  5. *.auto.tfvars, in alphabetical order\n  6. -var and -var-file, in command line order"},
	{"id": "repeter", "titre": "Repeating: count, for_each, dynamic", "texte": "count identifies each instance by its position: x[0], x[1]…\nfor_each identifies it by a key: x[\"pediatrics\"]. It takes a map or a set of strings; toset(list) converts.\n\nresource \"nova_vm\" \"x\" {\n  for_each = toset(var.names)\n  name     = \"vm-${each.key}\"\n  cluster  = \"upstairs\"\n}\n\nA repeated block inside a resource is written with dynamic:\n\ndynamic \"security_rule\" {\n  for_each = var.flows\n  content {\n    name     = security_rule.key\n    priority = security_rule.value.priority\n  }\n}\n\nThe iterator has the name of the block, not each."},
	{"id": "expressions", "titre": "Useful expressions and functions", "texte": "[for v in var.names : upper(v)]               a list\n{ for k, v in nova_vm.x : k => v.ip }          a map\n{ for i, n in var.names : n => i }             the position of each name\nnova_vm.x[*].ip                               the same value from every instance (splat, with count)\ncondition ? a : b\n\nelement(list, i)      goes back to the start when i passes the end\nlookup(map, key, default)\nmerge(map1, map2)     the last one wins\ncidrsubnet(\"10.61.0.0/16\", 8, 1)   →  \"10.61.1.0/24\"\ntoset, keys, values, length, join, format\n\nterraform console lets you try an expression."},
	{"id": "deplacer", "titre": "Moving, removing, importing", "texte": "moved {\n  from = nova_vm.x[1]\n  to   = nova_vm.x[\"adults\"]\n}\nsame object, new address: nothing is recreated. Command equivalent: terraform state mv.\n\nremoved {\n  from = nova_vm.x\n  lifecycle {\n    destroy = false\n  }\n}\nTerraform stops managing the object, without destroying it. Remove the resource block too. As a command: terraform state rm.\n\nimport {\n  to = rempart_policy.x\n  id = \"fw-north-107\"\n}\nadopts an existing object. plan -generate-config-out=file.tf writes the resource block. As a command: terraform import ADDRESS ID, and the resource block must already exist."},
	{"id": "conditions", "titre": "Conditions: validation, precondition, postcondition, check", "texte": "variable \"tier\" {\n  type = string\n  validation {\n    condition     = contains([\"prod\", \"staging\"], var.tier)\n    error_message = \"tier must be prod or staging.\"\n  }\n}\n\nIn a resource:\nlifecycle {\n  precondition {\n    condition     = …\n    error_message = \"…\"\n  }\n  postcondition {\n    condition     = self.https_only\n    error_message = \"…\"\n  }\n}\n\nAt the root:\ncheck \"name\" {\n  assert {\n    condition     = …\n    error_message = \"…\"\n  }\n}\n\nvalidation, precondition and postcondition stop the plan or the apply; check warns and carries on."},
	{"id": "dependances", "titre": "Dependencies and lifecycle", "texte": "A reference (azurerm_resource_group.x.name) creates the dependency by itself.\nWhen no reference is possible: depends_on = [rempart_policy.x]\n\nlifecycle {\n  create_before_destroy = true      creates the replacement before destroying\n  prevent_destroy       = true      refuses any plan that would destroy\n  ignore_changes        = [tags]    leaves these differences alone\n  replace_triggered_by  = [x.y.id]  replaces when something else changes\n}\n\nterraform graph shows the links."},
	{"id": "secrets", "titre": "Secrets", "texte": "sensitive = true masks the value on screen. It stays in clear text in the state.\n\nephemeral reads a value without writing it anywhere, neither in the plan nor in the state. It can only go into a write-only argument (…_wo), a provider block or another ephemeral value.\n\nTerraform does not see a write-only argument change: increase …_wo_version so that it sends it again."},
	{"id": "modules", "titre": "Modules", "texte": "module \"backup\" {\n  source  = \"ormelis/backup/azurerm\"       public registry: NAMESPACE/NAME/PROVIDER\n  version = \"~> 1.2\"                       registry only\n  site    = \"verger\"\n}\n\n./modules/x            local folder, no version\napp.terraform.io/ORG/NAME/PROVIDER     private registry\ngit::https://…?ref=v1.2.0              git\n\nA module only sees the variables passed to it. The parent only sees the outputs of the module: module.backup.account."},
	{"id": "etat", "titre": "State and backends", "texte": "With no backend block, the state is in terraform.tfstate, next to the code.\n\nterraform {\n  backend \"http\" {}\n}\nThe settings can come from a file: init -backend-config=store.tfbackend\n\ninit -migrate-state    copies the state to the new backend\ninit -reconfigure      starts on the new backend without copying anything\n\nstate list / state show ADDRESS / state pull\nforce-unlock ID        releases a leftover lock, if nobody is applying\n\nplan -refresh-only     shows the drift; apply -refresh-only accepts it into the state, without touching the infrastructure"},
	{"id": "logs", "titre": "Detailed logs", "texte": "TF_LOG=DEBUG terraform apply\nLevels: TRACE, DEBUG, INFO, WARN, ERROR.\nTF_LOG_PATH=debug.log sends the logs to a file (without TF_LOG, nothing is logged).\nTF_LOG_CORE and TF_LOG_PROVIDER separate the core from the providers."},
	{"id": "hcp", "titre": "HCP Terraform", "texte": "terraform login        asks for a token, stores it in ~/.terraform.d/credentials.tfrc.json\n\nterraform {\n  cloud {\n    organization = \"ormelis\"\n    workspaces {\n      name    = \"my-workspace\"\n      project = \"My project\"\n    }\n  }\n}\n\nExecution mode: Remote (at HCP), Local (on your machine, HCP keeps the state), Agent (on your side, through an agent that goes out to HCP).\nWorkspace variables, variable sets per project, policies after the plan, run triggers after a successful apply, health assessments that report drift without fixing it."},
}

// ---- bilan de fin ----

func (j *Jeu) bilan() any {
	h := j.p.Histoire
	lignes, f := []string{}, []string{}
	tot := 0
	for _, s := range services {
		if n := h.Coupures[s.ID]; n > 2 {
			tot += n
			lignes = append(lignes, fmt.Sprintf("%s: %d min of downtime", s.Nom, 1+n/10))
		}
	}

	ajoute := func(n, oui, non string) {
		if h.Notes[n] {
			f = append(f, oui)
		} else if non != "" {
			f = append(f, non)
		}
	}
	if h.Finis[3] {
		ajoute("c3-tmpoa-perdue", "The tmp-oa rule went missing this morning. The crews got their tablets back, and Idriss found a use for his backup.", "The tmp-oa rule has a name, a comment and an owner. The ambulances noticed nothing.")
	}
	if h.Finis[2] {
		ajoute("c2-kiosks-recreees", "Two kiosks restarted in front of families who were waiting. Edwige remembers.", "The reception kiosk went away without the other two so much as blinking.")
	}
	if h.Finis[6] {
		ajoute("c6-tilleuls-coupee", "Les Tilleuls lost its network for a few minutes, while it was being rebuilt.", "Les Tilleuls changed address in the code without ever losing its network.")
	}
	if h.Finis[7] {
		ajoute("politique-outre", "A policy was overridden. Your name is in the run history, and Noémie has read it.", "")
	}
	if h.Finis[8] {
		ajoute("c8-relay-coupe", "The emergency board went dark during the move. The porters wrote on a window with a marker.", "The emergency board left the basement without going dark.")
	}
	return jm{"coupures": lignes, "faits": f, "total": tot, "indices": len(h.Indices)}
}
