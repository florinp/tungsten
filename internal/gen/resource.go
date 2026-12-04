package gen

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/str"
)

// ResourceOptions configure make:tungsten-resource.
type ResourceOptions struct {
	// Module is the app's module path, such as "app".
	Module string
	// ModelsImport is the models package's import path, such as
	// "app/models".
	ModelsImport string
	// Package is the target package's name, such as "admin".
	Package string
	// Empty leaves the form and table bodies to the developer.
	Empty bool
	// View adds an infolist, which gives the resource a view page.
	View bool
	// Simple manages records in modals over the list.
	Simple bool
	// Columns are the table's live columns by name, from --db.
	Columns map[string]db.ColumnInfo
}

// ResourcePlan is what make:tungsten-resource writes.
type ResourcePlan struct {
	// Type is the definition's type, such as "PostResource".
	Type string
	// Slug is the resource's URL segment, such as "posts".
	Slug string
	// File is the file name, such as "posts.go".
	File string
	// Registration is the expression to register, such as
	// resource.New[models.Post](admin.PostResource{}).
	Registration string
	// Required lists the JSON names of required form fields.
	Required []string
	// HasMany lists relations that a relation manager could show.
	HasMany []string
	// Skipped lists fields the generator had no builder for.
	Skipped []string
	Source  []byte
}

// longText are field names whose strings get a textarea without --db.
var longText = []string{"body", "content", "description", "notes", "bio", "summary", "excerpt", "text", "message"}

type resourceData struct {
	Package, Type, Model, Models, ModelsImport string
	Configure                                  []string
	Form, Columns, Filters, Entries            []string
	Options                                    []enumOptions
	Empty, View, DefaultSort                   bool
	Imports                                    []string
}

type enumOptions struct {
	Method string
	Values []string
}

// Resource writes the definition of a resource for model.
func Resource(models *Models, model *Model, opts ResourceOptions) (ResourcePlan, error) {
	g := &resourceGen{models: models, model: model, opts: opts, q: model.Package + "."}
	plan := ResourcePlan{
		Type: model.Name + "Resource",
		Slug: str.Kebab(str.Plural(model.Name)),
		File: str.Snake(str.Plural(model.Name)) + ".go",
	}
	plan.Registration = fmt.Sprintf("resource.New[%s%s](%s.%s{})", g.q, model.Name, opts.Package, plan.Type)
	d := resourceData{
		Package: opts.Package, Type: plan.Type, Model: g.q + model.Name, Models: model.Package, ModelsImport: opts.ModelsImport,
		Empty: opts.Empty, View: opts.View,
	}
	if title := g.recordTitle(); title != "" {
		d.Configure = append(d.Configure, fmt.Sprintf("c.RecordTitle = %q", title),
			fmt.Sprintf("// c.GlobalSearch = []string{%q} // for the panel's GlobalSearch (Cmd+K)", title))
	}
	if opts.Simple {
		d.Configure = append(d.Configure, "c.Simple = true")
	}

	searchable := 0
	for _, f := range model.Fields {
		if f.Relation == "has_many" || f.Relation == "has_one" {
			plan.HasMany = append(plan.HasMany, f.JSON)
		}
		form, required, ok := g.formFor(f)
		if ok && form != "" {
			d.Form = append(d.Form, form)
			if required {
				plan.Required = append(plan.Required, f.JSON)
			}
		} else if !ok {
			plan.Skipped = append(plan.Skipped, f.Name+" ("+f.Type+")")
			d.Form = append(d.Form, fmt.Sprintf("// TODO: %s (%s) has no generated field.", f.Name, f.Type))
		}
		if column := g.columnFor(f, &searchable); column != "" {
			d.Columns = append(d.Columns, column)
		}
		if filter := g.filterFor(f); filter != "" {
			d.Filters = append(d.Filters, filter)
		}
		if entry := g.entryFor(f); entry != "" {
			d.Entries = append(d.Entries, entry)
		}
		if f.Name == "CreatedAt" {
			d.DefaultSort = true
		}
	}
	d.Options = g.options

	imports := []string{"github.com/florinp/tungsten/resource", "github.com/florinp/tungsten/schema", "github.com/florinp/tungsten/table"}
	if !opts.Empty && (slices.ContainsFunc(d.Form, isCode("form.")) || len(d.Options) > 0) {
		imports = append(imports, "github.com/florinp/tungsten/form")
	}
	if opts.View && slices.ContainsFunc(d.Entries, isCode("entry.")) {
		imports = append(imports, "github.com/florinp/tungsten/entry")
	}
	slices.Sort(imports)
	d.Imports = imports

	src, err := renderGo("resource.go.tmpl", d)
	if err != nil {
		return plan, err
	}
	plan.Source = src

	return plan, nil
}

