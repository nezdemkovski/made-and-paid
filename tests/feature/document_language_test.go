package feature_test

import (
	"net/http"
	"testing"
)

func TestDocumentLanguageIsIndependentOfTheIssuerAndTheVisitor(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := emailedCustomer(t, client)
	cost := record(t, client, expenseForm(buyer.ID, map[string]any{"lines": []any{line("Paper", "1", "1", "0")}}))
	settings := documentsForm(map[string]any{"language": "en", "currency": "CZK", "round_total": false})
	submit(t, client, http.MethodPut, "/settings/documents", settings).AssertRedirect("/settings/documents")
	onExpense(t, client, http.MethodPost, cost.ID, "/payments", map[string]any{"paid_on": "2026-11-02", "amount": "1", "bank_account_id": cashRegister(t, client).ID}, "PAYMENT_RECORDED")
	expensePage(client, cost.ID).ReloadOnly("cashVoucher").
		AssertProp("cashVoucher.language", "en").AssertProp("cashVoucher.amount_in_words", "One Czech crown")

	invoice := issue(t, client, invoiceForm(buyer.ID, map[string]any{"language": "de"}))
	estimate := offer(t, client, estimateForm(buyer.ID, nil))
	settings["language"] = "cs"
	submit(t, client, http.MethodPut, "/settings/documents", settings).AssertRedirect("/settings/documents")
	visitor := client.NewBrowser()
	assertContains(t, visitor.Get("/public/invoices/"+invoice.Token+"/html").AssertOK().Body, `<html lang="de">`, "Lieferant")
	assertContains(t, visitor.Get("/public/estimates/"+estimate.Token+"/html").AssertOK().Body, `<html lang="en">`, "Supplier")
	invoicePage(client, invoice.ID).ReloadOnly("emailDraft").AssertProp("emailDraft.subject", "Rechnung Nr. #no#")
	estimatePage(client, estimate.ID).ReloadOnly("emailDraft").AssertProp("emailDraft.subject", "Estimate No. #no#")
}

func TestNewDocumentsRespectTheContactsLanguageAndKeepExplicitChoices(t *testing.T) {
	s := newInvoicesAPI(t)
	buyer := addContact(t, s.web, map[string]any{"name": "Customer", "country": "US", "language": "de"})
	foreign := addContact(t, stranger(s.web.NewBrowser()), map[string]any{"name": "Other customer", "language": "sk"})
	submit(t, s.web, http.MethodPut, "/settings/documents", documentsForm(map[string]any{"language": "en", "currency": "CZK"})).AssertRedirect("/settings/documents")
	for _, path := range []string{"/invoices", "/estimates"} {
		url := path + "/create?contact_id=" + itoa(buyer.ID)
		s.web.Get(url).AssertOK().AssertProp("values.language", "de")
		s.api.Get(s.path(url)).AssertOK().AssertJSONPath("language", "de")
		s.api.Get(s.path(path+"/create?contact_id="+itoa(foreign.ID))).AssertOK().AssertJSONPath("language", "en")
	}
	s.api.PostJSON(s.path("/invoices"), invoiceForm(buyer.ID, nil)).AssertCreated().AssertJSONPath("language", "de")
	s.api.PostJSON(s.path("/estimates"), estimateForm(buyer.ID, nil)).AssertCreated().AssertJSONPath("language", "de")

	invoice := s.create(t, map[string]any{"contact_id": buyer.ID, "language": "sk"})
	estimate := s.offer(t, map[string]any{"contact_id": buyer.ID, "language": "sk"})
	for _, path := range []string{s.on(invoice.ID, ""), s.onEstimate(estimate.ID, "")} {
		s.api.PatchJSON(path, map[string]any{"note": "Edited"}).AssertOK().AssertJSONPath("language", "sk")
	}
	s.api.Get(s.path("/invoices/create?from="+itoa(invoice.ID))).AssertOK().AssertJSONPath("language", "sk")
	s.api.Get(s.path("/estimates/create?from="+itoa(estimate.ID))).AssertOK().AssertJSONPath("language", "sk")
}
