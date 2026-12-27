package feature_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type apiOwner struct {
	guest   *laraveltest.Client
	web     *laraveltest.Client
	user    models.User
	account models.Account
}

func newAPIOwner(t *testing.T, with ...laraveltest.Option) apiOwner {
	t.Helper()
	client := tests.New(t, with...)
	user := client.Create(factories.User, func(u *models.User) { u.Name = "Napojení" })
	account := memberOf(client, user, models.RoleOwner, "Moje firma")
	return apiOwner{guest: client, web: client.ActingAs(&user), user: user, account: account}
}

func issueAPIToken(t *testing.T, web *laraveltest.Client, name string, scopes ...string) string {
	t.Helper()
	if len(scopes) == 0 {
		scopes = []string{models.APIRead, models.APIWrite, models.APIWebhooks}
	}
	confirmPassword(t, web)
	res := submit(t, web, http.MethodPost, "/settings/user/api-credentials", map[string]any{"name": name, "scopes": scopes}).
		AssertRedirect("/settings/user/api-credentials").AssertFlash("toast.code", "API_TOKEN_CREATED").AssertFlash("issuedAPIToken.name", name)
	token := res.Flash[string]("issuedAPIToken.token")
	if token == "" {
		t.Fatal("missing issued token")
	}
	return token
}

func TestAPITokensRequirePasswordConfirmationAndAreShownOnce(t *testing.T) {
	o := newAPIOwner(t)
	const settings = "/settings/user/api-credentials"
	o.web.Get(settings).AssertRedirect("/settings/user/confirm-password")

	token := issueAPIToken(t, o.web, "Eshop", models.APIRead)
	page := o.web.Get(settings).AssertOK().AssertInertia("ApiTokens/Index").
		AssertFlashMissing("issuedAPIToken").AssertPropMissing("tokens.0.token").AssertPropMissing("tokens.0.token_hash").
		AssertProp("tokens.0.name", "Eshop").AssertProp("tokens.0.scopes", []string{models.APIRead}).
		AssertProp("tokens.0.last_used_at", nil)
	expiry := page.Prop[time.Time]("tokens.0.expires_at")
	if want := o.guest.Now().AddDate(0, 0, 90); !expiry.Equal(want) {
		t.Fatalf("expires at %v, want %v", expiry, want)
	}
	o.guest.AssertDatabaseMissing("personal_access_tokens", db.Values{"token": token})
	o.guest.AssertDatabaseCount("personal_access_tokens", 1)

	o.guest.Travel(2 * time.Minute)
	o.guest.WithToken(token).Get("/api/user").AssertOK()
	o.web.Get(settings).AssertProp("tokens.0.last_used_at", o.guest.Now().UTC().Format(time.RFC3339))
}

func TestAPITokenIssuanceRejectsMissingAndUnknownScopes(t *testing.T) {
	o := newAPIOwner(t)
	confirmPassword(t, o.web)
	const settings = "/settings/user/api-credentials"
	submit(t, o.web, http.MethodPost, settings, map[string]any{"name": "", "scopes": []string{models.APIRead}}).AssertInvalid("name")
	submit(t, o.web, http.MethodPost, settings, map[string]any{"name": "Test", "scopes": []string{}}).AssertInvalid("scopes")
	submit(t, o.web, http.MethodPost, settings, map[string]any{"name": "Test", "scopes": []string{"*"}}).AssertInvalid("scopes.0")
	o.guest.AssertDatabaseCount("personal_access_tokens", 0)
	o.guest.AssertDatabaseMissing("user_events", db.Values{"user_id": o.user.ID, "kind": "api_token_created"})
}