func isCode(prefix string) func(string) bool {
	return func(line string) bool { return strings.Contains(line, prefix) && !strings.HasPrefix(line, "//") }
}

type resourceGen struct {
	models  *Models
	model   *Model
	opts    ResourceOptions
	q       string
	options []enumOptions
}

// recordTitle returns the JSON name of the field that titles a record.
func (g *resourceGen) recordTitle() string {
	for _, want := range []string{"title", "name", "label", "subject", "email"} {
		for _, f := range g.model.Fields {
			if f.JSON == want && strings.TrimPrefix(f.Type, "*") == "string" {
				return want
			}
		}
	}

	return ""
}

// kind sorts a field by what it holds.
type kind int

const (
	kindSkip kind = iota
	kindString
	kindEmail
	kindText
	kindBool
	kindInt
	kindFloat
	kindTime
	kindDate
	kindEnum
	kindKeyValue
	kindTags
	kindForeignKey
	kindBelongsTo
	kindBelongsToMany
	kindOther
)

func (g *resourceGen) kind(f Field) kind {
	if f.Hidden || f.Name == "ID" || strings.Contains(f.Type, "crypt.") {
		return kindSkip
	}
	switch f.Relation {
	case "belongs_to":
		return kindBelongsTo
	case "belongs_to_many":
		return kindBelongsToMany
	case "":
	default:
		return kindSkip
	}
	if _, ok := g.belongsTo(f); ok {
		return kindForeignKey
	}
	if len(f.Enum) > 0 {
		return kindEnum
	}
	base := strings.TrimPrefix(f.Type, "*")
	if u := g.models.Underlying(base); u != "" && !strings.Contains(base, ".") {
		base = u
	}
	switch base {
	case "string":
		column, ok := g.opts.Columns[f.Column]
		switch {
		case strings.Contains(strings.ToLower(f.JSON), "email"):
			return kindEmail
		case ok && strings.Contains(strings.ToLower(column.Type), "text"):
			return kindText
		case !ok && slices.Contains(longText, f.JSON):
			return kindText
		}
		return kindString
	case "bool":
		return kindBool
	case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64":
		return kindInt
	case "float32", "float64", "numeric.Decimal":
		return kindFloat
	case "time.Time":
		return kindTime
	case "date.Date":
		return kindDate
	case "db.JSON[map[string]string]":
		return kindKeyValue
	case "db.JSON[[]string]":
		return kindTags
	}

	return kindOther
}

// belongsTo returns the belongs-to relation whose foreign key f is, such
// as Author for AuthorID.
func (g *resourceGen) belongsTo(f Field) (Field, bool) {
	name, ok := strings.CutSuffix(f.Name, "ID")
	if !ok || name == "" {
		return Field{}, false
	}
	rel, ok := g.model.Field(name)

	return rel, ok && rel.Relation == "belongs_to"
}

func (g *resourceGen) required(f Field) bool {
	return !f.Pointer && !f.HasDefault
}

func (g *resourceGen) maxLength(f Field) string {
	if column, ok := g.opts.Columns[f.Column]; ok {
		t := column.Type
		if open := strings.Index(t, "("); open >= 0 && strings.HasSuffix(t, ")") {
			if n, err := strconv.Atoi(t[open+1 : len(t)-1]); err == nil {
				return fmt.Sprintf(".MaxLength(%d)", n)
			}
		}
		return ""
	}

	return ".MaxLength(255)"
}

