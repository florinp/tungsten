package panel

import (
	"context"
	"fmt"
	"reflect"

	"go.laravel.com/hash"
	"go.laravel.com/model"
)

// CreateUser creates a user of the panel's user type, for
// `laravel make:tungsten-user`. It sets the type's Name, Email and
// Password fields, hashing the password. denied is the Access gate's
// answer for the new user, so the command can warn when the panel would
// refuse them.
func (p *Panel[U]) CreateUser(ctx context.Context, name, email, password string) (denied, err error) {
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
	if err := model.Create(ctx, &u); err != nil {
		return nil, err
	}

	return p.allowed(ctx, &u), nil
}
