package tungsten

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/schema"
	"go.laravel.com/str"

	"github.com/florinp/tungsten/internal/gen"
	"github.com/florinp/tungsten/panel"
)

// The make:tungsten-* commands write Go and TSX files the developer then
// owns (subsystems/console-generators.md). They never overwrite a file
// without --force and never edit bootstrap/app.go: they print the line
// that registers what they wrote (Q8).

// generator holds what every generator needs: the app's directory, module
// path and target package.
type generator struct {
	dir    string
	force  bool
	pkgDir string
}

func (g *generator) flags(flags *flag.FlagSet) {
	flags.StringVar(&g.pkgDir, "dir", "admin", "the directory, from the app's root, to write the Go file to")
	flags.BoolVar(&g.force, "force", false, "replace files that exist")
}

func (g *generator) start(ctx context.Context) (module, pkg string, err error) {
	g.dir = config.From(ctx).App.BasePath
	if g.dir == "" {
		if g.dir, err = os.Getwd(); err != nil {
			return "", "", err
		}
	}
	if module, err = gen.ModulePath(g.dir); err != nil {
		return "", "", err
	}

	return module, gen.PackageName(g.path(g.pkgDir)), nil
}

// path returns the absolute path of rel, a slash-separated path from the
// app's root.
func (g *generator) path(rel string) string { return filepath.Join(g.dir, filepath.FromSlash(rel)) }

// write creates rel and reports it.
func (g *generator) write(out *console.Console, rel string, data []byte) error {
	if err := gen.Create(g.path(rel), data, g.force); err != nil {
		return err
	}
	out.Success("Created " + rel)

	return nil
}

func modelArg(name string) laravel.Argument {
	return laravel.Argument{Name: name, Description: "the name, such as " + map[string]string{"Model": "Post", "Name": "Settings", "ID": "admin"}[name], Required: true}
}

// MakeResourceCommand is `laravel make:tungsten-resource Model`: it writes a
// resource definition for a model, with a field and a column for each of
// the model's fields, and a smoke test.
type MakeResourceCommand struct {
	generator
	models   string
	panel    string
	empty    bool
	view     bool
	simple   bool
	fromDB   bool
	register bool
	noTest   bool
}

func (*MakeResourceCommand) Name() string { return "make:tungsten-resource" }

func (*MakeResourceCommand) Description() string {
	return "Create a Tungsten resource for a model, with a smoke test"
}

func (c *MakeResourceCommand) Flags(flags *flag.FlagSet) {
	c.generator.flags(flags)
	flags.StringVar(&c.models, "models", "models", "the directory of the models package")
	flags.StringVar(&c.panel, "panel", "admin", "the ID of the panel the smoke test signs in to")
	flags.BoolVar(&c.empty, "empty", false, "leave the form and table empty instead of reading the model's fields")
	flags.BoolVar(&c.view, "view", false, "add an infolist, which gives the resource a view page")
	flags.BoolVar(&c.simple, "simple", false, "create and edit records in modals over the list")
	flags.BoolVar(&c.fromDB, "db", false, "read string lengths and text columns from the database's schema")
	flags.BoolVar(&c.register, "register", false, "add the resource to the Resources list in <dir>/resources.go")
	flags.BoolVar(&c.noTest, "no-test", false, "don't write the smoke test")
}

func (*MakeResourceCommand) Arguments() []laravel.Argument {
	return []laravel.Argument{modelArg("Model")}
}

