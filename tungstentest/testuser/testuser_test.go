package testuser_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"github.com/florinp/tungsten/panel"
	"github.com/florinp/tungsten/tungstentest"
	"github.com/florinp/tungsten/tungstentest/testuser"
)

func TestTheTestPanelLetsAdminsIn(t *testing.T) {
	client := laraveltest.New(t, testuser.Options([]panel.Any{testuser.Panel("admin")}), laraveltest.Env(testuser.Env), laraveltest.RefreshDatabase)

	admin := client.Create(testuser.Users, testuser.Admin)
	tungstentest.Panel(t, client, "admin").ActingAs(&admin).AssertNavigationGroup("", "Dashboard")

	user := client.Create(testuser.Users)
	tungstentest.Panel(t, client, "admin").ActingAs(&user).Visit("").AssertForbidden()
}
