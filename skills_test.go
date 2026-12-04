package tungsten_test

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/florinp/tungsten/internal/testapp"
	"github.com/florinp/tungsten/panel"
)

const (
	mainSkill = ".agents/skills/writing-tungsten-panels/SKILL.md"
	docsPath  = ".agents/skills/writing-tungsten-panels/scripts/docs-path.sh"
	testSkill = ".agents/skills/testing-tungsten-panels/SKILL.md"
	formSkill = ".agents/skills/tungsten-forms-and-infolists/SKILL.md"
)

func lockSkills(t *testing.T, dir string) map[string]string {
	t.Helper()

	var l struct {
		Skills map[string]string `json:"skills"`
	}
	data, err := os.ReadFile(filepath.Join(dir, lockFile))
	if err == nil {
		err = json.Unmarshal(data, &l)
	}
	if err != nil {
		t.Fatal(err)
	}

	return l.Skills
}

func readApp(t *testing.T, dir, rel string) string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}

	return string(data)
}

func writeApp(t *testing.T, dir, rel, content string) {
	t.Helper()

	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestInstallWritesTheAgentSkills(t *testing.T) {
	dir := installedApp(t)
	client, _ := optInClient(t, dir, panel.New[testapp.User]("admin"))

	client.Command("tungsten:install").AssertSuccessful().
		AssertErrorOutputContains("Writing the agent skills to .agents/skills").
		AssertErrorOutputContains("List the agent skills in AGENTS.md")

	skill := readApp(t, dir, mainSkill)
	if !strings.HasPrefix(skill, "---\nname: writing-tungsten-panels\n") {
		t.Errorf("%s starts %q", mainSkill, skill[:min(len(skill), 60)])
	}
	if info, err := os.Stat(filepath.Join(dir, docsPath)); err != nil || info.Mode()&0o100 == 0 {
		t.Errorf("%s is not executable: %v", docsPath, err)
	}
	if sums := lockSkills(t, dir); sums[mainSkill] != sha([]byte(skill)) || sums[docsPath] == "" {
		t.Errorf("the lock records the skills %v", sums)
	}

	// An app whose AGENTS.md lists the skills isn't told to again.
	writeApp(t, dir, "AGENTS.md", "- `writing-tungsten-panels` — Tungsten.\n")
	client.Command("tungsten:install").AssertSuccessful().AssertErrorOutputMissing("List the agent skills in AGENTS.md")
}

func TestInstallKeepsTheSkillsTheDeveloperChanged(t *testing.T) {
	dir := installedApp(t)
	client, _ := optInClient(t, dir, panel.New[testapp.User]("admin"))
	client.Command("tungsten:install").AssertSuccessful()
	fresh := readApp(t, dir, mainSkill)

	writeApp(t, dir, testSkill, "my own testing notes\n")
	if err := os.Remove(filepath.Join(dir, formSkill)); err != nil {
		t.Fatal(err)
	}
	// An unchanged skill of an older version.
	writeApp(t, dir, mainSkill, "an older version\n")
	sums := lockSkills(t, dir)
	sums[mainSkill] = sha([]byte("an older version\n"))
	data, _ := os.ReadFile(filepath.Join(dir, lockFile))
	var l map[string]any
	if err := json.Unmarshal(data, &l); err != nil {
		t.Fatal(err)
	}
	l["skills"] = sums
	data, _ = json.Marshal(l)
	writeApp(t, dir, lockFile, string(data))

	client.Command("tungsten:install").AssertSuccessful().
		AssertOutputContains("kept " + testSkill + ", which you changed")

	if got := readApp(t, dir, testSkill); got != "my own testing notes\n" {
		t.Errorf("the changed skill is %q", got)
	}
	if _, err := os.Stat(filepath.Join(dir, formSkill)); err == nil {
		t.Error("the install brought back a deleted skill")
	}
	if got := readApp(t, dir, mainSkill); got != fresh {
		t.Error("the install kept an unchanged skill of an older version")
	}
}

func TestInstallSkipsTheSkillsWhenAsked(t *testing.T) {
	dir := installedApp(t)
	client, _ := optInClient(t, dir, panel.New[testapp.User]("admin"))

	client.Command("tungsten:install --skip-skills").AssertSuccessful().AssertErrorOutputMissing("agent skills")
	if _, err := os.Stat(filepath.Join(dir, ".agents")); err == nil {
		t.Error("--skip-skills wrote .agents")
	}

	client.Command("tungsten:install --dry-run").AssertSuccessful().AssertErrorOutputContains("Writing the agent skills")
	if _, err := os.Stat(filepath.Join(dir, ".agents")); err == nil {
		t.Error("--dry-run wrote .agents")
	}
}

func TestUpgradeAddsTheSkillsAndSetsChangedOnesAside(t *testing.T) {
	dir := installedApp(t)
	client, _ := optInClient(t, dir, panel.New[testapp.User]("admin"))
	writeApp(t, dir, testSkill, "my own testing notes\n")

	client.Command("tungsten:upgrade --dry-run").AssertSuccessful().
		AssertOutputContains(mainSkill).AssertOutputContains("added")
	if _, err := os.Stat(filepath.Join(dir, mainSkill)); err == nil {
		t.Error("the dry run wrote a skill")
	}

	upstream := "storage/framework/tungsten-upgrade/" + panel.Version + "/" + testSkill + ".upstream"
	client.Command("tungsten:upgrade").AssertSuccessful().
		AssertErrorOutputContains("List the agent skills in AGENTS.md").
		AssertOutputContains(upstream)

	if !strings.Contains(readApp(t, dir, mainSkill), "name: writing-tungsten-panels") {
		t.Error("the upgrade didn't write the main skill")
	}
	if got := readApp(t, dir, testSkill); got != "my own testing notes\n" {
		t.Errorf("the upgrade replaced the developer's skill with %q", got)
	}
	if !strings.Contains(readApp(t, dir, upstream), "name: testing-tungsten-panels") {
		t.Error("the upgrade didn't set the new version of the changed skill aside")
	}
	if sums := lockSkills(t, dir); sums[mainSkill] == "" || sums[testSkill] != "" {
		t.Errorf("the lock records the skills %v", sums)
	}
}
