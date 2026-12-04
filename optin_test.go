package tungsten_test

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/process"
	"go.laravel.com/processtest"

	"github.com/florinp/tungsten/internal/testapp"
	"github.com/florinp/tungsten/panel"
)

// optInClient runs commands against the app in dir with npm faked: the
// sync writes the page entry and one extras module per opt-in item named.
func optInClient(t *testing.T, dir string, p panel.Any) (*laraveltest.Client, *processtest.Fake) {
	t.Helper()

	client := laraveltest.New(t, testapp.OptionsWith(p), testEnv, laraveltest.Env(map[string]string{"APP_BASE_PATH": dir}))
	sync := processtest.AnswerFunc(func(cmd *process.Command) processtest.Answer {
		files := []string{"resources/js/pages/tungsten/Page.tsx", "resources/js/components/tungsten/renderers.tsx"}
		for _, arg := range cmd.Args[2:] {
			if name, ok := cutTungsten(arg); ok && name != "panel" && name != "slot" {
				files = append(files, "resources/js/components/tungsten/extras/"+name+".ts")
			}
		}
		for _, rel := range files {
			p := filepath.Join(cmd.Dir, filepath.FromSlash(rel))
			_ = os.MkdirAll(filepath.Dir(p), 0o755)
			if _, err := os.Stat(p); err != nil {
				_ = os.WriteFile(p, []byte("// "+rel+"\n"), 0o644)
			}
		}
		return processtest.Result{Output: "tungsten: installed"}
	})

	return client, processtest.New(client).PreventStrayProcesses().
		Respond("npm install *", processtest.Result{}).
		Respond("npx tungsten sync *", sync)
}

func cutTungsten(arg string) (string, bool) {
	return tungstenItem(arg)
}

// syncOf is the sync command tungsten:install runs for a base-* app with
// the default registry and the opt-in items, as processtest shows it: each
// address is quoted for its #.
func syncOf(items ...string) string {
	cmd := "npx tungsten sync"
	for _, item := range append([]string{"panel", "slot"}, items...) {
		cmd += " 'florinp/tungsten-registry/" + item + "#v" + panel.Version + "'"
	}
	return cmd
}

func lockItems(t *testing.T, dir string) []string {
	t.Helper()

	var l struct {
		Items []string `json:"items"`
	}
	data, err := os.ReadFile(filepath.Join(dir, lockFile))
	if err == nil {
		err = json.Unmarshal(data, &l)
	}
	if err != nil {
		t.Fatal(err)
	}

	return l.Items
}

func TestInstallAddsOptInItemsOnlyWhenAsked(t *testing.T) {
	dir := installedApp(t)
	_ = os.Remove(filepath.Join(dir, lockFile))
	client, processes := optInClient(t, dir, panel.New[testapp.User]("admin"))

	client.Command("tungsten:install").AssertSuccessful()
	processes.AssertRan(syncOf())
	if items := lockItems(t, dir); len(items) != 0 {
		t.Errorf("a plain install recorded the opt-in items %v", items)
	}
	if _, err := os.Stat(filepath.Join(dir, "resources/js/components/tungsten/extras")); err == nil {
		t.Error("a plain install wrote opt-in modules")
	}

	client.Command("tungsten:install --with rich-editor,@tungsten/builder").AssertSuccessful()
	processes.AssertRan(syncOf("builder", "rich-editor"))
	if items := lockItems(t, dir); !slices.Equal(items, []string{"builder", "rich-editor"}) {
		t.Errorf("the lock records the opt-in items %v", items)
	}

	// A later install keeps the items installed before.
	client.Command("tungsten:install --with code-editor").AssertSuccessful()
	processes.AssertRan(syncOf("builder", "code-editor", "rich-editor"))

	// So does an upgrade.
	_ = os.WriteFile(filepath.Join(dir, lockFile), []byte(`{"version": "0.1.0", "items": ["builder"], "files": {}}`), 0o644)
	client.Command("tungsten:upgrade --dry-run").AssertSuccessful().AssertOutputContains(strings.ReplaceAll(syncOf("builder"), "'", ""))
}

func TestInstallRefusesAnUnknownOptInItem(t *testing.T) {
	dir := installedApp(t)
	client, processes := optInClient(t, dir, panel.New[testapp.User]("admin"))

	client.Command("tungsten:install --with charts").AssertFailed().AssertErrorOutputContains(`"charts" is not an opt-in item`)
	processes.AssertNothingRan()
}

