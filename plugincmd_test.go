package tungsten_test

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/process"
	"go.laravel.com/processtest"

	"github.com/florinp/tungsten/internal/testapp"
	"github.com/florinp/tungsten/panel"
)

const lockFile = "resources/js/components/tungsten/.tungsten-lock.json"

// installedApp returns an app directory as tungsten:install leaves it.
func installedApp(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	write := func(rel, content string) {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("package.json", `{"name": "app"}`)
	write("components.json", `{"style": "base-nova", "registries": {"@tungsten": "http://localhost/{style}/{name}.json"}}`)
	write("resources/js/tungsten.tsx", "export default {};\n")
	write(lockFile, `{"version": "0.1.0", "files": {"resources/js/tungsten.tsx": "abc"}}`)

	return dir
}

func pluginCommandClient(t *testing.T, dir string) (*laraveltest.Client, *processtest.Fake) {
	t.Helper()

	client := laraveltest.New(t, testapp.OptionsWith(panel.New[testapp.User]("admin")), testEnv,
		laraveltest.Env(map[string]string{"APP_BASE_PATH": dir}))
	// The sync writes the plugin's files, as shadcn would.
	sync := processtest.AnswerFunc(func(cmd *process.Command) processtest.Answer {
		for _, rel := range []string{"resources/js/components/announcements/banner.tsx", "resources/js/components/announcements/register.ts"} {
			p := filepath.Join(cmd.Dir, filepath.FromSlash(rel))
			_ = os.MkdirAll(filepath.Dir(p), 0o755)
			_ = os.WriteFile(p, []byte("// "+rel), 0o644)
		}
		return processtest.Result{Output: "tungsten: installed"}
	})

	return client, processtest.New(client).PreventStrayProcesses().Respond("npx tungsten sync *", sync)
}

func TestThePluginCommandInstallsItemsAndRecordsThem(t *testing.T) {
	dir := installedApp(t)
	client, processes := pluginCommandClient(t, dir)

	client.Command("tungsten:plugin @announcements=https://example.com/r/{name}.json @announcements/banner").
		AssertSuccessful().
		AssertErrorOutputContains("import { components as announcements } from '@/components/announcements/register';")
	processes.AssertRan("npx tungsten sync @announcements/banner")

	components, _ := os.ReadFile(filepath.Join(dir, "components.json"))
	if !strings.Contains(string(components), `"@announcements": "https://example.com/r/{name}.json"`) {
		t.Errorf("components.json is %s", components)
	}
	var l struct {
		Files   map[string]string `json:"files"`
		Plugins map[string]struct {
			URL   string            `json:"url"`
			Items []string          `json:"items"`
			Files map[string]string `json:"files"`
		} `json:"plugins"`
	}
	data, _ := os.ReadFile(filepath.Join(dir, lockFile))
	if err := json.Unmarshal(data, &l); err != nil {
		t.Fatal(err)
	}
	p := l.Plugins["@announcements"]
	if l.Files["resources/js/tungsten.tsx"] != "abc" || p.URL != "https://example.com/r/{name}.json" || len(p.Items) != 1 || len(p.Files) != 2 ||
		p.Files["resources/js/components/announcements/banner.tsx"] == "" {
		t.Errorf("the lock is %s", data)
	}
}

func TestThePluginCommandRefusesBadArguments(t *testing.T) {
	dir := installedApp(t)
	client, processes := pluginCommandClient(t, dir)

	for _, line := range []string{
		"tungsten:plugin @announcements=https://example.com/r/{name}.json",
		"tungsten:plugin announcements=https://example.com/r/{name}.json announcements/banner",
		"tungsten:plugin @tungsten=https://example.com/r/{name}.json @tungsten/panel",
		"tungsten:plugin @announcements=https://example.com/r/banner.json @announcements/banner",
		"tungsten:plugin @announcements=https://example.com/r/{name}.json @other/banner",
	} {
		client.Command(line).AssertFailed()
	}
	client.Command("tungsten:plugin --dry-run @announcements=https://example.com/r/{name}.json @announcements/banner").
		AssertSuccessful().AssertOutputContains("npx tungsten sync @announcements/banner")
	processes.AssertNothingRan()
}
