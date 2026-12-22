package feature_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/vite"
	"go.laravel.com/webtest"

	"app/tests"
)

func asInertia(client *laraveltest.Client) *laraveltest.Client {
	version, _ := vite.From(client.Context()).ManifestHash()
	return client.WithHeader("X-Inertia", "true").WithHeader("X-Inertia-Version", version)
}

func submit(t *testing.T, client *laraveltest.Client, method, path string, body any) *webtest.Response {
	t.Helper()
	payload, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	switch method {
	case http.MethodPost:
		return client.PostBody(path, "application/json", payload)
	case http.MethodPut:
		return client.PutBody(path, "application/json", payload)
	case http.MethodPatch:
		return client.PatchBody(path, "application/json", payload)
	}
	request := httptest.NewRequest(method, path, bytes.NewReader(payload))
	request.Header.Set("Content-Type", "application/json")
	return client.Do(request)
}

func assertErrorPage(res *webtest.Response, status int) *webtest.Response {
	return res.AssertStatus(status).AssertInertia("Error").AssertProp("error.status", status)
}

func assertFlashedError(res *webtest.Response, code string) *webtest.Response {
	return res.AssertFlash("error.code", code)
}

func TestPageHistoryIsEncryptedOnlyWhereBrowsersCanEncrypt(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"TRUSTED_PROXIES": "10.244.0.0/24"}))
	proxied := client.WithHeader("X-Forwarded-Proto", "https")
	for _, scenario := range []struct {
		name      string
		client    *laraveltest.Client
		url       string
		encrypted bool
	}{
		{"HTTPS", client, "https://books.example/login", true},
		{"HTTPS at a trusted proxy", proxied.WithIP("10.244.0.12"), "http://books.example/login", true},
		{"HTTPS claimed by an untrusted client", proxied.WithIP("192.0.2.3"), "http://books.example/login", false},
		{"HTTP on a local network name", client, "http://umbrel.local:8424/login", false},
		{"HTTP on a local network address", client, "http://192.168.1.20:8424/login", false},
		{"HTTP on localhost", client, "http://localhost:8000/login", true},
		{"HTTP on a localhost subdomain", client, "http://books.localhost:8000/login", true},
		{"HTTP on a name that starts with localhost", client, "http://localhost.example/login", false},
		{"HTTP on IPv4 loopback", client, "http://127.0.0.1:8000/login", true},
		{"HTTP on IPv6 loopback", client, "http://[::1]:8000/login", true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			res := asInertia(scenario.client).Get(scenario.url).AssertOK()
			var page struct {
				EncryptHistory bool `json:"encryptHistory"`
			}
			if err := json.Unmarshal([]byte(res.Body), &page); err != nil {
				t.Fatal(err)
			}
			if page.EncryptHistory != scenario.encrypted {
				t.Errorf("encryptHistory = %t, want %t", page.EncryptHistory, scenario.encrypted)
			}
		})
	}
}
