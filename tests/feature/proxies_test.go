package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestRedirectsUseTheSchemeReportedByTrustedProxies(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_URL":         "https://billing.example",
		"TRUSTED_PROXIES": "10.244.0.0/24",
	})).WithoutRedirects()
	forwarded := client.WithHeader("X-Forwarded-Proto", "https")
	forwarded.WithIP("10.244.0.12").Get("http://billing.example/invoices").AssertHeader("Location", "https://billing.example/login")
	forwarded.WithIP("192.0.2.3").WithHeader("X-Forwarded-Host", "other.example").Get("http://billing.example/invoices").AssertHeader("Location", "http://billing.example/login")
	client.WithIP("10.244.0.12").WithHeader("X-Forwarded-Proto", "http").Get("http://billing.example/invoices").AssertHeader("Location", "http://billing.example/login")
}

func TestInertiaReloadUsesThePublicURLFromTheCallingProxy(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"TRUSTED_PROXIES": "*"}))
	client.WithIP("192.0.2.10").
		WithHeader("X-Forwarded-Host", "billing.example").
		WithHeader("X-Forwarded-Proto", "https").
		WithHeader("X-Inertia", "true").
		WithHeader("X-Inertia-Version", "previous").
		Get("http://internal:8000/login?lang=cs").
		AssertStatus(409).AssertHeader("X-Inertia-Location", "https://billing.example/login?lang=cs")
}

func TestTrustedHostsExtendTheApplicationHost(t *testing.T) {
	for name, tc := range map[string]struct {
		trusted string
		status  map[string]int
	}{
		"only the application host by default": {"", map[string]int{"billing.example": 200, "eu.billing.example": 200, "192.168.1.50": 400}},
		"listed hosts":                         {"192.168.1.50,*.internal.example", map[string]int{"billing.example": 200, "eu.billing.example": 200, "192.168.1.50": 200, "books.internal.example": 200, "192.168.1.51": 400}},
		"every host":                           {"*", map[string]int{"billing.example": 200, "192.168.1.51": 200}},
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t, laraveltest.Env(map[string]string{
				"APP_ENV":       "production",
				"APP_DEBUG":     "false",
				"APP_URL":       "https://billing.example",
				"MCP_ENABLED":   "false",
				"TRUSTED_HOSTS": tc.trusted,
			}))
			for host, status := range tc.status {
				client.Get("https://" + host + ":8424/login").AssertStatus(status)
			}
		})
	}
}
