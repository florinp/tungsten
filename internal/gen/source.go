package gen

import (
	"bufio"
	"bytes"
	"embed"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"text/template"
)

//go:embed templates
var templates embed.FS

// render executes the template named name with data.
func render(name string, data any) ([]byte, error) {
	t, err := template.New(name).Funcs(template.FuncMap{"quote": strconv.Quote}).ParseFS(templates, "templates/"+name)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// renderGo executes a Go template and formats the result. A formatting
// error is a generator bug, so the error carries the raw output.
func renderGo(name string, data any) ([]byte, error) {
	raw, err := render(name, data)
	if err != nil {
		return nil, err
	}
	formatted, err := format.Source(raw)
	if err != nil {
		return nil, fmt.Errorf("gen: %s produced Go that doesn't format (%w):\n%s", name, err, raw)
	}

	return formatted, nil
}

// ModulePath returns the module path the go.mod in dir declares, such as
// "app".
func ModulePath(dir string) (string, error) {
	file, err := os.Open(filepath.Join(dir, "go.mod"))
	if err != nil {
		return "", fmt.Errorf("the app's go.mod can't be read: %w", err)
	}
	defer file.Close()

	lines := bufio.NewScanner(file)
	for lines.Scan() {
		if path, ok := strings.CutPrefix(strings.TrimSpace(lines.Text()), "module "); ok {
			return strings.Trim(strings.TrimSpace(path), `"`), nil
		}
	}

	return "", errors.New("the app's go.mod declares no module")
}

// PackageName returns the package name the Go files in dir declare, or the
// directory's name when it has none.
func PackageName(dir string) string {
	files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		if parsed, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.PackageClauseOnly); err == nil {
			return parsed.Name.Name
		}
	}

	return strings.ReplaceAll(filepath.Base(dir), "-", "")
}

// HasDecl reports whether the Go package in dir declares a top-level name,
// such as the User factory in database/factories.
func HasDecl(dir, name string) bool {
	files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			continue
		}
		for _, decl := range parsed.Decls {
			switch decl := decl.(type) {
			case *ast.FuncDecl:
				if decl.Recv == nil && decl.Name.Name == name {
					return true
				}
			case *ast.GenDecl:
				for _, spec := range decl.Specs {
					switch spec := spec.(type) {
					case *ast.ValueSpec:
						for _, n := range spec.Names {
							if n.Name == name {
								return true
							}
						}
					case *ast.TypeSpec:
						if spec.Name.Name == name {
							return true
						}
					}
				}
			}
		}
	}

	return false
}

// AddImport returns source with path imported, unless it imports it
// already.
func AddImport(source []byte, path string) ([]byte, error) {
	parsed, err := parser.ParseFile(token.NewFileSet(), "", source, parser.ImportsOnly)
	if err != nil {
		return nil, err
	}
	quoted := strconv.Quote(path)
	for _, spec := range parsed.Imports {
		if spec.Path.Value == quoted {
			return source, nil
		}
	}

	offset := func(pos token.Pos) int { return int(pos - parsed.FileStart) }
	var decl *ast.GenDecl
	if len(parsed.Decls) > 0 {
		decl, _ = parsed.Decls[0].(*ast.GenDecl)
	}
	var edited []byte
	switch {
	case decl == nil || decl.Tok != token.IMPORT:
		at := offset(parsed.Name.End())
		edited = slices.Concat(source[:at], []byte("\n\nimport "+quoted+"\n"), source[at:])
	case decl.Lparen.IsValid():
		at := offset(decl.Rparen)
		edited = slices.Concat(source[:at], []byte("\t"+quoted+"\n"), source[at:])
	default:
		spec := source[offset(decl.Specs[0].Pos()):offset(decl.Specs[0].End())]
		edited = slices.Concat(source[:offset(decl.Pos())], []byte("import (\n\t"+string(spec)+"\n\t"+quoted+"\n)"), source[offset(decl.End()):])
	}

	return format.Source(edited)
}

// AddToList adds entry to the composite literal that the package-level
// variable name is set to, such as var Resources = []resource.Any{...}.
// It reports false, changing nothing, when the list holds entry already.
func AddToList(source []byte, name, entry string) ([]byte, bool, error) {
	parsed, err := parser.ParseFile(token.NewFileSet(), "", source, parser.ParseComments)
	if err != nil {
		return nil, false, err
	}
	list := findList(parsed, name)
	if list == nil {
		return nil, false, fmt.Errorf("the file has no var %s = []...{} list to add to", name)
	}
	offset := func(pos token.Pos) int { return int(pos - parsed.FileStart) }
	want := strings.TrimSuffix(strings.TrimSpace(entry), ",")
	for _, elt := range list.Elts {
		if strings.TrimSpace(string(source[offset(elt.Pos()):offset(elt.End())])) == want {
			return source, false, nil
		}
	}

	at := offset(list.Rbrace)
	insert := want + ",\n"
	if at > 0 && source[at-1] != '\n' {
		insert = "\n" + insert
	}
	edited, err := format.Source(slices.Concat(source[:at], []byte(insert), source[at:]))
	if err != nil {
		return nil, false, err
	}

	return edited, true, nil
}

func findList(file *ast.File, name string) *ast.CompositeLit {
	for _, decl := range file.Decls {
		decl, ok := decl.(*ast.GenDecl)
		if !ok || decl.Tok != token.VAR {
			continue
		}
		for _, spec := range decl.Specs {
			spec := spec.(*ast.ValueSpec)
			for i, n := range spec.Names {
				if n.Name != name || i >= len(spec.Values) {
					continue
				}
				if lit, ok := spec.Values[i].(*ast.CompositeLit); ok {
					return lit
				}
			}
		}
	}

	return nil
}

// UserModel returns the user type that bootstrap/app.go signs users in
// as, from auth.Session[models.User]{}, or "models.User".
func UserModel(bootstrap string) string {
	parsed, err := parser.ParseFile(token.NewFileSet(), bootstrap, nil, parser.SkipObjectResolution)
	if err != nil {
		return "models.User"
	}
	found := ""
	ast.Inspect(parsed, func(n ast.Node) bool {
		index, ok := n.(*ast.IndexExpr)
		if !ok || found != "" {
			return found == ""
		}
		sel, ok := index.X.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Session" {
			return true
		}
		if pkg, ok := sel.X.(*ast.Ident); !ok || pkg.Name != "auth" {
			return true
		}
		if arg, ok := index.Index.(*ast.SelectorExpr); ok {
			if pkg, ok := arg.X.(*ast.Ident); ok {
				found = pkg.Name + "." + arg.Sel.Name
			}
		}
		return false
	})
	if found == "" {
		return "models.User"
	}

	return found
}
