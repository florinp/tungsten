package mfa

import (
	"encoding/base64"
	"regexp"
	"strings"
	"testing"
)

func TestRecoveryCodesAreRandomAndMatchOnlyTheirHash(t *testing.T) {
	key := []byte("app key")
	codes := NewRecoveryCodes(8)
	format := regexp.MustCompile(`^[a-z2-9]{5}-[a-z2-9]{5}$`)
	seen := map[string]bool{}
	for _, c := range codes {
		if !format.MatchString(c) || seen[c] {
			t.Fatalf("code %q in %v", c, codes)
		}
		seen[c] = true
	}
	hashes := HashAll(key, codes)
	for _, h := range hashes {
		if strings.Contains(h, codes[0]) {
			t.Fatal("a hash holds its code")
		}
	}
	if i := Match(key, hashes, strings.ToUpper(strings.ReplaceAll(codes[3], "-", " "))); i != 3 {
		t.Errorf("the fourth code, typed in capitals with a space, matched %d", i)
	}
	if i := Match(key, hashes, "aaaaa-aaaaa"); i != -1 {
		t.Errorf("an unknown code matched %d", i)
	}
	if i := Match([]byte("another key"), hashes, codes[0]); i != -1 {
		t.Error("a code matched under another key")
	}
}

func TestEmailCodesAreSixDigits(t *testing.T) {
	if !regexp.MustCompile(`^\d{6}$`).MatchString(NewEmailCode()) {
		t.Error("an email code is not six digits")
	}
}

func TestQRCodeIsAnSVGDataURL(t *testing.T) {
	url, err := QRCode(URI("Blog", "ada@example.com", NewSecret()))
	if err != nil {
		t.Fatal(err)
	}
	encoded, ok := strings.CutPrefix(url, "data:image/svg+xml;base64,")
	if !ok {
		t.Fatalf("got %.40s", url)
	}
	svg, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || !strings.HasPrefix(string(svg), "<svg") || strings.Contains(string(svg), "<script") {
		t.Errorf("the image is %.80s (%v)", svg, err)
	}
}
