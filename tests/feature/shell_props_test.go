package feature_test

import (
	"net/http"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestEveryPageSharesWhatTheMemberMaySeeAndChange(t *testing.T) {
	client, account := ownerClient(t)

	client.Get("/dashboard").AssertOK().
		AssertProp("access.owner", true).AssertProp("access.manage_members", true).
		AssertProp("access.menu_items", []string{"invoices", "expenses", "deals", "inventory", "subjects", "reports"}).
		AssertProp("access.panels", []string{"chart", "unpaid_invoices_and_expenses", "bank_account_balances", "todos", "latest_invoices", "expected_cashflow", "quick_links", "drafts", "tax_overview", "vat_turnover"}).
		AssertProp("access.writable_sections", []string{"invoices", "expenses", "reports", "contacts", "settings"})

	writer := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(writer, models.RoleWrite)).State(onlySections(models.SectionInvoices)))
	client.ActingAs(&writer).Get("/dashboard").AssertOK().
		AssertProp("access.owner", false).AssertProp("access.manage_members", false).
		AssertProp("access.menu_items", []string{"invoices", "deals", "inventory", "subjects"}).
		AssertProp("access.writable_sections", []string{"invoices", "contacts", "settings"})

	joined(client, account, models.RoleRead).Get("/dashboard").AssertOK().
		AssertProp("access.writable_sections", []string{})
}

func TestEveryPageSharesTheUsersPreferences(t *testing.T) {
	var queries tests.QueryCounter
	client := tests.New(t, &queries)
	user := client.Create(factories.User)
	memberOf(client, user, models.RoleOwner, "Moje firma")
	client = client.ActingAs(&user)

	client.Get("/dashboard").AssertOK().
		AssertProp("preferences.app_theme", "auto")

	submit(t, client, http.MethodPut, "/settings/interface", map[string]any{"app_theme": "dark"}).AssertOK()
	before := queries.CountFrom("user_preferences")
	client.Get("/dashboard").AssertProp("preferences.app_theme", "dark").AssertSee(`data-theme="dark" class="dark"`)
	if n := queries.CountFrom("user_preferences") - before; n != 1 {
		t.Errorf("rendering the theme and preferences took %d reads", n)
	}
}

func TestGuestsGetNoAccessOrPreferences(t *testing.T) {
	client, _ := ownerClient(t)

	client.NewBrowser().Get("/login").AssertOK().AssertProp("access", nil).AssertProp("preferences", nil)
}
