package panel

import (
	"context"
	"database/sql"
	"fmt"
	"reflect"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
)

// CreateUser creates a user of the panel's user type, for
// `laravel make:tungsten-user`. It sets the type's Name, Email and
// Password fields, hashing the password, and marks the email address
// verified when the type records that. denied is the Access gate's answer
// for the new user, so the command can warn when the panel would refuse
// them.
func (p *Panel[U]) CreateUser(ctx context.Context, name, email, password string) (denied, err error) {
	u, err := p.newUser(ctx, name, email, password, true)
	if err != nil {
		return nil, err
	}

	return p.allowed(ctx, u), nil
}

// newUser creates a user with name, email and password, which it hashes.
// verified marks the email address verified, when U records that.
func (p *Panel[U]) newUser(ctx context.Context, name, email, password string, verified bool) (*U, error) {
	var u U
	v := reflect.ValueOf(&u).Elem()
	if v.Kind() != reflect.Struct {
		return nil, fmt.Errorf("panel %s: the user type %T is not a struct", p.id, u)
	}
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return nil, err
	}
	for field, value := range map[string]string{"Name": name, "Email": email, "Password": hashed} {
		f := v.FieldByName(field)
		if !f.IsValid() || f.Kind() != reflect.String || !f.CanSet() {
			return nil, fmt.Errorf("panel %s: the user type %T has no string field %s; create the user in a seeder instead", p.id, u, field)
		}
		f.SetString(value)
	}
	if verified {
		markVerified(v, date.Now(ctx).UTC())
	}
	if err := model.Create(ctx, &u); err != nil {
		return nil, err
	}

	return &u, nil
}

// checkNewUser reports whether U has the fields newUser sets.
func checkNewUser[U any]() error {
	t := reflect.TypeFor[U]()
	if t.Kind() != reflect.Struct {
		return fmt.Errorf("the user type %s is not a struct", t)
	}
	for _, name := range []string{"Name", "Email", "Password"} {
		if f, ok := t.FieldByName(name); !ok || f.Type.Kind() != reflect.String {
			return fmt.Errorf("the user type %s has no string field %s", t, name)
		}
	}

	return nil
}

// markVerified sets the EmailVerified or EmailVerifiedAt field of the user
// struct v, if it has one.
func markVerified(v reflect.Value, now time.Time) {
	if f := v.FieldByName("EmailVerified"); f.IsValid() && f.Kind() == reflect.Bool {
		f.SetBool(true)
		return
	}
	f := v.FieldByName("EmailVerifiedAt")
	if !f.IsValid() || !f.CanSet() {
		return
	}
	switch f.Interface().(type) {
	case *time.Time:
		f.Set(reflect.ValueOf(&now))
	case time.Time:
		f.Set(reflect.ValueOf(now))
	case sql.NullTime:
		f.Set(reflect.ValueOf(sql.NullTime{Time: now, Valid: true}))
	}
}

// verifiedColumn returns the column of U's EmailVerified or
// EmailVerifiedAt field, which auth.RequireVerifiedEmail reads, and the
// value that marks the address unverified. ok is false when U has neither
// field, or EmailVerifiedAt is not a time.
func verifiedColumn[U any]() (column string, unverified any, ok bool) {
	t := reflect.TypeFor[U]()
	var at string
	for _, f := range db.Fields(t) {
		sf := t.FieldByIndex(f.Index)
		switch {
		case sf.Name == "EmailVerified" && sf.Type.Kind() == reflect.Bool:
			return f.Column, false, true
		case sf.Name == "EmailVerifiedAt":
			switch reflect.Zero(sf.Type).Interface().(type) {
			case *time.Time, time.Time, sql.NullTime:
				at = f.Column
			}
		}
	}

	return at, nil, at != ""
}
