package feature_test

import (
	"encoding/json"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/handlers/home"
	"app/tests"
)

var guestRoutes = []string{
	"robots.show", "llms.show", "sitemap.index", "oauth.metadata", "oauth.resource",
	"register", "register.store", "login", "login.store", "two-factor.login", "two-factor.login.store",
	"password.request", "password.email", "password.reset", "password.update",
	"public-invoices.show", "public-invoice-pdfs.show", "public-invoice-html.show", "public-invoice-spayds.show", "public-invoice-exports.show", "public-invoice-files.show",
	"public-estimates.show", "public-estimate-pdfs.show", "public-estimate-html.show", "public-estimate-files.show",
	"public-feeds.show", "invitations.show", "public-ownership-transfers.show", "ownership-confirmations.store",
}

var routeParameter = regexp.MustCompile(`\{[^}]+\}`)

type listedRoute struct {
	Methods []string `json:"methods"`
	URI     string   `json:"uri"`
	Name    string   `json:"name"`
	Handler string   `json:"handler"`
}

func appRoutes(t *testing.T, client *laraveltest.Client) []listedRoute {
	t.Helper()
	listed := client.Command("route:list --json")
	if listed.Err != nil {
		t.Fatal(listed.Err)
	}
	var routes []listedRoute
	if err := json.Unmarshal([]byte(listed.Stdout), &routes); err != nil {
		t.Fatal(err)
	}
	return routes
}

func TestEveryAppRouteButTheGuestOnesSendsGuestsToTheLoginPage(t *testing.T) {
	client := tests.New(t)
	inertia := asInertia(client.WithoutRedirects())

	publicRoutes := slices.Clone(guestRoutes)
	for _, page := range home.Pages() {
		publicRoutes = append(publicRoutes, page.Name)
	}
	checked := false
	for _, route := range appRoutes(t, client) {
		if route.URI == "/{fallback...}" {
			continue
		}
		if !strings.HasPrefix(route.Handler, "app/") || slices.Contains(publicRoutes, route.Name) || strings.HasPrefix(route.Name, "api.") {
			continue
		}
		path := routeParameter.ReplaceAllString(route.URI, "1")
		for _, method := range route.Methods {
			if method == http.MethodHead {
				continue
			}
			t.Run(method+" "+route.URI, func(t *testing.T) {
				guestVisit(inertia, method, path).AssertRedirect("/login")
			})
			checked = true
		}
	}
	if !checked {
		t.Fatal("no protected routes found")
	}
}

func TestEveryPrivateAPIRouteAnswersGuestsWith401(t *testing.T) {
	client := tests.New(t).WithoutRedirects()

	checked := false
	for _, route := range appRoutes(t, client) {
		if !strings.HasPrefix(route.Name, "api.") || route.Name == "api.oauth-token.store" || route.Name == "api.progress.show" {
			continue
		}
		path := routeParameter.ReplaceAllString(route.URI, "1")
		for _, method := range route.Methods {
			if method == http.MethodHead {
				continue
			}
			t.Run(method+" "+route.URI, func(t *testing.T) {
				res := guestVisit(client, method, path)
				switch route.Name {
				case "api.mcp.register":
					res.AssertBadRequest().AssertJSONPath("error", "invalid_client_metadata")
				case "api.mcp.token":
					res.AssertBadRequest().AssertJSONPath("error", "invalid_target").AssertJSONMissingPath("access_token")
				case "api.mcp.revoke":
					res.AssertBadRequest().AssertJSONPath("error", "invalid_request")
				case "api.mcp.dispatch":
					res.AssertUnauthorized()
					if challenge := res.Header.Get("WWW-Authenticate"); !strings.HasPrefix(challenge, "Bearer ") || !strings.Contains(challenge, "/.well-known/oauth-protected-resource/mcp") {
						t.Fatalf("missing MCP resource challenge: %s", challenge)
					}
				default:
					res.AssertUnauthorized().AssertJSONPath("error.code", "UNAUTHORIZED")
				}
			})
			checked = true
		}
	}
	if !checked {
		t.Fatal("no protected routes found")
	}
}

func TestJSONClientsGet401(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/contacts").AssertUnauthorized()
	client.PostJSON("/contacts", nil).AssertUnauthorized()
}

func guestVisit(client *laraveltest.Client, method, path string) *webtest.Response {
	switch method {
	case http.MethodPost:
		return client.Post(path, nil)
	case http.MethodPut:
		return client.Put(path, nil)
	case http.MethodPatch:
		return client.Patch(path, nil)
	case http.MethodDelete:
		return client.Delete(path)
	}
	return client.Get(path)
}
