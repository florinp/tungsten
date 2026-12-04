package data

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// likeEscape is the escape character of the patterns LikePattern builds.
// It isn't a backslash, which MySQL string literals treat as an escape of
// their own.
const likeEscape = "!"

var likeEscaper = strings.NewReplacer(likeEscape, likeEscape+likeEscape, "%", likeEscape+"%", "_", likeEscape+"_")

// LikeMatch says where a LIKE pattern finds its text in a value.
type LikeMatch int

const (
	// Contains finds the text anywhere.
	Contains LikeMatch = iota
	// StartsWith finds it at the start.
	StartsWith
	// EndsWith finds it at the end.
	EndsWith
)

// LikePattern returns the LIKE pattern that finds text as match says. The
// wildcards "%" and "_" and the escape character in text are escaped, so
// they match themselves. Use the pattern with LikeValue, WhereLike or
// LikeSQL, which add its ESCAPE clause.
func LikePattern(text string, match LikeMatch) string {
	escaped := likeEscaper.Replace(text)
	switch match {
	case StartsWith:
		return escaped + "%"
	case EndsWith:
		return "%" + escaped
	}

	return "%" + escaped + "%"
}

// LikeValue is the right-hand side of a LIKE condition on a pattern from
// LikePattern: the bound pattern and its ESCAPE clause. Pass it as the
// value of Where, WhereRelation or WhereDoesntHaveRelation with the
// operator "like" or "not like". The match follows the column's collation:
// case-insensitive on SQLite and MySQL's default collations, case-sensitive
// on PostgreSQL.
func LikeValue(pattern string) db.Expr {
	return db.Raw("? escape '"+likeEscape+"'", pattern)
}

// LikeSQL returns the condition that column, qualified with its table,
// matches a pattern from LikePattern, ignoring case, in dialect d: what
// go.laravel.com's WhereLike(column, pattern, false) writes, with the
// ESCAPE clause. not negates it.
func LikeSQL(d db.Dialect, column, pattern string, not bool) (string, []any) {
	left := d.Quote(column)
	op := " like "
	if not {
		op = " not like "
	}
	escape := " escape '" + likeEscape + "'"
	switch d {
	case db.Postgres:
		op = strings.Replace(op, "like", "ilike", 1)
		return left + "::text" + op + "?" + escape, []any{pattern}
	case db.MySQL, db.MariaDB:
		return "lower(" + left + ")" + op + "lower(?)" + escape, []any{pattern}
	}

	return left + op + "?" + escape, []any{pattern}
}

// WhereLike narrows q to the records whose column, a column of fields'
// table, matches a pattern from LikePattern, ignoring case. or joins the
// condition to q's earlier ones with OR; not negates it. ctx carries the
// database, whose dialect the condition is written in.
func WhereLike[T any](ctx context.Context, q *model.Builder[T], fields *FieldMap, column, pattern string, or, not bool) *model.Builder[T] {
	sql, args := LikeSQL(db.From(ctx).Dialect(), fields.Column(column), pattern, not)
	if or {
		return q.OrWhereRaw(sql, args...)
	}

	return q.WhereRaw(sql, args...)
}
