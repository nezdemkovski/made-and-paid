package feature_test

import "testing"

func TestHistoricalDeductionIsStable(t *testing.T) {
	c, _ := ownerClient(t)
	c.TravelTo(day(t, "2026-12-20"))
	becomeVatPayer(t, c)
	setFilingTaxOffice(t, c)
	b := addContact(t, c, map[string]any{"name": "Supplier", "vat_no": "CZ25596641", "identities": ico("25596641")})
	record(t, c, expenseForm(b.ID, map[string]any{"issued_on": "2026-11-02", "lines": []any{line("X", "1", "20000", "21")}}))
	if got := vatPeriods(c, "2026")["11m"].Deduction; got != "4200.00" {
		t.Fatalf("November deduction %s, want 4200.00", got)
	}
	saveCompany(t, c, map[string]any{"vat_mode": "identified_person"})
	if got := vatPeriods(c, "2026")["11m"].Deduction; got != "4200.00" {
		t.Fatalf("November deduction %s, want 4200.00", got)
	}
	ret := vatFile(t, c, "/vat-statements/2026/vat-return?period=11m", "DPH-2026-11.xml")
	assertContains(t, ret, `typ_platce="P"`, `odp_tuz23_nar="4200"`)
}

func TestSingleEntryRecognizesPartialPayment(t *testing.T) {
	c, _ := ownerClient(t)
	c.TravelTo(day(t, "2026-11-20"))
	submit(t, c, "PUT", "/settings/taxes/profile", taxSettingsForm(map[string]any{"accounting_type": "single_entry", "flat_rate": nil})).AssertRedirect("/settings/taxes/profile").AssertFlash("toast.code", "TAX_SETTINGS_SAVED")
	e := record(t, c, expenseForm(asseco(t, c).ID, nil))
	onExpense(t, c, "POST", e.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "400"}, "PAYMENT_RECORDED")
	reportPage(c, "?year=2026&basis=paid").AssertProp("report.totals.expenses", "400.00")
	taxesPage(c, "?year=2026").LoadDeferredProps().AssertProp("estimate.expenses", "400.00")
	c.TravelTo(day(t, "2027-01-10"))
	onExpense(t, c, "POST", e.ID, "/payments", map[string]any{"paid_on": "2027-01-05", "amount": "600"}, "PAYMENT_RECORDED")
	taxesPage(c, "?year=2026").LoadDeferredProps().AssertProp("estimate.expenses", "400.00")
	taxesPage(c, "?year=2027").LoadDeferredProps().AssertProp("estimate.expenses", "600.00")
	fx := record(t, c, expenseForm(asseco(t, c).ID, map[string]any{"currency": "EUR", "exchange_rate": "25"}))
	onExpense(t, c, "POST", fx.ID, "/payments", map[string]any{"paid_on": "2027-01-06", "amount": "5", "local_amount": "126.25"}, "PAYMENT_RECORDED")
	taxesPage(c, "?year=2027").LoadDeferredProps().AssertProp("estimate.expenses", "726.25")
}
