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
	"regexp"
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
// tested with (ADR-003). The @tungsten registry is a GitHub repository that
// the shadcn CLI installs from directly, at the tag of this version
// (ADR-017).
const (
	shadcnCLI       = "shadcn@4.24.0"
	registryRepo    = "florinp/tungsten-registry"
	defaultRegistry = registryRepo + "#v" + panel.Version
	defaultCore     = "@tungsten-admin/core@" + panel.Version
)

// registryFlag is the usage of tungsten:install's and tungsten:upgrade's
// --registry.
const registryFlag = "where the @tungsten registry items come from: a GitHub repository and ref (owner/repo#ref), or a directory the registry's scripts/build-local.mjs built"

// registrySource is where the @tungsten items are installed from: a GitHub
// repository at a ref, such as florinp/tungsten-registry#v0.2.0, or a
// directory of built item JSON files.
type registrySource struct {
	repo, ref string
	dir       string
}

// githubRegistry matches owner/repo with an optional #ref, as the shadcn
// CLI reads a GitHub registry.
var githubRegistry = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9-]*[A-Za-z0-9])?/[A-Za-z0-9._-]+(?:#\S+)?$`)

// splitRegistry reads a --registry value, or one the lock recorded, without
// checking that a directory exists.
func splitRegistry(s string) registrySource {
	if githubRegistry.MatchString(s) && !strings.HasPrefix(s, ".") {
		repo, ref, _ := strings.Cut(s, "#")
		return registrySource{repo: repo, ref: ref}
	}

	return registrySource{dir: s}
}

// parseRegistry reads --registry. A directory is made absolute, because the
// sync runs in the app's directory.
func parseRegistry(s string) (registrySource, error) {
	r := splitRegistry(s)
	if r.dir == "" {
		return r, nil
	}
	abs, err := filepath.Abs(r.dir)
	if err != nil {
		return r, err
	}
	if info, err := os.Stat(abs); err != nil || !info.IsDir() {
		return r, console.Usagef("--registry %q is neither owner/repo#ref nor a directory", s)
	}
	r.dir = abs

	return r, nil
}

// item returns the address of the registry item name, as the shadcn CLI
// takes it.
func (r registrySource) item(name string) string {
	switch {
	case r.dir != "":
		return filepath.Join(r.dir, name+".json")
	case r.ref == "":
		return r.repo + "/" + name
	default:
		return r.repo + "/" + name + "#" + r.ref
	}
}

func (r registrySource) String() string {
	switch {
	case r.dir != "":
		return r.dir
	case r.ref == "":
		return r.repo
	default:
		return r.repo + "#" + r.ref
	}
}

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
	// skipSkills leaves out the agent skills.
	skipSkills bool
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

// syncArgs are the arguments of the sync that installs the panel, the base
// adapter for the app's shadcn base and the opt-in items from registry.
func syncArgs(registry registrySource, slot string, items []string) []string {
	args := []string{"tungsten", "sync", registry.item("panel"), registry.item(slot)}
	for _, item := range items {
		args = append(args, registry.item(item))
	}

	return args
}

// slotItem returns the registry item with the base adapter for a shadcn
// style, such as base-nova or radix-maia: the only file that differs
// between the bases (ADR-017).
func slotItem(style string) (string, error) {
	base, _, _ := strings.Cut(style, "-")
	switch base {
	case "base":
		return "slot", nil
	case "radix":
		return "slot-radix", nil
	}

	return "", fmt.Errorf("components.json's style is %q; the admin UI is built for the base-* and radix-* styles", style)
}

// componentsStyle returns the style in components.json, such as base-nova.
func componentsStyle(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("reading components.json: %w", err)
	}
	var c struct {
		Style string `json:"style"`
	}
	if err := json.Unmarshal(data, &c); err != nil {
		return "", fmt.Errorf("components.json is not valid JSON: %w", err)
	}

	return c.Style, nil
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
	flags.StringVar(&c.registry, "registry", defaultRegistry, registryFlag)
	flags.StringVar(&c.core, "core", defaultCore, "the npm package spec of @tungsten-admin/core, such as a path to a packed .tgz")
	flags.StringVar(&c.with, "with", "", "opt-in items to install too, separated by commas: "+strings.Join(OptInItems, ", "))
	flags.BoolVar(&c.skipSkills, "skip-skills", false, "don't write the skills for coding agents to "+skillsPath)
}

