package panel

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"slices"

	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/widget"
	"github.com/florinp/tungsten/wire"
)

// Inventory is what a panel's pages render, as tungsten:doctor checks it
// against the installed UI: the node types and the custom component keys.
type Inventory struct {
	// Types are the node types used, such as "field.text-input", sorted.
	Types []string
	// Custom maps each custom component key to the kinds it is used as,
	// such as "field" or "layout".
	Custom map[string][]string
	// Problems are the parts that failed to render without a request.
	Problems []string
}

// Inventory renders the panel's resources, custom pages, dashboard and
// render hooks without a request, and lists what they use. Call it after
// Check, which joins the plugins' parts with the app's.
func (p *Panel[U]) Inventory(ctx context.Context) Inventory {
	inv := Inventory{Custom: map[string][]string{}}
	types := map[string]bool{}
	var walk func(nodes []wire.Node, kind string)
	walk = func(nodes []wire.Node, kind string) {
		for _, n := range nodes {
			if n.Type != "" {
				types[n.Type] = true
			}
			if n.Type == "custom" && n.Component != "" {
				k := customKind(n, kind)
				if !slices.Contains(inv.Custom[n.Component], k) {
					inv.Custom[n.Component] = append(inv.Custom[n.Component], k)
				}
			}
			walk(n.Children, kind)
			for _, slot := range n.Slots {
				walk(slot, kind)
			}
		}
	}
	problem := func(err error) {
		if err != nil {
			inv.Problems = append(inv.Problems, err.Error())
		}
	}
	safely := func(what string, fn func()) {
		defer func() {
			if v := recover(); v != nil {
				problem(fmt.Errorf("panel %s: rendering %s panicked: %v", p.id, what, v))
			}
		}()
		fn()
	}

	for _, r := range p.resources {
		groups, err := r.Nodes(ctx)
		problem(err)
		for kind, nodes := range groups {
			walk(nodes, kind)
		}
	}
	probe := schema.Context{Context: ctx, Operation: schema.Create, State: schema.State{}}
	for _, c := range p.pages {
		safely("page "+c.slug, func() {
			if c.component != "" {
				walk([]wire.Node{{Type: "custom", Component: c.component, Props: wire.CustomPageProps{Kind: "page"}}}, "page")
			}
			if c.content != nil {
				nodes, errs := c.content(probe, schema.New("content")).Inspect(probe)
				problem(errors.Join(errs...))
				walk(nodes, "entry")
			}
			if c.form != nil {
				nodes, errs := c.form(schema.New("form")).Inspect(probe)
				problem(errors.Join(errs...))
				walk(nodes, "field")
			}
			nodes, err := p.widgetNodes(ctx, c.widgets)
			problem(err)
			walk(nodes, "widget")
		})
	}
	safely("the dashboard", func() {
		nodes, err := p.widgetNodes(ctx, p.widgets)
		problem(err)
		walk(nodes, "widget")
	})
	for _, h := range p.hooks {
		safely("render hook "+string(h.name), func() {
			nodes, errs := schema.New("hook").Components(h.components...).Inspect(probe)
			problem(errors.Join(errs...))
			walk(nodes, "layout")
		})
	}

	if p.mfa != nil {
		for _, t := range []string{"field.one-time-code", "mfa.methods", "mfa.qr-code", "mfa.recovery-codes"} {
			types[t] = true
		}
	}
	if p.search.on {
		types["shell.global-search"] = true
	}
	for t := range types {
		inv.Types = append(inv.Types, t)
	}
	slices.Sort(inv.Types)

	return inv
}

func (p *Panel[U]) widgetNodes(ctx context.Context, ws []widget.Widget) ([]wire.Node, error) {
	if len(ws) == 0 {
		return nil, nil
	}
	node, _, ok, err := widget.Render(widget.Context{Context: ctx, Panel: p.id}, nil, widget.Grid{Widgets: ws})
	if err != nil || !ok {
		return nil, err
	}

	return []wire.Node{node}, nil
}

// customKind returns the kind a custom node says it is, in props.kind, or
// else the kind of the place it sits in.
func customKind(n wire.Node, fallback string) string {
	encoded, err := json.Marshal(n.Props)
	if err != nil {
		return fallback
	}
	var props struct {
		Kind string `json:"kind"`
	}
	if json.Unmarshal(encoded, &props) == nil && props.Kind != "" {
		return props.Kind
	}

	return fallback
}
