package tests

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":        "testing",
			"APP_KEY":        "base64:dHVuZ3N0ZW4tdGVzdC1rZXktMzItYnl0ZXMtbG9uZyE=",
			"BCRYPT_ROUNDS":  "4",
			"CACHE_STORE":    "memory",
			"DATABASE_URL":   "sqlite::memory:",
			"SESSION_DRIVER": "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}
