package main

// Catalogue des ressources simulées. Le même tableau sert au fournisseur
// (schéma Terraform), au monde (contrôles) et à la documentation du jeu.
//
// Les noms et arguments « azurerm » et « vault » reprennent ceux des vrais
// fournisseurs, en version réduite. « rempart » et « nova » sont inventés.

type Champ struct {
	Nom   string
	T     string // string number bool list set map (de chaînes), bloc
	Mode  string // R obligatoire, O optionnel, C calculé, OC optionnel et calculé
	Force bool   // change => remplacement
	Sens  bool
	WO    bool // write-only
	Def   any
	Desc  string
	Bloc  []Champ // sous-champs si T == "bloc"
	Min   int
	Max   int
	// limites de version du fournisseur : "1" = seulement v1, "2" = seulement v2
	V string
}

type Type struct {
	Nom           string
	Desc          string
	Champs        []Champ
	Data          []string // champs à fournir pour la source de données (vide = pas de data)
	Eph           []string // idem pour une ressource éphémère
	SansRessource bool
	Exemple       string
}

type Fournisseur struct {
	Nom      string
	Source   string
	Versions []string
	Desc     string
	Config   []Champ
	Types    []Type
	Exemple  string
}

func id() Champ {
	return Champ{Nom: "id", T: "string", Mode: "C", Desc: "ID assigned by the platform."}
}

var tags = Champ{Nom: "tags", T: "map", Mode: "O", Desc: "Tags, as a map of strings."}

func az(ch ...Champ) []Champ {
	base := []Champ{id(), {Nom: "name", T: "string", Mode: "R", Force: true, Desc: "Name of the resource. Changing it forces a replacement."}}
	return append(base, ch...)
}

var rg = Champ{Nom: "resource_group_name", T: "string", Mode: "R", Force: true, Desc: "Name of the resource group that contains it."}
var loc = Champ{Nom: "location", T: "string", Mode: "R", Force: true, Desc: "Azure region, for example francecentral."}

