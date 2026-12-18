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
