package tungsten

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/process"

	"github.com/florinp/tungsten/panel"
	"github.com/florinp/tungsten/wire"
)

// The versions the installer pins. The shadcn CLI's commands are not part of
// its public API, so each release of the framework pins the one it was
// tested with (ADR-003).
const (
	shadcnCLI       = "shadcn@4.24.0"
	defaultRegistry = "https://registry.tungsten-admin.dev/v" + panel.Version + "/{style}/{name}.json"
	defaultCore     = "@tungsten-admin/core@" + panel.Version
)

// InstallCommand is `laravel tungsten:install`: it installs the admin UI into
// the app's frontend without asking anything (ADR-003).
type InstallCommand struct {
	dryRun   bool
	skipNPM  bool
	base     string
	preset   string
	registry string
	core     string
	with     string
}

// OptInItems are the registry items tungsten:install adds only when asked
// with --with, because they bring large libraries (ADR-003). Each item
// adds a module to components/tungsten/extras that registers its
// renderers, and loads its library lazily.
var OptInItems = []string{"builder", "code-editor", "global-search", "markdown-editor", "query-builder", "rich-editor", "table-grouping", "table-reorder", "table-summaries"}

// optInTypes maps the node types that opt-in items render to the items.
var optInTypes = map[string]string{
	"field.builder":         "builder",
	"builder.block":         "builder",
	"field.code-editor":     "code-editor",
	"field.markdown-editor": "markdown-editor",
	"field.rich-editor":     "rich-editor",
	"filter.query-builder":  "query-builder",
	"shell.global-search":   "global-search",
	"table.groups":          "table-grouping",
	"table.summaries":       "table-summaries",
	"table.reorder":         "table-reorder",
}

// optInList parses --with: item names separated by commas, with or
// without the @tungsten/ prefix.
func optInList(with string) ([]string, error) {
	var items []string
	for part := range strings.SplitSeq(with, ",") {
		name := strings.TrimPrefix(strings.TrimSpace(part), "@tungsten/")
		if name == "" {
			continue
		}
		if !slices.Contains(OptInItems, name) {
			return nil, console.Usagef("--with: %q is not an opt-in item; choose from %s", name, strings.Join(OptInItems, ", "))
		}
		if !slices.Contains(items, name) {
			items = append(items, name)
		}
	}
	slices.Sort(items)

	return items, nil
}

// syncArgs are the arguments of the sync that installs the panel and the
// opt-in items.
func syncArgs(items []string) []string {
	args := []string{"tungsten", "sync", "@tungsten/panel"}
	for _, item := range items {
		args = append(args, "@tungsten/"+item)
	}

	return args
}

func (*InstallCommand) Name() string { return "tungsten:install" }

func (*InstallCommand) Description() string {
	return "Install the Tungsten admin UI (shadcn registry items and @tungsten-admin/core)"
}

func (c *InstallCommand) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&c.dryRun, "dry-run", false, "print each step's command without running it")
	flags.BoolVar(&c.skipNPM, "skip-npm", false, "only check the app; run no npm or npx commands")
	flags.StringVar(&c.base, "base", "base", "the component library shadcn init sets up when the app has none: base or radix")
	flags.StringVar(&c.preset, "preset", "nova", "the shadcn preset shadcn init uses when the app has none")
	flags.StringVar(&c.registry, "registry", defaultRegistry, "the @tungsten registry URL, with {style} and {name} placeholders")
	flags.StringVar(&c.core, "core", defaultCore, "the npm package spec of @tungsten-admin/core, such as a path to a packed .tgz")
	flags.StringVar(&c.with, "with", "", "opt-in items to install too, separated by commas: "+strings.Join(OptInItems, ", "))
}

