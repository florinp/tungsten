package tungsten

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/process"
)

// PluginCommand is `laravel tungsten:plugin`: it installs a plugin's
// registry items into the app's frontend (plugins-and-extensibility.md).
// The plugin's Go module comes from `go get`; this is the second of the two
// commands.
//
//	laravel tungsten:plugin @announcements=https://example.com/r/{name}.json @announcements/banner
//
// It adds the plugin's registry namespace to components.json, installs the
// items with the same never-overwrite sync as tungsten:install, and records
// the files they wrote in the lock file under the namespace, so
// tungsten:upgrade and tungsten:doctor can tell plugin files apart.
type PluginCommand struct {
	dryRun bool
}

func (*PluginCommand) Name() string { return "tungsten:plugin" }

func (*PluginCommand) Description() string {
	return "Install a Tungsten plugin's registry items (@namespace=url item...)"
}

func (c *PluginCommand) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&c.dryRun, "dry-run", false, "print each step without changing anything")
}

func (*PluginCommand) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "namespace=url", Description: "the plugin's registry namespace and URL, such as @acme=https://acme.dev/r/{name}.json", Required: true},
		{Name: "items", Description: "the registry items to install, such as @acme/banner", Required: true, Many: true},
	}
}

var pluginNamespace = regexp.MustCompile(`^@[a-z0-9]+(-[a-z0-9]+)*$`)

func (c *PluginCommand) Run(ctx context.Context, out *console.Console) error {
	args := out.Args
	if len(args) < 2 {
		return console.Usagef("usage: tungsten:plugin @namespace=url item...")
	}
	ns, url, ok := strings.Cut(args[0], "=")
	switch {
	case !ok || !pluginNamespace.MatchString(ns):
		return console.Usagef("the first argument must be @namespace=url, such as @acme=https://acme.dev/r/{name}.json, not %q", args[0])
	case ns == "@tungsten" || ns == "@shadcn":
		return console.Usagef("the namespace %s is taken; a plugin needs its own", ns)
	case !strings.Contains(url, "{name}"):
		return console.Usagef("the registry URL %q has no {name} placeholder", url)
	}
	items := args[1:]
	for _, item := range items {
		if !strings.HasPrefix(item, ns+"/") {
			return console.Usagef("the item %q is not in the namespace %s", item, ns)
		}
	}

	dir := config.From(ctx).App.BasePath
	if dir == "" {
		var err error
		if dir, err = os.Getwd(); err != nil {
			return err
		}
	}
	componentsJSON := filepath.Join(dir, "components.json")
	if _, err := os.Stat(componentsJSON); err != nil {
		return fmt.Errorf("tungsten:plugin: %s has no components.json; run laravel tungsten:install first", dir)
	}
	l, err := readLock(dir)
	if err != nil {
		return err
	}

	sync := "npx tungsten sync " + strings.Join(items, " ")
	if c.dryRun {
		out.Step("Adding the " + ns + " registry to components.json")
		out.Line("  " + ns + " = " + url)
		out.Step("Installing " + strings.Join(items, ", "))
		out.Line("  " + sync)
		out.Step("Recording the plugin in " + lockPath)
		return nil
	}

	out.Step("Adding the " + ns + " registry to components.json")
	if err := addRegistry(componentsJSON, ns, url); err != nil {
		return err
	}

	before, err := hashTree(dir)
	if err != nil {
		return err
	}
	out.Step("Installing " + strings.Join(items, ", "))
	res, err := process.Dir(dir).Input("").Run(ctx, "npx", append([]string{"tungsten", "sync"}, items...)...)
	if err != nil {
		return fmt.Errorf("%s: %w", sync, err)
	}
	if res.Failed() {
		return fmt.Errorf("%s failed with exit code %d:\n%s%s", sync, res.ExitCode, res.Output, res.ErrorOutput)
	}
	after, err := hashTree(dir)
	if err != nil {
		return err
	}

	p := pluginLock{URL: url, Items: items, Files: map[string]string{}}
	if old, ok := l.Plugins[ns]; ok {
		p.Items = slices.Compact(slices.Sorted(slices.Values(append(old.Items, items...))))
		p.Files = old.Files
	}
	for rel, sum := range after {
		if before[rel] != sum {
			p.Files[rel] = sum
		}
	}
	if l.Plugins == nil {
		l.Plugins = map[string]pluginLock{}
	}
	l.Plugins[ns] = p
	out.Step("Recording the plugin in " + lockPath)
	if err := saveLock(dir, l); err != nil {
		return err
	}

	out.Success(fmt.Sprintf("Installed %s (%d files).", strings.Join(items, ", "), len(p.Files)))
	for _, rel := range slices.Sorted(func(yield func(string) bool) {
		for rel := range p.Files {
			if !yield(rel) {
				return
			}
		}
	}) {
		base := strings.TrimSuffix(path.Base(rel), path.Ext(rel))
		if base != "register" {
			continue
		}
		module := "@/" + strings.TrimSuffix(strings.TrimPrefix(rel, "resources/js/"), path.Ext(rel))
		name := strings.ReplaceAll(strings.TrimPrefix(ns, "@"), "-", "_")
		out.Note("Register the plugin's components in resources/js/tungsten.tsx", fmt.Sprintf(`import { components as %s } from '%s';

export default defineAdmin({
  components: { ...%s, /* your own */ },
});`, name, module, name))
	}
	out.Note("Then", "Add the plugin to your panel in Go (.Plugins(...)) and run `laravel migrate` for its tables.")

	return nil
}

// pluginLock is what tungsten:plugin installed for one namespace.
type pluginLock struct {
	URL   string            `json:"url"`
	Items []string          `json:"items"`
	Files map[string]string `json:"files"`
}

// readLock reads the lock file tungsten:install wrote.
func readLock(dir string) (lock, error) {
	var l lock
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(lockPath)))
	if errors.Is(err, fs.ErrNotExist) {
		return l, fmt.Errorf("tungsten: %s has no %s; run laravel tungsten:install first", dir, lockPath)
	}
	if err != nil {
		return l, err
	}
	if err := json.Unmarshal(data, &l); err != nil {
		return l, fmt.Errorf("tungsten: %s: %w", lockPath, err)
	}

	return l, nil
}

func saveLock(dir string, l lock) error {
	encoded, err := json.Marshal(l, json.Deterministic(true), jsontext.WithIndent("  "))
	if err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(dir, filepath.FromSlash(lockPath)), append(encoded, '\n'), 0o644)
}

// hashTree returns the SHA-256 of each file under resources/js, by its
// slash-separated path from dir.
func hashTree(dir string) (map[string]string, error) {
	sums := map[string]string{}
	root := filepath.Join(dir, "resources", "js")
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil || d.IsDir() || strings.HasPrefix(d.Name(), ".") {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		sums[filepath.ToSlash(rel)] = hex.EncodeToString(sum[:])
		return nil
	})

	return sums, err
}
