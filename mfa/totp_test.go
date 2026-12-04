package mfa

import (
	"strings"
	"testing"
	"time"
)

// The test vectors of RFC 6238, Appendix B: eight-digit codes for the
// ASCII seeds of each hash's length.
func TestCodesMatchTheRFC6238TestVectors(t *testing.T) {
	seeds := map[Algorithm][]byte{
		SHA1:   []byte("12345678901234567890"),
		SHA256: []byte("12345678901234567890123456789012"),
		SHA512: []byte("1234567890123456789012345678901234567890123456789012345678901234"),
	}
	vectors := []struct {
		unix int64
		want map[Algorithm]string
	}{
		{59, map[Algorithm]string{SHA1: "94287082", SHA256: "46119246", SHA512: "90693936"}},
		{1111111109, map[Algorithm]string{SHA1: "07081804", SHA256: "68084774", SHA512: "25091201"}},
		{1111111111, map[Algorithm]string{SHA1: "14050471", SHA256: "67062674", SHA512: "99943326"}},
		{1234567890, map[Algorithm]string{SHA1: "89005924", SHA256: "91819424", SHA512: "93441116"}},
		{2000000000, map[Algorithm]string{SHA1: "69279037", SHA256: "90698825", SHA512: "38618901"}},
		{20000000000, map[Algorithm]string{SHA1: "65353130", SHA256: "77737706", SHA512: "47863826"}},
	}
	for _, v := range vectors {
		step := Step(time.Unix(v.unix, 0))
		for alg, want := range v.want {
			if got := HOTP(seeds[alg], uint64(step), 8, alg); got != want {
				t.Errorf("at %d with %d: got %s, want %s", v.unix, alg, got, want)
			}
		}
	}
}

func TestCodeUsesSixDigitsOfTheSHA1Vector(t *testing.T) {
	secret := encoding.EncodeToString([]byte("12345678901234567890"))
	got, err := Code(secret, time.Unix(59, 0))
	if err != nil {
		t.Fatal(err)
	}
	if got != "287082" {
		t.Errorf("got %s, want the vector's last six digits, 287082", got)
	}
}

func TestVerifyAcceptsOneStepOfDriftAndRefusesReplays(t *testing.T) {
	secret := NewSecret()
	now := time.Unix(1_800_000_000, 0)
	codeAt := func(d time.Duration) string {
		c, err := Code(secret, now.Add(d))
		if err != nil {
			t.Fatal(err)
		}
		return c
	}

	step, ok := Verify(secret, codeAt(0), now, 1, 0)
	if !ok || step != Step(now) {
		t.Fatalf("the current code: ok %v, step %d", ok, step)
	}
	if _, ok := Verify(secret, codeAt(-Period), now, 1, 0); !ok {
		t.Error("the previous step's code was refused")
	}
	if _, ok := Verify(secret, codeAt(Period), now, 1, 0); !ok {
		t.Error("the next step's code was refused")
	}
	if _, ok := Verify(secret, codeAt(-2*Period), now, 1, 0); ok {
		t.Error("a code two steps old was accepted")
	}
	if _, ok := Verify(secret, codeAt(0), now, 1, Step(now)); ok {
		t.Error("a code was accepted again in its step")
	}
	if _, ok := Verify(secret, codeAt(-Period), now, 1, Step(now)); ok {
		t.Error("an older code was accepted after a newer one")
	}
	if _, ok := Verify(secret, "12345", now, 1, 0); ok {
		t.Error("a short code was accepted")
	}
	if _, ok := Verify("not base32!", codeAt(0), now, 1, 0); ok {
		t.Error("a bad secret verified")
	}
}

func TestSecretsAreRandomAndReadBackWithSpaces(t *testing.T) {
	a, b := NewSecret(), NewSecret()
	if a == b || len(a) != 32 {
		t.Fatalf("secrets %q and %q", a, b)
	}
	c1, _ := Code(a, time.Unix(1_800_000_000, 0))
	c2, err := Code(strings.ToLower(Grouped(a)), time.Unix(1_800_000_000, 0))
	if err != nil || c1 != c2 {
		t.Errorf("the grouped, lower-case secret gives %q (%v), want %q", c2, err, c1)
	}
}

func TestURIIsAnOtpauthLink(t *testing.T) {
	got := URI("Blog Admin", "ada@example.com", "JBSWY3DPEHPK3PXP")
	want := "otpauth://totp/Blog%20Admin:ada@example.com?algorithm=SHA1&digits=6&issuer=Blog+Admin&period=30&secret=JBSWY3DPEHPK3PXP"
	if got != want {
		t.Errorf("got %s\nwant %s", got, want)
	}
}
