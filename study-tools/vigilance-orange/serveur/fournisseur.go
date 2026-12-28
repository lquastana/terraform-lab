package main

// Fournisseur Terraform générique : il traduit le catalogue en schéma, puis
// chaque opération en appel HTTP vers le serveur du jeu.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dsschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	ephschema "github.com/hashicorp/terraform-plugin-framework/ephemeral/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	pschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/numberdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

type client struct {
	base, jeton, version, fournisseur, site string
}

type erreurAPI struct {
	Statut int
	Titre  string `json:"titre"`
	Detail string `json:"detail"`
	Cache  string `json:"cache"` // visible seulement dans les journaux DEBUG
}

func (c *client) appel(ctx context.Context, verbe, chemin string, corps any) (map[string]any, *erreurAPI) {
	b, _ := json.Marshal(corps)
	req, _ := http.NewRequestWithContext(ctx, verbe, c.base+"/sim/"+chemin, bytes.NewReader(b))
	req.Header.Set("X-Jeton", c.jeton)
	req.Header.Set("X-Site", c.site)
	req.Header.Set("X-Version", c.version)
	req.Header.Set("X-Atelier", os.Getenv("POSTE_ATELIER"))
	tflog.Debug(ctx, "Sending HTTP Request", map[string]any{"http_method": verbe, "http_path": "/" + chemin, "http_host": c.fournisseur + ".api.ormelis.example"})
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, &erreurAPI{Titre: "API unreachable", Detail: "The simulated platform did not answer. Is the game still running?\n\n" + err.Error()}
	}
	defer r.Body.Close()
	raw, _ := io.ReadAll(r.Body)
	if r.StatusCode >= 300 {
		e := &erreurAPI{Statut: r.StatusCode}
		json.Unmarshal(raw, e)
		champs := map[string]any{"http_status": r.StatusCode}
		if e.Cache != "" {
			champs["http_body"] = e.Cache
		} else {
			champs["http_body"] = e.Detail
		}
		tflog.Debug(ctx, "Received HTTP Response", champs)
		return nil, e
	}
	tflog.Debug(ctx, "Received HTTP Response", map[string]any{"http_status": r.StatusCode})
	m := map[string]any{}
	json.Unmarshal(raw, &m)
	return m, nil
}

// ---- conversions ----

func versGo(v tftypes.Value) any {
	if v.IsNull() || !v.IsKnown() {
		return nil
	}
	t := v.Type()
	switch {
	case t.Is(tftypes.String):
		var s string
		v.As(&s)
		return s
	case t.Is(tftypes.Bool):
		var b bool
		v.As(&b)
		return b
	case t.Is(tftypes.Number):
		f := big.NewFloat(0)
		v.As(&f)
		x, _ := f.Float64()
		return x
	}
	switch t.(type) {
	case tftypes.List, tftypes.Set, tftypes.Tuple:
		var l []tftypes.Value
		v.As(&l)
		out := []any{}
		for _, e := range l {
			out = append(out, versGo(e))
		}
		return out
	default:
		m := map[string]tftypes.Value{}
		v.As(&m)
		out := map[string]any{}
		for k, e := range m {
			out[k] = versGo(e)
		}
		return out
	}
}

func versTF(t tftypes.Type, v any) tftypes.Value {
	if v == nil {
		return tftypes.NewValue(t, nil)
	}
	switch {
	case t.Is(tftypes.String):
		return tftypes.NewValue(t, fmt.Sprint(v))
	case t.Is(tftypes.Bool):
		b, _ := v.(bool)
		return tftypes.NewValue(t, b)
	case t.Is(tftypes.Number):
		switch n := v.(type) {
		case float64:
			return tftypes.NewValue(t, big.NewFloat(n))
		case int:
			return tftypes.NewValue(t, big.NewFloat(float64(n)))
		}
	}
	switch tt := t.(type) {
	case tftypes.List:
		out := []tftypes.Value{}
		for _, e := range v.([]any) {
			out = append(out, versTF(tt.ElementType, e))
		}
		return tftypes.NewValue(t, out)
	case tftypes.Set:
		out := []tftypes.Value{}
		for _, e := range v.([]any) {
			out = append(out, versTF(tt.ElementType, e))
		}
		return tftypes.NewValue(t, out)
	case tftypes.Map:
		out := map[string]tftypes.Value{}
		for k, e := range v.(map[string]any) {
			out[k] = versTF(tt.ElementType, e)
		}
		return tftypes.NewValue(t, out)
	case tftypes.Object:
		m, _ := v.(map[string]any)
		out := map[string]tftypes.Value{}
		for k, et := range tt.AttributeTypes {
			out[k] = versTF(et, m[k])
		}
		return tftypes.NewValue(t, out)
	}
	return tftypes.NewValue(t, nil)
}

