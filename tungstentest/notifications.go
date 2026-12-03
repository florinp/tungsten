package tungstentest

import (
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"

	"go.laravel.com/webtest"

	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// Notifications lists the signed-in user's database notifications in the
// panel, newest first, as the bell's sheet loads them. The test fails
// unless the panel answers.
func (p *PanelTester) Notifications() wire.NotificationList {
	p.t.Helper()

	res := p.NotificationsResponse("")
	if res.Status != http.StatusOK {
		p.t.Fatalf("tungstentest: listing notifications answered %d:\n%s", res.Status, excerpt(res.Body))
	}
	var list wire.NotificationList
	if err := json.Unmarshal([]byte(res.Body), &list); err != nil {
		p.t.Fatalf("tungstentest: the notifications don't decode: %v", err)
	}

	return list
}

// NotificationsResponse sends the bell's list request, with ?before=
// when before is set, and returns the response.
func (p *PanelTester) NotificationsResponse(before string) *webtest.Response {
	p.t.Helper()

	target := p.path + "/-/notifications"
	if before != "" {
		target += "?before=" + url.QueryEscape(before)
	}

	return p.Fetch(http.MethodGet, target)
}

// DatabaseNotification returns the newest of the user's database
// notifications titled title. The test fails if there is none.
func (p *PanelTester) DatabaseNotification(title string) wire.DatabaseNotification {
	p.t.Helper()

	list := p.Notifications()
	for _, n := range list.Items {
		if n.Title == title {
			return n
		}
	}
	titles := make([]string, len(list.Items))
	for i, n := range list.Items {
		titles[i] = n.Title
	}
	p.t.Fatalf("tungstentest: no database notification is titled %q; the user has %q", title, titles)

	return wire.DatabaseNotification{}
}

// AssertDatabaseNotified fails the test unless the signed-in user has a
// database notification titled title in the panel.
func (p *PanelTester) AssertDatabaseNotified(title string) *PanelTester {
	p.t.Helper()

	p.DatabaseNotification(title)

	return p
}

// AssertNotDatabaseNotified fails the test if the signed-in user has a
// database notification titled title in the panel.
func (p *PanelTester) AssertNotDatabaseNotified(title string) *PanelTester {
	p.t.Helper()

	for _, n := range p.Notifications().Items {
		if n.Title == title {
			p.t.Errorf("tungstentest: the user has a database notification titled %q", title)
		}
	}

	return p
}

// AssertUnreadNotifications fails the test unless the signed-in user has
// n unread database notifications in the panel.
func (p *PanelTester) AssertUnreadNotifications(n int) *PanelTester {
	p.t.Helper()

	if got := p.Notifications().Unread; got != n {
		p.t.Errorf("tungstentest: the user has %d unread notifications, want %d", got, n)
	}

	return p
}

// MarkNotificationRead marks a notification read, as clicking it in the
// sheet does, and returns the response.
func (p *PanelTester) MarkNotificationRead(id string) *webtest.Response {
	p.t.Helper()

	return p.Fetch(http.MethodPost, p.path+"/-/notifications/"+url.PathEscape(id)+"/read")
}

// MarkAllNotificationsRead marks every notification read and returns the
// response.
func (p *PanelTester) MarkAllNotificationsRead() *webtest.Response {
	p.t.Helper()

	return p.Fetch(http.MethodPost, p.path+"/-/notifications/read-all")
}

// DeleteNotification deletes a notification and returns the response.
func (p *PanelTester) DeleteNotification(id string) *webtest.Response {
	p.t.Helper()

	return p.Fetch(http.MethodDelete, p.path+"/-/notifications/"+url.PathEscape(id))
}

// Fetch sends a request that expects JSON or a file, as the browser's
// fetch does, to target, a path from the site's root such as a
// notification action's URL.
func (p *PanelTester) Fetch(method, target string) *webtest.Response {
	p.t.Helper()

	request := httptest.NewRequest(method, target, nil)
	request.Header.Set("Accept", "application/json")
	request.Header.Set("X-Requested-With", "XMLHttpRequest")

	return p.client.Do(request)
}

// Download follows the action labelled label of n, such as an export's
// "Download", and returns the response. The test fails if n has no such
// action.
func (p *PanelTester) Download(n wire.DatabaseNotification, label string) *webtest.Response {
	p.t.Helper()

	for _, a := range n.Actions {
		if a.Label == label {
			return p.Fetch(http.MethodGet, a.URL)
		}
	}
	p.t.Fatalf("tungstentest: the notification %q has no action %q", n.Title, label)

	return nil
}

// tableQuery returns the "all matching" selection a header action that
// sends the table's query runs on, such as an export.
func tableQuery(page actionPage, node wire.Node) *wire.Selection {
	var props wire.ActionProps
	encoded, err := json.Marshal(node.Props)
	if err == nil {
		err = json.Unmarshal(encoded, &props)
	}
	if err != nil || !props.TableQuery || !strings.Contains(node.ID, ".header.") {
		return nil
	}
	l, ok := page.(*ListTester)
	if !ok {
		return nil
	}

	return &wire.Selection{All: true, Query: l.query.Encode()}
}

// Upload uploads files to the file upload field at path in the top modal,
// as picking them does: each is staged through the panel's uploads
// endpoint and added to the modal's state. A live field then evaluates,
// as the browser does after an upload.
func (a *ActionTester) Upload(path string, files ...File) *ActionTester {
	p := a.page.tester()
	p.t.Helper()

	if len(a.frames) == 0 {
		p.t.Fatalf("tungstentest: no modal is open")
	}
	top := a.top()
	var field *wire.Node
	walkNodes(top.mount.Form, func(n wire.Node) {
		if n.Path == templateOf(path) && field == nil {
			field = &n
		}
	})
	if field == nil {
		p.t.Fatalf("tungstentest: the modal of %s has no field %q", top.node.ID, path)
	}
	var props wire.FileUploadProps
	DecodeProps(p.t, *field, &props)
	for _, file := range files {
		call := a.call()
		res := p.upload(wire.UploadRequest{PageRef: a.pageRef(), Schema: top.mount.Schema, Field: field.ID, State: top.state, Mounted: &call}, file)
		if res.Status != http.StatusOK {
			p.t.Fatalf("tungstentest: uploading %s to %q answered %d:\n%s", file.Name, path, res.Status, excerpt(res.Body))
		}
		var staged wire.UploadedFile
		if err := json.Unmarshal([]byte(res.Body), &staged); err != nil {
			p.t.Fatalf("tungstentest: the upload response doesn't decode: %v", err)
		}
		current, _ := schema.State(top.state).Path(path)
		list, _ := current.([]any)
		if !props.Multiple {
			list = nil
		}
		item := map[string]any{"token": staged.Token, "name": staged.Name, "size": staged.Size, "mime": staged.Mime}
		schema.State(top.state).Set(path, append(slices.Clip(list), item))
	}
	if field.Live != nil {
		a.eval(path)
	}

	return a
}
