package tungsten

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/process"

	"github.com/florinp/tungsten/internal/udiff"
	"github.com/florinp/tungsten/panel"
	"github.com/florinp/tungsten/wire"
)

// UpgradeCommand is `laravel tungsten:upgrade`: it moves the app's admin UI
// to the Go module's version (ADR-003). Files the developer never changed
// are replaced. Changed files are kept, and the upstream changes are
// written next to a prompt for merging them, under
// storage/framework/tungsten-upgrade/<version>/ (S21).
type UpgradeCommand struct {
	dryRun   bool
	restore  bool
	force    string
	registry string
	core     string
	// skipSkills leaves the agent skills as they are.
	skipSkills bool
	// doctor runs after the upgrade.
	doctor *DoctorCommand
}

func (*UpgradeCommand) Name() string { return "tungsten:upgrade" }

func (*UpgradeCommand) Description() string {
	return "Upgrade the installed admin UI to this version of Tungsten, keeping your changes"
}

func (c *UpgradeCommand) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&c.dryRun, "dry-run", false, "list what would change without changing anything or running npm")
	flags.BoolVar(&c.restore, "restore", false, "recreate installed files that you deleted")
	flags.StringVar(&c.force, "force", "", "comma-separated changed files to replace with the new version anyway (your copy is saved next to the diff)")
	flags.StringVar(&c.registry, "registry", defaultRegistry, registryFlag)
	flags.StringVar(&c.core, "core", defaultCore, "the npm package spec of @tungsten-admin/core, such as a path to a packed .tgz")
	flags.BoolVar(&c.skipSkills, "skip-skills", false, "leave the skills for coding agents in "+skillsPath+" as they are")
}

// fileState is what the upgrade found for one installed file.
type fileState string

const (
	statePristine fileState = "pristine"
	stateModified fileState = "modified"
	stateMissing  fileState = "missing"
)

// ownedFile is installed once and then belongs to the developer, so the
// upgrade never touches it.
const ownedFile = "resources/js/tungsten.tsx"

// upgradeDir is where the diffs and the merge prompt go (S21).
func upgradeDir(version string) string { return "storage/framework/tungsten-upgrade/" + version }

// tracked reports whether rel is a file of the @tungsten registry that the
// lock records.
func tracked(rel string) bool {
	return strings.HasPrefix(rel, "resources/js/components/tungsten/") || rel == "resources/js/pages/tungsten/Page.tsx"
}