func TestRESTTokenScopesAreIndependentOfCompanyPermissions(t *testing.T) {
	o := newAPIOwner(t)
	contact := apiContact(o, "Original")
	path := accountPath(o.account, "/contacts/"+itoa(contact.ID))
	hooks := accountPath(o.account, "/webhooks")
	read := o.guest.WithToken(issueAPIToken(t, o.web, "Reports", models.APIRead))
	write := o.guest.WithToken(issueAPIToken(t, o.web, "Importer", models.APIWrite))
	webhooks := o.guest.WithToken(issueAPIToken(t, o.web, "Subscriptions", models.APIWebhooks))

	read.Get(path).AssertOK()
	read.PatchJSON(path, map[string]any{"name": "Denied"}).AssertForbidden().
		AssertHeader("WWW-Authenticate", `Bearer error="insufficient_scope", scope="api:write"`)
	read.Get(hooks).AssertForbidden().AssertHeader("WWW-Authenticate", `Bearer error="insufficient_scope", scope="api:webhooks"`)
	o.guest.AssertDatabaseHas("contacts", db.Values{"id": contact.ID, "name": "Original"})
	write.Get(path).AssertForbidden().AssertHeader("WWW-Authenticate", `Bearer error="insufficient_scope", scope="api:read"`)
	write.PatchJSON(path, map[string]any{"name": "Imported"}).AssertOK().AssertJSONPath("name", "Imported")
	webhooks.Get(hooks).AssertOK()
	webhooks.Get(path).AssertForbidden()
}

func TestRESTRequestThrottleCountsRequestsAcrossTokensOfTheSameUser(t *testing.T) {
	o := newAPIOwner(t)
	a := o.guest.WithToken(issueAPIToken(t, o.web, "First"))
	b := o.guest.WithToken(issueAPIToken(t, o.web, "Second"))
	for range 400 {
		a.Get("/api/user").AssertOK()
	}
	b.Get("/api/user").AssertStatus(http.StatusTooManyRequests).AssertHeader("X-RateLimit-Remaining", "0")
	o.guest.Travel(time.Minute)
	b.Get("/api/user").AssertOK()
}

func TestTheUserEndpointAnswersOnlyAValidUnexpiredToken(t *testing.T) {
	o := newAPIOwner(t)
	other := o.guest.Create(factories.Account, func(a *models.Account) { a.Name = "Druhá firma" })
	o.guest.Create(factories.Invitation.For(&other).State(factories.Member(o.user, models.RoleRead)))
	token := issueAPIToken(t, o.web, "Eshop")

	o.guest.WithToken(token).Get("/api/user").AssertOK().
		AssertJSONPath("id", float64(o.user.ID)).AssertJSONPath("name", "Napojení").AssertJSONPath("email", o.user.Email).
		AssertJSONCount("accounts", 2).
		AssertJSONPath("accounts.0.id", float64(o.account.ID)).AssertJSONPath("accounts.0.role", "owner").
		AssertJSONPath("accounts.1.name", "Druhá firma").AssertJSONPath("accounts.1.role", "read")

	o.guest.Get("/api/user").AssertUnauthorized().AssertHeader("WWW-Authenticate", `Bearer scope="api:read"`).
		AssertExactJSON(map[string]any{"message": "Unauthenticated."})
	o.guest.WithToken("not-a-real-token").Get("/api/user").AssertUnauthorized()
	o.guest.WithHeader("Authorization", "Basic dGVzdDp0ZXN0").Get("/api/user").AssertUnauthorized()
	o.guest.PostJSON("/api/oauth/token", map[string]any{"grant_type": "client_credentials"}).AssertNotFound()

	o.guest.Travel(90*24*time.Hour - time.Minute)
	o.guest.WithToken(token).Get("/api/user").AssertOK()
	o.guest.Travel(2 * time.Minute)
	o.guest.WithToken(token).Get("/api/user").AssertUnauthorized()
}

func TestTheRESTAPIKeepsInternalErrorTextOutOfItsAnswers(t *testing.T) {
	o := newAPIOwner(t, laraveltest.Env(map[string]string{"APP_DEBUG": "false"}))
	api := o.guest.WithToken(issueAPIToken(t, o.web, "Eshop"))
	contacts := accountPath(o.account, "/contacts")
	api.Get(contacts).AssertOK()
	if _, err := db.Exec(o.guest.Context(), "alter table contacts rename to hidden_contacts"); err != nil {
		t.Fatal(err)
	}
	api.Get(contacts).AssertStatus(http.StatusInternalServerError).AssertExactJSON(map[string]any{"message": "Server Error"})
}

