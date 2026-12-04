package tungsten

import (
	"context"
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/console"

	"github.com/florinp/tungsten/panel"
	"github.com/florinp/tungsten/wire"
)

// The Laravel for Go versions this release was tested with (R1): at least
// testedLaravelMin and below testedLaravelBelow. go.mod pins the minimum.
const (
	testedLaravelMin   = "v0.1.1"
	testedLaravelBelow = "v0.2.0"
)

// DoctorCommand is `laravel tungsten:doctor`: it checks that the Go module,
// the npm runtime and the installed UI match, and that every node type and
// custom component the panels use has something to draw it. It runs no
// subprocess, so it never meets a shadcn prompt (U4).
type DoctorCommand struct {
	panels []panel.Any
	strict bool
}

func (*DoctorCommand) Name() string { return "tungsten:doctor" }

func (*DoctorCommand) Description() string {
	return "Check the Tungsten install: versions, protocol, installed UI, theme tokens and custom components"
}

func (c *DoctorCommand) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&c.strict, "strict", false, "exit with status 1 on warnings too, for CI")
}

// check is one line of the doctor's report.
type doctorCheck struct {
	name, status, detail string
}

const (
	statusOK   = "OK"
	statusWarn = "WARN"
	statusFail = "FAIL"
)

func (c *DoctorCommand) Run(ctx context.Context, out *console.Console) error {
	dir := config.From(ctx).App.BasePath
	if dir == "" {
		var err error
		if dir, err = os.Getwd(); err != nil {
			return err
		}
	}
	checks := Diagnose(ctx, dir, c.panels)

	rows := make([][]string, len(checks))
	failed, warned := 0, 0
	for i, ch := range checks {
		rows[i] = []string{ch.name, ch.status, ch.detail}
		switch ch.status {
		case statusFail:
			failed++
		case statusWarn:
			warned++
		}
	}
	out.Table([]string{"Check", "Status", "Detail"}, rows)
	switch {
	case failed > 0:
		out.Errorf("%d checks failed and %d warned.", failed, warned)
		return console.Exit(1)
	case warned > 0 && c.strict:
		out.Errorf("%d checks warned (--strict).", warned)
		return console.Exit(1)
	case warned > 0:
		out.Warnf("%d checks warned.", warned)
	default:
		out.Success("Everything checks out.")
	}

	return nil
}

