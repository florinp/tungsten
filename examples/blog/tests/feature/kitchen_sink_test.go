package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"github.com/florinp/tungsten/tungstentest"
	"github.com/florinp/tungsten/wire"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// filled is a kitchen sink that passes validation.
var filled = tungstentest.State{
	"name":                    "Sink",
	"email":                   "sink@example.com",
	"website":                 "https://example.com",
	"phone":                   "(555) 123-4567",
	"passphrase":              "correct horse",
	"passphrase_confirmation": "correct horse",
	"price":                   9.5,
	"quantity":                3,
	"category":                "tools",
	"priority":                "high",
	"country":                 "no",
	"city":                    "oslo",
	"size":                    "m",
	"features":                []any{"wifi", "pool"},
	"channels":                []any{"email", "post"},
	"tags":                    []any{"new"},
	"active":                  true,
	"newsletter":              true,
	"color":                   "#ff8800",
	"starts_at":               "2026-12-10T10:00:00Z",
	"ends_at":                 "2026-12-10T12:00:00Z",
	"launch_date":             "2027-01-15",
	"opening_time":            "09:30",
	"metadata":                map[string]any{"material": "steel"},
	"variants": []any{
		map[string]any{"sku": "A1", "label": "Plain", "kind": "regular", "price": 10},
		map[string]any{"sku": "B2", "label": "Deal", "kind": "sale", "price": 8, "discount": 20},
	},
	"aliases": []any{"basin"},
	"rating":  4,
}

func TestTheKitchenSinkUsesEveryFieldAndLayout(t *testing.T) {
	client := tests.New(t)
	f := admin(t, client).Create("kitchen-sinks")

	types := map[string]bool{}
	var visit func(nodes []wire.Node)
	visit = func(nodes []wire.Node) {
		for _, n := range nodes {
			types[n.Type] = true
			if n.Component != "" {
				types[n.Component] = true
			}
			visit(n.Children)
		}
	}
	visit(f.PageProps().Body)

	for _, want := range []string{
		"layout.wizard", "layout.step", "layout.section", "layout.grid", "layout.fieldset", "layout.tabs", "layout.tab", "layout.group",
		"field.text-input", "field.textarea", "field.select", "field.toggle", "field.checkbox", "field.radio", "field.checkbox-list",
		"field.toggle-buttons", "field.date-time-picker", "field.tags-input", "field.key-value", "field.color-picker", "field.hidden",
		"field.text", "field.repeater", "custom", "app.rating",
		"field.rich-editor", "field.code-editor", "field.builder", "builder.block",
	} {
		if !types[want] {
			t.Errorf("the kitchen sink has no %s", want)
		}
	}
}

func TestSavingAFullKitchenSink(t *testing.T) {
	client := tests.New(t)

	admin(t, client).Create("kitchen-sinks").
		Fill(filled).
		Submit().
		AssertHasNoErrors().
		AssertNotified("Created")

	sink, err := model.Query[models.KitchenSink]().Where("name", "=", "Sink").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if sink.Reference != "kitchen-sink" || sink.Rating != 4 || sink.City != "oslo" || len(sink.Variants.V) != 2 || sink.Variants.V[1].Discount != 20 {
		t.Errorf("the saved sink is %+v", sink)
	}
	if sink.Metadata.V["material"] != "steel" || len(sink.Channels.V) != 2 || sink.LaunchDate != "2027-01-15" {
		t.Errorf("the saved sink is %+v", sink)
	}
}

func TestEachWizardStepIsValidatedBeforeTheNext(t *testing.T) {
	client := tests.New(t)

	admin(t, client).Create("kitchen-sinks").
		ValidateStep("Basics").
		AssertHasErrors("name", "email").
		Fill(tungstentest.State{"name": "Sink", "email": "sink@example.com", "passphrase": "short", "passphrase_confirmation": "other"}).
		ValidateStep("Basics").
		AssertHasErrors("passphrase").
		Fill(tungstentest.State{"passphrase": "long enough", "passphrase_confirmation": "long enough"}).
		ValidateStep("Basics").
		AssertHasNoErrors().
		Fill(tungstentest.State{"starts_at": "2026-12-10T10:00:00Z"}).
		ValidateStep("Schedule").
		AssertErrorMessage("ends_at", "The Ends at field is required.")
}

func TestTheCityOptionsFollowTheCountry(t *testing.T) {
	client := tests.New(t)

	f := admin(t, client).Create("kitchen-sinks").
		AssertFieldHidden("city").
		Set("country", "ro").
		AssertFieldVisible("city")

	var options struct {
		Options []wire.Option `json:"options"`
	}
	tungstentest.DecodeProps(t, f.Field("city"), &options)
	if len(options.Options) != 2 || options.Options[0].Value != "bucharest" {
		t.Errorf("the city options are %+v", options.Options)
	}

	f.Fill(tungstentest.State{"city": "oslo"})
	f.Fill(filled).Fill(tungstentest.State{"country": "ro", "city": "oslo"}).Submit().AssertHasErrors("city")
}

func TestRepeaterItemsAreValidatedWhereTheySit(t *testing.T) {
	client := tests.New(t)

	admin(t, client).Create("kitchen-sinks").
		Fill(filled).
		AddItem("variants", map[string]any{"sku": "", "label": "x", "kind": "sale"}).
		AssertFieldVisible("variants.2.discount").
		AssertFieldHidden("variants.0.discount").
		Submit().
		AssertHasErrors("variants.2.sku", "variants.2.discount")
}

func TestTheCustomRatingFieldIsValidated(t *testing.T) {
	client := tests.New(t)

	f := admin(t, client).Create("kitchen-sinks")
	if rating := f.Field("rating"); rating.Component != "app.rating" || rating.Type != "custom" {
		t.Errorf("the rating node is %+v", rating)
	}
	f.Fill(filled).Fill(tungstentest.State{"rating": 0}).
		Submit().
		AssertErrorMessage("rating", "The Rating field needs at least one star.")

	// A rating the user never touched is checked too.
	untouched := tungstentest.State{}
	for k, v := range filled {
		if k != "rating" {
			untouched[k] = v
		}
	}
	admin(t, client).Create("kitchen-sinks").Fill(untouched).
		Submit().
		AssertErrorMessage("rating", "The Rating field needs at least one star.")
}

func TestEditingAKitchenSink(t *testing.T) {
	client := tests.New(t)
	sink := client.Create(factories.KitchenSink, func(k *models.KitchenSink) { k.Name = "Old"; k.Aliases = db.NewJSON([]string{"a"}) })

	admin(t, client).Edit("kitchen-sinks", sink.ID).
		AssertFormState(tungstentest.State{"name": "Old", "aliases": []any{"a"}, "passphrase_confirmation": nil}).
		Fill(tungstentest.State{"name": "New", "aliases": []any{"a", "b"}, "category": "garden"}).
		Submit().
		AssertHasNoErrors()

	client.AssertDatabaseHas("kitchen_sinks", db.Values{"id": sink.ID, "name": "New", "category": "garden"})
}

func TestTheKitchenSinkPageIsSmall(t *testing.T) {
	client := tests.New(t)

	raw, gzipped := admin(t, client).Create("kitchen-sinks").PayloadSize()
	if gzipped >= 60_000 {
		t.Errorf("the kitchen sink page is %d bytes gzipped (%d raw), want under 60 KB", gzipped, raw)
	}
	t.Logf("kitchen sink page: %d bytes, %d gzipped", raw, gzipped)
}