func (c *InstallCommand) Run(ctx context.Context, out *console.Console) error {
	if c.base != "base" && c.base != "radix" {
		return console.Usagef("--base must be base or radix, not %q", c.base)
	}
	with, err := optInList(c.with)
	if err != nil {
		return err
	}

	dir := config.From(ctx).App.BasePath
	if dir == "" {
		var err error
		if dir, err = os.Getwd(); err != nil {
			return err
		}
	}

	if _, err := os.Stat(filepath.Join(dir, "package.json")); err != nil {
		return fmt.Errorf("tungsten:install: %s has no package.json; the admin UI needs the app's Vite frontend (laravel new --go sets one up)", dir)
	}
	if c.skipNPM {
		out.Success("The app has a frontend. Skipped the npm steps.")
		return nil
	}
	for _, program := range []string{"node", "npm", "npx"} {
		if _, err := exec.LookPath(program); err != nil && !c.dryRun {
			return fmt.Errorf("tungsten:install: %s is not on PATH; install Node.js, then run this command again", program)
		}
	}

	run := func(step string, program string, args ...string) error {
		out.Step(step)
		line := program + " " + strings.Join(args, " ")
		if c.dryRun {
			out.Line("  " + line)
			return nil
		}
		res, err := process.Dir(dir).Input("").Run(ctx, program, args...)
		if err != nil {
			return fmt.Errorf("%s: %w", line, err)
		}
		if res.Failed() {
			return fmt.Errorf("%s failed with exit code %d:\n%s%s", line, res.ExitCode, res.Output, res.ErrorOutput)
		}
		return nil
	}

	componentsJSON := filepath.Join(dir, "components.json")
	if _, err := os.Stat(componentsJSON); errors.Is(err, fs.ErrNotExist) {
		if err := run("Setting up shadcn/ui", "npx", "-y", shadcnCLI, "init", "--base", c.base, "--preset", c.preset, "--yes"); err != nil {
			return err
		}
	}

	out.Step("Adding the @tungsten registry to components.json")
	if c.dryRun {
		out.Line("  @tungsten = " + c.registry)
	} else if err := addRegistry(componentsJSON, "@tungsten", c.registry); err != nil {
		return err
	}

	if err := run("Installing @tungsten-admin/core", "npm", "install", "--save-exact", "--no-audit", "--no-fund", c.core); err != nil {
		return err
	}
	// Items installed before stay installed, and are kept up to date.
	if old, err := readLock(dir); err == nil {
		with = slices.Compact(slices.Sorted(slices.Values(append(with, old.Items...))))
	}
	// resources/js/tungsten.tsx is the developer's once it exists: the sync
	// never overwrites files, and the installer makes sure of it.
	owned := filepath.Join(dir, filepath.FromSlash(ownedFile))
	mine, ownedErr := os.ReadFile(owned)
	if err := run("Installing the admin UI", "npx", syncArgs(with)...); err != nil {
		return err
	}
	if ownedErr == nil && !c.dryRun {
		if now, err := os.ReadFile(owned); err != nil || !bytes.Equal(now, mine) {
			if err := os.WriteFile(owned, mine, 0o644); err != nil {
				return fmt.Errorf("tungsten:install: restoring %s: %w", ownedFile, err)
			}
		}
	}

	if !c.dryRun {
		out.Step("Writing " + lockPath)
		if err := writeLock(dir, with); err != nil {
			return err
		}
	}

	out.Success("The admin UI is installed.")
	out.Note("Register a panel in bootstrap/app.go", `Packages: []laravel.Package{
	tungsten.New(
		panel.New[models.User]("admin").
			Resources( /* resource.New[models.Post](admin.PostResource{}) */ ),
	),
},`)
	out.Note("Add the panel's head script to resources/views/app.html, right after {{.Head}}, so dark mode shows without a flash on reload", HeadScript)

	return nil
}

// HeadScript applies a panel page's dark mode, text direction and language
// before the page first paints (ADR-009). It reads the meta tags the panel
// adds to the head and the user's choice in localStorage, which the admin
// UI's appearance switcher writes. On pages outside a panel it does
// nothing.
const HeadScript = `<script>
(function () {
    var d = document.documentElement;
    function meta(name) {
        var el = document.querySelector('meta[name="' + name + '"]');
        return el && el.content;
    }
    var policy = meta('tungsten-dark-mode');
    if (!policy) return;
    if (meta('tungsten-dir')) d.dir = meta('tungsten-dir');
    if (meta('tungsten-locale')) d.lang = meta('tungsten-locale');
    var mode = policy === 'off' ? 'light' : policy;
    if (policy !== 'off') {
        try { mode = localStorage.getItem('tungsten.appearance') || mode; } catch (e) {}
    }
    var dark = mode === 'dark' || (mode === 'system' && window.matchMedia('(prefers-color-scheme: dark)').matches);
    d.classList.toggle('dark', dark);
})();
</script>`

