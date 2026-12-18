package feature_test

import "testing"

func TestPaidDateIsIndependentOfPaymentEntryOrder(t *testing.T) {
	for _, kind := range []string{"invoices", "expenses"} {
		for _, order := range []string{"chronological", "backfilled"} {
			t.Run(kind+"/"+order, func(t *testing.T) {
				s := newInvoicesAPI(t)
				form := map[string]any{"issued_on": "2025-12-01", "lines": []any{line("Service", "1", "1000", "0")}}
				var id int64
				if kind == "invoices" {
					id = s.create(t, form).ID
				} else {
					id = apiRecord(t, s.api, s.account, expenseForm(s.buyer.ID, form)).ID
				}
				path := s.path("/" + kind + "/" + itoa(id))
				dates := []string{"2025-12-31", "2026-01-02"}
				if order == "backfilled" {
					dates[0], dates[1] = dates[1], dates[0]
				}
				for _, day := range dates {
					s.api.PostJSON(path+"/payments", map[string]any{"paid_on": day, "amount": "500"}).AssertCreated()
				}
				s.api.Get(path).AssertOK().AssertJSONPath("status", "paid").AssertJSONPath("remaining", "0.00").AssertJSONPath("paid_on", "2026-01-02")
				field := "income"
				if kind == "expenses" {
					field = "expenses"
				}
				for _, year := range []string{"2025", "2026"} {
					reportPage(s.web, "?basis=paid&year="+year).AssertProp("report.totals."+field, "500.00")
				}
			})
		}
	}
}

func TestPaymentDateFollowsTheRemainingPayments(t *testing.T) {
	for _, kind := range []string{"invoices", "expenses"} {
		t.Run(kind, func(t *testing.T) {
			s := newInvoicesAPI(t)
			form := map[string]any{"issued_on": "2025-12-01", "lines": []any{line("Service", "1", "1000", "0")}}
			var id int64
			if kind == "invoices" {
				id = s.create(t, form).ID
			} else {
				id = apiRecord(t, s.api, s.account, expenseForm(s.buyer.ID, form)).ID
			}
			path := s.path("/" + kind + "/" + itoa(id))
			s.api.PostJSON(path+"/payments", map[string]any{"paid_on": "2026-01-02", "amount": "500"}).AssertCreated()
			s.api.PostJSON(path+"/payments", map[string]any{"paid_on": "2025-12-31", "amount": "600"}).AssertCreated()
			paid := s.api.Get(path).AssertOK().AssertJSONCount("payments", 2).JSON[paymentsView]()
			s.api.PatchJSON(path, map[string]any{"lines": []any{line("Service", "1", "600", "0")}}).AssertOK().AssertJSONPath("status", "paid").AssertJSONPath("paid_on", "2025-12-31")
			s.api.Delete(path + "/payments/" + itoa(paid.Payments[1].ID)).AssertNoContent()
			s.api.Get(path).AssertOK().AssertJSONPath("status", "paid").AssertJSONPath("paid_on", "2025-12-31")
			s.api.PatchJSON(path, map[string]any{"lines": []any{line("Service", "1", "700", "0")}}).AssertOK().AssertJSONPath("status", "open").AssertJSONPath("paid_on", nil)
		})
	}
}

func TestBackfilledProformaIssuesTheFinalOnCompletion(t *testing.T) {
	c, _ := ownerClient(t)
	p := proforma(t, c, asseco(t, c), "final_invoice_paid", []any{line("Deposit", "1", "1000", "0")})
	for _, day := range []string{"2024-10-15", "2024-10-12"} {
		onInvoice(t, c, "POST", p.ID, "/payments", map[string]any{"paid_on": day, "amount": "500"})
	}
	invoicePage(c, p.ID).AssertProp("invoice.paid_on", "2024-10-15")
	finals := related(t, c, p.ID, "invoice")
	if len(finals) != 1 {
		t.Fatalf("final invoices: %v", finals)
	}
	invoicePage(c, finals[0]).AssertProp("invoice.issued_on", "2024-10-15").AssertProp("invoice.paid_on", "2024-10-15")
}
