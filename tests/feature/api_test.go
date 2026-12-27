package feature_test

import (
	"encoding/base64"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

type apiCredentialView struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	ClientID   string  `json:"client_id"`
	LastUsedAt *string `json:"last_used_at"`
}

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

func issueCredential(t *testing.T, web *laraveltest.Client, name string) actions.IssuedAPICredential {
	t.Helper()
	confirmPassword(t, web)
	res := submit(t, web, http.MethodPost, "/settings/user/api-credentials", map[string]any{"name": name}).
		AssertRedirect("/settings/user/api-credentials").AssertFlash("toast.code", "API_CREDENTIAL_CREATED")
	return res.Flash[actions.IssuedAPICredential]("issuedCredential")
}

func basic(id, secret string) string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(id+":"+secret))
}

func accessToken(t *testing.T, guest *laraveltest.Client, c actions.IssuedAPICredential) string {
	t.Helper()
	res := guest.WithHeader("Authorization", basic(c.ClientID, c.ClientSecret)).
		Post("/api/oauth/token", url.Values{"grant_type": {"client_credentials"}}).AssertOK()
	return res.JSON[actions.AccessToken]().AccessToken
}

func TestAPICredentialsAreBehindThePasswordAndTheSecretIsShownOnce(t *testing.T) {
	o := newAPIOwner(t)
	o.web.Get("/settings/user/api-credentials").AssertRedirect("/settings/user/confirm-password")

	issued := issueCredential(t, o.web, "Eshop")
	if issued.Name != "Eshop" || issued.ClientID == "" || issued.ClientSecret == "" {
		t.Fatal("missing credential name, client ID or secret")
	}

	page := o.web.Get("/settings/user/api-credentials").AssertOK().AssertInertia("ApiCredentials/Index").
		AssertFlashMissing("issuedCredential").AssertPropMissing("credentials.0.client_secret").AssertPropMissing("credentials.0.secret_hash")
	listed := page.Prop[[]apiCredentialView]("credentials")
	if len(listed) != 1 || listed[0].Name != "Eshop" || listed[0].ClientID != issued.ClientID || listed[0].LastUsedAt != nil {
		t.Fatalf("listed = %+v", listed)
	}
	stored, err := model.Query[models.APICredential]().WhereEq("client_id", issued.ClientID).First(o.guest.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stored.SecretHash == "" || strings.Contains(stored.SecretHash, issued.ClientSecret) {
		t.Fatal("missing hash or secret stored in plain text")
	}

	submit(t, o.web, http.MethodPost, "/settings/user/api-credentials", map[string]any{"name": ""}).AssertInvalid("name")
	o.guest.AssertDatabaseCount("api_credentials", 1)
}

func TestClientCredentialsAreExchangedForATwoHourBearerToken(t *testing.T) {
	o := newAPIOwner(t)
	issued := issueCredential(t, o.web, "Skript")

	o.guest.WithHeader("Authorization", basic(issued.ClientID, issued.ClientSecret)).
		Post("/api/oauth/token", url.Values{"grant_type": {"client_credentials"}}).
		AssertOK().AssertHeader("Cache-Control", "no-store").
		AssertJSONPath("token_type", "Bearer").AssertJSONPath("expires_in", 7200).
		AssertJSONPathWhere[string]("access_token", func(s string) bool { return s != "" })

	o.guest.Post("/api/oauth/token", url.Values{
		"grant_type": {"client_credentials"}, "client_id": {issued.ClientID}, "client_secret": {issued.ClientSecret},
	}).AssertOK().AssertJSONPath("token_type", "Bearer")
	o.guest.PostJSON("/api/oauth/token", map[string]any{
		"grant_type": "client_credentials", "client_id": issued.ClientID, "client_secret": issued.ClientSecret,
	}).AssertOK()

	o.guest.WithHeader("Authorization", basic(issued.ClientID, "wrong")).
		Post("/api/oauth/token", url.Values{"grant_type": {"client_credentials"}}).
		AssertUnauthorized().AssertJSONPath("error.code", "INVALID_CLIENT")
	o.guest.WithHeader("Authorization", basic("unknown", issued.ClientSecret)).
		Post("/api/oauth/token", url.Values{"grant_type": {"client_credentials"}}).
		AssertUnauthorized().AssertJSONPath("error.code", "INVALID_CLIENT")
	o.guest.WithHeader("Authorization", basic(issued.ClientID, issued.ClientSecret)).
		Post("/api/oauth/token", url.Values{"grant_type": {"password"}}).
		AssertStatus(http.StatusUnprocessableEntity).AssertJSONPath("error.code", "VALIDATION_FAILED").
		AssertJSONPathWhere[[]any]("errors.grant_type", func(m []any) bool { return len(m) == 1 })

	listed := o.web.Get("/settings/user/api-credentials").Prop[[]apiCredentialView]("credentials")
	if listed[0].LastUsedAt == nil {
		t.Fatal("the exchange did not set last_used_at")
	}
}

func TestTheUserEndpointAnswersOnlyAValidUnexpiredToken(t *testing.T) {
	o := newAPIOwner(t)
	other := o.guest.Create(factories.Account, func(a *models.Account) { a.Name = "Druhá firma" })
	o.guest.Create(factories.Invitation.For(&other).State(factories.Member(o.user, models.RoleRead)))
	issued := issueCredential(t, o.web, "Eshop")
	token := accessToken(t, o.guest, issued)

	o.guest.WithToken(token).Get("/api/user").AssertOK().
		AssertJSONPath("id", float64(o.user.ID)).AssertJSONPath("name", "Napojení").AssertJSONPath("email", o.user.Email).
		AssertJSONCount("accounts", 2).
		AssertJSONPath("accounts.0.id", float64(o.account.ID)).AssertJSONPath("accounts.0.role", "owner").
		AssertJSONPath("accounts.1.name", "Druhá firma").AssertJSONPath("accounts.1.role", "read")

	o.guest.Get("/api/user").AssertUnauthorized().AssertHeader("WWW-Authenticate", "Bearer").
		AssertExactJSON(map[string]any{"error": map[string]any{"code": "UNAUTHORIZED", "message": "Unauthorized"}})
	o.guest.WithToken("not-a-real-token").Get("/api/user").AssertUnauthorized()
	o.guest.WithHeader("Authorization", basic(issued.ClientID, issued.ClientSecret)).Get("/api/user").AssertUnauthorized()

	o.guest.Travel(actions.APITokenLifetime - time.Minute)
	o.guest.WithToken(token).Get("/api/user").AssertOK()
	o.guest.Travel(2 * time.Minute)
	o.guest.WithToken(token).Get("/api/user").AssertUnauthorized()
}

func TestTokenPruningKeepsRecentlyExpiredAndValidTokens(t *testing.T) {
	o := newAPIOwner(t)
	inactive := issueCredential(t, o.web, "Inactive integration")
	active := issueCredential(t, o.web, "Active integration")
	expiredToken := accessToken(t, o.guest, inactive)
	accessToken(t, o.guest, active)

	o.guest.Travel(actions.APITokenLifetime + 24*time.Hour)
	o.guest.WithToken(expiredToken).Get("/api/user").AssertUnauthorized()
	validToken := accessToken(t, o.guest, active)
	o.guest.AssertDatabaseCount("personal_access_tokens", 3)

	o.guest.Command("auth:prune-tokens --hours=24").AssertSuccessful()
	o.guest.AssertDatabaseCount("personal_access_tokens", 3)

	o.guest.Travel(time.Minute)
	o.guest.Command("auth:prune-tokens --hours=24").AssertSuccessful()
	o.guest.AssertDatabaseMissing("personal_access_tokens", db.Values{"name": inactive.ClientID})
	o.guest.AssertDatabaseCount("personal_access_tokens", 1)
	o.guest.WithToken(validToken).Get("/api/user").AssertOK()
}

func TestRevokedCredentialsLoseTheirTokens(t *testing.T) {
	o := newAPIOwner(t)
	revoked := issueCredential(t, o.web, "Eshop")
	kept := issueCredential(t, o.web, "Účetní")
	revokedToken, keptToken := accessToken(t, o.guest, revoked), accessToken(t, o.guest, kept)

	listed := o.web.Get("/settings/user/api-credentials").Prop[[]apiCredentialView]("credentials")
	submit(t, o.web, http.MethodDelete, "/settings/user/api-credentials/"+itoa(listed[0].ID), nil).
		AssertRedirect("/settings/user/api-credentials").AssertFlash("toast.code", "API_CREDENTIAL_REVOKED")

	o.guest.WithToken(revokedToken).Get("/api/user").AssertUnauthorized()
	o.guest.WithHeader("Authorization", basic(revoked.ClientID, revoked.ClientSecret)).
		Post("/api/oauth/token", url.Values{"grant_type": {"client_credentials"}}).AssertUnauthorized()
	o.guest.WithToken(keptToken).Get("/api/user").AssertOK()
	o.guest.AssertDatabaseCount("personal_access_tokens", 1)
}

func TestAnotherLoginCannotRevokeCredentials(t *testing.T) {
	o := newAPIOwner(t)
	issueCredential(t, o.web, "Eshop")
	listed := o.web.Get("/settings/user/api-credentials").Prop[[]apiCredentialView]("credentials")

	intruder := stranger(o.guest)
	confirmPassword(t, intruder)
	intruder.Get("/settings/user/api-credentials").AssertOK().AssertProp("credentials", []any{})
	assertErrorPage(submit(t, intruder, http.MethodDelete, "/settings/user/api-credentials/"+itoa(listed[0].ID), nil), http.StatusNotFound)
	o.guest.AssertDatabaseHas("api_credentials", db.Values{"id": listed[0].ID, "name": "Eshop"})
}

func TestTheAccountEndpointServesOnlyTheTokenHoldersAccounts(t *testing.T) {
	o := newAPIOwner(t)
	token := accessToken(t, o.guest, issueCredential(t, o.web, "Eshop"))
	api := o.guest.WithToken(token)

	api.Get("/api/accounts/"+itoa(o.account.ID)).AssertOK().
		AssertJSONPath("id", float64(o.account.ID)).AssertJSONPath("name", "Moje firma").
		AssertJSONPath("role", "owner").AssertJSONPath("country", "CZ").AssertJSONPath("local_currency", "CZK").
		AssertJSONPath("time_zone", "Europe/Prague").AssertJSONPath("company.vat_mode", "non_vat_payer").
		AssertJSONPath("document_settings.due", float64(14)).
		AssertJSONPathWhere[[]any]("writable_sections", func(s []any) bool { return len(s) == len(models.AllSections) })

	_, foreign := strangerWithAccount(o.guest)
	api.Get("/api/accounts/"+itoa(foreign.ID)).AssertNotFound().AssertJSONPath("error.code", "ACCOUNT_NOT_FOUND")
	api.Get("/api/accounts/abc").AssertNotFound().AssertJSONPath("error.code", "ACCOUNT_NOT_FOUND")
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
	api.PatchJSON(contactPath, map[string]any{"name": "Blocked"}).AssertForbidden().AssertJSONPath("error.code", "FORBIDDEN")

	o.web.Delete(memberPath).AssertRedirect("/settings/members").AssertFlash("toast.code", "MEMBER_REMOVED")
	api.Get(contactPath).AssertNotFound().AssertJSONPath("error.code", "ACCOUNT_NOT_FOUND")
	api.PatchJSON(contactPath, map[string]any{"name": "Removed"}).AssertNotFound().AssertJSONPath("error.code", "ACCOUNT_NOT_FOUND")
	o.guest.AssertDatabaseHas("contacts", db.Values{"id": contact.ID, "name": "Edited"})
	api.Get(accountPath(other, "")).AssertOK().AssertJSONPath("role", "owner")
	api.Get("/api/user").AssertOK().AssertJSONCount("accounts", 1).AssertJSONPath("accounts.0.id", float64(other.ID))
}

func TestAPIRequestsAreCountedPerAccountAndMonth(t *testing.T) {
	o := newAPIOwner(t)
	o.guest.TravelTo(time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC))
	token := accessToken(t, o.guest, issueCredential(t, o.web, "Eshop"))
	api := o.guest.WithToken(token)

	api.Get("/api/accounts/" + itoa(o.account.ID)).AssertOK()
	api.Get("/api/accounts/" + itoa(o.account.ID)).AssertOK()
	api.Get("/api/user").AssertOK()
	o.web.Get("/settings/webhooks").AssertOK().AssertProp("apiRequests", map[string]any{"this_month": 2, "last_month": 0})

	o.guest.TravelTo(time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC))
	token = accessToken(t, o.guest, issueCredential(t, o.web, "Eshop 2"))
	o.guest.WithToken(token).Get("/api/accounts/" + itoa(o.account.ID)).AssertOK()
	o.web.Get("/settings/webhooks").AssertOK().AssertProp("apiRequests", map[string]any{"this_month": 1, "last_month": 2})
}

func TestCredentialHistoryRecordsOnlySuccessfulChangesWithoutSecrets(t *testing.T) {
	o := newAPIOwner(t)
	issueCredential(t, o.web, "Accounting")
	id := o.web.Get("/settings/user/api-credentials").Prop[int64]("credentials.0.id")
	path := "/settings/user/api-credentials/" + itoa(id)
	submit(t, o.web, http.MethodDelete, path, nil).AssertRedirect("/settings/user/api-credentials")
	assertErrorPage(submit(t, o.web, http.MethodDelete, path, nil), http.StatusNotFound)
	o.web.Get("/settings/user/events").AssertOK().AssertProp("events.total", 2).
		AssertProp("events.data.0.kind", "api_credential_revoked").AssertProp("events.data.0.detail", nil).
		AssertProp("events.data.1.kind", "api_credential_created").AssertProp("events.data.1.detail", nil)
	stranger(o.guest.NewBrowser()).Get("/settings/user/events").AssertProp("events.total", 0)
}