func (c *MakeResourceCommand) Run(ctx context.Context, out *console.Console) error {
	module, pkg, err := c.start(ctx)
	if err != nil {
		return err
	}
	models, err := gen.LoadModels(c.path(c.models))
	if err != nil {
		return fmt.Errorf("make:tungsten-resource: reading the models: %w", err)
	}
	model, err := models.Model(str.Studly(out.Args[0]))
	if err != nil {
		return console.Usagef("%s", err)
	}
	modelsImport := module + "/" + strings.Trim(c.models, "/")
	opts := gen.ResourceOptions{Module: module, ModelsImport: modelsImport, Package: pkg, Empty: c.empty, View: c.view, Simple: c.simple}
	if c.fromDB {
		columns, err := schema.Columns(ctx, model.Table)
		if err != nil {
			return fmt.Errorf("make:tungsten-resource: reading the columns of %s: %w", model.Table, err)
		}
		if len(columns) == 0 {
			return fmt.Errorf("make:tungsten-resource: the database has no table %s; run laravel migrate first", model.Table)
		}
		opts.Columns = map[string]db.ColumnInfo{}
		for _, col := range columns {
			opts.Columns[col.Name] = col
		}
	}

	plan, err := gen.Resource(models, model, opts)
	if err != nil {
		return err
	}
	if err := c.write(out, c.pkgDir+"/"+plan.File, plan.Source); err != nil {
		return err
	}
	if !c.noTest {
		if err := c.writeTest(out, module, model, plan); err != nil {
			return err
		}
	}

	entry := fmt.Sprintf("resource.New[%s.%s](%s{})", model.Package, model.Name, plan.Type)
	if c.register {
		if err := c.addToList(out, pkg, modelsImport, entry); err != nil {
			return err
		}
	} else {
		out.Note("Register the resource in your panel", fmt.Sprintf(".Resources(%s)", plan.Registration))
	}
	for _, field := range plan.Skipped {
		out.Warn("No field was generated for " + field + "; add one by hand.")
	}
	for _, rel := range plan.HasMany {
		out.Info(fmt.Sprintf("%s has %s: show them on the edit page with a relation manager (a Relations method).", model.Name, rel))
	}

	return nil
}

// writeTest writes the resource's smoke test, when the app has the
// tests.New helper and the User factory the starter app comes with.
func (c *MakeResourceCommand) writeTest(out *console.Console, module string, model *gen.Model, plan gen.ResourcePlan) error {
	if !gen.HasDecl(c.path("tests"), "New") || !gen.HasDecl(c.path("database/factories"), "User") {
		out.Warn("No smoke test was written: it needs tests.New in tests/ and a User factory in database/factories.")
		return nil
	}
	src, err := gen.ResourceTest(gen.SmokeTest{
		TestPackage:     gen.TestPackage(c.path("tests/feature")),
		FactoriesImport: module + "/database/factories",
		TestsImport:     module + "/tests",
		Type:            plan.Type,
		Panel:           c.panel,
		Slug:            plan.Slug,
		Table:           model.Table,
		Required:        plan.Required,
		Simple:          c.simple,
		Existing:        signedIn(model.Name),
	})
	if err != nil {
		return err
	}

	return c.write(out, "tests/feature/"+strings.TrimSuffix(plan.File, ".go")+"_resource_test.go", src)
}

// signedIn is how many records of the model the smoke test creates to sign
// in with: one User, from the starter's User factory.
func signedIn(model string) int {
	if model == "User" {
		return 1
	}

	return 0
}

// addToList adds entry to the Resources list in <dir>/resources.go,
// creating the file when there is none (Q8: never bootstrap/app.go).
func (c *MakeResourceCommand) addToList(out *console.Console, pkg, modelsImport, entry string) error {
	rel := c.pkgDir + "/resources.go"
	path := c.path(rel)
	source, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		src, err := gen.ResourceList(pkg, modelsImport, entry)
		if err != nil {
			return err
		}
		if err := gen.Create(path, src, false); err != nil {
			return err
		}
		out.Success("Created " + rel)
		out.Note("Pass the list to your panel", fmt.Sprintf(".Resources(%s.Resources...)", pkg))
		return nil
	}
	if err != nil {
		return err
	}
	edited, added, err := gen.AddToList(source, "Resources", entry)
	if err != nil {
		return fmt.Errorf("make:tungsten-resource: %s: %w", rel, err)
	}
	if !added {
		out.Info(rel + " lists the resource already.")
		return nil
	}
	for _, imp := range []string{"github.com/florinp/tungsten/resource", modelsImport} {
		if edited, err = gen.AddImport(edited, imp); err != nil {
			return err
		}
	}
	if err := os.WriteFile(path, edited, 0o644); err != nil {
		return err
	}
	out.Success("Added the resource to " + rel)

	return nil
}

// MakePanelCommand is `laravel make:tungsten-panel id`: it writes a panel
// constructor.
type MakePanelCommand struct {
	generator
	urlPath string
	tenant  string
}

func (*MakePanelCommand) Name() string        { return "make:tungsten-panel" }
func (*MakePanelCommand) Description() string { return "Create a Tungsten panel" }

func (c *MakePanelCommand) Flags(flags *flag.FlagSet) {
	c.generator.flags(flags)
	flags.StringVar(&c.urlPath, "path", "", "the panel's URL path (default /<id>)")
	flags.StringVar(&c.tenant, "tenant", "", "the tenant model, such as Team, for a panel with tenancy")
}

