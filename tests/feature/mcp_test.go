package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/mcpscope"
	"app/models"
)

func mcpClient(t *testing.T, web *laraveltest.Client, account models.Account) *laraveltest.Client {
	t.Helper()
	a := startMCPAuthorizationFor(t, apiOwner{web: web, guest: web.NewBrowser(), account: account})
	a.params.Set("scope", strings.Join(mcpscope.All(), " "))
	pair := a.token(a.exchange(t)).AssertOK().JSON[delegatedPair]()
	return a.guest.WithToken(pair.Access)
}

func mcpMember(t *testing.T, o apiOwner, role models.Role, section models.Section) (*laraveltest.Client, *laraveltest.Client) {
	t.Helper()
	member := o.guest.Create(factories.User)
	o.guest.Create(factories.Invitation.For(&o.account).State(factories.Member(member, role), onlySections(section)))
	web := o.guest.NewBrowser().ActingAs(&member)
	return web, mcpClient(t, web, o.account)
}

func mcpRequest(t *testing.T, client *laraveltest.Client, method string, params map[string]any) *webtest.Response {
	t.Helper()
	return submit(t, client.WithHeader("Accept", "application/json, text/event-stream"), "POST", "/mcp", map[string]any{"jsonrpc": "2.0", "id": "read", "method": method, "params": params})
}

func mcpCall(t *testing.T, client *laraveltest.Client, name string, args map[string]any) *webtest.Response {
	t.Helper()
	return mcpRequest(t, client, "tools/call", map[string]any{"name": name, "arguments": args}).
		AssertOK().AssertJSONPath("jsonrpc", "2.0").AssertJSONPath("id", "read")
}

func TestMCPRequiresDelegatedAccessEvenWithAnAuthenticatedBrowser(t *testing.T) {
	o := newAPIOwner(t)
	browser := o.guest.NewBrowser()
	logIn(t, browser, o.user.Email)
	for _, client := range []*laraveltest.Client{o.guest, browser, apiAs(t, o, &o.user)} {
		mcpRequest(t, client, "tools/list", map[string]any{}).AssertUnauthorized()
	}
}

func TestMCPDiscoveryAndCallsFollowTheReadersCurrentSections(t *testing.T) {
	s := newInvoicesAPI(t)
	api := mcpClient(t, s.web, s.account)
	inv := s.create(t, nil)
	_, reader := mcpMember(t, s.apiOwner, models.RoleRead, models.SectionInvoices)
	tools := mcpRequest(t, reader, "tools/list", map[string]any{}).AssertOK().AssertJSONCount("result.tools", len(expectedMCPTools("CZ", models.SectionInvoices)))
	for _, name := range []string{"get_company_context", "find_contacts", "list_invoices", "get_invoice"} {
		tools.AssertJSONFragment(map[string]any{"name": name})
	}
	args := map[string]any{"id": inv.ID}
	mcpCall(t, reader, "get_invoice", args).AssertJSONPath("result.structuredContent.id", inv.ID)
	if _, err := db.Table("memberships").WhereEq("account_id", s.account.ID).WhereEq("role", models.RoleRead).Update(s.guest.Context(), db.Values{"sections": db.NewJSON([]models.Section{models.SectionExpenses})}); err != nil {
		t.Fatal(err)
	}
	mcpRequest(t, reader, "tools/list", map[string]any{}).AssertOK().AssertJSONCount("result.tools", len(expectedMCPTools("CZ", models.SectionExpenses))).
		AssertDontSee("list_invoices").AssertDontSee("get_invoice")
	mcpCall(t, reader, "get_invoice", args).AssertJSONPath("error.code", -32602).AssertJSONMissingPath("result")
	mcpCall(t, api, "get_invoice", args).AssertJSONPath("result.structuredContent.id", inv.ID)
}

func TestMCPContactSearchOnlyMatchesAndReturnsPublicIdentity(t *testing.T) {
	o := newAPIOwner(t)
	c := apiContact(o, "Atlas", func(c *models.Contact) {
		c.PrivateNote = new("hidden-reference")
		c.EmailCopy = new("secret-copy@example.com")
		c.BankAccount = new("987654321/0100")
	})
	api := mcpClient(t, o.web, o.account)
	other, _ := strangerWithAccount(o.guest.NewBrowser())
	addContact(t, other, map[string]any{"name": "Atlas International"})
	find := func(query string) *webtest.Response {
		return mcpCall(t, api, "find_contacts", map[string]any{"query": query})
	}
	find("atlas").AssertJSONCount("result.structuredContent.contacts", 1).
		AssertJSONPath("result.structuredContent.contacts.0.id", c.ID).
		AssertJSONPath("result.structuredContent.contacts.0.name", c.Name).
		AssertDontSee("hidden-reference").AssertDontSee("secret-copy").AssertDontSee("987654321")
	for _, q := range []string{"hidden-reference", "secret-copy", "987654321"} {
		find(q).AssertJSONCount("result.structuredContent.contacts", 0).AssertJSONPath("result.structuredContent.has_more", false)
	}
}

