package tungsten_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/process"
	"go.laravel.com/processtest"

	"github.com/florinp/tungsten/internal/testapp"
	"github.com/florinp/tungsten/mfa"
	"github.com/florinp/tungsten/panel"
)

// m7 is the commit of M7, whose registry the upgrade test starts from.
const m7 = "f616355"

var snapshots sync.Map

// registrySnapshot returns the directory of the @tungsten registry's
// registry.json as it was at ref in this repository, or, when ref is "",
// as it is in the tungsten-registry checkout: TUNGSTEN_REGISTRY_DIR, or
// ../tungsten-registry. The test that uses it skips without git or the
// checkout.
func registrySnapshot(t *testing.T, ref string) string {
	t.Helper()
	if ref == "" {
		dir := os.Getenv("TUNGSTEN_REGISTRY_DIR")
		if dir == "" {
			dir = filepath.Join("..", "tungsten-registry")
		}
		if _, err := os.Stat(filepath.Join(dir, "registry.json")); err != nil {
			t.Skip("no tungsten-registry checkout at " + dir + "; set TUNGSTEN_REGISTRY_DIR")
		}
		abs, err := filepath.Abs(dir)
		if err != nil {
			t.Fatal(err)
		}
		return abs
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	if dir, ok := snapshots.Load(ref); ok {
		return dir.(string)
	}

	work, err := os.MkdirTemp("", "tungsten-snapshot-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(work) })
	archive := filepath.Join(work, "src.tar")
	cmd := exec.Command("git", "archive", "-o", archive, ref, "registry")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Skipf("git archive %s failed (a shallow clone?): %v\n%s", ref, err, out)
	}
	cmd = exec.Command("tar", "-xf", archive)
	cmd.Dir = work
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("tar: %v\n%s", err, out)
	}
	dir := filepath.Join(work, "registry")
	snapshots.Store(ref, dir)

	return dir
}

// registryItem is the part of a registry.json item the fake sync reads.
type registryItem struct {
	Name                 string   `json:"name"`
	RegistryDependencies []string `json:"registryDependencies"`
	Files                []struct {
		Path   string `json:"path"`
		Target string `json:"target"`
	} `json:"files"`
}

// registryItems reads the items of the registry.json in dir, by name.
func registryItems(t *testing.T, dir string) map[string]registryItem {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "registry.json"))
	if err != nil {
		t.Fatal(err)
	}
	var registry struct {
		Items []registryItem `json:"items"`
	}
	if err := json.Unmarshal(data, &registry); err != nil {
		t.Fatal(err)
	}
	items := map[string]registryItem{}
	for _, item := range registry.Items {
		items[item.Name] = item
	}

	return items
}

// tungstenItem returns the name of the @tungsten item an address names: a
// GitHub address (florinp/tungsten-registry/panel#v0.2.0), a built item
// file (/dist/panel.json), or, in M7's registry, @tungsten/panel. Stock
// shadcn items, such as button, are not @tungsten items.
func tungstenItem(address string) (string, bool) {
	if name, ok := strings.CutPrefix(address, "@tungsten/"); ok {
		return name, true
	}
	if name, ok := strings.CutPrefix(address, "florinp/tungsten-registry/"); ok {
		name, _, _ = strings.Cut(name, "#")
		return name, true
	}
	if strings.HasSuffix(address, ".json") {
		return strings.TrimSuffix(filepath.Base(address), ".json"), true
	}

	return "", false
}

// targetPath returns where an item file's target is written in the app.
func targetPath(target string) string {
	if after, ok := strings.CutPrefix(target, "@components/"); ok {
		return "resources/js/components/" + after
	}

	return strings.TrimPrefix(target, "~/")
}

