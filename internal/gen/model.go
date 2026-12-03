// Package gen writes the Go and TSX files of the make:tungsten-* commands
// (subsystems/console-generators.md). It reads models statically, with
// go/parser, so it works on an app that doesn't compile yet.
package gen

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/str"
)

// Model is a model struct as the generators see it.
type Model struct {
	// Name is the type's name, such as "Post".
	Name string
	// Package is the package's name, such as "models".
	Package string
	// Table is the model's table: its TableName method's result when it
	// returns a string literal, else Laravel for Go's convention.
	Table  string
	Fields []Field
}

// Field is one struct field of a model.
type Field struct {
	// Name is the Go name, such as "PublishedAt".
	Name string
	// JSON is the state key: the json tag's name, else the Go name.
	JSON string
	// Column is the column: the db tag's name, else the snake-case name.
	Column string
	// Type is the field's type expression, such as "*time.Time".
	Type string
	// Pointer fields are nullable.
	Pointer bool
	// HasDefault is set by a db:",default" tag: the database fills it.
	HasDefault bool
	// Relation is the model tag, such as "belongs_to", or "".
	Relation string
	// Elem is the related model's name for a relation, such as "User".
	Elem string
	// Enum lists the constants of a named string type declared in the
	// models package, such as ["PostDraft", "PostPublished"].
	Enum []string
	// EnumValues are the constants' values, in the same order.
	EnumValues []string
	// Hidden fields have json:"-" and never reach the browser.
	Hidden bool
}

// Models is the parsed models package.
type Models struct {
	Package string
	structs map[string]*ast.StructType
	tables  map[string]string
	// enums maps a named type to its constants and their values.
	enums map[string][][2]string
	// basics maps a named type to its underlying type expression.
	basics map[string]string
}

// LoadModels parses the Go files in dir, the app's models package.
func LoadModels(dir string) (*Models, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	m := &Models{structs: map[string]*ast.StructType{}, tables: map[string]string{}, enums: map[string][][2]string{}, basics: map[string]string{}}
	fset := token.NewFileSet()
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		m.Package = file.Name.Name
		m.read(file)
	}
	if m.Package == "" {
		return nil, fmt.Errorf("%s has no Go files", dir)
	}

	return m, nil
}

func (m *Models) read(file *ast.File) {
	for _, decl := range file.Decls {
		switch decl := decl.(type) {
		case *ast.GenDecl:
			switch decl.Tok {
			case token.TYPE:
				for _, spec := range decl.Specs {
					spec := spec.(*ast.TypeSpec)
					if s, ok := spec.Type.(*ast.StructType); ok {
						m.structs[spec.Name.Name] = s
					} else {
						m.basics[spec.Name.Name] = types.ExprString(spec.Type)
					}
				}
			case token.CONST:
				m.readConsts(decl)
			}
		case *ast.FuncDecl:
			// func (Post) TableName() string { return "articles" }
			if decl.Recv == nil || decl.Name.Name != "TableName" || decl.Body == nil || len(decl.Body.List) != 1 {
				continue
			}
			ret, ok := decl.Body.List[0].(*ast.ReturnStmt)
			if !ok || len(ret.Results) != 1 {
				continue
			}
			lit, ok := ret.Results[0].(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				continue
			}
			name, _ := strconv.Unquote(lit.Value)
			recv := decl.Recv.List[0].Type
			if star, ok := recv.(*ast.StarExpr); ok {
				recv = star.X
			}
			if id, ok := recv.(*ast.Ident); ok {
				m.tables[id.Name] = name
			}
		}
	}
}

// readConsts records the typed string constants of a const block, such as
// PostDraft PostStatus = "draft".
func (m *Models) readConsts(decl *ast.GenDecl) {
	var typ string
	for _, spec := range decl.Specs {
		spec := spec.(*ast.ValueSpec)
		if spec.Type != nil {
			typ = ""
			if id, ok := spec.Type.(*ast.Ident); ok {
				typ = id.Name
			}
		}
		if typ == "" || len(spec.Values) != len(spec.Names) {
			continue
		}
		for i, name := range spec.Names {
			lit, ok := spec.Values[i].(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				continue
			}
			value, _ := strconv.Unquote(lit.Value)
			m.enums[typ] = append(m.enums[typ], [2]string{name.Name, value})
		}
	}
}

// Structs returns the names of the package's struct types, sorted.
func (m *Models) Structs() []string {
	var names []string
	for name := range m.structs {
		names = append(names, name)
	}
	slices.Sort(names)

	return names
}