func (*MakePanelCommand) Arguments() []laravel.Argument { return []laravel.Argument{modelArg("ID")} }

func (c *MakePanelCommand) Run(ctx context.Context, out *console.Console) error {
	module, pkg, err := c.start(ctx)
	if err != nil {
		return err
	}
	id := str.Kebab(out.Args[0])
	user := gen.UserModel(c.path("bootstrap/app.go"))
	d := gen.NewPanel(pkg, module, id, c.urlPath, user)
	if c.tenant != "" {
		d = d.WithTenant(c.tenant)
	}
	src, err := gen.Panel(d)
	if err != nil {
		return err
	}
	if err := c.write(out, c.pkgDir+"/"+str.Snake(id)+"_panel.go", src); err != nil {
		return err
	}
	if _, err := os.Stat(c.path(c.pkgDir + "/resources.go")); c.tenant == "" && errors.Is(err, os.ErrNotExist) {
		list, err := gen.ResourceList(pkg, "", "")
		if err != nil {
			return err
		}
		if err := c.write(out, c.pkgDir+"/resources.go", list); err != nil {
			return err
		}
	}
	out.Note("Register the panel in bootstrap/app.go", fmt.Sprintf("Packages: []laravel.Package{\n\ttungsten.New(%s.%s()),\n},", pkg, d.Func))
	if c.tenant != "" {
		out.Info(fmt.Sprintf("Add resources with laravel make:tungsten-resource <Model>, list them in %s, and check the Tenants query's join table.", d.Func))
		return nil
	}
	out.Info("Add resources with laravel make:tungsten-resource <Model> --register, and create a user with laravel make:tungsten-user.")

	return nil
}

// MakePageCommand is `laravel make:tungsten-page Name`: it writes a custom
// page, and with --react the React page it renders.
type MakePageCommand struct {
	generator
	form     bool
	react    bool
	reactDir string
}

func (*MakePageCommand) Name() string        { return "make:tungsten-page" }
func (*MakePageCommand) Description() string { return "Create a Tungsten custom page" }

func (c *MakePageCommand) Flags(flags *flag.FlagSet) {
	c.generator.flags(flags)
	flags.BoolVar(&c.form, "form", false, "a page with a form that it saves itself")
	flags.BoolVar(&c.react, "react", false, "a React page of your own inside the panel's shell")
	flags.StringVar(&c.reactDir, "react-dir", "admin", "the directory under resources/js/pages for the React page")
}

func (*MakePageCommand) Arguments() []laravel.Argument { return []laravel.Argument{modelArg("Name")} }

func (c *MakePageCommand) Run(ctx context.Context, out *console.Console) error {
	_, pkg, err := c.start(ctx)
	if err != nil {
		return err
	}
	if c.form && c.react {
		return console.Usagef("choose --form or --react, not both")
	}
	d := gen.NewPage(pkg, out.Args[0], strings.Trim(c.reactDir, "/"))
	body := "content"
	switch {
	case c.form:
		body = "form"
	case c.react:
		body = "react"
	}
	src, err := gen.Page(d, body)
	if err != nil {
		return err
	}
	if err := c.write(out, c.pkgDir+"/"+str.Snake(d.Name)+"_page.go", src); err != nil {
		return err
	}
	if c.react {
		tsx, err := gen.PageTSX(d)
		if err != nil {
			return err
		}
		if err := c.write(out, "resources/js/pages/"+d.Component+".tsx", tsx); err != nil {
			return err
		}
	}
	out.Note("Register the page in your panel", fmt.Sprintf(".Pages(%s.%s())", pkg, d.Func))

	return nil
}

// MakeWidgetCommand is `laravel make:tungsten-widget Name`: it writes a
// stats, chart, table or custom widget.
type MakeWidgetCommand struct {
	generator
	chart  bool
	table  string
	react  bool
	models string
}

func (*MakeWidgetCommand) Name() string        { return "make:tungsten-widget" }
func (*MakeWidgetCommand) Description() string { return "Create a Tungsten dashboard widget" }

func (c *MakeWidgetCommand) Flags(flags *flag.FlagSet) {
	c.generator.flags(flags)
	flags.BoolVar(&c.chart, "chart", false, "a chart widget (the default is a stats widget)")
	flags.StringVar(&c.table, "table", "", "a table widget of this `Model`'s latest records")
	flags.BoolVar(&c.react, "react", false, "a widget drawn by a React component of your own")
	flags.StringVar(&c.models, "models", "models", "the directory of the models package")
}

