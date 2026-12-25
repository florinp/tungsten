package notify

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/broadcast"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/notification"
	"go.laravel.com/schema"
	"go.laravel.com/str"

	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/wire"
)

// Table is the table database notifications are stored in (ADR-014).
const Table = "tungsten_notifications"

// Migration creates the notifications table. The tungsten package
// registers it with the app's migrations.
var Migration = db.Migration{
	Name: "2026_12_04_100000_create_tungsten_notifications_table",
	Run: func(ctx context.Context) error {
		return schema.Create(ctx, Table, func(t *schema.Blueprint) {
			t.String("id").Length(26).Primary()
			// The user's key as text, so int, UUID and ULID keys all fit.
			t.String("user_id")
			// "" shows the notification in every panel the user signs in to.
			t.String("panel").Default("")
			t.String("type").Default("")
			// Text, not JSON: unresolved lang.Key texts hold NUL markers,
			// which Postgres's JSON types refuse.
			t.Text("data")
			t.Timestamp("read_at").Nullable()
			t.Timestamp("created_at")
			t.Index("user_id", "panel", "read_at")
		})
	},
}

// Route says whose bell a database notification goes to.
type Route struct {
	// User is the user's primary key as text.
	User string `json:"user"`
	// Panel is the ID of the panel that shows it; "" shows it in every
	// panel.
	Panel string `json:"panel,omitzero"`
}

// Notifiable is a notifiable of the "tungsten" channel: a user model that
// says where its notifications go. Laravel for Go notifications reach the
// bell when their Messages put a Notification in Channels.
type Notifiable interface {
	TungstenRoute() Route
}

// Channel is the "tungsten" notification channel. The tungsten package
// registers it, so a Laravel for Go notification may send to the bell:
//
//	func (n InvoicePaid) Messages(ctx context.Context, u *models.User) (notification.Messages, error) {
//		return notification.Messages{Channels: []any{notify.Success("Invoice paid")}}, nil
//	}
//
// with a notifiable that implements Notifiable, or notification.Routes{"tungsten": notify.Route{...}}.
var Channel = notification.NewChannel("tungsten", Notifiable.TungstenRoute, func(ctx context.Context, to Route, n Notification) error {
	return SendTo(ctx, to, n)
})

// Send stores n for user, shown behind the bell of the panel ctx belongs
// to: a panel's request, or a panel's queued job. Elsewhere it shows in
// every panel the user signs in to.
func Send[U any](ctx context.Context, user *U, n Notification) error {
	key, err := UserKey(user)
	if err != nil {
		return err
	}

	return SendTo(ctx, Route{User: key, Panel: PanelOf(ctx)}, n)
}

// SendTo stores n for the user and panel of to. When broadcasting is set
// up, it also broadcasts Created, which refreshes the bell of a panel with
// LiveNotifications.
func SendTo(ctx context.Context, to Route, n Notification) error {
	if to.User == "" {
		return errors.New("notify: a database notification needs a user")
	}
	data, err := json.Marshal(n.Wire())
	if err != nil {
		return err
	}
	kind := n.kind
	if kind == "" {
		kind = "notification"
	}
	err = db.Table(Table).Insert(ctx, db.Values{
		"id":         nextID(),
		"user_id":    to.User,
		"panel":      to.Panel,
		"type":       kind,
		"data":       string(data),
		"created_at": date.Now(ctx).UTC(),
	})
	if err != nil {
		return err
	}
	if broadcasts(ctx) {
		return broadcast.From(ctx).Event(ctx, Created{User: to.User})
	}

	return nil
}

var lastID struct {
	sync.Mutex
	id string
}

// nextID returns a ULID greater than every one this process made before,
// so notifications stored in the same millisecond list in the order they
// were sent.
func nextID() string {
	id := str.ULID()
	lastID.Lock()
	defer lastID.Unlock()
	if id <= lastID.id {
		b := []byte(lastID.id)
		for i := len(b) - 1; i >= 0; i-- {
			if j := strings.IndexByte(crockford, b[i]); j < len(crockford)-1 {
				b[i] = crockford[j+1]
				break
			}
			b[i] = crockford[0]
		}
		id = string(b)
	}
	lastID.id = id

	return id
}

// crockford is the alphabet of str.ULID, in lowercase since Laravel for Go v0.3.0.
const crockford = "0123456789abcdefghjkmnpqrstvwxyz"

// broadcasts reports whether the app publishes broadcasts somewhere.
func broadcasts(ctx context.Context) bool {
	switch config.From(ctx).Broadcasting.Connection {
	case "", "discard":
		return false
	}

	return true
}

// Created is broadcast to a user's private channel when a notification is
// stored for them. Its payload carries no notification data.
type Created struct {
	User string `json:"-"`
}

// BroadcastOn returns the user's private channel.
func (e Created) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private(ChannelName(e.User))}
}

// BroadcastAs names the event.
func (Created) BroadcastAs() string { return "tungsten.notification.created" }

