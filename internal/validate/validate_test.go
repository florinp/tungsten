package validate_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"testing/fstest"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"github.com/florinp/tungsten/internal/validate"
	"github.com/florinp/tungsten/lang"
)

func TestAMissingRequiredFieldIsReportedUnderItsPathWithItsLabel(t *testing.T) {
	errs := mustValidate(t, []validate.Field{
		{Path: "title", Label: "Title", Rules: []validation.Rule{rule.Required}},
	}, map[string]any{})

	assertMessages(t, errs, "title", "The Title field is required.")
}

func TestABlankRequiredFieldIsReported(t *testing.T) {
	errs := mustValidate(t, []validate.Field{
		{Path: "title", Label: "Title", Rules: []validation.Rule{rule.Required}},
	}, map[string]any{"title": ""})

	assertMessages(t, errs, "title", "The Title field is required.")
}

func TestRulesWithParametersUseTheLabel(t *testing.T) {
	errs := mustValidate(t, []validate.Field{
		{Path: "title", Label: "Title", Rules: []validation.Rule{rule.Required, rule.Max(5)}},
	}, map[string]any{"title": "far too long"})

	assertMessages(t, errs, "title", "The Title field must not be greater than 5 characters.")
}

func TestOptionalBlankFieldsSkipTheirOtherRules(t *testing.T) {
	errs := mustValidate(t, []validate.Field{
		{Path: "email", Label: "Email", Rules: []validation.Rule{rule.Email}},
	}, map[string]any{"email": ""})

	if len(errs) != 0 {
		t.Fatalf("got errors %v for a blank optional field", errs)
	}
}

func TestValidStateHasNoErrors(t *testing.T) {
	errs := mustValidate(t, []validate.Field{
		{Path: "title", Label: "Title", Rules: []validation.Rule{rule.Required, rule.Max(255)}},
		{Path: "status", Label: "Status", Rules: []validation.Rule{rule.Required, rule.In("draft", "published")}},
	}, map[string]any{"title": "Hello", "status": "draft"})

	if len(errs) != 0 {
		t.Fatalf("got errors %v for valid state", errs)
	}
}

func TestErrorsFollowTheOrderOfTheFields(t *testing.T) {
	errs := mustValidate(t, []validate.Field{
		{Path: "title", Label: "Title", Rules: []validation.Rule{rule.Required}},
		{Path: "status", Label: "Status", Rules: []validation.Rule{rule.In("draft", "published")}},
	}, map[string]any{"status": "archived"})

	var paths []string
	for path := range errs.All() {
		paths = append(paths, path)
	}
	if !slices.Equal(paths, []string{"title", "status"}) {
		t.Fatalf("got error paths %v, want [title status]", paths)
	}
	assertMessages(t, errs, "status", "The selected Status is invalid.")
}

func TestStateKeysWithoutAFieldAreIgnored(t *testing.T) {
	errs := mustValidate(t, []validate.Field{
		{Path: "title", Label: "Title", Rules: []validation.Rule{rule.Required}},
	}, map[string]any{"title": "Hello", "is_admin": "yes"})

	if len(errs) != 0 {
		t.Fatalf("got errors %v", errs)
	}
}

func TestNestedPathsAreValidatedAtTheirConcretePaths(t *testing.T) {
	errs := mustValidate(t, []validate.Field{
		{Path: "items", Label: "Items", Rules: []validation.Rule{rule.Min(1)}},
		{Path: "items.0.name", Label: "Name", Required: true},
		{Path: "items.1.name", Label: "Name", Required: true},
		{Path: "aliases.0", Label: "Alias", Rules: []validation.Rule{rule.Max(3)}},
	}, map[string]any{
		"items":   []any{map[string]any{"name": "A"}, map[string]any{"name": ""}},
		"aliases": []any{"toolong"},
	})

	assertMessages(t, errs, "items.1.name", "The Name field is required.")
	assertMessages(t, errs, "aliases.0", "The Alias field must not be greater than 3 characters.")
	if len(errs) != 2 {
		t.Errorf("got errors %v, want two", errs)
	}
}

func TestListRulesCountItems(t *testing.T) {
	errs := mustValidate(t, []validate.Field{
		{Path: "items", Label: "Variants", Rules: []validation.Rule{rule.Min(2)}},
	}, map[string]any{"items": []any{map[string]any{}}})

	assertMessages(t, errs, "items", "The Variants field must have at least 2 items.")
}

func TestNumbersAreMeasuredByValue(t *testing.T) {
	errs := mustValidate(t, []validate.Field{
		{Path: "price", Label: "Price", Rules: []validation.Rule{rule.Numeric, rule.Min(3)}},
	}, map[string]any{"price": 2.5})

	assertMessages(t, errs, "price", "The Price field must be at least 3.")
}

func TestRequiredMarksTheFieldRequired(t *testing.T) {
	errs := mustValidate(t, []validate.Field{
		{Path: "title", Label: "Title", Required: true, Rules: []validation.Rule{rule.Max(3)}},
	}, map[string]any{"title": nil})

	assertMessages(t, errs, "title", "The Title field is required.")
}

