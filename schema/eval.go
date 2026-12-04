package schema

import (
	"slices"
	"strings"

	"github.com/florinp/tungsten/cond"
	"github.com/florinp/tungsten/wire"
)

// Evaluate handles a live change (ADR-002): changed is the concrete path
// that changed in c.State, which holds the browser's state. It runs the
// changed field's AfterStateUpdated hook, then re-renders every component
// that depends on the changed path or on a path the hook wrote. Nothing is
// saved. A field that is hidden or disabled runs no hook.
func (s *Schema) Evaluate(c Context, changed string) (wire.EvalResult, error) {
	result := wire.EvalResult{Set: map[string]any{}, Patch: []wire.Node{}}
	paths := []string{changed}

	for _, e := range s.Entries(c) {
		if e.Path != changed || !e.Active() || e.Info.AfterStateUpdated == nil {
			continue
		}
		set := &setter{scope: e.Scope}
		if err := e.Info.AfterStateUpdated(e.Context(c), set); err != nil {
			return wire.EvalResult{}, err
		}
		hidden := s.HiddenOnServer(c)
		for _, w := range set.writes {
			c.State.Set(w.path, w.value)
			paths = append(paths, w.path)
			// A field hidden on the server keeps its value off the
			// browser.
			top, _, _ := strings.Cut(w.path, ".")
			if !slices.Contains(hidden, top) {
				result.Set[w.path] = w.value
			}
		}
		break
	}

	patch, err := s.renderDependents(c, func(p Placed) bool { return dependsOnAny(p, paths) })
	if err != nil {
		return wire.EvalResult{}, err
	}
	result.Patch = patch
	markLive(result.Patch, s.dependencies())

	return result, nil
}

// ItemPatches renders, for each repeater item in c.State, the components in
// it that depend on other fields. Items share one template, rendered without
// an item, so these patches give each item its own options or labels.
func (s *Schema) ItemPatches(c Context) ([]wire.Node, error) {
	patches, err := s.renderDependents(c, func(p Placed) bool {
		return p.Scope != "" && len(p.Component.Common().dependsOn) > 0
	})
	if err != nil {
		return nil, err
	}
	markLive(patches, s.dependencies())

	return patches, nil
}

// renderDependents renders the placed components that match, each once per
// repeater item, as patches carrying the item's scope.
func (s *Schema) renderDependents(c Context, match func(Placed) bool) ([]wire.Node, error) {
	patches := []wire.Node{}
	seen := map[string]bool{}
	var err error
	s.Walk(c, func(p Placed) {
		// Items share template IDs, so a node is the same component only
		// within one item.
		key := p.Scope + "|" + p.ID()
		if err != nil || seen[key] || !match(p) {
			return
		}
		seen[key] = true
		var node wire.Node
		var ok bool
		if node, ok, err = Render(p.Context(c), p.At, p.Component); ok && err == nil {
			node.Scope = p.Scope
			patches = append(patches, node)
		}
	})
	if err != nil {
		return nil, err
	}

	return patches, nil
}

// dependsOnAny reports whether p depends on one of paths.
func dependsOnAny(p Placed, paths []string) bool {
	for _, dep := range p.Component.Common().dependsOn {
		if slices.Contains(paths, cond.Resolve(dep, p.Scope)) {
			return true
		}
	}

	return false
}

type write struct {
	path  string
	value any
}

// setter collects an AfterStateUpdated hook's writes, resolving paths in
// the changed field's repeater item.
type setter struct {
	scope  string
	writes []write
}

func (s *setter) Value(path string, v any) {
	s.writes = append(s.writes, write{path: cond.Resolve(path, s.scope), value: v})
}

func (s *setter) Clear(path string) { s.Value(path, nil) }
