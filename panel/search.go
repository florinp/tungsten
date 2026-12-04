package panel

import (
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"go.laravel.com/middleware"
	"go.laravel.com/rate"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/wire"
)

// maxGlobalSearch is the longest search term the global search takes.
const maxGlobalSearch = 200

// globalSearch is the panel's global search setup.
type globalSearch struct {
	on   bool
	keys []string
}

// GlobalSearch adds a search box to the shell, opened with Cmd+K or
// Ctrl+K, that searches every resource whose Config lists GlobalSearch
// attributes. It renders with the global-search registry item. Results
// come only from resources the user may list, within each resource's
// scope and the current tenant.
func (p *Panel[U]) GlobalSearch() *Panel[U] {
	p.search.on = true
	if p.search.keys == nil {
		p.search.keys = []string{"mod+k"}
	}

	return p
}

// GlobalSearchKeys sets the shortcuts that open the global search, such
// as "mod+k" or "/"; "mod" is Cmd on a Mac and Ctrl elsewhere. None leaves
// only the button.
func (p *Panel[U]) GlobalSearchKeys(keys ...string) *Panel[U] {
	p.GlobalSearch()
	p.search.keys = append([]string{}, keys...)

	return p
}

// checkSearch reports a global search no resource takes part in.
func (p *Panel[U]) checkSearch() error {
	if !p.search.on {
		return nil
	}
	for _, r := range p.resources {
		if r.GloballySearchable() {
			return nil
		}
	}

	return fmt.Errorf("panel %s: GlobalSearch needs a resource whose Config lists GlobalSearch attributes", p.id)
}

// shareSearch adds the global search's configuration to the shell's props.
func (p *Panel[U]) shareSearch(r *web.Request, shared *wire.Shared) {
	if p.search.on {
		shared.Search = &wire.SearchConfig{URL: p.base(r) + "/-/search", Keys: p.search.keys}
	}
}

// searchRoutes registers the global search and reorder endpoints.
func (p *Panel[U]) searchRoutes(group *routing.Router) {
	if p.search.on {
		// The box searches as the user types: allow a busy session.
		group.Middleware(middleware.Throttle{Limit: rate.PerMinute(240), Bucket: "tungsten.search"}).
			Get("/-/search", p.globalSearch).Name("internal.search")
	}
	group.Post("/-/reorder", p.reorder).Name("internal.reorder")
}

// globalSearch answers GET /{panel}/-/search?q=: the matching records of
// each searchable resource the user may list, grouped by resource in
// navigation order. Each resource scopes its query to the tenant.
func (p *Panel[U]) globalSearch(r *web.Request) *web.Response {
	if !p.search.on {
		return web.Abort(http.StatusNotFound)
	}
	term := strings.TrimSpace(r.URL.Query().Get("q"))
	if utf8.RuneCountInString(term) > maxGlobalSearch {
		return web.Fail(&web.Error{Status: http.StatusBadRequest, Message: lang.T(r, "search.errors.too-long", lang.Args{"max": maxGlobalSearch})})
	}
	results := wire.SearchResults{Groups: []wire.SearchGroup{}}
	if term == "" {
		return web.JSON(results)
	}
	for _, res := range p.resources {
		group, ok, err := res.GlobalSearch(r, term)
		if err != nil {
			return web.Fail(err)
		}
		if ok && len(group.Results) > 0 {
			results.Groups = append(results.Groups, group)
		}
	}

	return web.JSON(results)
}

// reorder handles POST /{panel}/-/reorder: a reorderable table's rows in
// their new order. Like an action, it is bound to the signed page it comes
// from, and the resource authorizes it again.
func (p *Panel[U]) reorder(r *web.Request) *web.Response {
	rr, err := r.Bind[wire.ReorderRequest]()
	if err != nil {
		return web.Fail(err)
	}
	res, ok := p.verified(r, rr.PageRef)
	if !ok {
		return web.Fail(errForbidden)
	}

	return res.Reorder(r, rr)
}
