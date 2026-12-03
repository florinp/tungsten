package feature_test

import (
	"testing"

	"github.com/florinp/tungsten/tungstentest"

	"app/database/factories"
	"app/tests"
)

func TestGermanTranslatesThePanel(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, factories.Admin)
	admin := tungstentest.Panel(t, client, "admin").ActingAs(&user).WithLocale("de-DE,de;q=0.9")

	shared := admin.Shared()
	if shared.Locale.Code != "de" || shared.Navigation[0].Items[0].Label != "Übersicht" {
		t.Errorf("the locale is %+v and the first item %+v", shared.Locale, shared.Navigation[0].Items[0])
	}
	messages := admin.Visit("").Prop[map[string]string]("tungsten.messages")
	if messages["forms.save"] != "Speichern" || messages["forms.invalid"] != "Das Formular konnte nicht gespeichert werden." {
		t.Errorf("forms.save is %q", messages["forms.save"])
	}

	admin.Create("posts").
		Fill(tungstentest.State{"title": "", "body": "Text"}).
		Submit().
		AssertErrorMessage("title", "Das Feld Titel ist erforderlich.")
	admin.Create("posts").
		Fill(tungstentest.State{"title": "Hallo", "slug": "hallo", "body": "Welt"}).
		Submit().
		AssertHasNoErrors().
		AssertNotified("Erstellt")
}

func TestUsersCanSwitchTheLanguage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, factories.Admin)
	admin := tungstentest.Panel(t, client, "admin").ActingAs(&user)

	if code := admin.Shared().Locale.Code; code != "en" {
		t.Fatalf("the locale is %q, want English first", code)
	}
	admin.SwitchLocale("de")
	if code := admin.Shared().Locale.Code; code != "de" {
		t.Errorf("after switching, the locale is %q", code)
	}
}

func TestEnglishLabelsStayEnglish(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, factories.Admin)

	tungstentest.Panel(t, client, "admin").ActingAs(&user).Create("posts").
		Fill(tungstentest.State{"title": ""}).
		Submit().
		AssertErrorMessage("title", "The Title field is required.")
}