func TestWebLoginCookiesCannotAuthenticateToTheRESTAPI(t *testing.T) {
	o := newAPIOwner(t)
	logIn(t, o.guest, o.user.Email)
	o.guest.Get("/settings/user").AssertOK()

	hooks := accountPath(o.account, "/webhooks")
	o.guest.Get("/api/user").AssertUnauthorized().AssertHeader("WWW-Authenticate", `Bearer scope="api:read"`)
	o.guest.Get(hooks).AssertUnauthorized()
	o.guest.PostJSON(hooks, map[string]any{"url": "https://example.test/events"}).AssertUnauthorized()
	o.guest.AssertDatabaseCount("webhooks", 0)
}

func TestTokenPruningKeepsRecentlyExpiredAndValidTokens(t *testing.T) {
	o := newAPIOwner(t)
	expired := issueAPIToken(t, o.web, "Inactive integration")
	o.guest.Travel(90 * 24 * time.Hour)
	o.guest.WithToken(expired).Get("/api/user").AssertUnauthorized()
	valid := issueAPIToken(t, o.web, "Active integration")
	o.guest.Travel(24 * time.Hour)

	o.guest.Command("auth:prune-tokens --hours=24").AssertSuccessful()
	o.guest.AssertDatabaseCount("personal_access_tokens", 2)

	o.guest.Travel(time.Minute)
	o.guest.Command("auth:prune-tokens --hours=24").AssertSuccessful()
	o.guest.AssertDatabaseMissing("personal_access_tokens", db.Values{"name": "Inactive integration"})
	o.guest.AssertDatabaseCount("personal_access_tokens", 1)
	o.guest.WithToken(valid).Get("/api/user").AssertOK()
}

func TestRevokingOneAPITokenLeavesOtherTokensWorking(t *testing.T) {
	o := newAPIOwner(t)
	revoked := issueAPIToken(t, o.web, "Eshop")
	kept := issueAPIToken(t, o.web, "Účetní")
	id := o.web.Get("/settings/user/api-credentials").Prop[int64]("tokens.0.id")
	submit(t, o.web, http.MethodDelete, "/settings/user/api-credentials/"+itoa(id), nil).
		AssertRedirect("/settings/user/api-credentials").AssertFlash("toast.code", "API_TOKEN_REVOKED")

	o.guest.WithToken(revoked).Get("/api/user").AssertUnauthorized()
	o.guest.WithToken(kept).Get("/api/user").AssertOK()
	o.guest.AssertDatabaseCount("personal_access_tokens", 1)
}

func TestAnotherLoginCannotListOrRevokeAPITokens(t *testing.T) {
	o := newAPIOwner(t)
	token := issueAPIToken(t, o.web, "Eshop")
	id := o.web.Get("/settings/user/api-credentials").Prop[int64]("tokens.0.id")

	intruder := stranger(o.guest)
	confirmPassword(t, intruder)
	intruder.Get("/settings/user/api-credentials").AssertOK().AssertProp("tokens", []any{})
	assertErrorPage(submit(t, intruder, http.MethodDelete, "/settings/user/api-credentials/"+itoa(id), nil), http.StatusNotFound)
	o.guest.WithToken(token).Get("/api/user").AssertOK()
}

func TestTheAccountEndpointServesOnlyTheTokenHoldersAccounts(t *testing.T) {
	o := newAPIOwner(t)
	token := issueAPIToken(t, o.web, "Eshop")
	api := o.guest.WithToken(token)

	api.Get("/api/accounts/"+itoa(o.account.ID)).AssertOK().
		AssertJSONPath("id", float64(o.account.ID)).AssertJSONPath("name", "Moje firma").
		AssertJSONPath("role", "owner").AssertJSONPath("country", "CZ").AssertJSONPath("local_currency", "CZK").
		AssertJSONPath("time_zone", "Europe/Prague").AssertJSONPath("company.vat_mode", "non_vat_payer").
		AssertJSONPath("document_settings.due", float64(14)).
		AssertJSONPathWhere[[]any]("writable_sections", func(s []any) bool { return len(s) == len(models.AllSections) })

	_, foreign := strangerWithAccount(o.guest)
	api.Get("/api/accounts/"+itoa(foreign.ID)).AssertNotFound().AssertJSONPath("code", "ACCOUNT_NOT_FOUND")
	api.Get("/api/accounts/abc").AssertNotFound().AssertJSONPath("code", "ACCOUNT_NOT_FOUND")
	o.guest.Get("/api/accounts/" + itoa(o.account.ID)).AssertUnauthorized()
	o.guest.AssertDatabaseMissing("api_request_counts", db.Values{"account_id": foreign.ID})
}

