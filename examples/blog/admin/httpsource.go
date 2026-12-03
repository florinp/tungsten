package admin

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"go.laravel.com/db"

	"github.com/florinp/tungsten/data"
)

// HTTPSource is a data.Source over a REST API, the example of a custom
// source in ADR-006. The API lists records at its base URL with the
// query parameters page, per_page, sort (a field, with "-" for
// descending), search and one parameter per filter, answering
// {"data": [...], "total": n}; it finds, updates and deletes one record at
// <base>/<key>, and creates one with a POST to the base URL.
type HTTPSource[T any] struct {
	// Base returns the API's base URL for a request, such as
	// "https://links.example.com/api/links".
	Base func(ctx context.Context) string
	// KeyOf returns a record's key.
	KeyOf func(rec T) string
	// Supports lists the sorts, searches and filters the API understands;
	// the panel checks the resource's table against it at startup.
	Supports data.Supports
	Client   *http.Client
}

var _ data.Capabilities = (*HTTPSource[struct{}])(nil)

// Capabilities returns Supports.
func (s *HTTPSource[T]) Capabilities() data.Supports { return s.Supports }

// List asks the API for one page of records.
func (s *HTTPSource[T]) List(ctx context.Context, q data.Query) (data.Page[T], error) {
	v := url.Values{}
	v.Set("page", strconv.Itoa(max(q.Page, 1)))
	v.Set("per_page", strconv.Itoa(max(q.PerPage, 1)))
	if len(q.Sort) > 0 {
		sort := q.Sort[0].Column
		if q.Sort[0].Desc {
			sort = "-" + sort
		}
		v.Set("sort", sort)
	}
	if q.Search != "" {
		v.Set("search", q.Search)
	}
	for name, state := range q.Filters {
		v.Set(name, fmt.Sprint(state))
	}
	var body struct {
		Data  []T `json:"data"`
		Total int `json:"total"`
	}
	if err := s.do(ctx, http.MethodGet, "?"+v.Encode(), nil, &body); err != nil {
		return data.Page[T]{}, err
	}
	per := max(q.PerPage, 1)
	page := max(q.Page, 1)

	return data.Page[T]{Items: body.Data, Total: body.Total, Page: page, PerPage: per, HasMore: page*per < body.Total}, nil
}

// Find asks the API for the record with key.
func (s *HTTPSource[T]) Find(ctx context.Context, key string) (T, error) {
	var rec T
	err := s.do(ctx, http.MethodGet, "/"+url.PathEscape(key), nil, &rec)

	return rec, err
}

// Create posts rec, and reads back the record the API created.
func (s *HTTPSource[T]) Create(ctx context.Context, rec *T) error {
	return s.do(ctx, http.MethodPost, "", rec, rec)
}

// Update puts the whole of rec, which has the new values set.
func (s *HTTPSource[T]) Update(ctx context.Context, rec *T, _ data.Values) error {
	return s.do(ctx, http.MethodPut, "/"+url.PathEscape(s.KeyOf(*rec)), rec, rec)
}

// Delete deletes rec.
func (s *HTTPSource[T]) Delete(ctx context.Context, rec *T) error {
	return s.do(ctx, http.MethodDelete, "/"+url.PathEscape(s.KeyOf(*rec)), nil, nil)
}

// Key returns rec's key.
func (s *HTTPSource[T]) Key(rec T) string { return s.KeyOf(rec) }

func (s *HTTPSource[T]) do(ctx context.Context, method, path string, in, out any) error {
	var body bytes.Buffer
	if in != nil {
		if err := json.MarshalWrite(&body, in); err != nil {
			return err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, s.Base(ctx)+path, &body)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	client := s.Client
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	res, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("links API: %w", err)
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == http.StatusNotFound:
		// The resource answers 404, as for a missing model.
		return &db.NotFoundError{}
	case res.StatusCode >= 300:
		return fmt.Errorf("links API: %s %s answered %s", method, req.URL.Path, res.Status)
	case out == nil || res.StatusCode == http.StatusNoContent:
		return nil
	}

	return json.UnmarshalRead(res.Body, out)
}
