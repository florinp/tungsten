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

func TestGermanTranslatesTheMFAChallenge(t *testing.T) {
	client := tests.New(t)
	user := adminWith(t, client, "ada@example.com")
	withApp(t, client, user)
	admin := tungstentest.Panel(t, client, "admin").WithLocale("de-DE,de;q=0.9")
	admin.Login("ada@example.com", "password")

	if title := admin.MFAChallenge().PageProps().Title; title != "Zwei-Faktor-Authentifizierung" {
		t.Errorf("the challenge's title is %q", title)
	}
	admin.CompleteMFA("000000").AssertErrorMessage("code", "Der Code ist ungültig.")
}

func TestGermanTranslatesTheTableFeatures(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, factories.Admin)
	client.Create(factories.Post)
	admin := tungstentest.Panel(t, client, "admin").ActingAs(&user).WithLocale("de-DE,de;q=0.9")

	admin.List("posts").AssertSummary("views", "Summe", admin.List("posts").Table().Summaries.All["views"][0].Text).
		QueryBuilder("advanced", tungstentest.All(tungstentest.Rule("views", "at_least", "0"))).
		AssertFilterIndicators("Advanced: Views ist mindestens 0")
}
