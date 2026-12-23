package tests

import (
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

var today = time.Date(2026, time.December, 3, 12, 0, 0, 0, time.UTC)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":              "testing",
			"APP_DEBUG":            "true",
			"APP_URL":              "http://example.com",
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			"FEATURE_STORE":        "memory",
			"INERTIA_SSR":          "false",
			"MAIL_MAILER":          "log",
			"OTEL_SDK_DISABLED":    "true",
			"QUEUE_CONNECTION":     "sync",
			"SEARCH_ENGINE":        "database",
			"SESSION_DRIVER":       "memory",
			"WORKFLOW_STORE":       "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...).TravelTo(today)
}