// addRegistry sets the URL of a registry namespace in components.json,
// keeping the file's other settings.
func addRegistry(path, namespace, url string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("tungsten:install: reading components.json: %w", err)
	}
	settings, registries, err := parseComponents(data)
	if err != nil {
		return fmt.Errorf("tungsten:install: %w", err)
	}
	if registries[namespace] == url {
		return nil
	}
	registries[namespace] = url
	encoded, err := json.Marshal(registries, json.Deterministic(true))
	if err != nil {
		return err
	}
	settings["registries"] = encoded

	// Keep the file's key order: shadcn reads it either way, but people diff it.
	var keys []string
	dec := jsontext.NewDecoder(bytes.NewReader(data))
	if _, err := dec.ReadToken(); err == nil {
		for dec.PeekKind() != '}' {
			name, err := dec.ReadToken()
			if err != nil {
				break
			}
			keys = append(keys, name.String())
			if err := dec.SkipValue(); err != nil {
				break
			}
		}
	}
	if !slices.Contains(keys, "registries") {
		keys = append(keys, "registries")
	}

	var buf bytes.Buffer
	enc := jsontext.NewEncoder(&buf, jsontext.WithIndent("  "))
	if err := enc.WriteToken(jsontext.BeginObject); err != nil {
		return err
	}
	for _, key := range keys {
		if err := enc.WriteToken(jsontext.String(key)); err != nil {
			return err
		}
		if err := enc.WriteValue(settings[key]); err != nil {
			return err
		}
	}
	if err := enc.WriteToken(jsontext.EndObject); err != nil {
		return err
	}

	return os.WriteFile(path, buf.Bytes(), 0o644)
}

// parseComponents parses components.json: its settings, kept raw, and its
// registries by namespace.
func parseComponents(data []byte) (map[string]jsontext.Value, map[string]any, error) {
	var settings map[string]jsontext.Value
	if err := json.Unmarshal(data, &settings); err != nil {
		return nil, nil, fmt.Errorf("components.json is not valid JSON: %w", err)
	}
	registries := map[string]any{}
	if raw, ok := settings["registries"]; ok {
		if err := json.Unmarshal(raw, &registries); err != nil {
			return nil, nil, fmt.Errorf("components.json's registries: %w", err)
		}
	}

	return settings, registries, nil
}

const lockPath = "resources/js/components/tungsten/.tungsten-lock.json"

// lock records the SHA-256 of each installed file as it was written, so
// tungsten:upgrade can tell files the developer changed from pristine ones.
type lock struct {
	Version string `json:"version"`
	// Protocol is the wire protocol of the installed files (ADR-001).
	Protocol int               `json:"protocol,omitzero"`
	Files    map[string]string `json:"files"`
	// Items are the opt-in items installed with --with, such as
	// "rich-editor"; tungsten:upgrade installs them again.
	Items []string `json:"items,omitzero"`
	// Plugins holds what tungsten:plugin installed, by registry namespace.
	Plugins map[string]pluginLock `json:"plugins,omitzero"`
}

func writeLock(dir string, items []string) error {
	l := lock{Version: panel.Version, Protocol: wire.Protocol, Files: map[string]string{}, Items: items}
	// Installing again keeps the plugins' records.
	if old, err := readLock(dir); err == nil {
		l.Plugins = old.Plugins
	}
	add := func(rel string) error {
		data, err := os.ReadFile(filepath.Join(dir, rel))
		if err != nil {
			return err
		}
		l.Files[filepath.ToSlash(rel)] = hash(data)
		return nil
	}

	components := filepath.Join(dir, "resources", "js", "components", "tungsten")
	err := filepath.WalkDir(components, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.HasPrefix(d.Name(), ".") {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		return add(rel)
	})
	if err != nil {
		return fmt.Errorf("tungsten:install: the admin UI was not installed in %s: %w", components, err)
	}
	for _, rel := range []string{"resources/js/pages/tungsten/Page.tsx", "resources/js/tungsten.tsx"} {
		if err := add(filepath.FromSlash(rel)); err != nil {
			return fmt.Errorf("tungsten:install: %w", err)
		}
	}

	return saveLock(dir, l)
}