// formFor returns the form builder expression for f: "" with ok to leave
// the field out, and !ok for a field the generator has no builder for.
func (g *resourceGen) formFor(f Field) (expr string, required, ok bool) {
	if f.Name == "CreatedAt" || f.Name == "UpdatedAt" || f.Name == "DeletedAt" {
		return "", false, true
	}
	k := g.kind(f)
	required = g.required(f)
	name := strconv.Quote(f.JSON)
	switch k {
	case kindSkip, kindBelongsTo:
		return "", false, true
	case kindOther:
		return "", false, false
	case kindString:
		expr = "form.TextInput(" + name + ")" + g.maxLength(f)
	case kindEmail:
		expr = "form.TextInput(" + name + ").Email()" + g.maxLength(f)
	case kindText:
		expr = "form.Textarea(" + name + ").ColumnSpanFull()"
	case kindBool:
		return "form.Toggle(" + name + ")", false, true
	case kindInt:
		expr = "form.TextInput(" + name + ").Integer()"
	case kindFloat:
		expr = "form.TextInput(" + name + ").Numeric()"
	case kindTime:
		expr = "form.DateTimePicker(" + name + ")"
	case kindDate:
		expr = "form.DatePicker(" + name + ")"
	case kindEnum:
		expr = "form.Select(" + name + ").Options(r." + g.enum(f) + "()...)"
	case kindKeyValue:
		return "form.KeyValue(" + name + ")", false, true
	case kindTags:
		return "form.TagsInput(" + name + ")", false, true
	case kindForeignKey:
		rel, _ := g.belongsTo(f)
		expr = fmt.Sprintf("form.Select(%s).Label(%q).Relationship(%q, %q).Searchable()",
			name, str.Headline(rel.Name), rel.JSON, g.models.TitleField(rel.Elem))
	case kindBelongsToMany:
		return fmt.Sprintf("form.Select(%s).Relationship(%q, %q).Multiple().Searchable()",
			name, f.JSON, g.models.TitleField(f.Elem)), false, true
	}
	if required {
		expr += ".Required()"
	}

	return expr, required, true
}

// enum returns the name of the method that lists f's enum options, adding
// it the first time.
func (g *resourceGen) enum(f Field) string {
	typ := strings.TrimPrefix(f.Type, "*")
	method := str.Camel(typ) + "Options"
	if slices.ContainsFunc(g.options, func(o enumOptions) bool { return o.Method == method }) {
		return method
	}
	o := enumOptions{Method: method}
	for i, name := range f.Enum {
		o.Values = append(o.Values, fmt.Sprintf("{Value: string(%s%s), Label: %q}", g.q, name, str.Headline(f.EnumValues[i])))
	}
	g.options = append(g.options, o)

	return method
}

func (g *resourceGen) columnFor(f Field, searchable *int) string {
	name := strconv.Quote(f.JSON)
	switch f.Name {
	case "CreatedAt", "UpdatedAt":
		return "t.DateTime(" + name + ").Sortable().Toggleable(true)"
	case "DeletedAt":
		return ""
	}
	switch g.kind(f) {
	case kindString, kindEmail:
		expr := "t.Text(" + name + ")"
		if *searchable < 2 {
			*searchable++
			expr += ".Searchable()"
		}
		return expr + ".Sortable()"
	case kindBool:
		return "t.Boolean(" + name + ")"
	case kindInt, kindFloat:
		return "t.Text(" + name + ").Sortable()"
	case kindTime:
		return "t.DateTime(" + name + ").Sortable()"
	case kindDate:
		return "t.DateTime(" + name + ").Date().Sortable()"
	case kindEnum:
		return "t.Badge(" + name + ").Sortable()"
	case kindForeignKey:
		rel, _ := g.belongsTo(f)
		return fmt.Sprintf("t.Text(%q).Label(%q)", rel.JSON+"."+g.models.TitleField(rel.Elem), str.Headline(rel.Name))
	}

	return ""
}

func (g *resourceGen) filterFor(f Field) string {
	switch g.kind(f) {
	case kindEnum:
		return fmt.Sprintf("t.SelectFilter(%q).Options(r.%s()...)", f.JSON, g.enum(f))
	case kindBool:
		return fmt.Sprintf("t.TernaryFilter(%q)", f.JSON)
	}

	return ""
}

func (g *resourceGen) entryFor(f Field) string {
	name := strconv.Quote(f.JSON)
	switch f.Name {
	case "CreatedAt", "UpdatedAt":
		return "entry.Text(" + name + ")"
	case "DeletedAt":
		return ""
	}
	switch g.kind(f) {
	case kindString, kindEmail, kindInt, kindFloat, kindTime, kindDate:
		return "entry.Text(" + name + ")"
	case kindText:
		return "entry.Text(" + name + ").ColumnSpanFull()"
	case kindBool:
		return "entry.Boolean(" + name + ")"
	case kindEnum:
		return "entry.Badge(" + name + ")"
	case kindKeyValue:
		return "entry.KeyValue(" + name + ")"
	case kindTags:
		return "entry.Badge(" + name + ")"
	case kindForeignKey:
		rel, _ := g.belongsTo(f)
		return fmt.Sprintf("entry.Text(%q).Label(%q)", rel.JSON+"."+g.models.TitleField(rel.Elem), str.Headline(rel.Name))
	case kindBelongsToMany:
		return fmt.Sprintf("entry.Badge(%q).Label(%q)", f.JSON+"."+g.models.TitleField(f.Elem), str.Headline(f.Name))
	}

	return ""
}
