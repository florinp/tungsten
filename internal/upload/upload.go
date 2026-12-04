// Package upload stages files that a form's file upload field sends before
// the form is saved (ADR-015).
//
// The browser uploads each file as soon as it is picked. The file is
// stored under Dir on the staging disk, and the browser gets a token: an
// HMAC over the file's path, the field, the user and an expiry. The form's
// state holds the token. On save the token is verified, and the file is
// moved to the field's disk. Files that are never saved are pruned after
// Lifetime.
package upload

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"io"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

// Dir is the directory staged files are stored under, on the staging disk.
const Dir = "tungsten-tmp"

// Lifetime is how long a staged file and its token last.
const Lifetime = 24 * time.Hour

// ErrInvalid is returned for a token that is forged, expired, or made for
// another field or user.
var ErrInvalid = errors.New("upload: the token is invalid or has expired")

// Claims is what a token binds.
type Claims struct {
	// Field is the panel and the field's name, such as "admin|cover".
	Field string `json:"f"`
	User  string `json:"u"`
	// Path is the file's path on the staging disk.
	Path string `json:"p"`
	// Name is the name the browser sent, for display only.
	Name    string `json:"n"`
	Size    int64  `json:"s"`
	Mime    string `json:"m"`
	Expires int64  `json:"e"`
}

// Stage stages the uploads of one signed-in user of one panel.
type Stage struct {
	key   []byte
	panel string
	disk  string
	user  string
}

// New returns the stage of the user with key user on panel, keyed by the
// app key. disk names the staging disk; "" is the app's default disk.
func New(appKey, panel, disk, user string) *Stage {
	derived := hmac.New(sha256.New, []byte(appKey))
	derived.Write([]byte("tungsten.upload-token.v1"))

	return &Stage{key: derived.Sum(nil), panel: panel, disk: disk, user: user}
}

type stageKey struct{}

// With returns ctx carrying s.
func With(ctx context.Context, s *Stage) context.Context {
	return context.WithValue(ctx, stageKey{}, s)
}

// From returns the stage ctx carries.
func From(ctx context.Context) (*Stage, bool) {
	s, ok := ctx.Value(stageKey{}).(*Stage)

	return s, ok && s != nil
}

// Disk returns the staging disk.
func (s *Stage) Disk(ctx context.Context) *storage.Disk {
	return DiskNamed(ctx, s.disk)
}

// DiskNamed returns the disk named name, or the app's default disk for "".
func DiskNamed(ctx context.Context, name string) *storage.Disk {
	if name == "" {
		return storage.From(ctx)
	}

	return storage.From(ctx).Disk(name)
}

// URL returns the public URL of a saved file on disk, or a temporary one
// for a private disk, or "".
func URL(ctx context.Context, disk *storage.Disk, p string) string {
	if url, err := disk.URL(ctx, p); err == nil {
		return url
	}
	if url, err := disk.TemporaryURL(ctx, p, time.Hour); err == nil {
		return url
	}

	return ""
}

// Store stages f for the field named field, and returns the token
// and what it binds.
func (s *Stage) Store(ctx context.Context, field string, f *web.Upload) (string, Claims, error) {
	path, err := f.Store(ctx, s.Disk(ctx), Dir+"/"+s.userDir())
	if err != nil {
		return "", Claims{}, err
	}
	c := Claims{
		Field:   s.field(field),
		User:    s.user,
		Path:    path,
		Name:    f.Name,
		Size:    f.Size,
		Mime:    f.ContentType(),
		Expires: date.Now(ctx).Add(Lifetime).Unix(),
	}

	return s.sign(c), c, nil
}

// Verify returns the claims of token, made by Store for field and this
// user, unexpired.
func (s *Stage) Verify(ctx context.Context, field, token string) (Claims, error) {
	c, err := s.claims(ctx, token)
	if err != nil {
		return Claims{}, err
	}
	if c.Field != s.field(field) {
		return Claims{}, ErrInvalid
	}

	return c, nil
}