// ChannelName is the private broadcast channel of a user's notifications.
func ChannelName(user string) string { return "tungsten.notifications." + user }

// ChannelPattern is the channel pattern the package authorizes.
const ChannelPattern = "tungsten.notifications.{user}"

// UserKey returns u's ID as text: its AuthIdentifier, which panels key
// the signed-in user by, or else its primary key.
func UserKey[U any](u *U) (string, error) {
	if u == nil {
		return "", errors.New("notify: no user")
	}
	if a, ok := any(*u).(auth.Authenticatable); ok {
		return a.AuthIdentifier(), nil
	}
	key, err := model.KeyField(reflect.TypeFor[U]())
	if err != nil {
		return "", err
	}

	return fmt.Sprint(reflect.ValueOf(u).Elem().FieldByIndex(key.Index).Interface()), nil
}

type panelKey struct{}

// WithPanel returns ctx belonging to the panel with ID id. Panels set it
// on their requests and queued jobs.
func WithPanel(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, panelKey{}, id)
}

// PanelOf returns the ID of the panel ctx belongs to, or "".
func PanelOf(ctx context.Context) string {
	id, _ := ctx.Value(panelKey{}).(string)

	return id
}

// Inbox reads and changes one user's notifications in one panel. Every
// query is limited to that user, so an ID from another user's inbox
// matches nothing.
type Inbox struct {
	User  string
	Panel string
}

type row struct {
	ID        string
	Data      string
	ReadAt    *time.Time
	CreatedAt time.Time
}

func (in Inbox) query() *db.Query {
	return db.Table(Table).WhereEq("user_id", in.User).WhereIn("panel", []string{in.Panel, ""})
}

// Unread counts the unread notifications.
func (in Inbox) Unread(ctx context.Context) (int, error) {
	if in.User == "" {
		return 0, nil
	}

	return in.query().WhereNull("read_at").Count(ctx)
}

// List returns up to limit notifications, newest first, older than the one
// with ID before when it is set, localized for ctx.
func (in Inbox) List(ctx context.Context, before string, limit int) (wire.NotificationList, error) {
	q := in.query().Select("id", "data", "read_at", "created_at").OrderByDesc("id").Limit(limit + 1)
	if before != "" {
		q = q.WhereLt("id", before)
	}
	rows, err := q.Get[row](ctx)
	if err != nil {
		return wire.NotificationList{}, err
	}
	list := wire.NotificationList{Items: make([]wire.DatabaseNotification, 0, min(len(rows), limit))}
	for i, r := range rows {
		if i == limit {
			list.Next = rows[i-1].ID
			break
		}
		var n wire.Notification
		if err := json.Unmarshal([]byte(r.Data), &n); err != nil {
			return wire.NotificationList{}, err
		}
		item := wire.DatabaseNotification{ID: r.ID, Notification: n, CreatedAt: r.CreatedAt.UTC().Format(time.RFC3339)}
		if r.ReadAt != nil {
			item.ReadAt = r.ReadAt.UTC().Format(time.RFC3339)
		}
		list.Items = append(list.Items, item)
	}
	if list.Unread, err = in.Unread(ctx); err != nil {
		return wire.NotificationList{}, err
	}

	return lang.Localize(ctx, list), nil
}

// ErrNotFound is returned for an ID that is not in the inbox.
var ErrNotFound = errors.New("notify: no such notification")

// MarkRead marks the notification with ID id read.
func (in Inbox) MarkRead(ctx context.Context, id string) error {
	n, err := in.query().WhereEq("id", id).Update(ctx, db.Values{"read_at": date.Now(ctx).UTC()})
	if err == nil && n == 0 {
		// A notification read already changes no row on some drivers.
		exists, err := in.query().WhereEq("id", id).Exists(ctx)
		if err != nil {
			return err
		}
		if !exists {
			return ErrNotFound
		}
	}

	return err
}

// MarkAllRead marks every unread notification read.
func (in Inbox) MarkAllRead(ctx context.Context) error {
	_, err := in.query().WhereNull("read_at").Update(ctx, db.Values{"read_at": date.Now(ctx).UTC()})

	return err
}

// Delete deletes the notification with ID id.
func (in Inbox) Delete(ctx context.Context, id string) error {
	n, err := in.query().WhereEq("id", id).Delete(ctx)
	if err == nil && n == 0 {
		return ErrNotFound
	}

	return err
}

// Prune deletes the notifications read more than age ago, and returns how
// many it deleted. The tungsten package schedules it daily.
func Prune(ctx context.Context, age time.Duration) (int64, error) {
	return db.Table(Table).WhereNotNull("read_at").WhereLt("read_at", date.Now(ctx).UTC().Add(-age)).Delete(ctx)
}

// Type sets the kind of notification stored with it, such as "export".
func (n Notification) Type(kind string) Notification {
	n.kind = strings.TrimSpace(kind)

	return n
}