// diagnose runs the doctor's checks on the app in dir.
func Diagnose(ctx context.Context, dir string, panels []panel.Any) []doctorCheck {
	var checks []doctorCheck
	add := func(name, status, detail string) { checks = append(checks, doctorCheck{name, status, detail}) }

	add("Tungsten", statusOK, panel.Version+", protocol "+strconv.Itoa(wire.Protocol))
	add(laravelCheck())

	l, lockErr := readLock(dir)
	if lockErr != nil {
		add("Lock file", statusFail, lockErr.Error())
	} else {
		switch {
		case l.Version != panel.Version:
			add("Installed UI version", statusWarn, fmt.Sprintf("the UI was installed from %s; run laravel tungsten:upgrade", l.Version))
		default:
			add("Installed UI version", statusOK, l.Version)
		}
		switch {
		case l.Protocol == 0:
			add("Installed UI protocol", statusWarn, "the lock file records no protocol; run laravel tungsten:upgrade")
		case l.Protocol != wire.Protocol:
			add("Installed UI protocol", statusFail, fmt.Sprintf("the UI speaks protocol %d and the server %d; run laravel tungsten:upgrade", l.Protocol, wire.Protocol))
		default:
			add("Installed UI protocol", statusOK, strconv.Itoa(l.Protocol))
		}
		add(lockFilesCheck(dir, l))
	}

	var core struct {
		Version string `json:"version"`
	}
	if data, err := os.ReadFile(filepath.Join(dir, "node_modules", "@tungsten-admin", "core", "package.json")); err != nil {
		add("@tungsten-admin/core", statusFail, "not installed; run npm install, or laravel tungsten:install")
	} else if err := json.Unmarshal(data, &core); err != nil || core.Version != panel.Version {
		add("@tungsten-admin/core", statusWarn, fmt.Sprintf("version %s, but the Go module is %s; run laravel tungsten:upgrade", core.Version, panel.Version))
	} else {
		add("@tungsten-admin/core", statusOK, core.Version)
	}

	add(registryCheck(dir))
	add(tokensCheck(dir))

	renderers, rendererErr := os.ReadFile(filepath.Join(dir, "resources", "js", "components", "tungsten", "renderers.tsx"))
	// Opt-in items register their renderers in modules under extras/.
	extras, _ := filepath.Glob(filepath.Join(dir, "resources", "js", "components", "tungsten", "extras", "*.ts"))
	for _, path := range extras {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		// They are short, with keys anywhere on a line; list each key on a
		// line of its own, as renderers.tsx does.
		for _, m := range stringKey.FindAllStringSubmatch(string(data), -1) {
			renderers = append(renderers, "\n'"+m[1]+"':"...)
		}
	}
	registered := registeredKeys(dir, l)
	for _, p := range panels {
		if err := p.Check(); err != nil {
			add("Panel "+p.ID(), statusFail, err.Error())
			continue
		}
		inv := p.Inventory(ctx)
		for _, problem := range inv.Problems {
			add("Panel "+p.ID(), statusWarn, "couldn't inspect without a request: "+problem)
		}
		if rendererErr != nil {
			add("Panel "+p.ID()+" UI", statusFail, "resources/js/components/tungsten/renderers.tsx is missing; run laravel tungsten:install")
		} else if missing := missingRenderers(string(renderers), inv.Types); len(missing) > 0 {
			var builtIn, items []string
			for _, t := range missing {
				if item, ok := optInTypes[t]; ok {
					if !slices.Contains(items, item) {
						items = append(items, item)
					}
				} else {
					builtIn = append(builtIn, t)
				}
			}
			if len(items) > 0 {
				slices.Sort(items)
				add("Panel "+p.ID()+" opt-in items", statusFail, "the panel uses "+strings.Join(items, ", ")+", which is not installed; run laravel tungsten:install --with "+strings.Join(items, ","))
			}
			if len(builtIn) > 0 {
				add("Panel "+p.ID()+" UI", statusFail, "no renderer for "+strings.Join(builtIn, ", ")+"; restore the registry item, or run laravel tungsten:upgrade --restore")
			}
		} else {
			add("Panel "+p.ID()+" UI", statusOK, fmt.Sprintf("%d node types, all installed", len(inv.Types)))
		}
		var unregistered []string
		for _, key := range sortedKeys(inv.Custom) {
			if !registered[key] {
				unregistered = append(unregistered, key+" ("+strings.Join(inv.Custom[key], ", ")+")")
			}
		}
		switch {
		case len(unregistered) > 0:
			add("Panel "+p.ID()+" custom components", statusWarn, "not found in resources/js/tungsten.tsx or a plugin's files: "+strings.Join(unregistered, ", "))
		case len(inv.Custom) > 0:
			add("Panel "+p.ID()+" custom components", statusOK, fmt.Sprintf("%d registered", len(inv.Custom)))
		}
		if scopes := p.TenantScopes(); scopes != nil {
			add("Panel "+p.ID()+" tenancy", statusOK, tenancyDetail(scopes))
		}
		if plugins := p.PluginList(); len(plugins) > 0 {
			ids := make([]string, len(plugins))
			for i, pl := range plugins {
				ids[i] = pl.ID()
			}
			detail := strings.Join(ids, ", ")
			if lockErr == nil && len(l.Plugins) > 0 {
				detail += "; registry items from " + strings.Join(sortedKeys(l.Plugins), ", ")
			}
			add("Panel "+p.ID()+" plugins", statusOK, detail)
		}
	}

	return checks
}

// tenancyDetail lists how a tenant panel's resources are scoped: by
// column, through a relationship, or shared by every tenant.
func tenancyDetail(scopes map[string]string) string {
	by := map[string][]string{}
	for _, slug := range sortedKeys(scopes) {
		by[scopes[slug]] = append(by[scopes[slug]], slug)
	}
	var parts []string
	for _, scope := range sortedKeys(by) {
		slugs := strings.Join(by[scope], ", ")
		switch {
		case scope == "shared":
			parts = append(parts, "shared by every tenant: "+slugs)
		case strings.HasPrefix(scope, "via "):
			parts = append(parts, slugs+" "+scope)
		default:
			parts = append(parts, slugs+" by "+scope)
		}
	}
	if len(parts) == 0 {
		return "no resources"
	}

	return strings.Join(parts, "; ")
}

// laravelCheck compares the Laravel for Go module the app runs with the
// tested range.
func laravelCheck() (string, string, string) {
	const name = "Laravel for Go"
	info, found := debug.ReadBuildInfo()
	if !found {
		return name, statusWarn, "the binary has no build information"
	}
	for _, dep := range info.Deps {
		if dep.Path != "go.laravel.com" {
			continue
		}
		v := dep.Version
		if dep.Replace != nil {
			v = dep.Replace.Version
		}
		if v == "" || v == "(devel)" {
			return name, statusWarn, "a local copy; tested with " + testedLaravelMin + " up to below " + testedLaravelBelow
		}
		if semverLess(v, testedLaravelMin) || !semverLess(v, testedLaravelBelow) {
			return name, statusWarn, fmt.Sprintf("%s is outside the tested range (%s up to below %s)", v, testedLaravelMin, testedLaravelBelow)
		}
		return name, statusOK, v
	}

	return name, statusWarn, "go.laravel.com is not in the build information"
}