// ---- schémas ----

func typeAttr(t string) attr.Type {
	switch t {
	case "number":
		return types.NumberType
	case "bool":
		return types.BoolType
	case "list":
		return types.ListType{ElemType: types.StringType}
	case "map":
		return types.MapType{ElemType: types.StringType}
	}
	return types.StringType
}

func attributRes(c Champ) schema.Attribute {
	req, opt, comp := c.Mode == "R", strings.HasPrefix(c.Mode, "O"), strings.HasSuffix(c.Mode, "C") || c.Def != nil
	figé := c.Mode == "C"
	switch c.T {
	case "number":
		a := schema.NumberAttribute{Required: req, Optional: opt, Computed: comp, Sensitive: c.Sens, WriteOnly: c.WO, Description: c.Desc}
		if c.Def != nil {
			a.Default = numberdefault.StaticBigFloat(big.NewFloat(float64(c.Def.(int))))
		}
		return a
	case "bool":
		a := schema.BoolAttribute{Required: req, Optional: opt, Computed: comp, Description: c.Desc}
		if c.Def != nil {
			a.Default = booldefault.StaticBool(c.Def.(bool))
		}
		if c.Force {
			a.PlanModifiers = []planmodifier.Bool{boolplanmodifier.RequiresReplace()}
		}
		return a
	case "list":
		a := schema.ListAttribute{ElementType: types.StringType, Required: req, Optional: opt, Computed: comp, Description: c.Desc}
		if c.Force {
			a.PlanModifiers = []planmodifier.List{listplanmodifier.RequiresReplace()}
		}
		return a
	case "map":
		return schema.MapAttribute{ElementType: types.StringType, Required: req, Optional: opt, Computed: comp, Sensitive: c.Sens, Description: c.Desc}
	}
	a := schema.StringAttribute{Required: req, Optional: opt, Computed: comp, Sensitive: c.Sens, WriteOnly: c.WO, Description: c.Desc}
	if c.Def != nil {
		a.Default = stringdefault.StaticString(c.Def.(string))
	}
	if c.Force {
		a.PlanModifiers = append(a.PlanModifiers, stringplanmodifier.RequiresReplace())
	}
	if figé {
		a.PlanModifiers = append(a.PlanModifiers, stringplanmodifier.UseStateForUnknown())
	}
	return a
}

type nbBlocs struct {
	nom      string
	min, max int
}

func (n nbBlocs) Description(context.Context) string         { return "" }
func (n nbBlocs) MarkdownDescription(context.Context) string { return "" }
func (n nbBlocs) verifie(nb int, inconnu bool, p path.Path, d *diag.Diagnostics) {
	if inconnu {
		return
	}
	if nb < n.min {
		d.AddError(fmt.Sprintf("Insufficient %s blocks", n.nom), fmt.Sprintf("At least %d %q blocks are required.", n.min, n.nom))
	}
	if n.max > 0 && nb > n.max {
		d.AddAttributeError(p, fmt.Sprintf("Too many %s blocks", n.nom), fmt.Sprintf("No more than %d %q blocks are allowed", n.max, n.nom))
	}
}
func (n nbBlocs) ValidateList(_ context.Context, r validator.ListRequest, s *validator.ListResponse) {
	n.verifie(len(r.ConfigValue.Elements()), r.ConfigValue.IsUnknown(), r.Path, &s.Diagnostics)
}

func versionOK(c Champ, v string) bool { return c.V == "" || strings.HasPrefix(v, c.V+".") }

