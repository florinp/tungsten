// Package keys derives purpose-bound keys from the application key, so a MAC
// made for one purpose can never be accepted for another.
package keys

import (
	"crypto/hmac"
	"crypto/sha256"
)

// Derive returns HMAC-SHA256(appKey, label). label names the purpose and a
// version, such as "tungsten.page-signature.v1"; changing it invalidates
// everything made with the old key.
func Derive(appKey, label string) []byte {
	mac := hmac.New(sha256.New, []byte(appKey))
	mac.Write([]byte(label))

	return mac.Sum(nil)
}
