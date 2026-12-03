// Package sign makes and checks the page signature that binds the panel's
// internal endpoints to the page the browser was given (ADR-001, ADR-007).
package sign

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
)

// Page is what a signature binds: the panel, the route the page was rendered
// for, the record on that page (empty on list and create pages), the schema
// operation and the signed-in user's ID.
type Page struct {
	Panel     string
	Route     string
	RecordKey string
	Operation string
	User      string
}

// Signer signs pages with a key derived from the application key.
type Signer struct {
	key []byte
}

// New returns a Signer keyed by appKey, the application's APP_KEY. The key is
// derived with a fixed label so a page signature can never be confused with
// another HMAC made from the same application key.
func New(appKey string) Signer {
	derived := hmac.New(sha256.New, []byte(appKey))
	derived.Write([]byte("tungsten.page-signature.v1"))

	return Signer{key: derived.Sum(nil)}
}

// Sign returns the URL-safe base64 signature of p.
func (s Signer) Sign(p Page) string {
	return base64.RawURLEncoding.EncodeToString(s.mac(p))
}

// Verify reports whether signature was made by Sign for exactly p.
func (s Signer) Verify(p Page, signature string) bool {
	got, err := base64.RawURLEncoding.DecodeString(signature)
	if err != nil {
		return false
	}

	return hmac.Equal(got, s.mac(p))
}

// mac length-prefixes every part so text cannot move from one part to the
// next without changing the signature...
func (s Signer) mac(p Page) []byte {
	m := hmac.New(sha256.New, s.key)
	for _, part := range []string{p.Panel, p.Route, p.RecordKey, p.Operation, p.User} {
		var size [8]byte
		binary.BigEndian.PutUint64(size[:], uint64(len(part)))
		m.Write(size[:])
		m.Write([]byte(part))
	}

	return m.Sum(nil)
}