func (c *InstallCommand) Run(ctx context.Context, out *console.Console) error {
	if c.base != "base" && c.base != "radix" {
		return console.Usagef("--base must be base or radix, not %q", c.base)
	}
	with, err := optInList(c.with)
	if err != nil {
		return err
	}
	registry, err := parseRegistry(c.registry)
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
	// The style shadcn init sets up, until components.json exists.
	style := c.base + "-" + c.preset
	if _, err := os.Stat(componentsJSON); errors.Is(err, fs.ErrNotExist) {
		if err := run("Setting up shadcn/ui", "npx", "-y", shadcnCLI, "init", "--base", c.base, "--preset", c.preset, "--yes"); err != nil {
			return err
		}
	}
	if _, err := os.Stat(componentsJSON); err == nil || !c.dryRun {
		if style, err = componentsStyle(componentsJSON); err != nil {
			return fmt.Errorf("tungsten:install: %w", err)
		}
	}
	slot, err := slotItem(style)
	if err != nil {
		return fmt.Errorf("tungsten:install: %w", err)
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
	if err := run("Installing the admin UI from "+registry.String(), "npx", syncArgs(registry, slot, with)...); err != nil {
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
		if err := writeLock(dir, registry.String(), with); err != nil {
			return err
		}
	}
	if !c.skipSkills {
		if err := c.installSkills(dir, out); err != nil {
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
	if !c.skipSkills && !listsSkills(dir) {
		out.Note("List the agent skills in AGENTS.md, under the Laravel for Go skills", SkillsNote)
	}

	return nil
}

// installSkills writes the skills for coding agents and records them in
// the lock, keeping any the developer changed or deleted.
func (c *InstallCommand) installSkills(dir string, out *console.Console) error {
	out.Step("Writing the agent skills to " + skillsPath)
	l, err := readLock(dir)
	if err != nil && !c.dryRun {
		return err
	}
	sums, changes, err := syncSkills(dir, l.Skills, "", !c.dryRun)
	if err != nil {
		return fmt.Errorf("tungsten:install: writing the agent skills: %w", err)
	}
	for _, ch := range changes {
		if ch.state == "modified" {
			out.Line("  kept " + ch.file + ", which you changed")
		}
	}
	if c.dryRun {
		return nil
	}
	l.Skills = sums

	return saveLock(dir, l)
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
// keeping the file's other settings. An empty url removes the namespace.
func addRegistry(path, namespace, url string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("tungsten:install: reading components.json: %w", err)
	}
	settings, registries, err := parseComponents(data)
	if err != nil {
		return fmt.Errorf("tungsten:install: %w", err)
	}
	if _, ok := registries[namespace]; url == "" && !ok || url != "" && registries[namespace] == url {
		return nil
	}
	if url == "" {
		delete(registries, namespace)
	} else {
		registries[namespace] = url
	}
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
	// Registry is where the @tungsten items were installed from, such as
	// florinp/tungsten-registry#v0.2.0.
	Registry string `json:"registry,omitzero"`
	// Plugins holds what tungsten:plugin installed, by registry namespace.
	Plugins map[string]pluginLock `json:"plugins,omitzero"`
	// Skills holds the SHA-256 of each agent skill file under .agents/skills
	// as it was written, by its path from the app's root.
	Skills map[string]string `json:"skills,omitzero"`
}

func writeLock(dir, registry string, items []string) error {
	l := lock{Version: panel.Version, Protocol: wire.Protocol, Registry: registry, Files: map[string]string{}, Items: items}
	// Installing again keeps the plugins' and the skills' records.
	if old, err := readLock(dir); err == nil {
		l.Plugins, l.Skills = old.Plugins, old.Skills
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
