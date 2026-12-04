package mfa

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"errors"
	"fmt"
	"hash"
	"net/url"
	"strings"
	"time"
)

// TOTP is RFC 6238 with the parameters every authenticator app supports:
// HMAC-SHA1, six digits and a 30-second step. S19/U13: pquerna/otp had no
// release after v1.5.0 (2024-12-31) and no code change in 2025 or 2026, so
// the framework computes codes itself.
const (
	// Period is the length of one time step.
	Period = 30 * time.Second
	// Digits is the length of a code.
	Digits = 6
)

// Algorithm is the HMAC hash of a code.
type Algorithm int

const (
	SHA1 Algorithm = iota
	SHA256
	SHA512
)

func (a Algorithm) hash() func() hash.Hash {
	switch a {
	case SHA256:
		return sha256.New
	case SHA512:
		return sha512.New
	}

	return sha1.New
}

var encoding = base32.StdEncoding.WithPadding(base32.NoPadding)

// NewSecret returns a random 160-bit secret in base32, the size RFC 4226
// recommends for HMAC-SHA1.
func NewSecret() string {
	b := make([]byte, 20)
	_, _ = rand.Read(b)

	return encoding.EncodeToString(b)
}

// decodeSecret reads a base32 secret, ignoring case, spaces and padding.
func decodeSecret(secret string) ([]byte, error) {
	s := strings.ToUpper(strings.NewReplacer(" ", "", "-", "", "=", "").Replace(secret))
	key, err := encoding.DecodeString(s)
	if err != nil || len(key) == 0 {
		return nil, errors.New("mfa: the secret is not base32")
	}

	return key, nil
}

// HOTP returns RFC 4226's one-time password for key at counter.
func HOTP(key []byte, counter uint64, digits int, alg Algorithm) string {
	mac := hmac.New(alg.hash(), key)
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], counter)
	mac.Write(msg[:])
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	value := binary.BigEndian.Uint32(sum[offset:offset+4]) & 0x7fffffff
	mod := uint32(1)
	for range digits {
		mod *= 10
	}

	return fmt.Sprintf("%0*d", digits, value%mod)
}

// Step returns the time step t falls in.
func Step(t time.Time) int64 {
	return t.Unix() / int64(Period/time.Second)
}

// Code returns the code of secret at time t.
func Code(secret string, t time.Time) (string, error) {
	key, err := decodeSecret(secret)
	if err != nil {
		return "", err
	}

	return HOTP(key, uint64(Step(t)), Digits, SHA1), nil
}

// Verify checks code against secret at time t, accepting window steps
// before and after t's step for clock drift. Steps up to and including
// after are refused, so a code that was accepted once is not accepted
// again (replay protection); pass the last accepted step, or 0. It returns
// the step the code matched.
func Verify(secret, code string, t time.Time, window int, after int64) (int64, bool) {
	key, err := decodeSecret(secret)
	if err != nil {
		return 0, false
	}
	code = strings.ReplaceAll(code, " ", "")
	if len(code) != Digits {
		return 0, false
	}
	now := Step(t)
	var matched int64
	found := 0
	for step := now - int64(window); step <= now+int64(window); step++ {
		if step <= after || step < 0 {
			continue
		}
		// Every candidate is compared, so the time taken doesn't say
		// which step matched.
		if subtle.ConstantTimeCompare([]byte(HOTP(key, uint64(step), Digits, SHA1)), []byte(code)) == 1 && found == 0 {
			matched, found = step, 1
		}
	}

	return matched, found == 1
}

// URI returns the otpauth:// link an authenticator app reads from the QR
// code: issuer is the app's name and account the user's email address.
func URI(issuer, account, secret string) string {
	label := url.PathEscape(account)
	if issuer != "" {
		label = url.PathEscape(issuer) + ":" + label
	}
	q := url.Values{}
	q.Set("secret", secret)
	if issuer != "" {
		q.Set("issuer", issuer)
	}
	q.Set("algorithm", "SHA1")
	q.Set("digits", fmt.Sprint(Digits))
	q.Set("period", fmt.Sprint(int(Period/time.Second)))

	return "otpauth://totp/" + label + "?" + q.Encode()
}

// Grouped returns secret in groups of four characters, for typing in by
// hand.
func Grouped(secret string) string {
	var b strings.Builder
	for i, r := range secret {
		if i > 0 && i%4 == 0 {
			b.WriteByte(' ')
		}
		b.WriteRune(r)
	}

	return b.String()
}
