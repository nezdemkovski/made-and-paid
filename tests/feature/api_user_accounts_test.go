package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAPIUserListsOnlyAcceptedAccountsWithTheirOwnSectionsInOneQuery(t *testing.T) {
	var queries tests.QueryCounter
	client := tests.New(t, &queries)
	user := client.Create(factories.User)
	second := client.Create(factories.Account)
	first := memberOf(client, user, models.RoleOwner, "Studio")
	client.Create(factories.Invitation.For(&second).State(factories.Member(user, models.RoleRead), onlySections(models.SectionInvoices)))
	pending := client.Create(factories.Account)
	client.Create(factories.Invitation.For(&pending), func(m *models.Membership) { m.Email = user.Email })
	memberOf(client, client.Create(factories.User), models.RoleOwner, "Other")
	if _, err := db.Table("companies").WhereEq("account_id", first.ID).Update(client.Context(), db.Values{"identities": db.NewJSON(models.Identities{{Type: "cz-ico", Code: "12345678"}})}); err != nil {
		t.Fatal(err)
	}
	api := apiAs(t, apiOwner{guest: client}, &user)

	reads := func() int {
		return queries.CountFrom("memberships") + queries.CountFrom("accounts") + queries.CountFrom("companies")
	}
	before := reads()
	api.Get("/api/user").AssertOK().AssertJSONCount("accounts", 2).
		AssertJSONPath("accounts.0.id", float64(first.ID)).AssertJSONPath("accounts.0.identities.0.code", "12345678").
		AssertJSONCount("accounts.0.sections", 5).
		AssertJSONPath("accounts.1.id", float64(second.ID)).AssertJSONPath("accounts.1.identities", []any{}).
		AssertJSONPath("accounts.1.sections", []any{"invoices", "contacts", "settings"}).
		AssertJSONMissingPath("accounts.0.membership_id").AssertJSONMissingPath("accounts.0.mcp_disabled")
	if n := reads() - before; n != 1 {
		t.Errorf("listing companies took %d queries", n)
	}
}
