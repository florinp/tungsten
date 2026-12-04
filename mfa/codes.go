package mfa

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
)

// recoveryAlphabet has no 0, 1, l or o, so codes read back unambiguously.
const recoveryAlphabet = "abcdefghijkmnpqrstuvwxyz23456789"

// NewRecoveryCodes returns n recovery codes such as "k7mnp-x3qrt": ten
// random characters, 50 bits each.
func NewRecoveryCodes(n int) []string {
	codes := make([]string, n)
	for i := range codes {
		b := make([]byte, 10)
		for j := range b {
			b[j] = recoveryAlphabet[randInt(len(recoveryAlphabet))]
		}
		codes[i] = string(b[:5]) + "-" + string(b[5:])
	}

	return codes
}

// NewEmailCode returns a random six-digit code.
func NewEmailCode() string {
	return fmt.Sprintf("%06d", randInt(1_000_000))
}

func randInt(n int) int {
	v, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		panic(err)
	}

	return int(v.Int64())
}

// normalize drops case, spaces and dashes, which users type either way.
func normalize(code string) string {
	return strings.ToLower(strings.NewReplacer(" ", "", "-", "").Replace(code))
}

// Hash returns the HMAC-SHA256 of code under key, in hex. Recovery codes
// and email codes are stored only hashed: they carry enough randomness, or
// live briefly enough, that a keyed hash is enough, and checking eight of
// them stays fast where bcrypt would take seconds.
func Hash(key []byte, code string) string {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(normalize(code)))

	return hex.EncodeToString(mac.Sum(nil))
}

// HashAll hashes each of codes.
func HashAll(key []byte, codes []string) []string {
	out := make([]string, len(codes))
	for i, c := range codes {
		out[i] = Hash(key, c)
	}

	return out
}

// Match returns the index of the hash in hashes that code has, or -1. It
// compares every hash, in constant time each.
func Match(key []byte, hashes []string, code string) int {
	want := []byte(Hash(key, code))
	found := -1
	for i, h := range hashes {
		if hmac.Equal([]byte(h), want) && found < 0 {
			found = i
		}
	}

	return found
}