func (*MakeWidgetCommand) Arguments() []laravel.Argument { return []laravel.Argument{modelArg("Name")} }

func (c *MakeWidgetCommand) Run(ctx context.Context, out *console.Console) error {
	module, pkg, err := c.start(ctx)
	if err != nil {
		return err
	}
	kinds := 0
	for _, set := range []bool{c.chart, c.table != "", c.react} {
		if set {
			kinds++
		}
	}
	if kinds > 1 {
		return console.Usagef("choose one of --chart, --table and --react")
	}
	d := gen.NewWidget(pkg, out.Args[0])
	kind := "stats"
	switch {
	case c.chart:
		kind = "chart"
	case c.react:
		kind = "custom"
	case c.table != "":
		kind = "table"
		models, err := gen.LoadModels(c.path(c.models))
		if err != nil {
			return fmt.Errorf("make:tungsten-widget: reading the models: %w", err)
		}
		model, err := models.Model(str.Studly(c.table))
		if err != nil {
			return console.Usagef("%s", err)
		}
		d.TableWidget(models, model, module+"/"+strings.Trim(c.models, "/"))
	}
	src, err := gen.Widget(d, kind)
	if err != nil {
		return err
	}
	if err := c.write(out, c.pkgDir+"/"+str.Snake(d.Name)+"_widget.go", src); err != nil {
		return err
	}
	if c.react {
		tsx, err := gen.WidgetTSX(d)
		if err != nil {
			return err
		}
		rel := "resources/js/components/admin/" + str.Kebab(d.Name) + ".tsx"
		if err := c.write(out, rel, tsx); err != nil {
			return err
		}
		out.Note("Register the component in resources/js/tungsten.tsx", fmt.Sprintf("import { %s } from '@/components/admin/%s';\n\n'%s': { kind: 'widget', component: %s },",
			d.Name, str.Kebab(d.Name), d.Key, d.Name))
	}
	out.Note("Add the widget to a dashboard", fmt.Sprintf(".Dashboard(%s.%s())", pkg, d.Func))

	return nil
}

// MakeUserCommand is `laravel make:tungsten-user`: it creates a user who
// can sign in to a panel. It writes no file.
type MakeUserCommand struct {
	panels   []panel.Any
	panel    string
	name     string
	email    string
	password string
}

func (*MakeUserCommand) Name() string { return "make:tungsten-user" }
func (*MakeUserCommand) Description() string {
	return "Create a user who can sign in to a Tungsten panel"
}

func (c *MakeUserCommand) Flags(flags *flag.FlagSet) {
	flags.StringVar(&c.panel, "panel", "", "the ID of the panel whose Access gate checks the user (default: the first panel)")
	flags.StringVar(&c.name, "name", "", "the user's name")
	flags.StringVar(&c.email, "email", "", "the user's email address")
	flags.StringVar(&c.password, "password", "", "the user's password")
}

func (c *MakeUserCommand) Run(ctx context.Context, out *console.Console) error {
	var target panel.Any
	for _, p := range c.panels {
		if c.panel == "" || p.ID() == c.panel {
			target = p
			break
		}
	}
	if target == nil {
		if c.panel == "" {
			return errors.New("make:tungsten-user: the app has no panel")
		}
		return console.Usagef("the app has no panel %q", c.panel)
	}

	ask := func(value *string, question string, secret bool, opts ...console.Option) error {
		if *value != "" {
			return nil
		}
		var err error
		opts = append(opts, console.Required())
		if secret {
			*value, err = out.Secret(ctx, question, opts...)
		} else {
			*value, err = out.Ask(ctx, question, opts...)
		}
		return err
	}
	if err := ask(&c.name, "What is the user's name?", false); err != nil {
		return err
	}
	if err := ask(&c.email, "What is their email address?", false, console.Validate(func(s string) error {
		if !strings.Contains(s, "@") {
			return errors.New("enter an email address")
		}
		return nil
	})); err != nil {
		return err
	}
	if err := ask(&c.password, "Choose a password", true, console.Validate(func(s string) error {
		if len(s) < 8 {
			return errors.New("use at least 8 characters")
		}
		return nil
	})); err != nil {
		return err
	}

	denied, err := target.CreateUser(ctx, c.name, c.email, c.password)
	if err != nil {
		return err
	}
	out.Success(fmt.Sprintf("Created %s <%s>.", c.name, c.email))
	if denied != nil {
		out.Warn(fmt.Sprintf("The %s panel's Access gate refuses this user: %v", target.ID(), denied))
	}

	return nil
}