// fakeSync stands in for `npx tungsten sync`: it installs @tungsten items
// from the registry.json in registry the way addRegistryItems does, never
// overwriting a file and following @tungsten dependencies. Stock shadcn
// items are left out; the host already has them.
func fakeSync(t *testing.T, registry string) processtest.AnswerFunc {
	items := registryItems(t, registry)
	return func(cmd *process.Command) processtest.Answer {
		seen := map[string]bool{}
		var install func(name string) error
		install = func(name string) error {
			if seen[name] {
				return nil
			}
			seen[name] = true
			item, ok := items[name]
			if !ok {
				return errors.New("the registry has no item " + name)
			}
			for _, f := range item.Files {
				content, err := os.ReadFile(filepath.Join(registry, filepath.FromSlash(f.Path)))
				if err != nil {
					return err
				}
				p := filepath.Join(cmd.Dir, filepath.FromSlash(targetPath(f.Target)))
				if _, err := os.Stat(p); err == nil {
					continue
				}
				if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
					return err
				}
				if err := os.WriteFile(p, content, 0o644); err != nil {
					return err
				}
			}
			for _, dep := range item.RegistryDependencies {
				if name, ok := tungstenItem(dep); ok {
					if err := install(name); err != nil {
						return err
					}
				}
			}
			return nil
		}
		for _, arg := range cmd.Args[2:] {
			name, ok := tungstenItem(arg)
			if !ok {
				return processtest.Result{ExitCode: 1, ErrorOutput: "not a @tungsten item: " + arg}
			}
			// M7's registry had no separate base adapter: lib carried it.
			if _, ok := items[name]; !ok && strings.HasPrefix(name, "slot") {
				continue
			}
			if err := install(name); err != nil {
				return processtest.Result{ExitCode: 1, ErrorOutput: err.Error()}
			}
		}
		return processtest.Result{Output: "tungsten: installed"}
	}
}

