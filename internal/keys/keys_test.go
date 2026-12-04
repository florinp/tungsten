package keys_test

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"testing"

	"github.com/florinp/tungsten/internal/keys"
)

func TestDeriveIsHMACOfTheLabelUnderTheAppKey(t *testing.T) {
	mac := hmac.New(sha256.New, []byte("app-key"))
	mac.Write([]byte("tungsten.page-signature.v1"))
	if got := keys.Derive("app-key", "tungsten.page-signature.v1"); !bytes.Equal(got, mac.Sum(nil)) {
		t.Errorf("Derive = %x, want HMAC-SHA256(appKey, label)", got)
	}
}

func TestDerivedKeysDifferByLabelAndAppKey(t *testing.T) {
	a := keys.Derive("app-key", "tungsten.page-signature.v1")
	if bytes.Equal(a, keys.Derive("app-key", "tungsten.upload-token.v1")) {
		t.Error("two labels derive the same key")
	}
	if bytes.Equal(a, keys.Derive("other-key", "tungsten.page-signature.v1")) {
		t.Error("two app keys derive the same key")
	}
	if len(a) != sha256.Size {
		t.Errorf("the key has %d bytes, want %d", len(a), sha256.Size)
	}
}