var fournisseurs = []Fournisseur{
	{
		Nom: "azurerm", Source: "hashicorp/azurerm", Versions: []string{"4.48.0", "4.52.0"},
		Desc:   "Manages Azure cloud resources. The features block is required, even when empty.",
		Config: []Champ{{Nom: "subscription_id", T: "string", Mode: "O", Desc: "Subscription; if not set, the ARM_SUBSCRIPTION_ID environment variable (already defined on your workstation)."}, {Nom: "features", T: "bloc", Min: 1, Max: 1, Desc: "Provider settings. Required, can stay empty."}},
		Exemple: `provider "azurerm" {
  features {}
}`,
		Types: []Type{
			{Nom: "azurerm_resource_group", Desc: "A resource group: the box that contains the others.", Champs: az(loc, tags), Data: []string{"name"},
				Exemple: `resource "azurerm_resource_group" "example" {
  name     = "rg-example"
  location = "francecentral"
}`},
			{Nom: "azurerm_virtual_network", Desc: "A virtual network.", Champs: az(rg, loc, Champ{Nom: "address_space", T: "list", Mode: "R", Desc: "Address ranges, a list of CIDR blocks."}, tags), Data: []string{"name", "resource_group_name"},
				Exemple: `resource "azurerm_virtual_network" "example" {
  name                = "vnet-example"
  resource_group_name = azurerm_resource_group.example.name
  location            = azurerm_resource_group.example.location
  address_space       = ["10.50.0.0/16"]
}`},
			{Nom: "azurerm_subnet", Desc: "A subnet inside a virtual network.", Champs: az(rg, Champ{Nom: "virtual_network_name", T: "string", Mode: "R", Force: true, Desc: "Parent virtual network."}, Champ{Nom: "address_prefixes", T: "list", Mode: "R", Desc: "Ranges of the subnet, inside those of the network."}), Data: []string{"name", "virtual_network_name", "resource_group_name"},
				Exemple: `resource "azurerm_subnet" "example" {
  name                 = "snet-example"
  resource_group_name  = azurerm_resource_group.example.name
  virtual_network_name = azurerm_virtual_network.example.name
  address_prefixes     = ["10.50.1.0/24"]
}`},
			{Nom: "azurerm_network_security_group", Desc: "A network security group.", Champs: az(rg, loc, tags, Champ{Nom: "security_rule", T: "bloc", Desc: "One rule. Repeatable block: as many blocks as rules.", Bloc: []Champ{
				{Nom: "name", T: "string", Mode: "R"}, {Nom: "priority", T: "number", Mode: "R", Desc: "From 100 to 4096, unique in the group."},
				{Nom: "direction", T: "string", Mode: "R", Desc: "Inbound or Outbound."}, {Nom: "access", T: "string", Mode: "R", Desc: "Allow or Deny."},
				{Nom: "protocol", T: "string", Mode: "R", Desc: "Tcp, Udp or *."}, {Nom: "source_port_range", T: "string", Mode: "O"}, {Nom: "destination_port_range", T: "string", Mode: "O"},
				{Nom: "source_address_prefix", T: "string", Mode: "O"}, {Nom: "destination_address_prefix", T: "string", Mode: "O"}}}),
				Exemple: `resource "azurerm_network_security_group" "example" {
  name                = "nsg-example"
  resource_group_name = azurerm_resource_group.example.name
  location            = azurerm_resource_group.example.location

  security_rule {
    name                       = "https"
    priority                   = 100
    direction                  = "Inbound"
    access                     = "Allow"
    protocol                   = "Tcp"
    source_port_range          = "*"
    destination_port_range     = "443"
    source_address_prefix      = "10.0.0.0/8"
    destination_address_prefix = "*"
  }
}`},
			{Nom: "azurerm_service_plan", Desc: "The compute capacity that hosts web applications.", Champs: az(rg, loc, Champ{Nom: "os_type", T: "string", Mode: "R", Force: true, Desc: "Linux or Windows."}, Champ{Nom: "sku_name", T: "string", Mode: "R", Desc: "Size: B1, S1, P1v3, P2v3…"}, tags),
				Exemple: `resource "azurerm_service_plan" "example" {
  name                = "plan-example"
  resource_group_name = azurerm_resource_group.example.name
  location            = azurerm_resource_group.example.location
  os_type             = "Linux"
  sku_name            = "B1"
}`},
			{Nom: "azurerm_linux_web_app", Desc: "A Linux web application.", Champs: az(rg, loc, Champ{Nom: "service_plan_id", T: "string", Mode: "R", Desc: "ID of the azurerm_service_plan."}, Champ{Nom: "https_only", T: "bool", Mode: "O", Def: false}, Champ{Nom: "app_settings", T: "map", Mode: "O", Desc: "Settings passed to the application."}, tags, Champ{Nom: "default_hostname", T: "string", Mode: "C", Desc: "Public host name, for example app-example.azurewebsites.net."}, Champ{Nom: "site_config", T: "bloc", Min: 1, Max: 1, Desc: "Required, can stay empty.", Bloc: []Champ{{Nom: "always_on", T: "bool", Mode: "O"}, {Nom: "minimum_tls_version", T: "string", Mode: "O"}}}),
				Exemple: `resource "azurerm_linux_web_app" "example" {
  name                = "app-example"
  resource_group_name = azurerm_resource_group.example.name
  location            = azurerm_resource_group.example.location
  service_plan_id     = azurerm_service_plan.example.id
  https_only          = true

  site_config {}
}`},
			{Nom: "azurerm_storage_account", Desc: "A storage account. Its name: 3 to 24 characters, lowercase letters and digits only.", Champs: az(rg, loc, Champ{Nom: "account_tier", T: "string", Mode: "R", Force: true, Desc: "Standard or Premium."}, Champ{Nom: "account_replication_type", T: "string", Mode: "R", Desc: "LRS, ZRS, GRS…"}, Champ{Nom: "min_tls_version", T: "string", Mode: "O", Def: "TLS1_2"}, tags, Champ{Nom: "primary_blob_endpoint", T: "string", Mode: "C"}), Data: []string{"name", "resource_group_name"},
				Exemple: `resource "azurerm_storage_account" "example" {
  name                     = "stexemple"
  resource_group_name      = azurerm_resource_group.example.name
  location                 = azurerm_resource_group.example.location
  account_tier             = "Standard"
  account_replication_type = "LRS"
}`},
			{Nom: "azurerm_postgresql_flexible_server", Desc: "A managed PostgreSQL server. The password is given either through administrator_password (kept in the state) or through administrator_password_wo (write-only: never written to the plan or the state), which is changed by increasing administrator_password_wo_version.", Champs: az(rg, loc, Champ{Nom: "version", T: "string", Mode: "O", Def: "16"}, Champ{Nom: "administrator_login", T: "string", Mode: "R", Force: true}, Champ{Nom: "administrator_password", T: "string", Mode: "O", Sens: true}, Champ{Nom: "administrator_password_wo", T: "string", Mode: "O", WO: true, Desc: "Write-only: accepts an ephemeral value."}, Champ{Nom: "administrator_password_wo_version", T: "number", Mode: "O", Desc: "Increase it so that Terraform sends the password again."}, Champ{Nom: "sku_name", T: "string", Mode: "O", Def: "B_Standard_B1ms"}, Champ{Nom: "storage_mb", T: "number", Mode: "O", Def: 32768}, tags, Champ{Nom: "fqdn", T: "string", Mode: "C"}),
				Exemple: `resource "azurerm_postgresql_flexible_server" "example" {
  name                              = "psql-example"
  resource_group_name               = azurerm_resource_group.example.name
  location                          = azurerm_resource_group.example.location
  administrator_login               = "admin_example"
  administrator_password_wo         = ephemeral.vault_kv_secret_v2.example.data["password"]
  administrator_password_wo_version = 1
}`},
		},
	},
	{
		Nom: "rempart", Source: "hexaserve/rempart", Versions: []string{"1.4.2", "1.5.0", "2.0.0"},
		Desc:   "Drives Rempart firewalls, one appliance per site. From 2.0, the port argument becomes the ports list and the appliance must speak API v2.",
		Config: []Champ{{Nom: "site", T: "string", Mode: "O", Desc: "Target appliance: north (default) or south. One provider = one appliance; for two sites, declare a second block with an alias."}},
		Exemple: `provider "rempart" {
  site = "north"
}

provider "rempart" {
  alias = "south"
  site  = "south"
}

resource "rempart_policy" "to_south" {
  provider = rempart.south
  # …
}`,
		Types: []Type{
			{Nom: "rempart_policy", Desc: "A filtering rule. Import: terraform import rempart_policy.x <id>, the ID is shown in the firewall console (e.g. fw-north-107).", Champs: []Champ{id(),
				{Nom: "name", T: "string", Mode: "R", Desc: "Name of the rule, unique on the appliance."}, {Nom: "source", T: "list", Mode: "R", Desc: "Source networks, a list of CIDR blocks."}, {Nom: "destination", T: "string", Mode: "R", Desc: "Target network or machine, as a CIDR block."},
				{Nom: "protocol", T: "string", Mode: "O", Def: "tcp"}, {Nom: "port", T: "number", Mode: "R", V: "1", Desc: "Destination port (provider 1.x)."}, {Nom: "ports", T: "list", Mode: "R", V: "2", Desc: "Destination ports (provider 2.x)."},
				{Nom: "action", T: "string", Mode: "O", Def: "accept", Desc: "accept or deny."}, {Nom: "comment", T: "string", Mode: "O"}, {Nom: "site", T: "string", Mode: "C", Desc: "Appliance that carries the rule."}},
				Exemple: `resource "rempart_policy" "example" {
  name        = "example-https"
  source      = ["10.20.0.0/24"]
  destination = "10.50.1.10/32"
  port        = 443
  comment     = "Why this rule exists"
}`},
		},
	},
	{
		Nom: "nova", Source: "hexaserve/nova", Versions: []string{"3.1.0"},
		Desc:    "Drives the Nova hypervisor: virtual machines in the on-site rooms.",
		Exemple: `provider "nova" {}`,
		Types: []Type{
			{Nom: "nova_vm", Desc: "A virtual machine. Changing name or cluster forces a replacement. Import: terraform import nova_vm.x <id>, the ID is shown in the hypervisor console (e.g. vm-2041).", Champs: []Champ{id(),
				{Nom: "name", T: "string", Mode: "R", Force: true}, {Nom: "cluster", T: "string", Mode: "R", Force: true, Desc: "basement (server room below) or upstairs (2nd floor room)."}, {Nom: "vcpus", T: "number", Mode: "O", Def: 2}, {Nom: "memory_gb", T: "number", Mode: "O", Def: 4},
				{Nom: "network", T: "string", Mode: "O", Def: "vlan-20", Desc: "Network of the machine."}, {Nom: "notes", T: "string", Mode: "O"}, {Nom: "ip", T: "string", Mode: "C"}, {Nom: "host", T: "string", Mode: "C", Desc: "Physical host that runs it."}},
				Data: []string{"name"},
				Exemple: `resource "nova_vm" "example" {
  name      = "vm-example"
  cluster   = "upstairs"
  vcpus     = 2
  memory_gb = 4
}`},
		},
	},
	{
		Nom: "vault", Source: "hashicorp/vault", Versions: []string{"5.4.0"},
		Desc:    "Reads secrets from Vault. The token comes from the VAULT_TOKEN environment variable (already defined on your workstation).",
		Config:  []Champ{{Nom: "address", T: "string", Mode: "O", Desc: "Address of the server; if not set, VAULT_ADDR."}, {Nom: "token", T: "string", Mode: "O", Sens: true}},
		Exemple: `provider "vault" {}`,
		Types: []Type{
			{Nom: "vault_kv_secret_v2", SansRessource: true, Desc: "Reads a key/value secret. Exists as data (the value ends up in the state) and as ephemeral (the value is written nowhere).", Champs: []Champ{{Nom: "id", T: "string", Mode: "C"}, {Nom: "mount", T: "string", Mode: "R", Desc: "Mount point, for example secret."}, {Nom: "name", T: "string", Mode: "R", Desc: "Path of the secret."}, {Nom: "data", T: "map", Mode: "C", Sens: true, Desc: "The values: data[\"password\"]."}, {Nom: "version", T: "number", Mode: "C"}},
				Data: []string{"mount", "name"}, Eph: []string{"mount", "name"},
				Exemple: `ephemeral "vault_kv_secret_v2" "example" {
  mount = "secret"
  name  = "path/to/secret"
}`},
		},
	},
}

func trouveFournisseur(nom string) *Fournisseur {
	for i := range fournisseurs {
		if fournisseurs[i].Nom == nom {
			return &fournisseurs[i]
		}
	}
	return nil
}

func trouveType(nom string) *Type {
	for i := range fournisseurs {
		for j := range fournisseurs[i].Types {
			if fournisseurs[i].Types[j].Nom == nom {
				return &fournisseurs[i].Types[j]
			}
		}
	}
	return nil
}
