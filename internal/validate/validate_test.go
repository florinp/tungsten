package validate_test

import (
	"context"
	"slices"
	"testing"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"github.com/florinp/tungsten/internal/validate"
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
