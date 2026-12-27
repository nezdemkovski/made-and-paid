package feature_test

import (
	"net/http"
	"slices"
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
	for name, tc := range map[string]struct {
		id    int64
		error string
	}{"get_contact": {c.ID, "CONTACT_NOT_FOUND"}, "get_deal": {deal.ID, "DEAL_NOT_FOUND"}} {
		mcpCall(t, otherAPI, name, map[string]any{"id": tc.id}).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", tc.error).AssertJSONMissingPath("result.structuredContent")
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

func TestMCPLatelyUninvoicedContactPagesMatchTheOverviewAndFullList(t *testing.T) {
	o := newAPIOwner(t)
	o.guest.TravelTo(day(t, "2026-12-03"))
	add := func(name, lastIssued string) int64 {
		c := apiContact(o, name)
		sell(t, o.web, c.ID, "2026-05-17", "1000", nil)
		sell(t, o.web, c.ID, lastIssued, "1500", nil)
		return c.ID
	}
	last := add("Beta", "2026-06-16")
	older := add("Zulu", "2026-06-15")
	want := []int64{older}
	for i := range 25 {
		want = append(want, add([]string{"atlas", "Atlas"}[i%2], "2026-06-16"))
	}
	want = append(want, last)

	api := mcpClient(t, o.web, o.account)
	for _, page := range []struct {
		number int
		ids    []int64
		more   bool
	}{{1, want[:25], true}, {2, want[25:], false}, {3, nil, false}} {
		response := mcpCall(t, api, "list_lately_uninvoiced_contacts", map[string]any{"page": page.number}).
			AssertJSONPath("result.structuredContent.page", page.number).
			AssertJSONPath("result.structuredContent.has_more", page.more).
			AssertJSONCount("result.structuredContent.items", len(page.ids))
		for i, id := range page.ids {
			response.AssertJSONPath("result.structuredContent.items."+itoa(int64(i))+".id", id)
		}
	}
	mcpCall(t, api, "list_lately_uninvoiced_contacts", map[string]any{"page": 10001}).
		AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "INVALID_PAGE. Check page.")
	if got := uninvoicedIDs(latelyUninvoiced(o.web)); !slices.Equal(got, want) {
		t.Fatalf("full list IDs %v, want %v", got, want)
	}
	preview := contactOverview(o.web, "").Prop[[]uninvoicedView]("uninvoiced")
	if got := uninvoicedIDs(preview); !slices.Equal(got, want[:5]) {
		t.Fatalf("preview IDs %v, want %v", got, want[:5])
	}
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
	mcpCall(t, api, "list_number_series", empty).AssertJSONCount("result.structuredContent.items", 0)
	o.guest.AssertDatabaseMissing("number_series", db.Values{"account_id": o.account.ID})
}
