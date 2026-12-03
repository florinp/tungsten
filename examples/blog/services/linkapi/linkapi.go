// Package linkapi is a small REST service for links, kept in memory. It
// stands in for an external API, so the admin can show a resource whose
// records come over HTTP (admin/links.go). The blog serves it at
// /api/demo/links.
//
//	GET    /?page=1&per_page=10&sort=-clicks&search=go&tag=go  {"data": [...], "total": 3}
//	GET    /{id}
//	POST   /             a link as JSON; answers with the created link
//	PUT    /{id}         a link as JSON
//	DELETE /{id}
package linkapi

import (
	"encoding/json/v2"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/db"

	"github.com/florinp/tungsten/data"

	"app/models"
)

// Seed returns the links the service starts with.
func Seed() []models.Link {
	return []models.Link{
		{ID: 1, Title: "The Go blog", URL: "https://go.dev/blog", Tag: "go", Clicks: 120},
		{ID: 2, Title: "Laravel documentation", URL: "https://laravel.com/docs", Tag: "php", Clicks: 340},
		{ID: 3, Title: "The Go specification", URL: "https://go.dev/ref/spec", Tag: "go", Clicks: 75},
		{ID: 4, Title: "shadcn/ui", URL: "https://ui.shadcn.com", Tag: "ui", Clicks: 210},
		{ID: 5, Title: "Inertia.js", URL: "https://inertiajs.com", Tag: "ui", Clicks: 64},
	}
}

// Store returns an in-memory store of links, seeded.
func Store() *data.SliceSource[models.Link] {
	return data.Slice(Seed(), func(l models.Link) string { return strconv.FormatInt(l.ID, 10) }).
		Sortable("title", "clicks").
		Searchable("title", "url").
		Filter("tag", func(l models.Link, state any) bool { return l.Tag == state }).
		NewKey(func(l *models.Link, items []models.Link) {
			l.ID = 0
			for _, other := range items {
				l.ID = max(l.ID, other.ID)
			}
			l.ID++
		})
}

// Handler serves the links in store, at the root of its own path: mount it
// with http.StripPrefix.
func Handler(store *data.SliceSource[models.Link]) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		v := r.URL.Query()
		q := data.Query{Search: v.Get("search"), Filters: map[string]any{}}
		q.Page, _ = strconv.Atoi(v.Get("page"))
		q.PerPage, _ = strconv.Atoi(v.Get("per_page"))
		if sort := v.Get("sort"); sort != "" {
			q.Sort = []data.Sort{{Column: strings.TrimPrefix(sort, "-"), Desc: strings.HasPrefix(sort, "-")}}
		}
		if tag := v.Get("tag"); tag != "" {
			q.Filters["tag"] = tag
		}
		page, err := store.List(r.Context(), q)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		items := page.Items
		if items == nil {
			items = []models.Link{}
		}
		write(w, http.StatusOK, map[string]any{"data": items, "total": page.Total})
	})
	mux.HandleFunc("GET /{id}", func(w http.ResponseWriter, r *http.Request) {
		l, err := store.Find(r.Context(), r.PathValue("id"))
		if db.IsNotFound(err) {
			http.NotFound(w, r)
			return
		}
		write(w, http.StatusOK, l)
	})
	mux.HandleFunc("POST /{$}", func(w http.ResponseWriter, r *http.Request) {
		var l models.Link
		if err := json.UnmarshalRead(r.Body, &l); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := store.Create(r.Context(), &l); err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		write(w, http.StatusCreated, l)
	})
	mux.HandleFunc("PUT /{id}", func(w http.ResponseWriter, r *http.Request) {
		var l models.Link
		if err := json.UnmarshalRead(r.Body, &l); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		l.ID, _ = strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err := store.Update(r.Context(), &l, nil); db.IsNotFound(err) {
			http.NotFound(w, r)
			return
		}
		write(w, http.StatusOK, l)
	})
	mux.HandleFunc("DELETE /{id}", func(w http.ResponseWriter, r *http.Request) {
		l, err := store.Find(r.Context(), r.PathValue("id"))
		if err == nil {
			err = store.Delete(r.Context(), &l)
		}
		if db.IsNotFound(err) {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Mounted with StripPrefix, the base URL itself arrives empty.
		if r.URL.Path == "" {
			r.URL.Path = "/"
		}
		mux.ServeHTTP(w, r)
	})
}

func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.MarshalWrite(w, v)
}
