package data_test

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/db"

	"github.com/florinp/tungsten/data"
)

type team struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type project struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	TeamID *int64 `json:"-"`
	Team   *team  `json:"team,omitzero" model:"belongs_to"`
}

type task struct {
	ID        int64    `json:"id"`
	ProjectID int64    `json:"project_id"`
	Project   *project `json:"project,omitzero" model:"belongs_to"`
}

func TestTenantRulesAreCheckedAgainstTheRecordType(t *testing.T) {
	projects, err := data.NewFieldMap[project]()
	if err != nil {
		t.Fatal(err)
	}
	tasks, err := data.NewFieldMap[task]()
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		fields *data.FieldMap
		rule   data.TenantRule
		err    string
	}{
		// A column without a JSON name still counts.
		{projects, data.TenantRule{Column: "team_id"}, ""},
		{projects, data.TenantRule{Column: "owner_id"}, `no column "owner_id"`},
		{tasks, data.TenantRule{Via: "project.team_id"}, ""},
		{tasks, data.TenantRule{Via: "project.team.id"}, ""},
		{tasks, data.TenantRule{Via: "project.owner_id"}, `no column "owner_id"`},
		{tasks, data.TenantRule{Via: "board.team_id"}, `no relationship for`},
		{tasks, data.TenantRule{Via: "team_id"}, "must be a relationship and a column"},
		{tasks, data.TenantRule{None: true}, ""},
		{tasks, data.TenantRule{}, "names no column"},
	}
	for _, c := range cases {
		err := data.CheckTenantRule(c.fields, c.rule)
		switch {
		case c.err == "" && err != nil:
			t.Errorf("%+v: %v", c.rule, err)
		case c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)):
			t.Errorf("%+v: the error is %v, want one with %q", c.rule, err, c.err)
		}
	}
}

func tenantProjects() data.Source[project] {
	one, two := int64(1), int64(2)
	src := data.Slice([]project{{ID: 1, Name: "Acme site", TeamID: &one}, {ID: 2, Name: "Globex app", TeamID: &two}},
		func(p project) string { return strconv.FormatInt(p.ID, 10) }).
		NewKey(func(p *project, items []project) { p.ID = int64(len(items) + 1) })
	fields, _ := data.NewFieldMap[project]()

	return data.ScopeSource[project](src, fields, data.TenantRule{Column: "team_id"})
}

func TestAScopedSourceKeepsToTheRequestsTenant(t *testing.T) {
	acme := data.WithTenant(context.Background(), data.Tenant{Column: "team_id", Value: int64(1)})
	src := tenantProjects()

	if _, err := src.Find(acme, "1"); err != nil {
		t.Errorf("finding the tenant's own record: %v", err)
	}
	if _, err := src.Find(acme, "2"); !db.IsNotFound(err) {
		t.Errorf("finding another tenant's record answered %v, want not found", err)
	}
	// The slice does not filter by tenant, so its list leaks: the scoped
	// source refuses it rather than return the other tenant's row.
	if _, err := src.List(acme, data.Query{Page: 1, PerPage: 10}); err == nil {
		t.Error("a list with another tenant's record succeeded")
	}
	// Outside a tenant nothing is read.
	if _, err := src.Find(context.Background(), "1"); err == nil {
		t.Error("a scoped source found a record outside a tenant")
	}

	created := project{Name: "New"}
	if err := src.Create(acme, &created); err != nil {
		t.Fatal(err)
	}
	if created.TeamID == nil || *created.TeamID != 1 {
		t.Errorf("the new record's team is %v, want 1", created.TeamID)
	}

	other := int64(2)
	moved := created
	moved.TeamID = &other
	if err := src.Update(acme, &moved, data.Values{"team_id": other, "name": "New"}); err != nil {
		t.Fatal(err)
	}
	if moved.TeamID == nil || *moved.TeamID != 1 {
		t.Errorf("an update moved the record to team %v", *moved.TeamID)
	}

	foreign := project{ID: 2, TeamID: &other}
	if err := src.Delete(acme, &foreign); !db.IsNotFound(err) {
		t.Errorf("deleting another tenant's record answered %v, want not found", err)
	}
}
