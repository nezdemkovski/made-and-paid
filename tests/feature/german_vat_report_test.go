package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"

	"app/models"
)

func TestGermanIssuedDocumentsKeepVATFieldsAcrossAChangeOfPayerStatus(t *testing.T) {
	c, a := ownerClient(t)
	buyer := germanCompany(t, c, a)
	sale := invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "vat_turnover_class": "domestic_excluded", "lines": []any{line("Asset", "1", "100", "0")}})
	i := issue(t, c, sale)
	if _, err := db.Table("companies").WhereEq("account_id", a.ID).Update(c.Context(), db.Values{"vat_no": "DE111111125", "vat_mode": models.VatModeVatPayer}); err != nil {
		t.Fatal(err)
	}
	expense := expenseForm(buyer.ID, map[string]any{"currency": "EUR", "received_on": "2026-12-02", "vat_deduction_percent": 50, "lines": []any{line("Equipment", "1", "100", "19")}})
	e := record(t, c, expense)
	sale["note"] = "Updated sale"
	onInvoice(t, c, http.MethodPut, i.ID, "", sale).AssertValid()
	c.AssertDatabaseHas("invoices", db.Values{"id": i.ID, "note": "Updated sale", "vat_turnover_class": "domestic_excluded"})
	companyIn(t, c, a, "DE")
	expense["description"] = "Updated expense"
	path := "/expenses/" + itoa(e.ID)
	lookUpOnForm(c, path+"/edit", "preview", expense).AssertProp("preview.total", "119.00")
	c.Get("/expenses/create?duplicate_of=" + itoa(e.ID)).AssertOK().AssertPropMissing("values.vat_deduction_percent")
	submit(t, c, http.MethodPut, path, expense).AssertRedirect(path).AssertValid()
	c.AssertDatabaseHas("expenses", db.Values{"id": e.ID, "description": "Updated expense", "vat_payer": true, "vat_deduction_percent": 50})
}

func TestGermanDraftDropsAnUnavailableDeductionBeforeEditing(t *testing.T) {
	c, a := ownerClient(t)
	supplier := germanCompany(t, c, a)
	if _, err := db.Table("companies").WhereEq("account_id", a.ID).Update(c.Context(), db.Values{"vat_no": "DE111111125", "vat_mode": models.VatModeVatPayer}); err != nil {
		t.Fatal(err)
	}
	form := expenseForm(supplier.ID, map[string]any{"currency": "EUR", "received_on": "2026-12-02", "draft": true, "vat_deduction_percent": 50, "lines": []any{line("Equipment", "1", "100", "19")}})
	draft := record(t, c, form)
	path := "/expenses/" + itoa(draft.ID)
	c.Get(path+"/edit").AssertOK().AssertProp("values.vat_deduction_percent", 50)
	companyIn(t, c, a, "DE")
	c.Get(path + "/edit").AssertOK().AssertPropMissing("values.vat_deduction_percent")
	c.AssertDatabaseHas("expenses", db.Values{"id": draft.ID, "draft": true, "vat_deduction_percent": 50})
	api := mcpClient(t, c, a)
	mcpConfirmed(t, api, c, "update_expense", map[string]any{"expense_id": draft.ID, "original_number": "DE-2"}).AssertJSONPath("result.structuredContent.id", draft.ID)
	c.AssertDatabaseHas("expenses", db.Values{"id": draft.ID, "draft": true, "original_number": "DE-2", "vat_deduction_percent": nil})
	delete(form, "vat_deduction_percent")
	form["draft"] = false
	submit(t, c, http.MethodPut, path, form).AssertRedirect(path).AssertValid()
	c.AssertDatabaseHas("expenses", db.Values{"id": draft.ID, "draft": false, "vat_payer": false, "vat_deduction_percent": nil})
}

func TestGermanDraftDropsTurnoverExclusionAfterVATRegistration(t *testing.T) {
	s := newInvoicesAPI(t)
	c, a := s.web, s.account
	buyer := germanCompany(t, c, a)
	form := invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "draft": true, "vat_turnover_class": "domestic_excluded", "lines": []any{line("Asset", "1", "100", "0")}})
	edit := issue(t, c, form)
	partial := issue(t, c, form)
	final := issue(t, c, form)
	path := "/invoices/" + itoa(edit.ID)
	c.Get(path+"/edit").AssertOK().AssertProp("values.vat_turnover_class", "domestic_excluded")
	if _, err := db.Table("companies").WhereEq("account_id", a.ID).Update(c.Context(), db.Values{"vat_no": "DE111111125", "vat_mode": models.VatModeVatPayer}); err != nil {
		t.Fatal(err)
	}
	c.Get(path + "/edit").AssertOK().AssertPropMissing("values.vat_turnover_class")
	c.AssertDatabaseHas("invoices", db.Values{"id": edit.ID, "vat_turnover_class": "domestic_excluded"})
	form["note"] = "Edited"
	submit(t, c, http.MethodPut, path, form).AssertValid().AssertRedirect(path)
	c.AssertDatabaseHas("invoices", db.Values{"id": edit.ID, "draft": true, "note": "Edited", "vat_turnover_class": nil})
	s.api.PatchJSON(s.on(partial.ID, ""), map[string]any{"note": "Updated"}).AssertOK()
	c.AssertDatabaseHas("invoices", db.Values{"id": partial.ID, "draft": true, "note": "Updated", "vat_turnover_class": nil})
	s.api.PatchJSON(s.on(final.ID, ""), map[string]any{"draft": false}).AssertOK()
	c.AssertDatabaseHas("invoices", db.Values{"id": final.ID, "draft": false, "vat_turnover_class": nil})
	assertAPIError(s.api.PatchJSON(s.on(partial.ID, ""), map[string]any{"vat_turnover_class": "domestic_excluded"}), http.StatusUnprocessableEntity, "COUNTRY_UNSUPPORTED")
	c.AssertDatabaseHas("invoices", db.Values{"id": partial.ID, "vat_turnover_class": nil})
}
