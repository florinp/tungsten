package gen

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestModelsAreReadFromTheSource(t *testing.T) {
	dir := t.TempDir()
	src := `package models

import "time"

type Level string

const (
	LevelLow  Level = "low"
	LevelHigh Level = "high"
)

type Timestamps struct {
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Ticket struct {
	ID       int64  ` + "`json:\"id\"`" + `
	Subject  string ` + "`json:\"subject\"`" + `
	Email    string ` + "`json:\"email\" db:\"contact_email\"`" + `
	Level    Level  ` + "`json:\"level\"`" + `
	Hits     int    ` + "`json:\"hits\" db:\",default\"`" + `
	Secret   string ` + "`json:\"-\"`" + `
	Ignored  string ` + "`db:\"-\"`" + `
	OwnerID  *int64 ` + "`json:\"owner_id\"`" + `
	Owner    *User  ` + "`json:\"owner,omitzero\" model:\"belongs_to\"`" + `
	Timestamps
}

func (Ticket) TableName() string { return "support_tickets" }

type User struct {
	ID   int64  ` + "`json:\"id\"`" + `
	Name string ` + "`json:\"name\"`" + `
}
`
	if err := os.WriteFile(filepath.Join(dir, "ticket.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	models, err := LoadModels(dir)
	if err != nil {
		t.Fatal(err)
	}
	m, err := models.Model("Ticket")
	if err != nil {
		t.Fatal(err)
	}
	if m.Table != "support_tickets" {
		t.Errorf("the table is %q", m.Table)
	}
	var names []string
	for _, f := range m.Fields {
		names = append(names, f.Name)
	}
	if want := []string{"ID", "Subject", "Email", "Level", "Hits", "Secret", "OwnerID", "Owner", "CreatedAt", "UpdatedAt"}; !slices.Equal(names, want) {
		t.Errorf("the fields are %v, want %v", names, want)
	}
	email, _ := m.Field("Email")
	level, _ := m.Field("Level")
	hits, _ := m.Field("Hits")
	secret, _ := m.Field("Secret")
	if email.Column != "contact_email" || !slices.Equal(level.Enum, []string{"LevelLow", "LevelHigh"}) || !hits.HasDefault || !secret.Hidden {
		t.Errorf("email %+v, level %+v, hits %+v, secret %+v", email, level, hits, secret)
	}

	plan, err := Resource(models, m, ResourceOptions{ModelsImport: "app/models", Package: "admin"})
	if err != nil {
		t.Fatal(err)
	}
	src2 := string(plan.Source)
	for _, want := range []string{
		`c.RecordTitle = "subject"`,
		`// c.GlobalSearch = []string{"subject"}`,
		`form.TextInput("email").Email().MaxLength(255).Required()`,
		`form.TextInput("hits").Integer(),`,
		`form.Select("owner_id").Label("Owner").Relationship("owner", "name").Searchable(),`,
		`t.Text("owner.name").Label("Owner")`,
	} {
		if !strings.Contains(src2, want) {
			t.Errorf("the resource lacks %s:\n%s", want, src2)
		}
	}
	if strings.Contains(src2, `"secret"`) {
		t.Errorf("a json:\"-\" field reached the resource:\n%s", src2)
	}
	if plan.Slug != "tickets" || plan.File != "tickets.go" {
		t.Errorf("slug %q, file %q", plan.Slug, plan.File)
	}
	if _, err := models.Model("Nope"); err == nil || !strings.Contains(err.Error(), "Ticket, Timestamps, User") {
		t.Errorf("a missing model's error is %v", err)
	}
}