func TestMessagesReplaceARulesDefaultMessage(t *testing.T) {
	errs := mustValidate(t, []validate.Field{
		{Path: "title", Label: "Title", Required: true, Messages: map[string]lang.Text{"required": "Give :attribute a name."}},
	}, map[string]any{})

	assertMessages(t, errs, "title", "Give Title a name.")
}

func TestConfirmedComparesWithTheConfirmationField(t *testing.T) {
	fields := []validate.Field{
		{Path: "password", Label: "Password", Rules: []validation.Rule{validate.Confirmed()}},
	}

	errs := mustValidate(t, fields, map[string]any{"password": "secret", "password_confirmation": "other"})
	assertMessages(t, errs, "password", "The Password field confirmation does not match.")

	if errs := mustValidate(t, fields, map[string]any{"password": "secret", "password_confirmation": "secret"}); len(errs) != 0 {
		t.Errorf("got errors %v for a matching confirmation", errs)
	}
}

func TestDateComparisonsReadTheOtherFieldAndItsLabel(t *testing.T) {
	fields := []validate.Field{
		{Path: "starts_at", Label: "Starts at"},
		{Path: "ends_at", Label: "Ends at", Rules: []validation.Rule{validate.After("starts_at")}},
	}

	errs := mustValidate(t, fields, map[string]any{"starts_at": "2026-05-01T10:00:00Z", "ends_at": "2026-05-01T09:00:00Z"})
	assertMessages(t, errs, "ends_at", "The Ends at field must be a date after Starts at.")

	if errs := mustValidate(t, fields, map[string]any{"starts_at": "2026-05-01", "ends_at": "2026-05-02"}); len(errs) != 0 {
		t.Errorf("got errors %v for a later date", errs)
	}
	if errs := mustValidate(t, fields, map[string]any{"ends_at": "2026-05-02"}); len(errs) != 0 {
		t.Errorf("got errors %v when the other date is blank", errs)
	}
}

func TestOtherFieldsResolveInsideTheFieldsScope(t *testing.T) {
	errs := mustValidate(t, []validate.Field{
		{Path: "slots.1.to", Label: "To", Scope: "slots.1", Rules: []validation.Rule{validate.AfterOrEqual("from")}},
	}, map[string]any{"slots": []any{
		map[string]any{"from": "2026-01-01", "to": "2026-01-01"},
		map[string]any{"from": "2026-02-01", "to": "2026-01-15"},
	}})

	assertMessages(t, errs, "slots.1.to", "The To field must be a date after or equal to from.")
}

func TestARulesOtherErrorIsReturned(t *testing.T) {
	broken := errors.New("database is down")
	_, err := validate.Validate(context.Background(), []validate.Field{
		{Path: "email", Label: "Email", Rules: []validation.Rule{failing{broken}}},
	}, map[string]any{"email": "a@b.c"})

	if !errors.Is(err, broken) {
		t.Fatalf("Validate returned %v, want the rule's error", err)
	}
}

func TestMessagesAndLabelsAreTranslated(t *testing.T) {
	catalogue, err := lang.NewCatalogue(fstest.MapFS{
		"de.json": {Data: []byte(`{
			"posts.title": "Titel",
			"posts.title.missing": "Gib :attribute an.",
			"validation.required": "Das Feld :attribute ist erforderlich.",
			"validation.max.string": ":Attribute darf höchstens :max Zeichen haben."
		}`)},
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := lang.WithLocale(context.Background(), catalogue, "de")

	errs, err := validate.Validate(ctx, []validate.Field{
		{Path: "title", Label: lang.Key("posts.title"), Required: true},
		{Path: "summary", Label: lang.Key("posts.title"), Rules: []validation.Rule{rule.Max(3)}},
		{Path: "subtitle", Label: lang.Key("posts.title"), Required: true, Messages: map[string]lang.Text{"required": lang.Key("posts.title.missing")}},
	}, map[string]any{"summary": "far too long"})
	if err != nil {
		t.Fatal(err)
	}

	assertMessages(t, errs, "title", "Das Feld Titel ist erforderlich.")
	assertMessages(t, errs, "summary", "Titel darf höchstens 3 Zeichen haben.")
	assertMessages(t, errs, "subtitle", "Gib Titel an.")
}

type failing struct{ err error }

func (f failing) Validate(context.Context, validation.Field) error { return f.err }

func mustValidate(t *testing.T, fields []validate.Field, state map[string]any) validation.Errors {
	t.Helper()

	errs, err := validate.Validate(context.Background(), fields, state)
	if err != nil {
		t.Fatalf("Validate returned %v", err)
	}

	return errs
}

func assertMessages(t *testing.T, errs validation.Errors, path string, want ...string) {
	t.Helper()

	if got := errs.Messages(path); !slices.Equal(got, want) {
		t.Fatalf("messages for %q are %q, want %q (all errors: %v)", path, got, want, errs)
	}
}
