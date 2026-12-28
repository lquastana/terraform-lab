// Chaque chapitre joué deux fois : avec la solution des indices (et des erreurs en route),
// puis avec une variante juste mais écrite autrement.
import assert from 'node:assert/strict'
const oui = { reponses: [['Enter a value', 'yes\r']] }

export const solutions = {
  async 1(p) {
    await p.non('terraform validate', /Missing required provider|Reference to undeclared/)
    await p.ok('terraform init'); await p.manque(/rempart 2\.0\.0/)
    await p.change('portal/versions.tf', ['source = "hexaserve/rempart"', 'source  = "hexaserve/rempart"\n      version = "~> 1.4"'])
    await p.non('terraform init', /locked provider .*2\.0\.0.* does not match configured version constraint/)
    await p.ok('terraform init -upgrade')
    await p.non('terraform validate', /undeclared input variable.*Did you mean "welcome_message"/)
    await p.change('portal/main.tf', ['welcome_mesage', 'welcome_message'])
    await p.ok('terraform validate'); await p.ok('terraform fmt'); await p.etape(1)
    const s = await p.ok('terraform plan -out=portal.tfplan'); assert.match(s, /P2v3/); assert.match(s, /4 to add/)
    await p.ok('rm zz-oa.auto.tfvars'); await p.ok('terraform plan -out=portal.tfplan'); await p.ok('terraform apply portal.tfplan')
    await p.etape(2)
    // Erreur : changer la variable sans nouvel état remplace la recette.
    const r = await p.ok('terraform plan -var environment=training'); assert.match(r, /must be replaced/)
    await p.ok('terraform apply -auto-approve -var environment=training'); await p.message('coupe'); await p.manque(/staging is gone|is missing/)
    await p.ok('terraform apply', oui); await p.manque(/training does not exist/)
    await p.ok('terraform workspace new training'); await p.ok('terraform apply -var environment=training', oui); await p.etape(3)
  },
  async 2(p) {
    await p.change('emergency/kiosks.tf', ['"reception", ', ''])
    assert.match(await p.ok('terraform plan'), /2 to add, 0 to change, 3 to destroy/)
    await p.ecrit('emergency/kiosks.tf', `variable "kiosks" {\n  type    = list(string)\n  default = ["pediatrics", "adults"]\n}\n\n` + await p.indice('then:\n\n', '\n\nThe plan'))
    assert.match(await p.ok('terraform plan'), /0 to add, 0 to change, 1 to destroy/)
    await p.ok('terraform apply', oui); await p.etape(1)
    await p.ecrit('emergency/screens.tf', await p.indice('In screens.tf:\n\n', '\n\nThen')); await p.ok('terraform apply', oui); await p.etape(2)
    await p.non('terraform apply -auto-approve -var group=x', /undeclared variable/)
    await p.ecrit('emergency/board.tf', await p.indice('In board.tf:\n\n', '\n\nThen')); await p.ok('terraform apply', oui); await p.etape(3)
    const t = await p.indice('', '')
    await p.ecrit('emergency/gardes.tf', t.slice(0, t.indexOf('In the nsg')) + t.slice(t.indexOf('check "board'), t.indexOf('Then terraform')))
    await p.manque(/0\.0\.0\.0/)
    await p.change('emergency/board.tf', ['  dynamic "security_rule"', await p.indice('nsg-board resource:\n\n', '\n\nAt the root') + '\n  dynamic "security_rule"'])
    await p.non('terraform plan -var tier=pord', /tier must be prod or staging/)
    await p.ok('terraform apply', oui); await p.etape(4)
  },
  async 3(p) {
    assert.match(await p.ok('terraform plan'), /10\.20\.9\.0/)
    // Erreur : appliquer sans lire écrase la modification d'Idriss.
    await p.ok('terraform apply', oui); await p.message('imaging-coupee')
    await p.change('gateway/imaging.tf', ['["10.20.8.0/24"]', '["10.20.8.0/24", "10.20.9.0/24"]'], [/comment .*/, 'comment     = "Scanners A and B to the imaging archive"'])
    await p.ok('terraform apply', oui); await p.ok('terraform apply -refresh-only -auto-approve'); await p.etape(1)
    let id = (await p.api('monde')).objets.rempart_policy.find(o => o.name === 'tmp-oa').id
    await p.ecrit('gateway/import.tf', `import {\n  to = rempart_policy.ambulances\n  id = "fw-north-0000"\n}\n`)
    await p.non('terraform plan -generate-config-out=ambulances.tf', /non-existent remote object/)
    await p.ok('rm -f ambulances.tf')
    await p.ecrit('gateway/import.tf', `import {\n  to = rempart_policy.ambulances\n  id = "${id}"\n}\n`)
    assert.match(await p.ok('terraform plan -generate-config-out=ambulances.tf'), /1 to import/)
    await p.change('gateway/ambulances.tf', [/ *comment .*/, '  comment = "Tablettes des ambulances"'])
    await p.ok('terraform apply', oui); await p.etape(2)
    const t = await p.indice('', '')
    await p.change('gateway/versions.tf', ['version = "~> 1.4"\n    }', 'version = "~> 1.4"\n    }\n' + t.slice(t.indexOf('    nova = {'), t.indexOf('\n\nIn relay'))])
    const relay = await p.indice('In relay.tf:\n\n', '\n\nterraform init')
    await p.ecrit('gateway/relay.tf', relay.replace(/ +depends_on.*\n/, ''))
    await p.non('terraform plan', /Inconsistent dependency lock file|missing/i)
    await p.ok('terraform init')
    await p.non('terraform apply -auto-approve', /amor|4011|PXE|network/i)
    await p.ok('terraform apply -auto-approve'); await p.manque(/graph/)
    await p.ecrit('gateway/relay.tf', relay); await p.etape(3)
  },
  async 4(p) {
    const C = `http://127.0.0.1:${p.port}/etat`
    await p.change('core/versions.tf', ['terraform {\n', 'terraform {\n  backend "http" {}\n\n'])
    await p.non('terraform plan', /Backend initialization required/)
    await p.ecrit('core/store.tfbackend', await p.indice('In store.tfbackend:\n\n', '\n\nterraform init'))
    // Erreur : -reconfigure repart sans rien recopier.
    await p.ok('terraform init -backend-config=store.tfbackend -reconfigure', { reponses: [['Enter a value', 'no\r']] }); await p.manque(/state push/)
    assert.match(await p.ok('terraform plan'), /4 to add/)
    await p.ok('terraform state push terraform.tfstate.backup'); await p.etape(1)
    await p.change('core/main.tf', ['care  = "10.62.2.0/24"', 'care  = "10.62.2.0/24"\n    standby = "10.62.9.0/24"'])
    await p.non('terraform plan', /Error acquiring the state lock.*7d1f0c52.*theo@pc-apprentice/)
    await p.ok('terraform force-unlock 7d1f0c52-3b6e-4e0b-9a41-5c0de0c0a512', oui); await p.ok('terraform apply', oui); await p.etape(2)
    await p.ok('terraform state pull > backup-core.json'); await p.message('stockage-fait')
    await p.change('core/store.tfbackend', [/\/core"/g, '/core-v2"'])
    await p.non('terraform init -backend-config=store.tfbackend', /Backend configuration changed/)
    await p.non('terraform init -backend-config=store.tfbackend -migrate-state -force-copy', /410|state/)
    await p.ok('terraform init -backend-config=store.tfbackend -reconfigure'); await p.etape(3)
  },
  async 5(p) {
    await p.change('records/main.tf', ['type        = string', 'type        = string\n  sensitive   = true'], ['nonsensitive(var.db_password)', 'var.db_password'])
    await p.non('terraform plan', /Output refers to sensitive values/)
    await p.change('records/main.tf', ['output "connection" {', 'output "connection" {\n  sensitive = true'])
    await p.ok('terraform apply', oui); assert.match(await p.ok('terraform output'), /<sensitive>/); assert.match(await p.ok('terraform output -raw connection'), /Springtime/)
    await p.ok('grep administrator_password terraform.tfstate > evidence.txt'); await p.etape(1)
    const t = await p.indice('', '')
    const bloc = await p.indice('variable and write:\n\n', '\n\nIn the database')
    const base = await p.ok('cat main.tf')
    await p.change('records/versions.tf', ['version = "~> 4.50"\n    }', 'version = "~> 4.50"\n    }\n' + t.slice(t.indexOf('    vault = {'), t.indexOf('\n\nIn main.tf'))])
    await p.change('records/main.tf', [/variable "db_password" \{[^}]*\}\n/, bloc], ['  administrator_password = var.db_password', '  administrator_password_wo         = data.vault_kv_secret_v2.postgres.data["password"]\n  administrator_password_wo_version = 1'], [/output "connection"[\s\S]*/, await p.indice('The output:\n\n', '\n\nrm')])
    await p.ok('terraform init')
    await p.non('terraform validate', /undeclared resource/)
    await p.change('records/main.tf', ['= data.vault', '= ephemeral.vault'])
    // Erreur : la sortie ne peut pas porter une valeur éphémère.
    await p.change('records/main.tf', ['adm_records@', 'adm_records:${ephemeral.vault_kv_secret_v2.postgres.data["password"]}@'])
    await p.non('terraform plan', /ephemeral/i)
    await p.change('records/main.tf', [':${ephemeral.vault_kv_secret_v2.postgres.data["password"]}@', '@'])
    await p.ok('terraform apply', oui); await p.manque(/You can still read the old/)
    await p.ok('rm -f secrets.auto.tfvars evidence.txt terraform.tfstate.backup'); await p.etape(2)
    assert.match(await p.ok('terraform plan'), /No changes/)
    await p.change('records/main.tf', ['wo_version = 1', 'wo_version = 2']); await p.ok('terraform apply', oui); await p.etape(3)
  },
  async 6(p) {
    await p.ecrit('clinics/modules/clinic/main.tf', await p.indice('modules/clinic/main.tf:\n\n', '\n\nmain.tf (replace'))
    const main = await p.indice('main.tf (replace everything):\n\n', '\n\nterraform init')
    await p.ecrit('clinics/main.tf', main.replace(/moved \{[\s\S]*?\n\}\n\n/g, ''))
    await p.non('terraform plan', /Module not installed/)
    await p.ok('terraform init'); assert.match(await p.ok('terraform plan'), /9 to add, 0 to change, 3 to destroy/)
    await p.ecrit('clinics/main.tf', main); assert.match(await p.ok('terraform plan'), /6 to add, 0 to change, 0 to destroy/)
    await p.ok('terraform apply', oui); await p.etape(1)
    const m = (await p.indice('', '(if your')).trim() + '\n'
    await p.ajoute('clinics/main.tf', m.replace('"~> 1.2"', '"~> 9.0"')); await p.non('terraform init', /no available version|Unresolvable/i)
    await p.change('clinics/main.tf', ['"~> 9.0"', '"~> 1.2"']); await p.ok('terraform init'); await p.ok('terraform apply', oui); await p.etape(2)
    await p.ok('terraform init'); await p.manque(/1\.3\.0/)
    assert.match(await p.ok('terraform init -upgrade'), /1\.3\.1/); assert.match(await p.ok('terraform apply', oui), /3 changed/); await p.etape(3)
  },
  async 7(p) {
    const t = await p.indice('', '')
    await p.change('failover/versions.tf', ['terraform {\n', 'terraform {\n' + t.slice(t.indexOf('  cloud {'), t.indexOf('\n\nterraform init')) + '\n\n'])
    await p.non('terraform init', /terraform login|unauthorized|token/i)
    await p.non('terraform login', /token|401|invalid/i, { reponses: [['Enter a value', 'yes\r'], ['Enter a value', 'mauvais-jeton\r']] })
    const j = (await p.hcp('jeton/creer', { description: 'poste' })).jeton
    assert.match(await p.ok('terraform login', { reponses: [['Enter a value', 'yes\r'], ['Enter a value', j + '\r']] }), /Retrieved token|Success|logged in/i)
    await p.ok('terraform init'); await p.etape(1)
    await p.non('terraform apply -auto-approve', /No value for required variable/)
    await p.hcp('var/poser', { espace: 'failover-prod', cle: 'crisis_unit', valeur: 'crisis-north', categorie: 'terraform' })
    await p.non('terraform apply', /required-tags/); await p.manque(/required-tags/)
    await p.change('failover/main.tf', [/service = "crisis-unit"/g, 'service     = "crisis-unit"\n    owner = "operations"'])
    await p.ok('terraform apply', { reponses: [['override', 'override\r'], ['Enter a value', 'yes\r']] }); await p.etape(2)
    await p.ok('cd ../crisis-network'); await p.change('crisis-network/main.tf', ['standard = "10.90.1.0/24"', 'standard = "10.90.1.0/24"\n    unit     = "10.90.2.0/24"'])
    await p.ok('terraform init'); assert.match(await p.ok('terraform plan'), /1 to add/)
    await p.non('terraform apply', /Apply not allowed for workspaces with a VCS connection/)
    await p.ok('git add main.tf'); await p.ok('git commit -m "Subnet for the unit"'); await p.ok('git push')
    const r = await p.run('crisis-network', /^(planned|policy_checked)$/); await p.hcp('run/confirmer', { run: r.id }); await p.etape(3)
    await p.ok('cd ../failover')
    await p.hcp('equipe/droit', { equipe: 'apprentices', projet: 'prj-storm', niveau: 'write' }); await p.manque(/too much/)
    await p.hcp('equipe/droit', { equipe: 'apprentices', projet: 'prj-storm', niveau: 'read' })
    await p.hcp('espace/source', { espace: 'crisis-network', source: 'failover-prod' }); await p.manque(/backwards/)
    await p.hcp('espace/source', { espace: 'crisis-network', source: 'failover-prod', retire: true }); await p.hcp('espace/source', { espace: 'failover-prod', source: 'crisis-network' })
    await p.hcp('espace/sante', { espace: 'failover-prod', actif: true }); await p.hcp('espace/evaluer', { espace: 'failover-prod' })
    await p.manque(/reports, it does not fix/)
    await p.ok('terraform apply', { reponses: [['override', 'override\r'], ['Enter a value', 'yes\r']] }); await p.etape(4)
    await p.ok('cd ../sensors'); await p.ok('terraform init'); await p.non('terraform apply -auto-approve', /i\/o timeout/)
    await p.hcp('espace/mode', { espace: 'basement-sensors', mode: 'agent', pool: 'basement-agents' }); await p.ok('terraform apply -auto-approve'); await p.etape(5)
  },
  async 8(p) {
    await p.ecrit('standby/basement.txt', 'nova_vm.timeclock\n'); await p.manque(/upstairs/)
    assert.match(await p.ok(`terraform show | grep -E '^# |cluster'`), /relay/)
    await p.ecrit('standby/basement.txt', await p.indice('basement.txt:\n\n', '')); await p.etape(1)
    await p.ecrit('standby/firewall.tf', await p.indice('In firewall.tf:\n\n', '\n\nTF_LOG')); await p.non('terraform apply -auto-approve', /409|refus/i)
    await p.non('TF_LOG_PATH=debug.log terraform apply -auto-approve'); await p.manque(/DEBUG or TRACE/)
    await p.non('TF_LOG=DEBUG TF_LOG_PATH=debug.log terraform apply -auto-approve'); assert.match(await p.ok('grep -o "CONFIG_LOCKED.*" debug.log | head -2'), /s-881/)
    await p.console('rempart/session', { id: 's-881' }); await p.ok('terraform apply', oui); await p.etape(2)
    await p.change('standby/main.tf', ['default     = "a"', 'default     = "b"'], ['standby = "a"', 'standby = "b"'])
    assert.match(await p.ok('terraform plan'), /destroy and then create|-\/\+/)
    await p.change('standby/main.tf', ['cluster = local.room[var.relay_room]', 'cluster = local.room[var.relay_room]\n\n  lifecycle {\n    create_before_destroy = true\n  }'])
    assert.match(await p.ok('terraform plan'), /create replacement and then destroy/); await p.ok('terraform apply', oui); await p.etape(3)
    assert(!(await p.etat()).evts.some(e => e.id === 'relay-coupe'), 'le relay ne devait pas couper')
    await p.change('standby/main.tf', [/resource "nova_vm" "probe" \{[\s\S]*?\n\}\n/, await p.indice('block and write:\n\n', '\n\nterraform')])
    await p.ok('terraform apply', oui); await p.etape(4)
  },
  async 9(p) {
    await p.non('terraform plan -destroy', /Instance cannot be destroyed/); await p.non('terraform destroy -auto-approve', /Instance cannot be destroyed/)
    await p.ok('terraform state rm azurerm_storage_account.registers')
    await p.change('demo/main.tf', [/resource "azurerm_storage_account" "registers" \{[\s\S]*?\n\}\n/, ''])
    await p.ok('terraform plan -destroy'); await p.ok('terraform destroy', oui)
    await p.jusqua(async () => (await p.etat()).fini, 'la fin')
  }
}

export const variantes = {
  async 1(p) {
    // Versions figées autrement, variables par l'environnement, plan nommé sans extension, second dossier au lieu d'un workspace.
    await p.change('portal/versions.tf', ['source = "hexaserve/rempart"', 'version = ">= 1.4, < 2.0"\n source = "hexaserve/rempart"'])
    await p.change('portal/main.tf', ['var.welcome_mesage', '"Bonjour"']); await p.change('portal/variables.tf', [/variable "welcome_message"[\s\S]*/, ''])
    await p.ok('terraform init && terraform fmt'); await p.etape(1)
    await p.ok('terraform plan -var="size=B1" -out plan1'); await p.ok('terraform apply plan1'); await p.etape(2)
    await p.ok('mkdir ../portal-training && cp *.tf ../portal-training/ && cd ../portal-training && terraform init && TF_VAR_environment=training terraform apply -auto-approve'); await p.etape(3)
  },
  async 2(p) {
    // Map à la place du set, state mv à la place de moved ; count + zipmap ; locals.
    await p.ecrit('emergency/kiosks.tf', `locals {\n  b = { pediatrics = 4, adults = 4 }\n}\nresource "nova_vm" "kiosks" {\n  for_each  = local.b\n  name      = format("kiosk-%s", each.key)\n  cluster   = "upstairs"\n  vcpus     = 2\n  memory_gb = each.value\n  network   = "vlan-30"\n}\n`)
    await p.ok(`terraform state mv 'nova_vm.kiosk[1]' 'nova_vm.kiosks["pediatrics"]' && terraform state mv 'nova_vm.kiosk[2]' 'nova_vm.kiosks["adults"]' && terraform apply -auto-approve`); await p.etape(1)
    await p.ecrit('emergency/e.tf', `locals {\n  names = ["screen-room-1", "screen-room-2", "screen-bay", "screen-corridor"]\n  salles = ["upstairs", "basement"]\n}\nresource "nova_vm" "mur" {\n  count   = length(local.names)\n  name    = local.names[count.index]\n  cluster = local.salles[count.index % 2]\n}\noutput "screen_addresses" {\n  value = zipmap(nova_vm.mur[*].name, nova_vm.mur[*].ip)\n}\n`)
    await p.ok('terraform apply -auto-approve'); await p.etape(2)
    await p.ecrit('emergency/t.tf', `variable "flows" {\n  type = map(object({ priority = number, port = string, source = string }))\n  validation {\n    condition = alltrue([for f in values(var.flows) : !endswith(f.source, "/0")])\n    error_message = "Trop ouvert."\n  }\n}\ndata "azurerm_resource_group" "rg" {\n  name = "rg-emergency-prod"\n}\nresource "azurerm_network_security_group" "n" {\n  name = "nsg-board"\n  resource_group_name = data.azurerm_resource_group.rg.name\n  location = "francecentral"\n  dynamic "security_rule" {\n    for_each = var.flows\n    iterator = f\n    content {\n      name = "flows-\${f.key}"\n      priority = f.value["priority"]\n      direction = "Inbound"\n      access = "Allow"\n      protocol = "*"\n      source_port_range = "*"\n      destination_port_range = f.value.port\n      source_address_prefix = f.value.source\n      destination_address_prefix = "*"\n    }\n  }\n}\nresource "azurerm_service_plan" "p" {\n  name = "p-board"\n  resource_group_name = data.azurerm_resource_group.rg.name\n  location = data.azurerm_resource_group.rg.location\n  os_type = "Linux"\n  sku_name = "B2"\n}\nresource "azurerm_linux_web_app" "a" {\n  name = "app-emergency-board"\n  resource_group_name = data.azurerm_resource_group.rg.name\n  location = data.azurerm_resource_group.rg.location\n  service_plan_id = azurerm_service_plan.p.id\n  https_only = true\n  site_config {}\n}\noutput "board_url" {\n  value = format("https://%s/", azurerm_linux_web_app.a.default_hostname)\n}\n`)
    await p.ok('terraform apply -auto-approve'); await p.etape(3)
    await p.change('emergency/t.tf', ['sku_name = "B2"', 'sku_name = "B2"\n  lifecycle {\n    postcondition {\n      condition = self.os_type == "Linux"\n      error_message = "Linux seulement."\n    }\n  }'])
    await p.ecrit('emergency/g.tf', `variable "tier" {\n  type = string\n  default = "prod"\n  validation {\n    condition = can(regex("^(prod|staging)$", var.tier))\n    error_message = "prod ou staging."\n  }\n}\ncheck "rg" {\n  data "azurerm_resource_group" "r" {\n    name = "rg-emergency-prod"\n  }\n  assert {\n    condition = data.azurerm_resource_group.r.location == "francecentral"\n    error_message = "Mauvaise région."\n  }\n}\n`)
    await p.ok('terraform apply -auto-approve'); await p.etape(4)
  },
  async 3(p) {
    await p.ok('terraform refresh'); await p.change('gateway/imaging.tf', ['["10.20.8.0/24"]', '[for n in [8, 9] : "10.20.${n}.0/24"]'], [/comment .*/, 'comment = "Scanners A and B to the imaging archive"']); await p.etape(1)
    const id = (await p.api('monde')).objets.rempart_policy.find(o => o.name === 'tmp-oa').id
    await p.non(`terraform import rempart_policy.amb ${id}`, /does not exist/)
    await p.ecrit('gateway/a.tf', `resource "rempart_policy" "amb" {\n  name = "ambulances-board"\n  source = ["10.77.0.0/24"]\n  destination = "10.50.1.0/24"\n  port = 8443\n  comment = "Tablettes des ambulances"\n}\n`)
    await p.ok(`terraform import rempart_policy.amb ${id}`); await p.ok('terraform apply -auto-approve'); await p.etape(2)
    await p.change('gateway/versions.tf', ['required_providers {', 'required_providers {\n    nova = { source = "hexaserve/nova" }\n    azurerm = { source = "hashicorp/azurerm" }'])
    // La VM cite une valeur de la règle : la dépendance est implicite.
    await p.ecrit('gateway/r.tf', `provider "rempart" {\n  alias = "s"\n  site = "south"\n}\nprovider "nova" {}\nprovider "azurerm" {\n  features {}\n}\nresource "rempart_policy" "n" {\n  name = "ambulance-relay"\n  source = ["10.77.0.0/24"]\n  destination = "10.40.0.0/24"\n  port = 8444\n}\nresource "rempart_policy" "s" {\n  provider = rempart.s\n  name = "ambulance-relay"\n  source = ["10.77.0.0/24"]\n  destination = "10.40.0.0/24"\n  port = 8444\n}\nresource "rempart_policy" "pxe" {\n  name = "netboot"\n  source = ["10.40.0.0/24"]\n  destination = "10.20.0.5/32"\n  port = 4011\n}\nresource "nova_vm" "r" {\n  name = "ambulance-relay"\n  cluster = "upstairs"\n  network = "vlan-40"\n  notes = "Règle \${rempart_policy.pxe.id}"\n}\nresource "azurerm_resource_group" "j" {\n  name = "rg-logs"\n  location = "francecentral"\n}\nresource "azurerm_storage_account" "j" {\n  name = "strelaylogs"\n  resource_group_name = azurerm_resource_group.j.name\n  location = "francecentral"\n  account_tier = "Standard"\n  account_replication_type = "ZRS"\n}\n`)
    await p.ok('terraform init && terraform apply -auto-approve'); await p.etape(3)
  },
  async 4(p) {
    const C = `http://127.0.0.1:${p.port}/etat`
    await p.change('core/versions.tf', ['terraform {\n', `terraform {\n  backend "http" {\n    address = "${C}/core"\n    lock_address = "${C}/core"\n    unlock_address = "${C}/core"\n  }\n`])
    await p.ok('terraform init -force-copy'); await p.etape(1)
    await p.ok('terraform force-unlock -force 7d1f0c52-3b6e-4e0b-9a41-5c0de0c0a512')
    await p.ajoute('core/main.tf', `resource "azurerm_subnet" "standby" {\n  name = "snet-standby-core"\n  resource_group_name = azurerm_resource_group.core.name\n  virtual_network_name = azurerm_virtual_network.core.name\n  address_prefixes = [cidrsubnet("10.62.0.0/16", 8, 9)]\n}`)
    await p.ok('terraform apply -auto-approve'); await p.etape(2)
    await p.ok('terraform state pull > ../backup-core.json'); await p.message('stockage-fait')
    await p.change('core/versions.tf', [/\/core"/g, '/core-v2"']); await p.ok('terraform init -reconfigure'); await p.etape(3)
  },
  async 5(p) {
    // Étape 1 identique ; étape 2 avec locals éphémères et bloc renommé.
    await p.change('records/main.tf', ['type        = string', 'type        = string\n  sensitive   = true'], ['nonsensitive(var.db_password)', 'var.db_password'], ['output "connection" {', 'output "connection" {\n  sensitive = true'])
    await p.ok('terraform apply -auto-approve'); await p.ok('terraform output'); await p.manque(/raw value/); await p.ok('terraform output -json'); await p.ok(`terraform state pull | grep -n Springtime > evidence.txt`); await p.etape(1)
    await p.ecrit('records/main.tf', `terraform {\n  required_providers {\n    azurerm = { source = "hashicorp/azurerm" }\n    vault = { source = "hashicorp/vault" }\n  }\n}\nprovider "azurerm" {\n  features {}\n}\nephemeral "vault_kv_secret_v2" "p" {\n  mount = "secret"\n  name = "records/postgres"\n}\nlocals {\n  mdp = ephemeral.vault_kv_secret_v2.p.data.password\n}\nresource "azurerm_resource_group" "records" {\n  name = "rg-records"\n  location = "francecentral"\n}\nresource "azurerm_postgresql_flexible_server" "records" {\n  name = "psql-records"\n  resource_group_name = azurerm_resource_group.records.name\n  location = "francecentral"\n  administrator_login = "adm_records"\n  administrator_password_wo = local.mdp\n  administrator_password_wo_version = 7\n}\n`)
    await p.ok('rm versions.tf secrets.auto.tfvars evidence.txt; terraform init && terraform apply -auto-approve; rm -f *.backup'); await p.etape(2)
    await p.change('records/main.tf', ['wo_version = 7', 'wo_version = 8']); await p.ok('terraform apply -auto-approve'); await p.etape(3)
  },
  async 6(p) {
    // Trois blocs module sans for_each, module dans un autre dossier, contrainte en intervalle.
    await p.ecrit('clinics/briques/network/x.tf', `variable "site" {\n  type = object({ name = string, cidr = string })\n}\nresource "azurerm_resource_group" "g" {\n  name = "rg-clinic-\${var.site.name}"\n  location = "francecentral"\n}\nresource "azurerm_virtual_network" "v" {\n  name = "vnet-clinic-\${var.site.name}"\n  resource_group_name = azurerm_resource_group.g.name\n  location = "francecentral"\n  address_space = [var.site.cidr]\n}\nresource "azurerm_subnet" "s" {\n  name = "snet-desktops"\n  resource_group_name = azurerm_resource_group.g.name\n  virtual_network_name = azurerm_virtual_network.v.name\n  address_prefixes = [replace(var.site.cidr, ".0.0/16", ".1.0/24")]\n}\noutput "tout" {\n  value = { id = azurerm_virtual_network.v.id, rg = azurerm_resource_group.g.name }\n}\n`)
    const mod = (n, c) => `module "${n}" {\n  source = "./briques/network"\n  site = { name = "${n}", cidr = "${c}" }\n}\nmodule "sauv_${n}" {\n  source = "ormelis/backup/azurerm"\n  version = ">= 1.2, < 2.0"\n  site = "${n}"\n  group = module.${n}.tout.rg\n}\n`
    await p.ecrit('clinics/main.tf', mod('tilleuls', '10.71.0.0/16') + mod('verger', '10.72.0.0/16') + mod('canal', '10.73.0.0/16') + `output "networks" {\n  value = [module.tilleuls.tout.id, module.verger.tout.id, module.canal.tout.id]\n}\n`)
    await p.ok('terraform init && for r in resource_group.tilleuls:resource_group.g virtual_network.tilleuls:virtual_network.v subnet.tilleuls:subnet.s; do terraform state mv azurerm_${r%%:*} module.tilleuls.azurerm_${r##*:}; done; terraform apply -auto-approve')
    await p.etape(2); assert(!(await p.etat()).evts.some(e => e.id === 'tilleuls-coupee'))
    await p.ok('terraform get -update && terraform apply -auto-approve'); await p.etape(3)
  },
  async 7(p) {
    // Jeton posé par variable d'environnement, ensemble de variables, taille baissée, mode Local.
    const j = (await p.hcp('jeton/creer')).jeton
    await p.ok(`mkdir -p ~/.terraform.d; echo '{"credentials":{"app.terraform.io":{"token":"${j}"}}}' > ~/.terraform.d/credentials.tfrc.json`)
    await p.hcp('espace/creer', { nom: 'failover-prod', projet: 'prj-storm' })
    await p.change('failover/versions.tf', ['terraform {\n', 'terraform {\n  cloud {\n    organization = "ormelis"\n    workspaces {\n      name = "failover-prod"\n    }\n  }\n']); await p.ok('terraform init'); await p.etape(1)
    await p.hcp('ensemble/creer', { nom: 'Crise', portee: 'prj-storm' }); const v = (await p.api('hcp')).ensembles.at(-1).id
    await p.hcp('var/poser', { ensemble: v, cle: 'crisis_unit', valeur: 'crisis-north', categorie: 'terraform' })
    await p.change('failover/main.tf', ['"P1v3"', '"S1"'], [/service = "crisis-unit"/g, 'service = "crisis-unit", owner = "ops"']); await p.ok('terraform apply -auto-approve'); await p.etape(2)
    await p.ok(`cd ../crisis-network && sed -i 's|standard = .*|&\\n    unit = "10.90.2.0/24"|' main.tf && git commit -qam crisis_unit && git push -q`)
    const r = await p.run('crisis-network', /^(planned|policy_checked)$/); await p.hcp('run/confirmer', { run: r.id }); await p.etape(3)
    await p.hcp('equipe/droit', { equipe: 'apprentices', projet: 'prj-storm', niveau: 'read' }); await p.hcp('espace/source', { espace: 'failover-prod', source: 'crisis-network' })
    await p.hcp('espace/sante', { espace: 'failover-prod', actif: true }); await p.hcp('espace/evaluer', { espace: 'failover-prod' }); await p.jusqua(async () => (await p.api('hcp')).espaces.find(e => e.nom === 'failover-prod').sante.statut === 'derive', 'dérive vue')
    await p.hcp('run/creer', { espace: 'failover-prod' }); const q = await p.run('failover-prod', /^(planned|policy_checked)$/); await p.hcp('run/confirmer', { run: q.id }); await p.etape(4)
    await p.ok('cd ../sensors && terraform init'); await p.hcp('espace/mode', { espace: 'basement-sensors', mode: 'local' })
    await p.non('terraform apply -auto-approve -input=false', /No value for required variable/); await p.ok('terraform apply -auto-approve -var threshold_cm=3'); await p.etape(5)
  },
  async 8(p) {
    await p.ok(`terraform show -json | python3 -c 'import json,sys; [print(r["address"]) for r in json.load(sys.stdin)["values"]["root_module"]["resources"] if r["values"]["cluster"]=="basement"]' > basement.txt`); await p.etape(1)
    await p.ecrit('standby/pf.tf', `resource "rempart_policy" "b" {\n  name = "live-move"\n  source = ["10.20.0.0/24"]\n  destination = "10.20.0.0/24"\n  port = 9000\n}\n`)
    await p.non('TF_LOG_PROVIDER=TRACE TF_LOG_PATH=/home/ops/infra/standby/j.txt terraform apply -auto-approve'); await p.console('rempart/session', { id: 's-881' }); await p.ok('terraform apply -auto-approve'); await p.etape(2)
    // Erreur d'abord : sans create_before_destroy, le tableau s'éteint.
    await p.ok('terraform apply -auto-approve -var relay_room=b'); await p.message('relay-coupe'); await p.manque(/destroys, then creates/)
    await p.change('standby/main.tf', ['default     = "a"', 'default     = "b"'], ['standby = "a"', 'standby = "b"'], ['cluster = local.room[var.relay_room]', 'cluster = local.room[var.relay_room]\n  lifecycle {\n    create_before_destroy = true\n  }']); await p.ok('terraform apply -auto-approve'); await p.etape(3)
    await p.ok('terraform state rm nova_vm.probe'); await p.change('standby/main.tf', [/resource "nova_vm" "probe" \{[\s\S]*?\n\}\n/, '']); await p.etape(4)
  },
  async 9(p) {
    // Erreur : la protection retirée, les registres partent ; l'histoire continue quand même.
    await p.change('demo/main.tf', ['prevent_destroy = true', 'prevent_destroy = false']); await p.ok('terraform destroy -auto-approve'); await p.message('registers-perdus')
    await p.jusqua(async () => (await p.etat()).fini, 'la fin')
  }
}
