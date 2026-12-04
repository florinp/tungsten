package data_test

import (
	"testing"

	"go.laravel.com/db"

	"github.com/florinp/tungsten/data"
)

func TestLikePatternsEscapeTheirWildcards(t *testing.T) {
	cases := map[string]string{
		"50%":   `%50!%%`,
		"a_b":   `%a!_b%`,
		"wow!":  `%wow!!%`,
		"plain": `%plain%`,
	}
	for text, want := range cases {
		if got := data.LikePattern(text, data.Contains); got != want {
			t.Errorf("LikePattern(%q) = %q, want %q", text, got, want)
		}
	}
	if got := data.LikePattern("x%", data.StartsWith); got != `x!%%` {
		t.Errorf("starts with: %q", got)
	}
	if got := data.LikePattern("x%", data.EndsWith); got != `%x!%` {
		t.Errorf("ends with: %q", got)
	}
}

func TestLikeSQLIgnoresCaseWithAnEscapeInEachDialect(t *testing.T) {
	cases := map[db.Dialect]string{
		db.SQLite:   `"posts"."title" like ? escape '!'`,
		db.Postgres: `"posts"."title"::text ilike ? escape '!'`,
		db.MySQL:    "lower(`posts`.`title`) like lower(?) escape '!'",
		db.MariaDB:  "lower(`posts`.`title`) not like lower(?) escape '!'",
	}
	for d, want := range cases {
		got, args := data.LikeSQL(d, "posts.title", "%a%", d == db.MariaDB)
		if got != want || len(args) != 1 || args[0] != "%a%" {
			t.Errorf("%s: LikeSQL = %q %v, want %q", d, got, args, want)
		}
	}
}