func (c *UpgradeCommand) Run(ctx context.Context, out *console.Console) error {
	dir := config.From(ctx).App.BasePath
	if dir == "" {
		var err error
		if dir, err = os.Getwd(); err != nil {
			return err
		}
	}
	l, err := readLock(dir)
	if err != nil {
		return err
	}
	registry, err := parseRegistry(c.registry)
	if err != nil {
		return err
	}
	target := panel.Version
	forced := map[string]bool{}
	for _, rel := range strings.Split(c.force, ",") {
		if rel = strings.TrimSpace(rel); rel != "" {
			forced[filepath.ToSlash(rel)] = true
		}
	}
	if l.Version == target && len(forced) == 0 && !c.restore {
		out.Success("The admin UI is up to date (" + target + ").")
		return c.runDoctor(ctx, out)
	}
	componentsJSON := filepath.Join(dir, "components.json")
	style, err := componentsStyle(componentsJSON)
	if err != nil {
		return fmt.Errorf("tungsten:upgrade: %w", err)
	}
	slot, err := slotItem(style)
	if err != nil {
		return fmt.Errorf("tungsten:upgrade: %w", err)
	}

	// Classify every installed file against the hash it had when it was
	// written.
	states := map[string]fileState{}
	var paths []string
	for rel, sum := range l.Files {
		if rel == ownedFile || !tracked(rel) {
			continue
		}
		paths = append(paths, rel)
		if states[rel], err = stateOf(dir, rel, sum); err != nil {
			return err
		}
	}
	slices.Sort(paths)
	for rel := range forced {
		if states[rel] != stateModified {
			return console.Usagef("--force names %s, which is not a changed installed file", rel)
		}
	}

	out.Info(fmt.Sprintf("Upgrading the admin UI from %s to %s.", l.Version, target))
	if c.dryRun {
		rows := make([][]string, 0, len(paths))
		for _, rel := range paths {
			action := map[fileState]string{statePristine: "replace", stateModified: "keep, write a diff", stateMissing: "leave deleted"}[states[rel]]
			if states[rel] == stateMissing && c.restore {
				action = "restore"
			}
			if forced[rel] {
				action = "replace, save your copy"
			}
			rows = append(rows, []string{rel, string(states[rel]), action})
		}
		if !c.skipSkills {
			_, changes, err := syncSkills(dir, l.Skills, upgradeDir(target), false)
			if err != nil {
				return err
			}
			for _, ch := range changes {
				rows = append(rows, []string{ch.file, ch.state, ch.result})
			}
		}
		out.Table([]string{"File", "State", "Upgrade"}, rows)
		out.Step("Would run")
		out.Line("  npm install --save-exact --no-audit --no-fund " + c.core)
		out.Line("  npx " + strings.Join(syncArgs(registry, slot, l.Items), " "))
		return nil
	}

	// Before the registry moved to GitHub, the installer added it to
	// components.json as the @tungsten namespace (ADR-017).
	if err := addRegistry(componentsJSON, "@tungsten", ""); err != nil {
		return err
	}
	run := func(step, program string, args ...string) error {
		out.Step(step)
		line := program + " " + strings.Join(args, " ")
		res, err := process.Dir(dir).Input("").Run(ctx, program, args...)
		if err != nil {
			return fmt.Errorf("%s: %w", line, err)
		}
		if res.Failed() {
			return fmt.Errorf("%s failed with exit code %d:\n%s%s", line, res.ExitCode, res.Output, res.ErrorOutput)
		}
		return nil
	}
	if err := run("Installing @tungsten-admin/core "+target, "npm", "install", "--save-exact", "--no-audit", "--no-fund", c.core); err != nil {
		return err
	}

	// Set the changed files aside and delete the pristine ones, so the sync,
	// which never overwrites, writes the new version of each.
	stash, err := os.MkdirTemp("", "tungsten-upgrade-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stash)
	local := map[string][]byte{}
	for _, rel := range paths {
		abs := filepath.Join(dir, filepath.FromSlash(rel))
		switch states[rel] {
		case stateModified:
			data, err := os.ReadFile(abs)
			if err != nil {
				return err
			}
			local[rel] = data
			if err := os.WriteFile(filepath.Join(stash, hash([]byte(rel))), data, 0o644); err != nil {
				return err
			}
			if err := os.Remove(abs); err != nil {
				return err
			}
		case statePristine:
			if err := os.Remove(abs); err != nil {
				return err
			}
		}
	}
	// If the sync fails, put the changed files back before reporting it.
	restoreLocal := func() {
		for rel, data := range local {
			_ = os.WriteFile(filepath.Join(dir, filepath.FromSlash(rel)), data, 0o644)
		}
	}
	if err := run("Installing the admin UI "+target+" from "+registry.String(), "npx", syncArgs(registry, slot, l.Items)...); err != nil {
		restoreLocal()
		return err
	}
	after, err := hashTree(dir)
	if err != nil {
		restoreLocal()
		return err
	}

	// Rewrite the lock and write the diffs.
	diffDir := upgradeDir(target)
	files := map[string]string{}
	if sum, ok := l.Files[ownedFile]; ok {
		files[ownedFile] = sum
	}
	type row struct{ file, state, result string }
	var rows []row
	var merges []string
	for _, rel := range paths {
		abs := filepath.Join(dir, filepath.FromSlash(rel))
		sum, written := after[rel]
		switch states[rel] {
		case statePristine:
			if !written {
				rows = append(rows, row{rel, "pristine", "removed upstream"})
				continue
			}
			files[rel] = sum
			result := "replaced"
			if sum == l.Files[rel] {
				result = "unchanged"
			}
			rows = append(rows, row{rel, "pristine", result})
		case stateMissing:
			if written && !c.restore {
				if err := os.Remove(abs); err != nil {
					return err
				}
			}
			if written && c.restore {
				files[rel] = sum
				rows = append(rows, row{rel, "missing", "restored"})
				continue
			}
			// Keep the record, so the next upgrade leaves it deleted too.
			files[rel] = l.Files[rel]
			rows = append(rows, row{rel, "missing", "left deleted"})
		case stateModified:
			if !written {
				if err := os.WriteFile(abs, local[rel], 0o644); err != nil {
					return err
				}
				files[rel] = l.Files[rel]
				rows = append(rows, row{rel, "modified", "removed upstream; your copy is kept"})
				continue
			}
			upstream, err := os.ReadFile(abs)
			if err != nil {
				return err
			}
			// Later upgrades compare with the version this one installed,
			// so a file merged up to it counts as pristine again.
			files[rel] = sum
			if string(upstream) == string(local[rel]) {
				rows = append(rows, row{rel, "modified", "matches the new version"})
				continue
			}
			diff := udiff.Diff("a/"+rel+" (yours)", "b/"+rel+" ("+target+")", string(local[rel]), string(upstream))
			diffPath := diffDir + "/" + rel + ".diff"
			if err := writeFile(dir, diffPath, []byte(diff)); err != nil {
				return err
			}
			if err := writeFile(dir, diffDir+"/"+rel+".upstream", upstream); err != nil {
				return err
			}
			if forced[rel] {
				if err := writeFile(dir, diffDir+"/"+rel+".yours", local[rel]); err != nil {
					return err
				}
				rows = append(rows, row{rel, "modified", "replaced (--force); your copy is " + diffDir + "/" + rel + ".yours"})
				continue
			}
			if err := os.WriteFile(abs, local[rel], 0o644); err != nil {
				return err
			}
			merges = append(merges, rel)
			rows = append(rows, row{rel, "modified", "kept; diff in " + diffPath})
		}
	}
	for rel, sum := range after {
		if tracked(rel) && states[rel] == "" && rel != ownedFile {
			if _, ok := l.Files[rel]; !ok {
				files[rel] = sum
				rows = append(rows, row{rel, "new", "added"})
			}
		}
	}
	if !c.skipSkills {
		out.Step("Writing the agent skills to " + skillsPath)
		sums, changes, err := syncSkills(dir, l.Skills, upgradeDir(target), true)
		if err != nil {
			return fmt.Errorf("tungsten:upgrade: writing the agent skills: %w", err)
		}
		l.Skills = sums
		for _, ch := range changes {
			rows = append(rows, row{ch.file, ch.state, ch.result})
		}
	}
	slices.SortFunc(rows, func(a, b row) int { return strings.Compare(a.file, b.file) })

	l.Version, l.Protocol, l.Registry, l.Files = target, wire.Protocol, registry.String(), files
	out.Step("Writing " + lockPath)
	if err := saveLock(dir, l); err != nil {
		return err
	}

	table := make([][]string, len(rows))
	for i, r := range rows {
		table[i] = []string{r.file, r.state, r.result}
	}
	out.Table([]string{"File", "State", "Result"}, table)
	if len(merges) > 0 {
		prompt := mergePrompt(target, diffDir, merges)
		if err := writeFile(dir, diffDir+"/PROMPT.md", []byte(prompt)); err != nil {
			return err
		}
		out.Warn(fmt.Sprintf("%d changed files kept their changes. Merge the new version into them; the diffs and a prompt for a coding agent are in %s.", len(merges), diffDir))
		out.Note("Agent prompt ("+diffDir+"/PROMPT.md)", prompt)
	}
	out.Success("The admin UI is on " + target + ". Run npm run types:check and npm run build to check it.")
	if !c.skipSkills && !listsSkills(dir) {
		out.Note("List the agent skills in AGENTS.md, under the Laravel for Go skills", SkillsNote)
	}

	return c.runDoctor(ctx, out)
}

func (c *UpgradeCommand) runDoctor(ctx context.Context, out *console.Console) error {
	if c.doctor == nil {
		return nil
	}
	out.NewLine()
	out.Step("Running tungsten:doctor")
	// The upgrade itself succeeded; a doctor finding is reported, not
	// turned into a failed upgrade.
	if err := c.doctor.Run(ctx, out); err != nil {
		if _, ok := errors.AsType[*console.ExitError](err); !ok {
			return err
		}
		out.Warn("tungsten:doctor found problems; fix them, then run laravel tungsten:doctor again.")
	}

	return nil
}

// mergePrompt is the prompt the upgrade writes for merging the new version
// of each changed file with a coding agent.
func mergePrompt(version, diffDir string, files []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Tungsten's admin UI was upgraded to %s. These files were changed in this app, so the upgrade kept them as they were. For each file, merge the new upstream version into it, keeping the app's own changes:\n\n", version)
	for _, rel := range files {
		fmt.Fprintf(&b, "- %s\n  diff: %s/%s.diff (turns the app's file into the new version)\n  new version: %s/%s.upstream\n", rel, diffDir, rel, diffDir, rel)
	}
	b.WriteString("\nKeep every deliberate local change. Take every upstream change that does not conflict with one: new props, fixed bugs, new imports. Where they conflict, prefer the local behaviour and add the upstream fix around it. Then run `npm run types:check` and `npm run build`, and fix what they report. Finally run `laravel tungsten:doctor`.\n")

	return b.String()
}

// writeFile writes data to rel under dir, creating its directories.
func writeFile(dir, rel string, data []byte) error {
	abs := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return err
	}

	return os.WriteFile(abs, data, 0o644)
}

// stateOf reports whether the installed file rel under dir is missing, or
// unchanged or changed since it was written with the SHA-256 sum.
func stateOf(dir, rel, sum string) (fileState, error) {
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return stateMissing, nil
	case err != nil:
		return "", err
	case hash(data) == sum:
		return statePristine, nil
	default:
		return stateModified, nil
	}
}

// hash returns the hex SHA-256 of data, as the lock records it.
func hash(data []byte) string {
	sum := sha256.Sum256(data)

	return hex.EncodeToString(sum[:])
}