// Model returns the struct named name.
func (m *Models) Model(name string) (*Model, error) {
	s, ok := m.structs[name]
	if !ok {
		return nil, fmt.Errorf("the %s package has no struct named %s; it has %s", m.Package, name, strings.Join(m.Structs(), ", "))
	}
	model := &Model{Name: name, Package: m.Package, Table: m.tables[name]}
	if model.Table == "" {
		model.Table = db.TableName(name)
	}
	model.Fields = m.fields(s, map[string]bool{name: true})

	return model, nil
}

// fields returns the fields of s, following embedded structs of the same
// package, whose columns Laravel for Go maps as if declared directly.
func (m *Models) fields(s *ast.StructType, seen map[string]bool) []Field {
	var out []Field
	for _, f := range s.Fields.List {
		tag := reflect.StructTag("")
		if f.Tag != nil {
			raw, _ := strconv.Unquote(f.Tag.Value)
			tag = reflect.StructTag(raw)
		}
		if len(f.Names) == 0 {
			if id, ok := f.Type.(*ast.Ident); ok && !seen[id.Name] {
				if inner, ok := m.structs[id.Name]; ok {
					seen[id.Name] = true
					out = append(out, m.fields(inner, seen)...)
				}
			}
			continue
		}
		for _, name := range f.Names {
			if !name.IsExported() {
				continue
			}
			field, ok := m.field(name.Name, f.Type, tag)
			if ok {
				out = append(out, field)
			}
		}
	}

	return out
}

func (m *Models) field(name string, typ ast.Expr, tag reflect.StructTag) (Field, bool) {
	f := Field{Name: name, JSON: name, Column: str.Snake(name), Type: types.ExprString(typ)}
	dbName, dbOpts, _ := strings.Cut(tag.Get("db"), ",")
	if dbName == "-" {
		return f, false
	}
	if dbName != "" {
		f.Column = dbName
	}
	f.HasDefault = slices.Contains(strings.Split(dbOpts, ","), "default")
	if jsonName, _, _ := strings.Cut(tag.Get("json"), ","); jsonName == "-" {
		f.Hidden = true
	} else if jsonName != "" {
		f.JSON = jsonName
	}
	f.Relation, _, _ = strings.Cut(tag.Get("model"), ",")

	base := typ
	if star, ok := typ.(*ast.StarExpr); ok {
		f.Pointer = true
		base = star.X
	}
	switch t := base.(type) {
	case *ast.Ident:
		if f.Relation != "" {
			f.Elem = t.Name
		}
		if consts, ok := m.enums[t.Name]; ok && m.basics[t.Name] == "string" {
			for _, c := range consts {
				f.Enum = append(f.Enum, c[0])
				f.EnumValues = append(f.EnumValues, c[1])
			}
		}
	case *ast.ArrayType:
		if id, ok := t.Elt.(*ast.Ident); ok && f.Relation != "" {
			f.Elem = id.Name
		}
	}

	return f, true
}

// Underlying returns the underlying type of a named type in the models
// package, such as "string" for PostStatus, or "".
func (m *Models) Underlying(name string) string { return m.basics[name] }

// TitleField returns the JSON name of the field that titles records of the
// model named name: the first of name, title, label or email it has, else
// "id".
func (m *Models) TitleField(name string) string {
	model, err := m.Model(name)
	if err != nil {
		return "id"
	}

	return model.TitleField()
}

// TitleField returns the JSON name of the string field that titles the
// model's records, or "id".
func (model *Model) TitleField() string {
	for _, want := range []string{"name", "title", "label", "email"} {
		for _, f := range model.Fields {
			if f.JSON == want && strings.TrimPrefix(f.Type, "*") == "string" {
				return want
			}
		}
	}

	return "id"
}

// Field returns the field with the Go name name.
func (model *Model) Field(name string) (Field, bool) {
	for _, f := range model.Fields {
		if f.Name == name {
			return f, true
		}
	}

	return Field{}, false
}

// ErrExists is returned when a generator would overwrite a file.
var ErrExists = errors.New("the file exists")

// Create writes data to path, creating its directory, and fails with
// ErrExists when the file exists, unless force is set.
func Create(path string, data []byte, force bool) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	flags := os.O_WRONLY | os.O_CREATE | os.O_EXCL
	if force {
		flags = os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	}
	file, err := os.OpenFile(path, flags, 0o644)
	if errors.Is(err, os.ErrExist) {
		return fmt.Errorf("%s: %w; pass --force to replace it", path, ErrExists)
	}
	if err != nil {
		return err
	}
	_, err = file.Write(data)

	return errors.Join(err, file.Close())
}
