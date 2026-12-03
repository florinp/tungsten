package cond_test

import (
	"encoding/json/v2"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/florinp/tungsten/cond"
)

// fixture is one case of testdata/conditions.json. The same file runs in
// @tungsten-admin/core's Vitest suite, so the browser and the server agree on
// every case (ADR-002).
type fixture struct {
	Name      string         `json:"name"`
	Condition cond.Condition `json:"condition"`
	State     map[string]any `json:"state"`
	Scope     string         `json:"scope"`
	Operation string         `json:"operation"`
	Want      bool           `json:"want"`
}

func TestEvalAgreesWithTheSharedFixtures(t *testing.T) {
	raw, err := os.ReadFile("testdata/conditions.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixtures []fixture
	if err := json.Unmarshal(raw, &fixtures); err != nil {
		t.Fatal(err)
	}
	if len(fixtures) == 0 {
		t.Fatal("no fixtures")
	}

	for _, f := range fixtures {
		t.Run(f.Name, func(t *testing.T) {
			got := cond.Eval(f.Condition, f.State, cond.Env{Scope: f.Scope, Operation: f.Operation})
			if got != f.Want {
				t.Errorf("Eval(%+v) = %v, want %v", f.Condition, got, f.Want)
			}
		})
	}
}

func TestBuildersProduceTheGrammarsTree(t *testing.T) {
	tests := map[string]struct {
		got  cond.Condition
		want cond.Condition
	}{
		"Eq":      {cond.Field("status").Eq("published"), cond.Condition{Op: cond.OpEq, Path: "status", Arg: "published"}},
		"Ne":      {cond.Field("status").Ne("draft"), cond.Condition{Op: cond.OpNe, Path: "status", Arg: "draft"}},
		"In":      {cond.Field("type").In("a", "b"), cond.Condition{Op: cond.OpIn, Path: "type", Arg: []any{"a", "b"}}},
		"NotIn":   {cond.Field("type").NotIn("a"), cond.Condition{Op: cond.OpNotIn, Path: "type", Arg: []any{"a"}}},
		"Gt":      {cond.Field("n").Gt(1), cond.Condition{Op: cond.OpGt, Path: "n", Arg: 1}},
		"Gte":     {cond.Field("n").Gte(1), cond.Condition{Op: cond.OpGte, Path: "n", Arg: 1}},
		"Lt":      {cond.Field("n").Lt(1), cond.Condition{Op: cond.OpLt, Path: "n", Arg: 1}},
		"Lte":     {cond.Field("n").Lte(1), cond.Condition{Op: cond.OpLte, Path: "n", Arg: 1}},
		"Filled":  {cond.Field("e").Filled(), cond.Condition{Op: cond.OpFilled, Path: "e"}},
		"Blank":   {cond.Field("e").Blank(), cond.Condition{Op: cond.OpBlank, Path: "e"}},
		"Truthy":  {cond.Field("e").Truthy(), cond.Condition{Op: cond.OpTruthy, Path: "e"}},
		"Falsy":   {cond.Field("e").Falsy(), cond.Condition{Op: cond.OpFalsy, Path: "e"}},
		"Matches": {cond.Field("e").Matches("^a"), cond.Condition{Op: cond.OpMatches, Path: "e", Arg: "^a"}},
		"And": {cond.Field("a").Filled().And(cond.Field("b").Filled()), cond.Condition{Op: cond.OpAnd, Args: []cond.Condition{
			{Op: cond.OpFilled, Path: "a"}, {Op: cond.OpFilled, Path: "b"},
		}}},
		"Or": {cond.Field("a").Filled().Or(cond.Field("b").Filled()), cond.Condition{Op: cond.OpOr, Args: []cond.Condition{
			{Op: cond.OpFilled, Path: "a"}, {Op: cond.OpFilled, Path: "b"},
		}}},
		"Not":       {cond.Field("a").Filled().Not(), cond.Condition{Op: cond.OpNot, Args: []cond.Condition{{Op: cond.OpFilled, Path: "a"}}}},
		"Operation": {cond.OnOperation("edit", "view"), cond.Condition{Op: cond.OpOperation, Arg: []any{"edit", "view"}}},
	}
	for name, tt := range tests {
		if !reflect.DeepEqual(tt.got, tt.want) {
			t.Errorf("%s: got %+v, want %+v", name, tt.got, tt.want)
		}
	}
}

func TestAndFlattensNestedAnds(t *testing.T) {
	a, b, c := cond.Field("a").Filled(), cond.Field("b").Filled(), cond.Field("c").Filled()

	got := a.And(b).And(c)
	if got.Op != cond.OpAnd || len(got.Args) != 3 {
		t.Errorf("a.And(b).And(c) = %+v, want one and of three", got)
	}
}

func TestPathsListsEveryResolvedPathAConditionReads(t *testing.T) {
	c := cond.Field("kind").Eq("file").And(cond.Field("/status").Filled().Or(cond.OnOperation("edit")))

	got := c.Paths("items.2")
	want := []string{"items.2.kind", "status"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Paths = %v, want %v", got, want)
	}
}

func TestResolve(t *testing.T) {
	for _, tt := range []struct{ path, scope, want string }{
		{"title", "", "title"},
		{"name", "items.0", "items.0.name"},
		{"/title", "items.0", "title"},
		{"/title", "", "title"},
	} {
		if got := cond.Resolve(tt.path, tt.scope); got != tt.want {
			t.Errorf("Resolve(%q, %q) = %q, want %q", tt.path, tt.scope, got, tt.want)
		}
	}
}

// A hook may write a typed value into the state, such as a nil *time.Time.
// The browser only ever sees it as null, so the server must treat it so too.
func TestATypedNilPointerIsBlank(t *testing.T) {
	var when *time.Time
	state := map[string]any{"published_at": when}

	if cond.Eval(cond.Field("published_at").Filled(), state, cond.Env{}) {
		t.Error("a nil *time.Time is filled, want blank")
	}
	if !cond.Eval(cond.Field("published_at").Blank(), state, cond.Env{}) {
		t.Error("a nil *time.Time is not blank")
	}
}
