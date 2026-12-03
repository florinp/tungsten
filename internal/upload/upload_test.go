package upload

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
)

// appContext returns a context that carries the application, as date.Now
// needs.
func appContext(t *testing.T) context.Context {
	return laraveltest.New(t, laravel.Options{}).Context()
}

func token(s *Stage, c Claims) string { return s.sign(c) }

func claimsFor(s *Stage) Claims {
	return Claims{Field: s.field("cover"), User: s.user, Path: Dir + "/ab/file.png", Name: "file.png", Expires: time.Now().Add(time.Hour).Unix()}
}

func TestATokenVerifiesForItsFieldAndUserOnly(t *testing.T) {
	ctx := appContext(t)
	s := New("key", "admin", "", "1")
	tok := token(s, claimsFor(s))

	if c, err := s.Verify(ctx, "cover", tok); err != nil || c.Name != "file.png" {
		t.Fatalf("Verify = %+v, %v", c, err)
	}
	cases := map[string]struct {
		s     *Stage
		field string
		token string
	}{
		"another field":  {s, "avatar", tok},
		"another user":   {New("key", "admin", "", "2"), "cover", tok},
		"another panel":  {New("key", "staff", "", "1"), "cover", tok},
		"another key":    {New("other", "admin", "", "1"), "cover", tok},
		"a tampered MAC": {s, "cover", tok[:len(tok)-2] + "AA"},
		"no MAC":         {s, "cover", strings.Split(tok, ".")[0]},
	}
	for name, c := range cases {
		if _, err := c.s.Verify(ctx, c.field, c.token); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: Verify = %v, want ErrInvalid", name, err)
		}
	}
}

func TestAnExpiredOrMisplacedTokenIsInvalid(t *testing.T) {
	ctx := appContext(t)
	s := New("key", "admin", "", "1")

	expired := claimsFor(s)
	expired.Expires = time.Now().Add(-time.Second).Unix()
	if _, err := s.Verify(ctx, "cover", token(s, expired)); !errors.Is(err, ErrInvalid) {
		t.Errorf("an expired token: %v", err)
	}
	outside := claimsFor(s)
	outside.Path = "covers/real.png"
	if _, err := s.Verify(ctx, "cover", token(s, outside)); !errors.Is(err, ErrInvalid) {
		t.Errorf("a token for a file outside the staging directory: %v", err)
	}
}

func TestEachUserHasTheirOwnDirectory(t *testing.T) {
	a, b := New("key", "admin", "", "1"), New("key", "admin", "", "2")
	if a.userDir() == b.userDir() || len(a.userDir()) != 16 {
		t.Errorf("the directories are %q and %q", a.userDir(), b.userDir())
	}
}
