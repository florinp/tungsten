package tungsten

import (
	"embed"
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// skillFiles are the skills for coding agents that tungsten:install copies
// into the app, next to the Laravel for Go starter's.
//
//go:embed skills
var skillFiles embed.FS

// skillsPath is where the app keeps its agent skills.
const skillsPath = ".agents/skills"

// SkillsNote lists the skills for the app's AGENTS.md.
const SkillsNote = `The admin panels are built with Tungsten. Never guess Tungsten APIs from Filament PHP; start with ` + "`writing-tungsten-panels`" + `, which locates the installed Tungsten docs:

- ` + "`writing-tungsten-panels`" + ` — Tungsten docs, panels, resources and their optional methods, generators, startup checks, and conventions.
- ` + "`tungsten-forms-and-infolists`" + ` — Fields, layouts, conditions, validation, live fields, relationships, repeaters, uploads, editors, and view-page entries.
- ` + "`tungsten-tables-and-actions`" + ` — Columns, filters, tabs, record/header/bulk actions, modals, toasts, exports, imports, relation managers, and data sources.
- ` + "`tungsten-widgets-and-pages`" + ` — Dashboards, stats, charts, table widgets, resource page widgets, and custom pages.
- ` + "`tungsten-auth-and-tenancy`" + ` — The panel Access gate, resource ` + "`Can`" + `, sign-in features, MFA, and tenant scoping.
- ` + "`tungsten-frontend`" + ` — Custom React components in ` + "`resources/js/tungsten.tsx`" + `, the installed components, render hooks, theming, install, upgrade, and doctor.
- ` + "`testing-tungsten-panels`" + ` — Testing panels with ` + "`tungstentest`" + `.`

// skillChange is what syncing the skills did, or would do, to one file.
type skillChange struct {
	file, state, result string
}

// syncSkills writes this version's skills under dir's .agents/skills.
// recorded holds the hash of each skill file as it was last written; the
// result is the new record. A missing file is written, and an unchanged
// file of an older version is replaced. A file the developer changed is
// kept, and so is the deletion of one that was written before; with
// upstream set, the new version of a changed file is written there
// instead. With write false nothing changes.
func syncSkills(dir string, recorded map[string]string, upstream string, write bool) (map[string]string, []skillChange, error) {
	sums := map[string]string{}
	var changes []skillChange
	err := fs.WalkDir(skillFiles, "skills", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := skillFiles.ReadFile(name)
		if err != nil {
			return err
		}
		rel := path.Join(skillsPath, strings.TrimPrefix(name, "skills/"))
		abs := filepath.Join(dir, filepath.FromSlash(rel))
		sum, was := hash(data), recorded[rel]

		local, err := os.ReadFile(abs)
		switch {
		case errors.Is(err, fs.ErrNotExist) && was != "":
			sums[rel] = was
			changes = append(changes, skillChange{rel, "deleted", "left deleted"})
			return nil
		case errors.Is(err, fs.ErrNotExist):
			changes = append(changes, skillChange{rel, "new", "added"})
		case err != nil:
			return err
		case hash(local) == sum:
			sums[rel] = sum
			return nil
		case hash(local) == was:
			changes = append(changes, skillChange{rel, "pristine", "replaced"})
		default:
			if was != "" {
				sums[rel] = was
			}
			result := "kept"
			if upstream != "" {
				result = "kept; the new version is " + upstream + "/" + rel + ".upstream"
				if write {
					if err := writeFile(dir, upstream+"/"+rel+".upstream", data); err != nil {
						return err
					}
				}
			}
			changes = append(changes, skillChange{rel, "modified", result})
			return nil
		}

		sums[rel] = sum
		if !write {
			return nil
		}
		if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
			return err
		}
		mode := fs.FileMode(0o644)
		if strings.HasSuffix(name, ".sh") {
			mode = 0o755
		}
		if err := os.WriteFile(abs, data, mode); err != nil {
			return err
		}

		return os.Chmod(abs, mode)
	})

	return sums, changes, err
}

// listsSkills reports whether the app's AGENTS.md already names the skills.
func listsSkills(dir string) bool {
	data, err := os.ReadFile(filepath.Join(dir, "AGENTS.md"))

	return err == nil && strings.Contains(string(data), "writing-tungsten-panels")
}
