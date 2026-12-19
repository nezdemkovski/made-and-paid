package feature_test

import (
	"net/http"
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
)

func clientWithInvoices(t *testing.T, client *laraveltest.Client) (string, invoiceView, invoiceView) {
	t.Helper()
	name := "Hledaný klient"
	buyer := addContact(t, client, map[string]any{"name": name, "country": "SK", "identities": partyIdentity("sk-ico", "12345679")})
	paid := issue(t, client, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-12-01", "note": "Projekt Orion", "lines": []any{line("Analýza", "1", "5000", "0")}}))
	open := issue(t, client, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-10-20", "lines": []any{line("Analýza", "1", "1000", "0")}}))
	onInvoice(t, client, http.MethodPost, paid.ID, "/paid", nil)
	issue(t, client, invoiceForm(asseco(t, client).ID, nil))
	return name, paid, open
}

func assertListed(t *testing.T, res *webtest.Response, prop string, want ...int64) {
	t.Helper()
	if got := listIDs(res, prop); !slices.Equal(got, want) {
		t.Errorf("listed %v, want %v", got, want)
	}
}

func TestTheInvoiceListFindsByTextStatusAmountDateAndCountry(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	name, paid, open := clientWithInvoices(t, client)
	q := "?q=" + url.QueryEscape(name)
	found := func(query string, want ...int64) {
		t.Helper()
		assertListed(t, invoiceList(client, query), "invoices.data", want...)
	}

	found(q+"&statuses[]=paid", paid.ID)
	found(q+"&amount_to=2000", open.ID)
	found(q+"&date_from=2026-11-26", paid.ID)
	found(q + "&date_to=2026-11-30&date_basis=paid")
	found(q+"&statuses[]=overdue", open.ID)
	found("?countries[]=SK", paid.ID, open.ID)
	found(q+"&statuses[]=overdue&statuses[]=paid", paid.ID, open.ID)
	found("?q=Anal%C3%BDza&lock=unlocked&documents[]=invoice", paid.ID, open.ID)
	found("?q=12345679", paid.ID, open.ID)
	found("?q=Orion", paid.ID)
	found("?q=%25")
	invoiceList(client, "").AssertProp("invoices.total", 3).AssertProp("moreOptions.statuses.2", "overdue")
}

func TestTheEstimateListFindsOrderedOnes(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	ordered := offer(t, client, estimateForm(buyer.ID, nil))
	offer(t, client, estimateForm(buyer.ID, nil))
	submit(t, client, http.MethodPost, "/estimates/"+itoa(ordered.ID)+"/order", nil)

	assertListed(t, estimateList(client, "?q="+url.QueryEscape(*ordered.Number)+"&statuses[]=ordered"), "estimates.data", ordered.ID)
	assertListed(t, estimateList(client, "?statuses[]=ordered&attachment=with"), "estimates.data")
}

func TestTheExpenseListFindsByTypeDeductibilityReceivedDateAndPaidAmount(t *testing.T) {
	client, _ := inboxOwner(t)
	client.TravelTo(day(t, "2026-12-03"))
	supplier := asseco(t, client)
	text := "Účtenka hledání"
	make := func(overrides map[string]any) expenseView {
		form := expenseForm(supplier.ID, map[string]any{"description": text, "lines": []any{line(text, "1", "500", "0")}})
		for k, v := range overrides {
			form[k] = v
		}
		return record(t, client, form)
	}
	receipt := make(map[string]any{"document_type": "bill", "tax_deductible": false, "received_on": "2026-02-10"})
	invoice := make(map[string]any{"received_on": "2026-12-01"})
	paid := make(nil)
	onExpense(t, client, http.MethodPost, invoice.ID, "/payments", map[string]any{"paid_on": "2026-12-02", "amount": "200", "mark_as_paid": false}, "PAYMENT_RECORDED")
	submit(t, client, http.MethodPost, "/expenses/"+itoa(paid.ID)+"/paid", nil)
	attach(client, "/expenses/"+itoa(paid.ID)+"/attachments", "uctenka.pdf", pdf)
	q := "?q=" + url.QueryEscape(text) + "&sort=number&order=asc"
	found := func(query string, want ...int64) {
		t.Helper()
		assertListed(t, expenseList(client, query), "expenses.data", want...)
	}

	found(q+"&statuses[]=open&statuses[]=overdue", receipt.ID, invoice.ID)
	found(q+"&documents[]=bill&tax_deductible=no", receipt.ID)
	found(q+"&date_basis=received&date_from=2026-02-01&date_to=2026-02-28", receipt.ID)
	found(q+"&paid_amount=less", invoice.ID)
	found(q+"&attachment=without", receipt.ID, invoice.ID)
	found(q+"&attachment=with", paid.ID)
	expenseList(client, q).AssertProp("expenses.total", 3).AssertProp("moreOptions.documents", []any{"invoice", "bill", "other"})
}

func TestTheQuickSearchShowsWhatTheMembersSectionsAllow(t *testing.T) {
	client, account := ownerClient(t)
	buyer := addContact(t, client, map[string]any{"name": "Rychlý odběratel"})
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"tags": []string{"Brno"}, "lines": []any{line("Rychlá práce", "1", "100", "0")}}))
	e := record(t, client, expenseForm(buyer.ID, map[string]any{"description": "Rychlý nákup", "tags": []string{"Praha"}}))
	est := offer(t, client, estimateForm(buyer.ID, map[string]any{"tags": []string{"Zlín"}, "lines": []any{line("Rychlý návrh", "1", "100", "0")}}))
	client.Get("/search?q=Rychl").AssertOK().AssertProp("results.invoices.0.tags.0.name", "Brno").
		AssertProp("results.expenses.0.tags.0.name", "Praha").AssertProp("results.estimates.0.id", est.ID).
		AssertProp("results.estimates.0.tags.0.name", "Zlín")
	submit(t, client, http.MethodDelete, "/estimates/"+itoa(est.ID), nil).AssertOK()

	page := client.Get("/search?q=Rychl").AssertOK().AssertInertia("Search/Index").AssertProp("q", "Rychl").
		AssertProp("results.invoices.0.id", inv.ID).AssertProp("results.expenses.0.id", e.ID).AssertProp("results.contacts.0.name", "Rychlý odběratel")
	if estimates := page.Prop[[]any]("results.estimates"); len(estimates) != 0 {
		t.Errorf("estimates %v", estimates)
	}
	client.Get("/search?q=R").AssertProp("results.invoices", []any{}).AssertProp("results.contacts", []any{})
	client.WithHeader("Accept", "application/json").Get("/search?q=Rychl").AssertOK().
		AssertJSONPath("invoices.0.id", inv.ID).AssertJSONPath("contacts.0.name", "Rychlý odběratel")

	user := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(user, models.RoleWrite)).State(onlySections(models.SectionInvoices)))
	writer := client.ActingAs(&user)
	writer.Get("/search?q=Rychl").AssertOK().AssertProp("results.invoices.0.id", inv.ID).
		AssertProp("results.expenses", []any{}).AssertProp("results.contacts.0.name", "Rychlý odběratel")
	assertErrorPage(writer.Get("/expenses"), http.StatusForbidden)
	writer.Get("/invoices").AssertOK()
}