// Available reports whether the staged file of c is still on the staging
// disk. A save moves it away, so a token can't be saved twice in a row.
func (s *Stage) Available(ctx context.Context, c Claims) bool {
	ok, err := s.Disk(ctx).Exists(ctx, c.Path)

	return err == nil && ok
}

// Claim marks the staged file of c as taken by a save, and returns
// ErrInvalid when another save took it first. The mark is atomic in the
// app's cache and lasts as long as a token, so two saves running at once
// can't both move the file to their records.
func (s *Stage) Claim(ctx context.Context, c Claims) error {
	sum := sha256.Sum256([]byte(c.Path))
	added, err := cache.Add(ctx, "tungsten:upload-claimed:"+hex.EncodeToString(sum[:16]), true, Lifetime)
	if err != nil {
		return err
	}
	if !added {
		return ErrInvalid
	}

	return nil
}

// Discard deletes the staged file of token, which this user made for any
// field.
func (s *Stage) Discard(ctx context.Context, token string) error {
	c, err := s.claims(ctx, token)
	if err != nil {
		return err
	}

	return s.Disk(ctx).Delete(ctx, c.Path)
}

// PreviewURL returns a short-lived URL of a staged file, or "" when the
// staging disk serves none.
func (s *Stage) PreviewURL(ctx context.Context, c Claims) string {
	url, err := s.Disk(ctx).TemporaryURL(ctx, c.Path, time.Hour)
	if err != nil {
		return ""
	}

	return url
}

func (s *Stage) claims(ctx context.Context, token string) (Claims, error) {
	body, mac, ok := strings.Cut(token, ".")
	if !ok {
		return Claims{}, ErrInvalid
	}
	got, err := base64.RawURLEncoding.DecodeString(mac)
	if err != nil || !hmac.Equal(got, s.mac(body)) {
		return Claims{}, ErrInvalid
	}
	raw, err := base64.RawURLEncoding.DecodeString(body)
	if err != nil {
		return Claims{}, ErrInvalid
	}
	var c Claims
	if err := json.Unmarshal(raw, &c); err != nil {
		return Claims{}, ErrInvalid
	}
	if c.User != s.user || !strings.HasPrefix(c.Path, Dir+"/") || date.Now(ctx).Unix() >= c.Expires {
		return Claims{}, ErrInvalid
	}

	return c, nil
}

func (s *Stage) sign(c Claims) string {
	raw, _ := json.Marshal(c)
	body := base64.RawURLEncoding.EncodeToString(raw)

	return body + "." + base64.RawURLEncoding.EncodeToString(s.mac(body))
}

func (s *Stage) mac(body string) []byte {
	m := hmac.New(sha256.New, s.key)
	io.WriteString(m, body)

	return m.Sum(nil)
}

func (s *Stage) field(id string) string { return s.panel + "|" + id }

// userDir keeps each user's files apart without putting the user's key,
// which may be an email address, in a path.
func (s *Stage) userDir() string {
	sum := sha256.Sum256([]byte(s.panel + "|" + s.user))

	return hex.EncodeToString(sum[:8])
}

// Prune deletes the files under Dir on disk that are older than Lifetime,
// and returns how many it deleted.
func Prune(ctx context.Context, disk *storage.Disk) (int, error) {
	cutoff := date.Now(ctx).Add(-Lifetime)
	deleted := 0
	var errs []error
	for path, err := range disk.AllFiles(ctx, Dir) {
		if err != nil {
			errs = append(errs, err)
			continue
		}
		modified, err := disk.LastModified(ctx, path)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if modified.After(cutoff) {
			continue
		}
		if err := disk.Delete(ctx, path); err != nil {
			errs = append(errs, err)
			continue
		}
		deleted++
	}

	return deleted, errors.Join(errs...)
}

// File adapts an upload to validation.File, so the field's file rules can
// check it.
func File(f *web.Upload) validation.File { return file{f} }

type file struct{ u *web.Upload }

func (f file) Name() string                 { return f.u.Name }
func (f file) Size() int64                  { return f.u.Size }
func (f file) ContentType() string          { return f.u.ContentType() }
func (f file) Extension() string            { return f.u.Extension() }
func (f file) Open() (io.ReadCloser, error) { return f.u.Open() }
