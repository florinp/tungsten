package resource

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"go.laravel.com/model"

	"github.com/florinp/tungsten/action"
	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/entry"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// WithInfolist gives a resource an infolist: the entries that show a
// record on its view page, and in the View action's modal
// (subsystems/infolists.md). A resource without one has no view page, and
// its View action shows the edit form with every field disabled.
type WithInfolist interface {
	Infolist(s *schema.Schema) *schema.Schema
}

// infolist builds the resource's infolist, or returns nil when it has none.
func (r *Resource[T]) infolist() *schema.Schema {
	w, ok := r.def.(WithInfolist)
	if !ok {
		return nil
	}

	return w.Infolist(schema.New("infolist"))
}

// hasViewPage reports whether the resource has a view page: it has an
// infolist and pages of its own.
func (r *Resource[T]) hasViewPage() bool {
	_, ok := r.def.(WithInfolist)

	return ok && !r.config.Simple && r.relation == nil
}

// checkInfolist reports entries that read a path the record type doesn't
// have.
func (r *Resource[T]) checkInfolist() error {
	infolist := r.infolist()
	if infolist == nil {
		return nil
	}
	_, err := infolistLoads(r.source.Fields(), infolist)
	errs := []error{err, infolist.Check()}
	infolist.Template(func(c schema.Component, _ schema.Location) {
		if h, ok := c.(action.Holder); ok {
			for _, a := range h.HeldActions() {
				errs = append(errs, action.Check(a))
			}
		}
	})

	return errors.Join(errs...)
}

// loads lists what an infolist reads through the record's relationships.
type loads struct {
	// with are relationship paths to load, such as "author" or
	// "comments.user".
	with []string
	// counts are relationships whose count field an entry shows.
	counts []string
}

// infolistLoads returns the relationships the infolist's entries read, so
// the view page loads them with the record.
func infolistLoads(fields *data.FieldMap, infolist *schema.Schema) (loads, error) {
	var (
		l    loads
		errs []error
	)
	infolist.Template(func(c schema.Component, at schema.Location) {
		e, ok := c.(entry.Entry)
		if !ok {
			return
		}
		info := e.EntryInfo()
		if info.Computed {
			return
		}
		var parts []string
		for part := range strings.SplitSeq(at.Path(info.Name), ".") {
			if part != "*" {
				parts = append(parts, part)
			}
		}
		with, count, err := resolveEntry(fields, parts)
		if err != nil {
			errs = append(errs, fmt.Errorf("infolist entry %q: %w", info.Name, err))
			return
		}
		if with != "" && !slices.Contains(l.with, with) {
			l.with = append(l.with, with)
		}
		if count != "" && !slices.Contains(l.counts, count) {
			l.counts = append(l.counts, count)
		}
	})

	return l, errors.Join(errs...)
}

// resolveEntry follows an entry's path through the record's
// relationships, and returns the relationship path to load, and the
// relationship whose count it shows, if any. The path may go on into a
// JSON field's keys, such as "metadata.source".
func resolveEntry(fields *data.FieldMap, parts []string) (with, count string, err error) {
	fm := fields
	var rels []string
	for i, part := range parts {
		if rel, ok := fm.Relation(part); ok {
			rels = append(rels, part)
			if rel.Related.Kind() != reflect.Struct {
				if i < len(parts)-1 {
					return "", "", fmt.Errorf("the relationship %q is polymorphic, so its fields can't be read by name", part)
				}
				break
			}
			if fm, err = rel.RelatedFields(); err != nil {
				return "", "", err
			}
			continue
		}
		if _, ok := fm.Field(part); ok {
			break
		}
		// A count field, tagged model:"count", such as "comments_count".
		if name, isCount := strings.CutSuffix(part, "_count"); isCount && len(rels) == 0 && i == len(parts)-1 {
			if _, ok := fm.Relation(name); ok {
				count = name
				break
			}
		}
		return "", "", fmt.Errorf("%s has no field or relationship %q", fm.Type(), part)
	}

	return strings.Join(rels, "."), count, nil
}

// viewState returns the state the infolist shows: rec encoded as JSON,
// with the relationships its entries read loaded.
func (r *Resource[T]) viewState(ctx context.Context, rec T, infolist *schema.Schema) (schema.State, error) {
	l, err := infolistLoads(r.source.Fields(), infolist)
	if err != nil {
		return nil, err
	}
	if len(l.with) > 0 {
		if err := model.Load(ctx, &rec, l.with...); err != nil {
			return nil, err
		}
	}
	if len(l.counts) > 0 {
		if err := model.LoadCount(ctx, &rec, l.counts...); err != nil {
			return nil, err
		}
	}
	raw, err := encode(rec)
	if err != nil {
		return nil, err
	}

	return schema.State(raw), nil
}

// infolistNodes renders the infolist for rec. Its conditions are settled
// on the server, and its entries carry their formatted values, so the
// record's state is not sent to the browser.
func (r *Resource[T]) infolistNodes(ctx context.Context, rec *T, infolist *schema.Schema) ([]wire.Node, error) {
	state, err := r.viewState(ctx, *rec, infolist)
	if err != nil {
		return nil, err
	}

	return infolist.Nodes(schema.Context{Context: ctx, Operation: schema.View, State: state, Record: rec, Static: true})
}