func schemaRessource(t Type, version string) schema.Schema {
	s := schema.Schema{Description: t.Desc, Attributes: map[string]schema.Attribute{}, Blocks: map[string]schema.Block{}}
	for _, c := range t.Champs {
		if !versionOK(c, version) {
			continue
		}
		if c.T == "bloc" {
			sous := map[string]schema.Attribute{}
			for _, x := range c.Bloc {
				sous[x.Nom] = attributRes(x)
			}
			obj := schema.NestedBlockObject{Attributes: sous}
			if c.Max == 1 {
				s.Blocks[c.Nom] = schema.ListNestedBlock{NestedObject: obj, Validators: []validator.List{nbBlocs{c.Nom, c.Min, c.Max}}}
			} else {
				s.Blocks[c.Nom] = schema.SetNestedBlock{NestedObject: obj}
			}
			continue
		}
		s.Attributes[c.Nom] = attributRes(c)
	}
	return s
}

// ---- fournisseur ----

type prov struct {
	f       *Fournisseur
	version string
}

func (p *prov) Metadata(_ context.Context, _ provider.MetadataRequest, r *provider.MetadataResponse) {
	r.TypeName, r.Version = p.f.Nom, p.version
}

func (p *prov) Schema(_ context.Context, _ provider.SchemaRequest, r *provider.SchemaResponse) {
	r.Schema = pschema.Schema{Description: p.f.Desc, Attributes: map[string]pschema.Attribute{}, Blocks: map[string]pschema.Block{}}
	for _, c := range p.f.Config {
		if c.T == "bloc" {
			r.Schema.Blocks[c.Nom] = pschema.ListNestedBlock{NestedObject: pschema.NestedBlockObject{Attributes: map[string]pschema.Attribute{}}, Validators: []validator.List{nbBlocs{c.Nom, c.Min, c.Max}}}
		} else {
			r.Schema.Attributes[c.Nom] = pschema.StringAttribute{Optional: true, Sensitive: c.Sens, Description: c.Desc}
		}
	}
}

func (p *prov) Configure(ctx context.Context, q provider.ConfigureRequest, r *provider.ConfigureResponse) {
	conf, _ := versGo(q.Config.Raw).(map[string]any)
	c := &client{base: os.Getenv("POSTE_API"), jeton: os.Getenv("POSTE_JETON"), version: p.version, fournisseur: p.f.Nom, site: "north"}
	if s, ok := conf["site"].(string); ok && s != "" {
		if s != "north" && s != "south" {
			r.Diagnostics.AddAttributeError(path.Root("site"), "Unknown appliance", fmt.Sprintf("No Rempart appliance is registered for site %q. Expected \"north\" or \"south\".", s))
			return
		}
		c.site = s
	}
	if p.f.Nom == "azurerm" && conf["subscription_id"] == nil && os.Getenv("ARM_SUBSCRIPTION_ID") == "" {
		r.Diagnostics.AddError("`subscription_id` is a required provider property when performing a plan/apply operation", "")
		return
	}
	if p.f.Nom == "vault" && conf["token"] == nil && os.Getenv("VAULT_TOKEN") == "" {
		r.Diagnostics.AddError("no vault token set on Client", "Set VAULT_TOKEN in the environment where Terraform runs, or the token argument of the provider block.")
		return
	}
	r.ResourceData, r.DataSourceData, r.EphemeralResourceData = c, c, c
}

func (p *prov) Resources(context.Context) []func() resource.Resource {
	var out []func() resource.Resource
	for _, t := range p.f.Types {
		if !t.SansRessource {
			out = append(out, func() resource.Resource { return &res{t: t, v: p.version} })
		}
	}
	return out
}
func (p *prov) DataSources(context.Context) []func() datasource.DataSource {
	var out []func() datasource.DataSource
	for _, t := range p.f.Types {
		if len(t.Data) > 0 {
			out = append(out, func() datasource.DataSource { return &data{t: t, v: p.version} })
		}
	}
	return out
}
func (p *prov) EphemeralResources(context.Context) []func() ephemeral.EphemeralResource {
	var out []func() ephemeral.EphemeralResource
	for _, t := range p.f.Types {
		if len(t.Eph) > 0 {
			out = append(out, func() ephemeral.EphemeralResource { return &eph{t: t} })
		}
	}
	return out
}

// ---- ressource ----

type res struct {
	t Type
	v string
	c *client
}