func TestMCPInvoiceReadsStayInsideTheAccountAndRespectDueDates(t *testing.T) {
	s := newInvoicesAPI(t)
	api := mcpClient(t, s.web, s.account)
	inv := s.create(t, map[string]any{"private_note": "hidden-reference", "due": 1})
	s.create(t, nil)
	other, _ := strangerWithAccount(s.guest.NewBrowser())
	foreign := issue(t, other, invoiceForm(asseco(t, other).ID, map[string]any{"due": 1}))
	mcpCall(t, api, "get_invoice", map[string]any{"id": foreign.ID}).
		AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "INVOICE_NOT_FOUND").AssertJSONMissingPath("result.structuredContent").AssertDontSee(foreign.Token)
	list := func(filters map[string]any) *webtest.Response {
		return mcpCall(t, api, "list_invoices", filters)
	}
	list(map[string]any{}).AssertJSONCount("result.structuredContent.invoices", 2)
	list(map[string]any{"status": "overdue", "due_from": "2026-11-03", "due_to": "2026-11-03"}).
		AssertJSONCount("result.structuredContent.invoices", 1).AssertJSONPath("result.structuredContent.invoices.0.id", inv.ID).
		AssertJSONPath("result.structuredContent.invoices.0.client_name", s.buyer.Name).
		AssertDontSee("hidden-reference").AssertDontSee(inv.Token).AssertDontSee(*s.buyer.Email)
	list(map[string]any{"number": "hidden-reference"}).AssertJSONCount("result.structuredContent.invoices", 0)
	list(map[string]any{"due_from": "2026-11-04"}).AssertJSONCount("result.structuredContent.invoices", 1)
	mcpCall(t, api, "get_invoice", map[string]any{"id": inv.ID}).
		AssertJSONPath("result.structuredContent.number", *inv.Number).AssertDontSee("hidden-reference").AssertDontSee(inv.Token).AssertDontSee(*s.buyer.Email)
	s.guest.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "private_note": "hidden-reference", "token": inv.Token})
}

func TestMCPRejectsUnknownArgumentsAndInvalidFilters(t *testing.T) {
	o := newAPIOwner(t)
	api := mcpClient(t, o.web, o.account)
	for _, tc := range []struct {
		name  string
		args  map[string]any
		error string
	}{
		{"get_company_context", map[string]any{"account_id": o.account.ID}, `validating "arguments": validating root: unexpected additional properties ["account_id"]`},
		{"get_invoice", map[string]any{}, `validating "arguments": validating root: required: missing properties: ["id"]`},
		{"list_invoices", map[string]any{"due_from": "2026-02-31"}, "INVALID_DUE_FROM. Check due_from."},
		{"list_invoices", map[string]any{"page": -1}, "INVALID_PAGE. Check page."},
		{"find_contacts", map[string]any{"query": "   "}, "INVALID_CONTACT_QUERY. Check query."},
	} {
		mcpCall(t, api, tc.name, tc.args).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", tc.error).AssertJSONMissingPath("result.structuredContent")
	}
}

