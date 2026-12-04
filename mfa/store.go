package mfa

import (
	"context"
	"crypto/subtle"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// Table holds each user's MFA state.
const Table = "tungsten_mfa"

// Migration creates the MFA table. The tungsten package registers it with
// the app's migrations when a panel has MFA.
var Migration = db.Migration{
	Name: "2026_12_05_000000_create_tungsten_mfa_table",
	Run: func(ctx context.Context) error {
		return schema.Create(ctx, Table, func(t *schema.Blueprint) {
			// The user's key as text, so int, UUID and ULID keys all fit.
			t.String("user_key").Length(191).Primary()
			// The app secret and the recovery code hashes are encrypted
			// with the app's key.
			t.Text("app_secret").Nullable()
			t.Timestamp("app_confirmed_at").Nullable()
			t.Text("recovery_codes").Nullable()
			t.Boolean("email_enabled").Default(false)
			// The last time step a code was accepted in, so a code isn't
			// accepted twice.
			t.BigInteger("last_used_step").Default(0)
			t.Timestamps()
		})
	},
}

// State is one user's MFA state.
type State struct {
	// App is true once the user confirmed an authenticator app.
	App bool
	// Email is true when the user gets codes by email.
	Email bool
	// Secret is the app's secret.
	Secret string
	// LastStep is the last time step a code was accepted in.
	LastStep int64
	// Codes are the hashes of the unused recovery codes.
	Codes []string
}

// Enabled reports whether the user has set up a method.
func (s State) Enabled() bool { return s.App || s.Email }

type row struct {
	UserKey        string
	AppSecret      *string
	AppConfirmedAt *time.Time
	RecoveryCodes  *string
	EmailEnabled   bool
	LastUsedStep   int64
}

func query() *db.Query { return db.Table(Table) }

// Load returns the state of the user with key user; a user who never set
// up MFA has the zero State.
func Load(ctx context.Context, user string) (State, error) {
	r, err := query().WhereEq("user_key", user).First[row](ctx)
	if db.IsNotFound(err) {
		return State{}, nil
	}
	if err != nil {
		return State{}, err
	}
	s := State{Email: r.EmailEnabled, LastStep: r.LastUsedStep}
	if r.AppSecret != nil && r.AppConfirmedAt != nil {
		s.App = true
		if s.Secret, err = crypt.DecryptString(ctx, *r.AppSecret); err != nil {
			return State{}, err
		}
	}
	if r.RecoveryCodes != nil {
		if s.Codes, err = crypt.Decrypt[[]string](ctx, *r.RecoveryCodes); err != nil {
			return State{}, err
		}
	}

	return s, nil
}

// save writes values to the user's row, creating it if needed.
func save(ctx context.Context, user string, values db.Values) error {
	values["updated_at"] = date.Now(ctx).UTC()
	exists, err := query().WhereEq("user_key", user).Exists(ctx)
	if err != nil {
		return err
	}
	if exists {
		_, err = query().WhereEq("user_key", user).Update(ctx, values)
		return err
	}
	values["user_key"] = user
	values["created_at"] = values["updated_at"]

	return query().Insert(ctx, values)
}

// EnableApp stores a confirmed app secret, the step its first code was
// accepted in, and the hashes of new recovery codes.
func EnableApp(ctx context.Context, user, secret string, step int64, codes []string) error {
	encrypted, err := crypt.EncryptString(ctx, secret)
	if err != nil {
		return err
	}
	values := db.Values{"app_secret": encrypted, "app_confirmed_at": date.Now(ctx).UTC(), "last_used_step": step, "recovery_codes": nil}
	if len(codes) > 0 {
		if values["recovery_codes"], err = crypt.Encrypt(ctx, codes); err != nil {
			return err
		}
	}

	return save(ctx, user, values)
}

// DisableApp removes the user's app secret and recovery codes.
func DisableApp(ctx context.Context, user string) error {
	return save(ctx, user, db.Values{"app_secret": nil, "app_confirmed_at": nil, "recovery_codes": nil})
}

// SetEmail turns email codes on or off for the user.
func SetEmail(ctx context.Context, user string, on bool) error {
	return save(ctx, user, db.Values{"email_enabled": on})
}

// UseStep records that a code from step was accepted. It returns false
// when a code from that step or a later one was accepted already, as when
// two requests race with the same code.
func UseStep(ctx context.Context, user string, step int64) (bool, error) {
	n, err := query().WhereEq("user_key", user).WhereLt("last_used_step", step).Update(ctx, db.Values{"last_used_step": step, "updated_at": date.Now(ctx).UTC()})

	return n == 1, err
}

// UseRecoveryCode removes the recovery code whose hash is at index i of
// s.Codes. It returns false when the codes changed since s was loaded,
// as when two requests race with the same code.
func UseRecoveryCode(ctx context.Context, user string, s State, i int) (bool, error) {
	var before string
	r, err := query().WhereEq("user_key", user).First[row](ctx)
	if err != nil {
		return false, err
	}
	if r.RecoveryCodes != nil {
		before = *r.RecoveryCodes
	}
	current, err := crypt.Decrypt[[]string](ctx, before)
	if err != nil || len(current) != len(s.Codes) || i >= len(current) || current[i] != s.Codes[i] {
		return false, nil
	}
	left := append(append([]string{}, current[:i]...), current[i+1:]...)
	encrypted, err := crypt.Encrypt(ctx, left)
	if err != nil {
		return false, err
	}
	// The update only lands if the column still holds what was read.
	n, err := query().WhereEq("user_key", user).WhereEq("recovery_codes", before).Update(ctx, db.Values{"recovery_codes": encrypted, "updated_at": date.Now(ctx).UTC()})

	return n == 1, err
}

// ReplaceRecoveryCodes stores the hashes of new recovery codes.
func ReplaceRecoveryCodes(ctx context.Context, user string, codes []string) error {
	encrypted, err := crypt.Encrypt(ctx, codes)
	if err != nil {
		return err
	}

	return save(ctx, user, db.Values{"recovery_codes": encrypted})
}

// emailKey is the cache key of the user's email code.
func emailKey(user string) string { return "tungsten.mfa.email:" + user }

// PutEmailCode stores the hash of an email code for the user, replacing
// any earlier one, for lifetime.
func PutEmailCode(ctx context.Context, user, hash string, lifetime time.Duration) error {
	return cache.Put(ctx, emailKey(user), hash, lifetime)
}

// UseEmailCode reports whether hash is the user's current email code, and
// if it is, uses it up: a code is accepted once.
func UseEmailCode(ctx context.Context, user, hash string) (bool, error) {
	stored, ok, err := cache.Get[string](ctx, emailKey(user))
	if err != nil || !ok || stored == "" || subtle.ConstantTimeCompare([]byte(stored), []byte(hash)) != 1 {
		return false, err
	}
	// Swapping the hash out succeeds for one request only.
	return cache.CompareAndSwap(ctx, emailKey(user), stored, "", time.Minute)
}