func TestIssuedTokenFollowsRoleChangesAndRemovalInOneCompany(t *testing.T) {
	o := newAPIOwner(t)
	user := o.guest.Create(factories.User)
	member := o.guest.Create(factories.Invitation.For(&o.account).State(factories.Member(user, models.RoleWrite)))
	other := memberOf(o.guest, user, models.RoleOwner, "Studio")
	contact := apiContact(o, "Original")
	memberPath := "/settings/members/" + itoa(member.ID)
	contactPath := accountPath(o.account, "/contacts/"+itoa(contact.ID))
	api := apiAs(t, apiOwner{guest: o.guest.NewBrowser()}, &user)
	api.PatchJSON(contactPath, map[string]any{"name": "Edited"}).AssertOK().AssertJSONPath("name", "Edited")

	submit(t, o.web, http.MethodPut, memberPath, map[string]any{"role": "read", "sections": []string{"invoices"}}).
		AssertRedirect("/settings/members")
	api.Get(accountPath(o.account, "")).AssertOK().
		AssertJSONPath("role", "read").AssertJSONPath("writable_sections", []any{}).
		AssertJSONPath("sections", []any{"invoices", "contacts", "settings"})
	api.PatchJSON(contactPath, map[string]any{"name": "Blocked"}).AssertForbidden().AssertJSONMissingPath("code")

	o.web.Delete(memberPath).AssertRedirect("/settings/members").AssertFlash("toast.code", "MEMBER_REMOVED")
	api.Get(contactPath).AssertNotFound().AssertJSONPath("code", "ACCOUNT_NOT_FOUND")
	api.PatchJSON(contactPath, map[string]any{"name": "Removed"}).AssertNotFound().AssertJSONPath("code", "ACCOUNT_NOT_FOUND")
	o.guest.AssertDatabaseHas("contacts", db.Values{"id": contact.ID, "name": "Edited"})
	api.Get(accountPath(other, "")).AssertOK().AssertJSONPath("role", "owner")
	api.Get("/api/user").AssertOK().AssertJSONCount("accounts", 1).AssertJSONPath("accounts.0.id", float64(other.ID))
}

func TestAPIRequestsAreCountedPerAccountAndMonth(t *testing.T) {
	o := newAPIOwner(t)
	o.guest.TravelTo(time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC))
	token := issueAPIToken(t, o.web, "Eshop")
	api := o.guest.WithToken(token)

	api.Get("/api/accounts/" + itoa(o.account.ID)).AssertOK()
	api.Get("/api/accounts/" + itoa(o.account.ID)).AssertOK()
	api.Get("/api/user").AssertOK()
	o.web.Get("/settings/webhooks").AssertOK().AssertProp("apiRequests", map[string]any{"this_month": 2, "last_month": 0})

	o.guest.TravelTo(time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC))
	token = issueAPIToken(t, o.web, "Eshop 2")
	o.guest.WithToken(token).Get("/api/accounts/" + itoa(o.account.ID)).AssertOK()
	o.web.Get("/settings/webhooks").AssertOK().AssertProp("apiRequests", map[string]any{"this_month": 1, "last_month": 2})
}

