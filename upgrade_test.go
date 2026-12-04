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

// registrySnapshot builds the @tungsten registry as it was at ref, or as
// it is in the working tree when ref is "", and returns the directory that
// holds base-nova/ and the other <base>-<style> folders. It needs git,
// node and npx with network access for shadcn, so the test that uses it
// skips without them.
func registrySnapshot(t *testing.T, ref string) string {
	t.Helper()
	if testing.Short() {
		t.Skip("builds two registries with the shadcn CLI")
	}
	for _, program := range []string{"git", "node", "npx"} {
		if _, err := exec.LookPath(program); err != nil {
			t.Skip(program + " is not installed")
		}
	}
	if dir, ok := snapshots.Load(ref); ok {
		return dir.(string)
	}

	work, err := os.MkdirTemp("", "tungsten-snapshot-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(work) })
	run := func(name string, args ...string) {
		cmd := exec.Command(name, args...)
		cmd.Dir = work
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, out)
		}
	}
	repo, _ := filepath.Abs(".")
	if ref == "" {
		for _, rel := range []string{"registry/src", "registry/variants", "registry/registry.json", "registry/build.mjs", "packages/core/package.json"} {
			if err := os.CopyFS(filepath.Join(work, rel), os.DirFS(filepath.Join(repo, rel))); err != nil {
				// A single file: copy it as one.
				data, readErr := os.ReadFile(filepath.Join(repo, rel))
				if readErr != nil {
					t.Fatal(err)
				}
				_ = os.MkdirAll(filepath.Dir(filepath.Join(work, rel)), 0o755)
				if err := os.WriteFile(filepath.Join(work, rel), data, 0o644); err != nil {
					t.Fatal(err)
				}
			}
		}
	} else {
		archive := filepath.Join(work, "src.tar")
		cmd := exec.Command("git", "archive", "-o", archive, ref, "registry", "packages/core/package.json")
		cmd.Dir = repo
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Skipf("git archive %s failed (a shallow clone?): %v\n%s", ref, err, out)
		}
		run("tar", "-xf", archive)
		_ = os.RemoveAll(filepath.Join(work, "registry", "public"))
	}
	run("node", "registry/build.mjs")
	dir := filepath.Join(work, "registry", "public")
	snapshots.Store(ref, dir)

	return dir
}

// registryItem is the part of a built registry item the fake sync reads.
type registryItem struct {
	RegistryDependencies []string `json:"registryDependencies"`
	Files                []struct {
		Content string `json:"content"`
		Target  string `json:"target"`
	} `json:"files"`
}

// fakeSync stands in for `npx tungsten sync`: it installs @tungsten items
// from a built registry the way addRegistryItems does, never overwriting a
// file and following @tungsten dependencies. Stock shadcn items are left
// out; the host already has them.
func fakeSync(registry string) processtest.AnswerFunc {
	return func(cmd *process.Command) processtest.Answer {
		seen := map[string]bool{}
		var install func(name string) error
		install = func(name string) error {
			if seen[name] {
				return nil
			}
			seen[name] = true
			data, err := os.ReadFile(filepath.Join(registry, "base-nova", name+".json"))
			if err != nil {
				return err
			}
			var item registryItem
			if err := json.Unmarshal(data, &item); err != nil {
				return err
			}
			for _, f := range item.Files {
				rel := strings.TrimPrefix(f.Target, "~/")
				if after, ok := strings.CutPrefix(f.Target, "@components/"); ok {
					rel = "resources/js/components/" + after
				}
				p := filepath.Join(cmd.Dir, filepath.FromSlash(rel))
				if _, err := os.Stat(p); err == nil {
					continue
				}
				if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
					return err
				}
				if err := os.WriteFile(p, []byte(f.Content), 0o644); err != nil {
					return err
				}
			}
			for _, dep := range item.RegistryDependencies {
				if after, ok := strings.CutPrefix(dep, "@tungsten/"); ok {
					if err := install(after); err != nil {
						return err
					}
				}
			}
			return nil
		}
		for _, arg := range cmd.Args[2:] {
			if err := install(strings.TrimPrefix(arg, "@tungsten/")); err != nil {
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
		Respond("npx tungsten sync *", fakeSync(registry))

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
		"package.json":          `{"name": "app"}`,
		"components.json":       `{"style": "base-nova", "registries": {}}`,
		"resources/css/app.css": ":root { --primary: x; --destructive: x; --success: x; --warning: x; --info: x; }\n",
	} {
		_ = os.MkdirAll(filepath.Dir(filepath.Join(dir, rel)), 0o755)
		if err := os.WriteFile(filepath.Join(dir, rel), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// Install from M7's registry, as that version would have.
	upgradeClient(t, dir, old).Command("tungsten:install --registry http://registry.test/v0.1.0/{style}/{name}.json").AssertSuccessful()
	lockPath := filepath.Join(dir, filepath.FromSlash(lockFile))
	var l struct {
		Version  string            `json:"version"`
		Protocol int               `json:"protocol"`
		Files    map[string]string `json:"files"`
	}
	data, _ := os.ReadFile(lockPath)
	if err := json.Unmarshal(data, &l); err != nil {
		t.Fatal(err)
	}
	l.Version, l.Protocol = "0.1.0", 0
	data, _ = json.Marshal(l)
	_ = os.WriteFile(lockPath, data, 0o644)

	upstream := func(rel string) string {
		t.Helper()
		var found string
		_ = filepath.WalkDir(filepath.Join(current, "base-nova"), func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || found != "" {
				return err
			}
			raw, _ := os.ReadFile(p)
			var item registryItem
			_ = json.Unmarshal(raw, &item)
			for _, f := range item.Files {
				if strings.HasSuffix(rel, strings.TrimPrefix(strings.TrimPrefix(f.Target, "~/"), "@components/")) {
					found = f.Content
				}
			}
			return nil
		})
		if found == "" {
			t.Fatalf("the current registry has no %s", rel)
		}
		return found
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

	upgradeClient(t, dir, current).Command("tungsten:upgrade --registry http://registry.test/v" + panel.Version + "/{style}/{name}.json").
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
	if components := read(t, dir, "components.json"); !strings.Contains(components, "v"+panel.Version+"/{style}") {
		t.Errorf("components.json is %s", components)
	}

	data, _ = os.ReadFile(lockPath)
	if err := json.Unmarshal(data, &l); err != nil {
		t.Fatal(err)
	}
	if l.Version != panel.Version || l.Protocol != 1 {
		t.Errorf("the lock is at %s, protocol %d", l.Version, l.Protocol)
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
		AssertOutputContains("npx tungsten sync @tungsten/panel")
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