func (r *res) Metadata(_ context.Context, _ resource.MetadataRequest, s *resource.MetadataResponse) {
	s.TypeName = r.t.Nom
}
func (r *res) Schema(_ context.Context, _ resource.SchemaRequest, s *resource.SchemaResponse) {
	s.Schema = schemaRessource(r.t, r.v)
}
func (r *res) Configure(_ context.Context, q resource.ConfigureRequest, s *resource.ConfigureResponse) {
	if q.ProviderData != nil {
		r.c = q.ProviderData.(*client)
	}
}

func erreur(d *diag.Diagnostics, verbe string, t string, nom any, e *erreurAPI) {
	titre := e.Titre
	if titre == "" {
		titre = fmt.Sprintf("%s %s (%v): unexpected status %d", verbe, t, nom, e.Statut)
	}
	d.AddError(titre, e.Detail)
}

func (r *res) avecSecrets(m map[string]any, conf tftypes.Value) map[string]any {
	c, _ := versGo(conf).(map[string]any)
	for _, ch := range r.t.Champs {
		if ch.WO && c != nil {
			m[ch.Nom] = c[ch.Nom]
		}
	}
	return m
}

func (r *res) sansSecrets(m map[string]any) map[string]any {
	for _, ch := range r.t.Champs {
		if ch.WO {
			m[ch.Nom] = nil
		}
	}
	return m
}

func (r *res) Create(ctx context.Context, q resource.CreateRequest, s *resource.CreateResponse) {
	m := r.avecSecrets(versGo(q.Plan.Raw).(map[string]any), q.Config.Raw)
	o, e := r.c.appel(ctx, "POST", r.t.Nom, m)
	if e != nil {
		erreur(&s.Diagnostics, "creating", r.t.Nom, m["name"], e)
		return
	}
	s.State.Raw = versTF(q.Plan.Raw.Type(), r.sansSecrets(o))
}

func (r *res) Read(ctx context.Context, q resource.ReadRequest, s *resource.ReadResponse) {
	m := versGo(q.State.Raw).(map[string]any)
	o, e := r.c.appel(ctx, "GET", r.t.Nom+"?id="+fmt.Sprint(m["id"]), nil)
	if e != nil {
		if e.Statut == 404 {
			s.State.RemoveResource(ctx)
			return
		}
		erreur(&s.Diagnostics, "reading", r.t.Nom, m["name"], e)
		return
	}
	s.State.Raw = versTF(q.State.Raw.Type(), r.sansSecrets(o))
}

func (r *res) Update(ctx context.Context, q resource.UpdateRequest, s *resource.UpdateResponse) {
	m := r.avecSecrets(versGo(q.Plan.Raw).(map[string]any), q.Config.Raw)
	avant := versGo(q.State.Raw).(map[string]any)
	m["id"] = avant["id"]
	o, e := r.c.appel(ctx, "PUT", r.t.Nom, m)
	if e != nil {
		erreur(&s.Diagnostics, "updating", r.t.Nom, m["name"], e)
		return
	}
	s.State.Raw = versTF(q.Plan.Raw.Type(), r.sansSecrets(o))
}

func (r *res) Delete(ctx context.Context, q resource.DeleteRequest, s *resource.DeleteResponse) {
	m := versGo(q.State.Raw).(map[string]any)
	if _, e := r.c.appel(ctx, "DELETE", r.t.Nom+"?id="+fmt.Sprint(m["id"]), nil); e != nil && e.Statut != 404 {
		erreur(&s.Diagnostics, "deleting", r.t.Nom, m["name"], e)
	}
}

func (r *res) ImportState(ctx context.Context, q resource.ImportStateRequest, s *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), q, s)
}

// ---- source de données ----

type data struct {
	t Type
	v string
	c *client
}

func contient(l []string, x string) bool {
	for _, e := range l {
		if e == x {
			return true
		}
	}
	return false
}

