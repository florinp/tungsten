package sign_test

import (
	"testing"

	"github.com/florinp/tungsten/internal/sign"
)

func TestASignedPageVerifies(t *testing.T) {
	s := sign.New("base64:c2VjcmV0LWtleS1mb3ItdGVzdHM=")
	page := sign.Page{Panel: "admin", Route: "admin.posts.edit", RecordKey: "42", Operation: "edit", User: "7"}

	if !s.Verify(page, s.Sign(page)) {
		t.Fatal("a signature does not verify for the page it was made for")
	}
}

func TestChangingAnyPartOfThePageBreaksTheSignature(t *testing.T) {
	s := sign.New("base64:c2VjcmV0LWtleS1mb3ItdGVzdHM=")
	page := sign.Page{Panel: "admin", Route: "admin.posts.edit", RecordKey: "42", Operation: "edit", User: "7"}
	signature := s.Sign(page)

	tampered := map[string]sign.Page{
		"panel":     {Panel: "app", Route: page.Route, RecordKey: page.RecordKey, Operation: page.Operation, User: page.User},
		"route":     {Panel: page.Panel, Route: "admin.users.edit", RecordKey: page.RecordKey, Operation: page.Operation, User: page.User},
		"record":    {Panel: page.Panel, Route: page.Route, RecordKey: "43", Operation: page.Operation, User: page.User},
		"operation": {Panel: page.Panel, Route: page.Route, RecordKey: page.RecordKey, Operation: "create", User: page.User},
		"user":      {Panel: page.Panel, Route: page.Route, RecordKey: page.RecordKey, Operation: page.Operation, User: "8"},
	}
	for part, p := range tampered {
		if s.Verify(p, signature) {
			t.Errorf("the signature still verifies after changing the %s", part)
		}
	}
}

func TestPartsCannotBeShiftedAcrossBoundaries(t *testing.T) {
	s := sign.New("base64:c2VjcmV0LWtleS1mb3ItdGVzdHM=")
	a := sign.Page{Panel: "admin", Route: "admin.posts.index"}
	b := sign.Page{Panel: "admin|admin.posts.index", Route: ""}

	if s.Verify(b, s.Sign(a)) {
		t.Fatal("moving text from one part to another kept the signature valid")
	}
}

func TestASignatureFromAnotherKeyDoesNotVerify(t *testing.T) {
	page := sign.Page{Panel: "admin", Route: "admin.posts.index"}
	signature := sign.New("base64:a2V5LW9uZQ==").Sign(page)

	if sign.New("base64:a2V5LXR3bw==").Verify(page, signature) {
		t.Fatal("a signature made with another app key verified")
	}
}

func TestGarbageSignaturesDoNotVerify(t *testing.T) {
	s := sign.New("base64:c2VjcmV0LWtleS1mb3ItdGVzdHM=")
	page := sign.Page{Panel: "admin", Route: "admin.posts.index"}

	for _, signature := range []string{"", "not-base64!", "AAAA"} {
		if s.Verify(page, signature) {
			t.Errorf("signature %q verified", signature)
		}
	}
}
