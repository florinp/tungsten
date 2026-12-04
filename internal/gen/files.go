package gen

import (
	"fmt"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strings"

	"go.laravel.com/str"
)

// SmokeTest is the data of a resource's generated smoke test.
type SmokeTest struct {
	TestPackage     string
	FactoriesImport string
	TestsImport     string
	Type            string
	Panel           string
	Slug            string
	Table           string
	Required        []string
	Simple          bool
	// Existing is how many records the test's own setup leaves in Table:
	// one when the resource is over users, since the test signs one in.
	Existing int
}

// ResourceTest writes a resource's smoke test.
func ResourceTest(d SmokeTest) ([]byte, error) { return renderGo("resource_test.go.tmpl", d) }

// TestPackage returns the package name the Go files in dir declare, test
// files included, or "feature_test".
func TestPackage(dir string) string {
	files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	for _, path := range files {
		if parsed, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.PackageClauseOnly); err == nil {
			return parsed.Name.Name
		}
	}

	return "feature_test"
}

// ResourceList writes a resources.go file whose Resources list holds
// entry, or nothing when entry is "".
func ResourceList(pkg, modelsImport, entry string) ([]byte, error) {
	return renderGo("resources.go.tmpl", map[string]string{"Package": pkg, "ModelsImport": modelsImport, "Entry": entry})
}

// PanelData is the data of make:tungsten-panel.
type PanelData struct {
	Package, Func, ID, Path, Brand, User, UserImport string
	CustomPath                                       bool
	// Tenant is the tenant model, such as "models.Team", for a panel with
	// tenancy; Pivot is the join table of its users, and TenantKey the
	// pivot's column of the tenant, such as "team_id".
	Tenant, Pivot, TenantKey string
}

// NewPanel returns the data for a panel with ID id, for users of type user,
// such as "models.User", in the app's module.
func NewPanel(pkg, module, id, path, user string) PanelData {
	userPkg, _, _ := strings.Cut(user, ".")
	if path == "" {
		path = "/" + id
	}

	return PanelData{
		Package: pkg, Func: str.Studly(id) + "Panel", ID: id, Path: path, Brand: str.Headline(id),
		User: user, UserImport: module + "/" + userPkg, CustomPath: path != "/"+id,
	}
}

// WithTenant makes d a panel with tenancy over the model tenant, such as
// "Team", in the user model's package.
func (d PanelData) WithTenant(tenant string) PanelData {
	userPkg, _, _ := strings.Cut(d.User, ".")
	_, name, ok := strings.Cut(tenant, ".")
	if !ok {
		name = tenant
	}
	name = str.Studly(name)
	d.Tenant = userPkg + "." + name
	// Laravel names a join table after both models, singular, in
	// alphabetical order.
	pair := []string{str.Snake(name), "user"}
	slices.Sort(pair)
	d.Pivot = pair[0] + "_" + pair[1]
	d.TenantKey = str.Snake(name) + "_id"

	return d
}

// Panel writes a panel constructor.
func Panel(d PanelData) ([]byte, error) { return renderGo("panel.go.tmpl", d) }

// PageData is the data of make:tungsten-page.
type PageData struct {
	Package, Name, Func, Slug, Title, Component string
}

// NewPage returns the data for a page named name, such as "Settings".
func NewPage(pkg, name, reactDir string) PageData {
	name = str.Studly(name)

	return PageData{
		Package: pkg, Name: name, Func: name + "Page", Slug: str.Kebab(name), Title: str.Headline(name),
		Component: strings.Trim(reactDir+"/"+name, "/"),
	}
}

// Page writes a custom page: body is "content", "form" or "react".
func Page(d PageData, body string) ([]byte, error) {
	switch body {
	case "content", "form", "react":
		return renderGo("page_"+body+".go.tmpl", d)
	}

	return nil, fmt.Errorf("gen: no page body %q", body)
}

// PageTSX writes the React page of a react custom page.
func PageTSX(d PageData) ([]byte, error) { return render("page.tsx.tmpl", d) }

// WidgetData is the data of make:tungsten-widget.
type WidgetData struct {
	Package, Name, Func, ID, Key, Title string
	// Table widgets only.
	Model, ModelsImport, Order string
	Columns                    []string
}

// NewWidget returns the data for a widget named name, such as
// "PostsOverview".
func NewWidget(pkg, name string) WidgetData {
	name = str.Studly(name)

	return WidgetData{
		Package: pkg, Name: name, Func: name + "Widget", ID: str.Snake(name), Key: "app." + str.Kebab(name), Title: str.Headline(name),
	}
}

// TableWidget fills in the table widget's columns from model.
func (d *WidgetData) TableWidget(models *Models, model *Model, modelsImport string) {
	d.Model = model.Package + "." + model.Name
	d.ModelsImport = modelsImport
	d.Order = "OrderByDesc(\"id\")"
	g := &resourceGen{models: models, model: model, q: model.Package + "."}
	searchable := 2
	for _, f := range model.Fields {
		if f.Name == "CreatedAt" {
			d.Order = "OrderByDesc(\"created_at\")"
			d.Columns = append(d.Columns, fmt.Sprintf("t.DateTime(%q).Since()", f.JSON))
			continue
		}
		if f.Name == "UpdatedAt" || len(d.Columns) >= 3 {
			continue
		}
		if column := g.columnFor(f, &searchable); column != "" {
			d.Columns = append(d.Columns, strings.TrimSuffix(column, ".Sortable()"))
		}
	}
	if len(d.Columns) == 0 {
		d.Columns = []string{`t.Text("id")`}
	}
}

// Widget writes a widget: kind is "stats", "chart", "table" or "custom".
func Widget(d WidgetData, kind string) ([]byte, error) {
	switch kind {
	case "stats", "chart", "table", "custom":
		return renderGo("widget_"+kind+".go.tmpl", d)
	}

	return nil, fmt.Errorf("gen: no widget kind %q", kind)
}

// WidgetTSX writes the React component of a custom widget.
func WidgetTSX(d WidgetData) ([]byte, error) { return render("widget.tsx.tmpl", d) }