func sha(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// upgradeClient runs commands against the app in dir, with npm faked and
// the sync installing from registry.
func upgradeClient(t *testing.T, dir, registry string) *laraveltest.Client {
	t.Helper()

	client := laraveltest.New(t, testapp.OptionsWith(panel.New[testapp.User]("admin")), testEnv,
		laraveltest.Env(map[string]string{"APP_BASE_PATH": dir}))
	processtest.New(client).PreventStrayProcesses().
		Respond("npm install *", processtest.Result{}).
		Respond("npx tungsten sync *", fakeSync(t, registry))

	return client
}

// TestUpgradingFromM7ReplacesPristineFilesAndDiffsModifiedOnes is M8's
// upgrade criterion: an app installed from M7's registry, upgraded to this
// version's, gets the new version of every file it left alone, keeps its
// changed and deleted files, and gets a diff and a merge prompt for each
// changed file.
func TestUpgradingFromM7ReplacesPristineFilesAndDiffsModifiedOnes(t *testing.T) {
	old := registrySnapshot(t, m7)
	current := registrySnapshot(t, "")

	dir := t.TempDir()
	for rel, content := range map[string]string{
		"package.json": `{"name": "app"}`,
		// M7's installer added its registry to components.json.
		"components.json":       `{"style": "base-nova", "registries": {"@tungsten": "http://registry.test/v0.1.0/{style}/{name}.json"}}`,
		"resources/css/app.css": ":root { --primary: x; --destructive: x; --success: x; --warning: x; --info: x; }\n",
	} {
		_ = os.MkdirAll(filepath.Dir(filepath.Join(dir, rel)), 0o755)
		if err := os.WriteFile(filepath.Join(dir, rel), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// Install from M7's registry, as that version would have.
	upgradeClient(t, dir, old).Command("tungsten:install --registry " + old).AssertSuccessful()
	lockPath := filepath.Join(dir, filepath.FromSlash(lockFile))
	var l struct {
		Version  string            `json:"version"`
		Protocol int               `json:"protocol"`
		Registry string            `json:"registry"`
		Files    map[string]string `json:"files"`
	}
	data, _ := os.ReadFile(lockPath)
	if err := json.Unmarshal(data, &l); err != nil {
		t.Fatal(err)
	}
	// As M7 wrote it: no protocol, and no registry.
	l.Version, l.Protocol, l.Registry = "0.1.0", 0, ""
	data, _ = json.Marshal(l)
	_ = os.WriteFile(lockPath, data, 0o644)

	currentItems := registryItems(t, current)
	upstream := func(rel string) string {
		t.Helper()
		for _, item := range currentItems {
			for _, f := range item.Files {
				if targetPath(f.Target) == rel && !strings.HasPrefix(f.Path, "variants/") {
					return read(t, current, f.Path)
				}
			}
		}
		t.Fatalf("the current registry has no %s", rel)
		return ""
	}
	const (
		shell  = "resources/js/components/tungsten/shell.tsx"
		page   = "resources/js/components/tungsten/page.tsx"
		table  = "resources/js/components/tungsten/table/table.tsx"
		widget = "resources/js/components/tungsten/widgets/widgets.tsx"
	)
	for _, rel := range []string{shell, page, table} {
		installed, err := os.ReadFile(filepath.Join(dir, rel))
		if err != nil {
			t.Fatal(err)
		}
		if string(installed) == upstream(rel) {
			t.Fatalf("%s is the same in M7's registry and this one; pick a file that changed", rel)
		}
	}
	// The developer edits the shell and deletes the widgets file.
	edited := "// Our own sidebar tweak.\n" + read(t, dir, shell)
	_ = os.WriteFile(filepath.Join(dir, shell), []byte(edited), 0o644)
	_ = os.Remove(filepath.Join(dir, widget))

	upgradeClient(t, dir, current).Command("tungsten:upgrade --registry " + current).
		AssertSuccessful().
		AssertErrorOutputContains("Upgrading the admin UI from 0.1.0 to " + panel.Version).
		AssertErrorOutputContains("1 changed files kept their changes").
		AssertErrorOutputContains("Running tungsten:doctor")

	// Pristine files are now this version's.
	for _, rel := range []string{page, table} {
		if read(t, dir, rel) != upstream(rel) {
			t.Errorf("%s was not replaced with the new version", rel)
		}
	}
	// The edited file keeps its edit, and a diff to the new version is
	// written beside a copy of it and the prompt.
	if read(t, dir, shell) != edited {
		t.Error("the edited shell was overwritten")
	}
	out := "storage/framework/tungsten-upgrade/" + panel.Version + "/"
	diff := read(t, dir, out+shell+".diff")
	if !strings.Contains(diff, "-// Our own sidebar tweak.") || !strings.Contains(diff, "+++ b/"+shell+" ("+panel.Version+")") || !strings.Contains(diff, "HookSlot") {
		t.Errorf("the diff doesn't take the edit out and the new version in:\n%s", diff)
	}
	if read(t, dir, out+shell+".upstream") != upstream(shell) {
		t.Error("the upstream copy is not the new version")
	}
	if prompt := read(t, dir, out+"PROMPT.md"); !strings.Contains(prompt, shell) || !strings.Contains(prompt, out+shell+".diff") {
		t.Errorf("the prompt is\n%s", prompt)
	}
	// The deleted file stays deleted.
	if _, err := os.Stat(filepath.Join(dir, widget)); !errors.Is(err, fs.ErrNotExist) {
		t.Error("the deleted widgets file came back")
	}
	// The registry is no longer a components.json namespace.
	if components := read(t, dir, "components.json"); strings.Contains(components, "@tungsten") {
		t.Errorf("components.json is %s", components)
	}

	data, _ = os.ReadFile(lockPath)
	if err := json.Unmarshal(data, &l); err != nil {
		t.Fatal(err)
	}
	if l.Version != panel.Version || l.Protocol != 1 || l.Registry != current {
		t.Errorf("the lock is at %s, protocol %d, from %s", l.Version, l.Protocol, l.Registry)
	}
	if l.Files[shell] != sha([]byte(upstream(shell))) || l.Files[page] != sha([]byte(upstream(page))) {
		t.Error("the lock doesn't record the new version's hashes")
	}
	if _, ok := l.Files[widget]; !ok {
		t.Error("the lock forgot the deleted file, so the next upgrade would bring it back")
	}

	// A second upgrade has nothing to do.
	upgradeClient(t, dir, current).Command("tungsten:upgrade").AssertSuccessful().AssertErrorOutputContains("up to date")
}

func TestUpgradeDryRunChangesNothing(t *testing.T) {
	dir := installedApp(t)
	tsx := filepath.Join(dir, "resources/js/components/tungsten/page.tsx")
	_ = os.MkdirAll(filepath.Dir(tsx), 0o755)
	_ = os.WriteFile(tsx, []byte("export {};\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, filepath.FromSlash(lockFile)),
		[]byte(`{"version": "0.1.0", "files": {"resources/js/components/tungsten/page.tsx": "`+sha([]byte("export {};\n"))+`"}}`), 0o644)
	before := read(t, dir, "components.json")

	client := laraveltest.New(t, testapp.OptionsWith(panel.New[testapp.User]("admin")), testEnv,
		laraveltest.Env(map[string]string{"APP_BASE_PATH": dir}))
	processtest.New(client).PreventStrayProcesses()
	client.Command("tungsten:upgrade --dry-run").AssertSuccessful().
		AssertOutputContains("resources/js/components/tungsten/page.tsx").
		AssertOutputContains("replace").
		AssertOutputContains("npx tungsten sync florinp/tungsten-registry/panel#v" + panel.Version + " florinp/tungsten-registry/slot#v" + panel.Version)
	if read(t, dir, "components.json") != before {
		t.Error("the dry run changed components.json")
	}
}

func TestDoctorReportsMismatchesAndMissingComponents(t *testing.T) {
	dir := installedApp(t)
	_ = os.MkdirAll(filepath.Join(dir, "resources", "css"), 0o755)
	_ = os.WriteFile(filepath.Join(dir, "resources", "css", "app.css"), []byte(":root { --primary: x; --destructive: x; }\n"), 0o644)
	p := panel.New[testapp.User]("admin")
	client := laraveltest.New(t, testapp.OptionsWith(p), testEnv, laraveltest.Env(map[string]string{"APP_BASE_PATH": dir}))
	processtest.New(client).PreventStrayProcesses()

	client.Command("tungsten:doctor").AssertExitCode(1).
		AssertOutputContains("the UI was installed from 0.1.0").
		AssertOutputContains("not installed; run npm install").
		AssertOutputContains("app.css has no --success, --warning, --info").
		AssertOutputContains("renderers.tsx is missing").
		AssertOutputContains("Laravel for Go")
}

func TestDoctorWantsTheMFARenderersInAnMFAPanel(t *testing.T) {
	dir := installedApp(t)
	renderers := filepath.Join(dir, "resources/js/components/tungsten/renderers.tsx")
	_ = os.MkdirAll(filepath.Dir(renderers), 0o755)
	_ = os.WriteFile(renderers, []byte("export const renderers = { form: SchemaForm, 'mfa.methods': MFAMethodsNode };\n"), 0o644)
	p := panel.New[testapp.User]("admin").MFA(mfa.App())
	client := laraveltest.New(t, testapp.OptionsWith(p), testEnv, laraveltest.Env(map[string]string{"APP_BASE_PATH": dir}))
	processtest.New(client).PreventStrayProcesses()

	client.Command("tungsten:doctor").AssertExitCode(1).
		AssertOutputContains("mfa.qr-code").
		AssertOutputContains("mfa.recovery-codes").
		AssertOutputContains("field.one-time-code")
}

func TestDoctorChecksTheRegistryTheUIWasInstalledFrom(t *testing.T) {
	for _, tc := range []struct{ registry, want string }{
		{"", "installed from the hosted registry the framework no longer uses"},
		{"florinp/tungsten-registry#v0.9.0", "is not this version's tag, v" + panel.Version},
		{"florinp/tungsten-registry#v" + panel.Version, "florinp/tungsten-registry#v" + panel.Version},
		{"/src/tungsten-registry/dist", "the local build in /src/tungsten-registry/dist"},
	} {
		dir := installedApp(t)
		_ = os.WriteFile(filepath.Join(dir, filepath.FromSlash(lockFile)),
			[]byte(`{"version": "`+panel.Version+`", "registry": "`+tc.registry+`", "files": {}}`), 0o644)
		client := laraveltest.New(t, testapp.OptionsWith(panel.New[testapp.User]("admin")), testEnv,
			laraveltest.Env(map[string]string{"APP_BASE_PATH": dir}))
		processtest.New(client).PreventStrayProcesses()
		client.Command("tungsten:doctor").AssertOutputContains(tc.want)
	}
}