func TestAPITokenHistoryRecordsOnlySuccessfulChangesWithoutSecrets(t *testing.T) {
	o := newAPIOwner(t)
	issueAPIToken(t, o.web, "Accounting")
	id := o.web.Get("/settings/user/api-credentials").Prop[int64]("tokens.0.id")
	path := "/settings/user/api-credentials/" + itoa(id)
	submit(t, o.web, http.MethodDelete, path, nil).AssertRedirect("/settings/user/api-credentials")
	assertErrorPage(submit(t, o.web, http.MethodDelete, path, nil), http.StatusNotFound)
	o.web.Get("/settings/user/events").AssertOK().AssertProp("events.total", 2).
		AssertProp("events.data.0.kind", "api_token_revoked").AssertProp("events.data.0.detail", nil).
		AssertProp("events.data.1.kind", "api_token_created").AssertProp("events.data.1.detail", nil)
	stranger(o.guest.NewBrowser()).Get("/settings/user/events").AssertProp("events.total", 0)
}

func TestEveryRESTRouteRequiresTheScopeOfItsKind(t *testing.T) {
	o := newAPIOwner(t)
	unscoped := []string{"/api/health/progress", "/api/{fallback...}"}
	without := map[string]*laraveltest.Client{
		models.APIRead:     o.guest.WithToken(issueAPIToken(t, o.web, "Without read", models.APIWrite, models.APIWebhooks)),
		models.APIWrite:    o.guest.WithToken(issueAPIToken(t, o.web, "Without write", models.APIRead, models.APIWebhooks)),
		models.APIWebhooks: o.guest.WithToken(issueAPIToken(t, o.web, "Without webhooks", models.APIRead, models.APIWrite)),
	}
	checked := map[string]bool{}
	for _, route := range appRoutes(t, o.guest) {
		if !strings.HasPrefix(route.URI, "/api/") || slices.Contains(unscoped, route.URI) {
			continue
		}
		path := strings.Replace(route.URI, "{account}", itoa(o.account.ID), 1)
		path = routeParameter.ReplaceAllString(path, "1")
		for _, method := range route.Methods {
			if method == http.MethodHead {
				continue
			}
			scope := models.APIWrite
			if strings.Contains(route.URI, "/webhooks") {
				scope = models.APIWebhooks
			} else if method == http.MethodGet {
				scope = models.APIRead
			}
			t.Run(method+" "+route.URI, func(t *testing.T) {
				submit(t, without[scope], method, path, map[string]any{}).AssertForbidden().
					AssertHeader("WWW-Authenticate", `Bearer error="insufficient_scope", scope="`+scope+`"`)
			})
			checked[scope] = true
		}
	}
	if len(checked) != len(without) {
		t.Fatalf("checked only the scopes %v", checked)
	}
}

func TestRESTDocumentWritesRequireTheWriteScope(t *testing.T) {
	o := newAPIOwner(t)
	contact := apiContact(o, "Buyer")
	documents := []struct {
		path  string
		table string
		form  map[string]any
	}{
		{"/invoices", "invoices", invoiceForm(contact.ID, nil)},
		{"/estimates", "estimates", estimateForm(contact.ID, nil)},
		{"/expenses", "expenses", expenseForm(contact.ID, nil)},
		{"/generators", "generators", generatorForm(contact.ID, nil)},
		{"/expense-generators", "expense_generators", expenseGeneratorForm(contact.ID, nil)},
	}
	write := o.guest.WithToken(issueAPIToken(t, o.web, "Importer", models.APIWrite))
	for _, scope := range []string{models.APIRead, models.APIWebhooks} {
		api := o.guest.WithToken(issueAPIToken(t, o.web, scope, scope))
		for _, d := range documents {
			t.Run(scope+d.path, func(t *testing.T) {
				path := accountPath(o.account, d.path)
				created := write.PostJSON(path, d.form).AssertCreated().JSON[struct {
					ID int64 `json:"id"`
				}]()
				before, err := db.Table(d.table).Count(o.guest.Context())
				if err != nil {
					t.Fatal(err)
				}
				api.PostJSON(path, d.form).AssertForbidden().
					AssertHeader("WWW-Authenticate", `Bearer error="insufficient_scope", scope="api:write"`)
				api.PatchJSON(path+"/"+itoa(created.ID), d.form).AssertForbidden().
					AssertHeader("WWW-Authenticate", `Bearer error="insufficient_scope", scope="api:write"`)
				o.guest.AssertDatabaseCount(d.table, int(before))
			})
		}
	}
}
