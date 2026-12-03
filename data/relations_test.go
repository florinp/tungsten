package data_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/florinp/tungsten/data"
)

type author struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type tag struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type note struct {
	ID       int64   `json:"id"`
	PostID   *int64  `json:"post_id"`
	AuthorID int64   `json:"author_id"`
	Author   *author `json:"author,omitzero" model:"belongs_to"`
	Body     string  `json:"body"`
}

type post struct {
	ID         int64   `json:"id"`
	AuthorID   int64   `json:"author_id"`
	Author     *author `json:"author,omitzero" model:"belongs_to"`
	Tags       []tag   `json:"tags,omitzero" model:"belongs_to_many"`
	Notes      []note  `json:"notes,omitzero" model:"has_many"`
	NotesCount *int    `json:"notes_count,omitzero" model:"count"`
	Title      string  `json:"title"`
}

func TestRelationsAreReadFromModelTags(t *testing.T) {
	m := fieldMap[post](t)
	kinds := map[string]data.RelationKind{}
	for _, r := range m.Relations() {
		kinds[r.Name] = r.Kind
	}
	want := map[string]data.RelationKind{"author": data.BelongsTo, "tags": data.BelongsToMany, "notes": data.HasMany}
	if !reflect.DeepEqual(kinds, want) {
		t.Errorf("the relations are %v, want %v", kinds, want)
	}
	notes, _ := m.Relation("notes")
	if notes.Count != "notes_count" {
		t.Errorf("the notes count field is %q", notes.Count)
	}
	if author, _ := m.Relation("author"); author.ForeignKey() != "author_id" {
		t.Errorf("the author's foreign key is %q", author.ForeignKey())
	}
	if table, parent, related := mustRelation(t, m, "tags").JoinTable(); table != "post_tag" || parent != "post_id" || related != "tag_id" {
		t.Errorf("the tags join table is %s(%s, %s)", table, parent, related)
	}
}

func mustRelation(t *testing.T, m *data.FieldMap, name string) *data.Relation {
	t.Helper()

	r, ok := m.Relation(name)
	if !ok {
		t.Fatalf("no relation %q", name)
	}

	return r
}

func TestResolveFollowsRelationsToAField(t *testing.T) {
	m := fieldMap[post](t)

	col, err := m.Resolve("notes.author.name")
	if err != nil {
		t.Fatal(err)
	}
	if col.RelationPath() != "notes.author" || col.Field.Column != "name" {
		t.Errorf("Resolve = %s → %s", col.RelationPath(), col.Field.Column)
	}
	if col, err := m.Resolve("title"); err != nil || col.RelationPath() != "" {
		t.Errorf("Resolve(title) = %+v, %v", col, err)
	}
	for path, msg := range map[string]string{
		"editor.name": `no relationship "editor"`,
		"author.age":  `no field with JSON name "age"`,
	} {
		if _, err := m.Resolve(path); err == nil || !strings.Contains(err.Error(), msg) {
			t.Errorf("Resolve(%s) = %v, want %q", path, err, msg)
		}
	}
}

func TestOnlyABelongsToRelationSorts(t *testing.T) {
	m := fieldMap[post](t)
	if _, err := mustRelation(t, m, "author").SortSubquery("name"); err != nil {
		t.Errorf("the author can't sort: %v", err)
	}
	if _, err := mustRelation(t, m, "tags").SortSubquery("name"); err == nil {
		t.Error("tags sort, want an error")
	}
}

func TestParseKeyFollowsTheKeysKind(t *testing.T) {
	m := fieldMap[note](t)
	id, _ := m.Field("id")
	if v, ok := data.ParseKey(id, "12"); !ok || v != int64(12) {
		t.Errorf("ParseKey(12) = %v, %v", v, ok)
	}
	if _, ok := data.ParseKey(id, "12; drop"); ok {
		t.Error("ParseKey accepted text for an integer key")
	}
	post, _ := m.Field("post_id")
	if v, ok := data.ParseKey(post, "3"); !ok || v != int64(3) {
		t.Errorf("ParseKey of a nullable key = %v, %v", v, ok)
	}
}

func fieldMap[T any](t *testing.T) *data.FieldMap {
	t.Helper()

	m, err := data.NewFieldMap[T]()
	if err != nil {
		t.Fatal(err)
	}

	return m
}