func (r *data) Metadata(_ context.Context, _ datasource.MetadataRequest, s *datasource.MetadataResponse) {
	s.TypeName = r.t.Nom
}
func (r *data) Schema(_ context.Context, _ datasource.SchemaRequest, s *datasource.SchemaResponse) {
	s.Schema = dsschema.Schema{Description: r.t.Desc, Attributes: map[string]dsschema.Attribute{}}
	for _, c := range r.t.Champs {
		if c.T == "bloc" || c.WO || !versionOK(c, r.v) {
			continue
		}
		req := contient(r.t.Data, c.Nom)
		switch c.T {
		case "list":
			s.Schema.Attributes[c.Nom] = dsschema.ListAttribute{ElementType: types.StringType, Required: req, Computed: !req, Sensitive: c.Sens}
		case "map":
			s.Schema.Attributes[c.Nom] = dsschema.MapAttribute{ElementType: types.StringType, Required: req, Computed: !req, Sensitive: c.Sens}
		case "number":
			s.Schema.Attributes[c.Nom] = dsschema.NumberAttribute{Required: req, Computed: !req}
		case "bool":
			s.Schema.Attributes[c.Nom] = dsschema.BoolAttribute{Required: req, Computed: !req}
		default:
			s.Schema.Attributes[c.Nom] = dsschema.StringAttribute{Required: req, Computed: !req, Sensitive: c.Sens}
		}
	}
}
func (r *data) Configure(_ context.Context, q datasource.ConfigureRequest, s *datasource.ConfigureResponse) {
	if q.ProviderData != nil {
		r.c = q.ProviderData.(*client)
	}
}
func (r *data) Read(ctx context.Context, q datasource.ReadRequest, s *datasource.ReadResponse) {
	m := versGo(q.Config.Raw).(map[string]any)
	o, e := r.c.appel(ctx, "POST", r.t.Nom+"/lecture", m)
	if e != nil {
		erreur(&s.Diagnostics, "reading", r.t.Nom, m["name"], e)
		return
	}
	s.State.Raw = versTF(q.Config.Raw.Type(), o)
}

// ---- ressource éphémère ----

type eph struct {
	t Type
	c *client
}

func (r *eph) Metadata(_ context.Context, _ ephemeral.MetadataRequest, s *ephemeral.MetadataResponse) {
	s.TypeName = r.t.Nom
}
func (r *eph) Schema(_ context.Context, _ ephemeral.SchemaRequest, s *ephemeral.SchemaResponse) {
	s.Schema = ephschema.Schema{Description: r.t.Desc, Attributes: map[string]ephschema.Attribute{}}
	for _, c := range r.t.Champs {
		req := contient(r.t.Eph, c.Nom)
		switch c.T {
		case "map":
			s.Schema.Attributes[c.Nom] = ephschema.MapAttribute{ElementType: types.StringType, Required: req, Computed: !req, Sensitive: c.Sens}
		case "number":
			s.Schema.Attributes[c.Nom] = ephschema.NumberAttribute{Required: req, Computed: !req}
		default:
			s.Schema.Attributes[c.Nom] = ephschema.StringAttribute{Required: req, Computed: !req, Sensitive: c.Sens}
		}
	}
}
func (r *eph) Configure(_ context.Context, q ephemeral.ConfigureRequest, s *ephemeral.ConfigureResponse) {
	if q.ProviderData != nil {
		r.c = q.ProviderData.(*client)
	}
}
func (r *eph) Open(ctx context.Context, q ephemeral.OpenRequest, s *ephemeral.OpenResponse) {
	m := versGo(q.Config.Raw).(map[string]any)
	o, e := r.c.appel(ctx, "POST", r.t.Nom+"/lecture", m)
	if e != nil {
		erreur(&s.Diagnostics, "opening", r.t.Nom, m["name"], e)
		return
	}
	s.Result.Raw = versTF(q.Config.Raw.Type(), o)
	s.RenewAt = time.Time{}
}

func lanceFournisseur(nomFichier string) {
	// terraform-provider-rempart_v1.4.2
	reste := strings.TrimPrefix(nomFichier, "terraform-provider-")
	nom, version, _ := strings.Cut(reste, "_v")
	f := trouveFournisseur(nom)
	if f == nil {
		fmt.Fprintln(os.Stderr, "unknown provider:", nomFichier)
		os.Exit(1)
	}
	err := providerserver.Serve(context.Background(), func() provider.Provider { return &prov{f: f, version: version} }, providerserver.ServeOpts{Address: "registry.terraform.io/" + f.Source})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