func TestDoctorNamesTheOptInItemsAPanelNeeds(t *testing.T) {
	dir := installedApp(t)
	renderers := filepath.Join(dir, "resources/js/components/tungsten/renderers.tsx")
	_ = os.MkdirAll(filepath.Join(filepath.Dir(renderers), "extras"), 0o755)
	_ = os.WriteFile(renderers, []byte("export const renderers = { form: SchemaForm, 'field.text-input': TextInputField };\n"), 0o644)
	client, _ := optInClient(t, dir, testapp.ContentPanel())

	client.Command("tungsten:doctor").AssertExitCode(1).
		AssertOutputContains("builder, code-editor, markdown-editor, rich-editor, which is not installed").
		AssertOutputContains("laravel tungsten:install --with builder,code-editor,markdown-editor,rich-editor")

	for name, keys := range map[string]string{
		"builder":         "'field.builder': BuilderField, 'builder.block': BuilderBlock",
		"code-editor":     "'field.code-editor': CodeEditorField",
		"markdown-editor": "'field.markdown-editor': MarkdownEditorField",
	} {
		_ = os.WriteFile(filepath.Join(filepath.Dir(renderers), "extras", name+".ts"), []byte("export const renderers = {\n  "+keys+",\n};\n"), 0o644)
	}
	client.Command("tungsten:doctor").AssertExitCode(1).
		AssertOutputContains("the panel uses rich-editor, which is not installed").
		AssertOutputContains("--with rich-editor")
}

func TestDoctorNamesTheTableAndSearchItems(t *testing.T) {
	dir := installedApp(t)
	renderers := filepath.Join(dir, "resources/js/components/tungsten/renderers.tsx")
	_ = os.WriteFile(renderers, []byte("export const renderers = { form: SchemaForm, 'field.text-input': TextInputField };\n"), 0o644)
	client, _ := optInClient(t, dir, testapp.OrdersPanel())

	client.Command("tungsten:doctor").AssertExitCode(1).
		AssertOutputContains("global-search, query-builder, table-grouping, table-reorder, table-summaries, which is not installed")
}

func TestInstallNeverOverwritesTheDevelopersConfig(t *testing.T) {
	dir := installedApp(t)
	config := filepath.Join(dir, "resources", "js", "tungsten.tsx")
	mine := "export default { components: { 'app.rating': Rating } };\n"
	if err := os.WriteFile(config, []byte(mine), 0o644); err != nil {
		t.Fatal(err)
	}
	client := laraveltest.New(t, testapp.OptionsWith(panel.New[testapp.User]("admin")), testEnv, laraveltest.Env(map[string]string{"APP_BASE_PATH": dir}))
	// A sync that writes every file of the registry, as an overwriting
	// shadcn would.
	sync := processtest.AnswerFunc(func(cmd *process.Command) processtest.Answer {
		for _, rel := range []string{"resources/js/pages/tungsten/Page.tsx", "resources/js/components/tungsten/renderers.tsx", "resources/js/tungsten.tsx"} {
			p := filepath.Join(cmd.Dir, filepath.FromSlash(rel))
			_ = os.MkdirAll(filepath.Dir(p), 0o755)
			_ = os.WriteFile(p, []byte("// "+rel+" from the registry\n"), 0o644)
		}
		return processtest.Result{Output: "tungsten: installed"}
	})
	processtest.New(client).PreventStrayProcesses().
		Respond("npm install *", processtest.Result{}).
		Respond("npx tungsten sync *", sync)

	client.Command("tungsten:install").AssertSuccessful()
	if got, _ := os.ReadFile(config); string(got) != mine {
		t.Errorf("after the install resources/js/tungsten.tsx is %q, want the developer's", got)
	}
}

func TestInstallPicksTheBaseAdapterForTheAppsStyle(t *testing.T) {
	dir := installedApp(t)
	_ = os.WriteFile(filepath.Join(dir, "components.json"), []byte(`{"style": "radix-maia"}`), 0o644)
	client, processes := optInClient(t, dir, panel.New[testapp.User]("admin"))

	client.Command("tungsten:install").AssertSuccessful()
	processes.AssertRan(strings.Replace(syncOf(), "/slot#", "/slot-radix#", 1))

	_ = os.WriteFile(filepath.Join(dir, "components.json"), []byte(`{"style": "new-york"}`), 0o644)
	client.Command("tungsten:install").AssertExitCode(1).AssertErrorOutputContains(`style is "new-york"`)
}

func TestInstallTakesALocalRegistryBuild(t *testing.T) {
	dir := installedApp(t)
	build := t.TempDir()
	client, processes := optInClient(t, dir, panel.New[testapp.User]("admin"))

	client.Command("tungsten:install --registry " + build).AssertSuccessful()
	processes.AssertRan("npx tungsten sync " + filepath.Join(build, "panel.json") + " " + filepath.Join(build, "slot.json"))
	var l struct {
		Registry string `json:"registry"`
	}
	data, _ := os.ReadFile(filepath.Join(dir, lockFile))
	if err := json.Unmarshal(data, &l); err != nil || l.Registry != build {
		t.Errorf("the lock records the registry %q, want %s", l.Registry, build)
	}

	client.Command("tungsten:install --registry ./no-such-dir").AssertExitCode(2).AssertErrorOutputContains("neither owner/repo#ref nor a directory")
}