// semverLess compares two vMAJOR.MINOR.PATCH versions, ignoring
// pre-release and build suffixes.
func semverLess(a, b string) bool {
	parse := func(v string) [3]int {
		v = strings.TrimPrefix(v, "v")
		v, _, _ = strings.Cut(v, "-")
		v, _, _ = strings.Cut(v, "+")
		var out [3]int
		for i, part := range strings.SplitN(v, ".", 3) {
			out[i], _ = strconv.Atoi(part)
		}
		return out
	}
	x, y := parse(a), parse(b)
	for i := range x {
		if x[i] != y[i] {
			return x[i] < y[i]
		}
	}

	return false
}

func lockFilesCheck(dir string, l lock) (string, string, string) {
	counts := map[fileState]int{}
	var missing []string
	for rel, sum := range l.Files {
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
		switch {
		case errors.Is(err, fs.ErrNotExist):
			counts[stateMissing]++
			missing = append(missing, rel)
		case err != nil:
			return "Installed files", statusFail, err.Error()
		case hash(data) == sum || rel == ownedFile:
			counts[statePristine]++
		default:
			counts[stateModified]++
		}
	}
	detail := fmt.Sprintf("%d unchanged, %d changed, %d deleted", counts[statePristine], counts[stateModified], counts[stateMissing])
	if slices.Contains(missing, "resources/js/pages/tungsten/Page.tsx") || slices.Contains(missing, ownedFile) {
		return "Installed files", statusFail, detail + "; the panel page needs resources/js/pages/tungsten/Page.tsx and resources/js/tungsten.tsx"
	}

	return "Installed files", statusOK, detail
}

func registryCheck(dir string) (string, string, string) {
	const name = "@tungsten registry"
	data, err := os.ReadFile(filepath.Join(dir, "components.json"))
	if err != nil {
		return name, statusFail, "no components.json; run laravel tungsten:install"
	}
	var settings struct {
		Registries map[string]any `json:"registries"`
	}
	if err := json.Unmarshal(data, &settings); err != nil {
		return name, statusFail, "components.json is not valid JSON: " + err.Error()
	}
	url, _ := settings.Registries["@tungsten"].(string)
	switch {
	case url == "":
		return name, statusFail, "components.json has no @tungsten registry; run laravel tungsten:install"
	case !strings.Contains(url, "{style}"):
		return name, statusWarn, url + " has no {style} placeholder, so every base gets the same files"
	case strings.Contains(url, "/v") && !strings.Contains(url, "/v"+panel.Version+"/"):
		return name, statusWarn, url + " is for another version; run laravel tungsten:upgrade"
	}

	return name, statusOK, url
}

// semanticTokens are the CSS variables the @tungsten/theme item adds to
// app.css beside shadcn's own (ADR-009).
var semanticTokens = []string{"--success:", "--warning:", "--info:", "--destructive:", "--primary:"}

func tokensCheck(dir string) (string, string, string) {
	const name = "Theme tokens"
	data, err := os.ReadFile(filepath.Join(dir, "resources", "css", "app.css"))
	if err != nil {
		return name, statusFail, "resources/css/app.css is missing"
	}
	var missing []string
	for _, token := range semanticTokens {
		if !strings.Contains(string(data), token) {
			missing = append(missing, strings.TrimSuffix(token, ":"))
		}
	}
	if len(missing) > 0 {
		return name, statusFail, "app.css has no " + strings.Join(missing, ", ") + "; run npx shadcn add @tungsten/theme"
	}

	return name, statusOK, "all present"
}

// builtin are node types the page draws without the renderer map.
var builtin = []string{"custom", "action"}

var rendererKey = regexp.MustCompile(`(?m)^\s*'?([a-z][a-z0-9.-]*)'?\s*:`)

// missingRenderers returns the node types in types that renderers.tsx has
// no entry for.
func missingRenderers(renderers string, types []string) []string {
	have := map[string]bool{}
	for _, m := range rendererKey.FindAllStringSubmatch(renderers, -1) {
		have[m[1]] = true
	}
	var missing []string
	for _, t := range types {
		if !have[t] && !slices.Contains(builtin, t) {
			missing = append(missing, t)
		}
	}

	return missing
}

var stringKey = regexp.MustCompile(`['"]([A-Za-z0-9_.:/-]+)['"]\s*:`)

// registeredKeys returns the string keys of resources/js/tungsten.tsx and
// of the plugins' installed files, which register custom components. It
// is a text search, so it may miss keys built at runtime.
func registeredKeys(dir string, l lock) map[string]bool {
	keys := map[string]bool{}
	scan := func(rel string) {
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil {
			return
		}
		for _, m := range stringKey.FindAllStringSubmatch(string(data), -1) {
			keys[m[1]] = true
		}
	}
	scan(ownedFile)
	for _, p := range l.Plugins {
		for rel := range p.Files {
			scan(rel)
		}
	}

	return keys
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	return keys
}