func TestAnotherAccountsDocumentsAreNeverFound(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	clientWithInvoices(t, client)
	record(t, client, expenseForm(asseco(t, client).ID, nil))

	other := stranger(client)
	for _, kind := range []string{"invoices", "estimates", "expenses"} {
		other.Get("/"+kind+"?q=Hledan").AssertOK().AssertProp(kind+".total", 0)
	}
	other.Get("/search?q=Hledan").AssertProp("results.invoices", []any{}).AssertProp("results.contacts", []any{})
}

func TestAttachmentFiltersOnlyCountFilesOfTheDocumentCompany(t *testing.T) {
	client, _ := ownerClient(t)
	contact := asseco(t, client)
	estimate := offer(t, client, estimateForm(contact.ID, nil))
	expense := record(t, client, expenseForm(contact.ID, nil))
	other := foreignOf(client)
	for _, file := range []models.File{
		{AccountID: other.ID, Name: "estimate.pdf", MimeType: "application/pdf", Path: "other/estimate.pdf", EstimateID: &estimate.ID},
		{AccountID: other.ID, Name: "expense.pdf", MimeType: "application/pdf", Path: "other/expense.pdf", ExpenseID: &expense.ID},
	} {
		if err := model.Create(client.Context(), &file); err != nil {
			t.Fatal(err)
		}
	}
	estimateList(client, "?attachment=with").AssertPropCount("estimates.data", 0)
	estimateList(client, "?attachment=without").AssertProp("estimates.data.0.id", estimate.ID)
	expenseList(client, "?attachment=with").AssertPropCount("expenses.data", 0)
	expenseList(client, "?attachment=without").AssertProp("expenses.data.0.id", expense.ID)
}
