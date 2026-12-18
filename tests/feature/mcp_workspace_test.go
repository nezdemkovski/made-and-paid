package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"

	"app/models"
)

func TestMCPReadsBillingDetailsAndThePendingDealStepWithoutNotes(t *testing.T) {
	o := newAPIOwner(t)
	o.guest.TravelTo(day(t, "2026-12-03"))
	c := apiContact(o, "Atlas", func(c *models.Contact) {
		c.City = new("Praha")
		c.EmailCopy = new("secret@example.com")
		c.PrivateNote = new("hidden-reference")
	})
	flow := newDealFlow(t, o.web, "Sales")
	deal := openDeal(t, o.web, map[string]any{"name": "Website", "contact_id": c.ID, "deal_flow_id": flow})
	submit(t, o.web, http.MethodPost, "/deals/"+itoa(deal.ID)+"/next-steps", map[string]any{"name": "Send quote", "due_on": "2026-12-04"}).AssertValid()
	api := mcpClient(t, o.web, o.account)
	mcpCall(t, api, "get_contact", map[string]any{"id": c.ID}).AssertJSONPath("result.structuredContent.name", "Atlas").AssertJSONPath("result.structuredContent.city", "Praha").AssertDontSee("hidden-reference").AssertDontSee("secret@example.com")
	mcpCall(t, api, "list_deals", map[string]any{"deal_flow_id": flow, "status": "open"}).AssertJSONPath("result.structuredContent.items.0.id", deal.ID)
	mcpCall(t, api, "list_deals", map[string]any{"status": "lost"}).AssertJSONCount("result.structuredContent.items", 0)
	mcpCall(t, api, "get_deal", map[string]any{"id": deal.ID}).AssertJSONPath("result.structuredContent.next_step", "Send quote").AssertJSONPath("result.structuredContent.due_on", "2026-12-04").AssertJSONMissingPath("result.structuredContent.history")
	outsider, other := strangerWithAccount(o.guest.NewBrowser())
	otherAPI := mcpClient(t, outsider, other)
	for name, id := range map[string]int64{"get_contact": c.ID, "get_deal": deal.ID} {
		mcpCall(t, otherAPI, name, map[string]any{"id": id}).AssertJSONPath("result.isError", true).AssertJSONMissingPath("result.structuredContent")
	}
}

func TestMCPActivityAndLateBillingFollowSectionVisibility(t *testing.T) {
	o := newAPIOwner(t)
	o.guest.TravelTo(day(t, "2026-12-03"))
	c := asseco(t, o.web)
	sell(t, o.web, c.ID, "2026-05-17", "1000", nil)
	sell(t, o.web, c.ID, "2026-06-16", "1500", nil)
	expense := record(t, o.web, expenseForm(c.ID, map[string]any{"issued_on": "2026-11-23", "due_on": "2026-12-06"}))
	o.web.Command("todos:scan").AssertSuccessful()
	_, invoices := mcpMember(t, o, models.RoleRead, models.SectionInvoices)
	_, expenses := mcpMember(t, o, models.RoleRead, models.SectionExpenses)
	empty := map[string]any{}
	mcpCall(t, invoices, "list_lately_uninvoiced_contacts", empty).AssertJSONPath("result.structuredContent.items.0.id", c.ID).AssertJSONPath("result.structuredContent.items.0.average_amount", "1250.00")
	mcpCall(t, expenses, "list_lately_uninvoiced_contacts", empty).AssertJSONPath("error.code", -32602)
	mcpCall(t, invoices, "list_events", empty).AssertSee("invoice_created").AssertDontSee("expense_created").AssertDontSee("detail")
	mcpCall(t, expenses, "list_events", empty).AssertSee("expense_created").AssertDontSee("invoice_created")
	mcpCall(t, invoices, "list_tasks", empty).AssertDontSee("expense_due")
	mcpCall(t, expenses, "list_tasks", empty).AssertJSONPath("result.structuredContent.items.0.expense_id", expense.ID).AssertDontSee("detail")
}

func TestMCPSettingsExposeSelectorsWithoutCreatingDefaults(t *testing.T) {
	o := newAPIOwner(t)
	bank := newBankAccount(o.web, "CZK")
	tag := addTag(t, o.web, "Travel", "")
	submit(t, o.web, http.MethodPost, "/settings/exchange-rates", map[string]any{"currency": "EUR", "rate": "24.355"}).AssertValid()
	api := mcpClient(t, o.web, o.account)
	empty := map[string]any{}
	mcpCall(t, api, "list_payment_accounts", empty).AssertJSONPath("result.structuredContent.items.0.id", bank.ID).AssertDontSee("2000145399").AssertDontSee("iban")
	mcpCall(t, api, "list_tags", empty).AssertJSONPath("result.structuredContent.items.0.id", tag.ID)
	mcpCall(t, api, "list_exchange_rates", empty).AssertJSONPath("result.structuredContent.items.0.rate", "24.355000").AssertJSONPath("result.structuredContent.items.0.local_currency", "CZK")
	if _, err := db.Table("number_series").WhereEq("account_id", o.account.ID).Delete(o.guest.Context()); err != nil {
		t.Fatal(err)
	}
	mcpCall(t, api, "list_number_series", empty).AssertJSONCount("result.structuredContent.items", 0)
	o.guest.AssertDatabaseMissing("number_series", db.Values{"account_id": o.account.ID})
}