func TestMCPReportsPartialPaymentsInTheDocumentCurrency(t *testing.T) {
	for _, tc := range []struct{ country, currency, total, paid, remaining string }{
		{"CZ", "CZK", "3.07", "1.01", "2.06"},
		{"DE", "EUR", "3.07", "1.01", "2.06"},
		{"US", "USD", "3.07", "1.01", "2.06"},
		{"JP", "JPY", "307", "101", "206"},
		{"KW", "KWD", "0.307", "0.101", "0.206"},
	} {
		t.Run(tc.currency, func(t *testing.T) {
			s := newInvoicesAPI(t)
			api := mcpClient(t, s.web, s.account)
			companyIn(t, s.web, s.account, tc.country)
			bank := newBankAccount(s.web, tc.currency)
			inv := s.create(t, map[string]any{"currency": tc.currency, "lines": []any{line("Service", "1", tc.total, "0")}})
			s.api.PostJSON(s.on(inv.ID, "/payments"), map[string]any{"amount": tc.paid, "bank_account_id": bank.ID}).AssertCreated().AssertJSONPath("remaining", tc.remaining)
			mcpCall(t, api, "get_company_context", map[string]any{}).AssertJSONPath("result.structuredContent.country", tc.country).
				AssertJSONPath("result.structuredContent.currency", tc.currency).AssertJSONPath("result.structuredContent.time_zone", models.CompanyDefaults[tc.country].TimeZone).
				AssertJSONPath("result.structuredContent.today", "2026-11-05").AssertJSONCount("result.structuredContent", 6).
				AssertJSONPath("result.structuredContent.identity_types.CZ.0.key", "cz-ico")
			expected := map[string]any{"id": inv.ID, "currency": tc.currency, "total": tc.total, "paid_amount": tc.paid, "remaining": tc.remaining}
			mcpCall(t, api, "get_invoice", map[string]any{"id": inv.ID}).AssertJSON(map[string]any{"result": map[string]any{"structuredContent": expected}})
			mcpCall(t, api, "list_invoices", map[string]any{"number": *inv.Number}).AssertJSON(map[string]any{"result": map[string]any{"structuredContent": map[string]any{"invoices": []any{expected}}}})
			s.guest.AssertDatabaseCount("invoice_payments", 1)
			s.guest.AssertDatabaseCount("bank_movements", 1)
		})
	}
}

func TestMCPContactPagesKeepStableOrderAcrossDuplicateNames(t *testing.T) {
	o := newAPIOwner(t)
	api := mcpClient(t, o.web, o.account)
	apiContact(o, "Atlas", func(c *models.Contact) { c.Archived = true })
	for range 25 {
		apiContact(o, "Atlas")
	}
	last := apiContact(o, "Atlas")
	mcpCall(t, api, "find_contacts", map[string]any{"query": "Atlas"}).
		AssertJSONCount("result.structuredContent.contacts", 25).AssertJSONPath("result.structuredContent.has_more", true).
		AssertJSONPath("result.structuredContent.page", 1)
	mcpCall(t, api, "find_contacts", map[string]any{"query": "Atlas", "page": 2}).
		AssertJSONCount("result.structuredContent.contacts", 1).AssertJSONPath("result.structuredContent.has_more", false).
		AssertJSONPath("result.structuredContent.contacts.0.id", last.ID)
}

func TestMCPPreservesAdvancesAndSignedCorrectionBalances(t *testing.T) {
	s := newInvoicesAPI(t)
	api := mcpClient(t, s.web, s.account)
	becomeVatPayer(t, s.web)
	lines := []any{line("Service", "1", "100", "21")}
	p := s.create(t, map[string]any{"document_type": "proforma", "proforma_followup": "none", "lines": lines})
	s.api.PostJSON(s.on(p.ID, "/payments"), map[string]any{"paid_on": "2026-11-03", "amount": "60"}).AssertCreated()
	final := s.create(t, map[string]any{"proforma_id": p.ID, "issued_on": "2026-11-05", "lines": lines})
	mcpCall(t, api, "get_invoice", map[string]any{"id": final.ID}).
		AssertJSONPath("result.structuredContent.total", "121.00").AssertJSONPath("result.structuredContent.advances_total", "60.00").
		AssertJSONPath("result.structuredContent.remaining", "61.00")
	original := s.create(t, map[string]any{"lines": lines})
	correction := s.create(t, map[string]any{"document_type": "correction", "note": "Service refund", "corrected_invoice_id": original.ID, "lines": []any{line("Service", "-1", "100", "21")}})
	mcpCall(t, api, "get_invoice", map[string]any{"id": correction.ID}).
		AssertJSONPath("result.structuredContent.document_type", "correction").AssertJSONPath("result.structuredContent.remaining", "-121.00")
}

func TestMCPOverdueInvoicesChangeAtCompanyMidnight(t *testing.T) {
	s := newInvoicesAPI(t)
	s.guest.TravelTo(moment(t, "2026-11-03T22:59:59Z"))
	inv := s.create(t, map[string]any{"due": 1})
	api := mcpClient(t, s.web, s.account)
	overdue := func() *webtest.Response { return mcpCall(t, api, "list_invoices", map[string]any{"status": "overdue"}) }
	overdue().AssertJSONCount("result.structuredContent.invoices", 0)
	s.guest.TravelTo(moment(t, "2026-11-03T23:00:00Z"))
	overdue().AssertJSONCount("result.structuredContent.invoices", 1).
		AssertJSONPath("result.structuredContent.invoices.0.id", inv.ID).
		AssertJSONPath("result.structuredContent.invoices.0.due_on", "2026-11-03").
		AssertJSONPath("result.structuredContent.invoices.0.remaining", inv.Total)
}
