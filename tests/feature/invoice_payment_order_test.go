package feature_test

import "testing"

func TestSettlementRetainsPaymentOrderAfterChangingTheIssueDate(t *testing.T) {
	for _, source := range []string{"proforma", "documents"} {
		t.Run(source, func(t *testing.T) {
			s := newInvoicesAPI(t)
			becomeVatPayer(t, s.web)
			lines := []any{line("Work", "1", "200", "21")}
			p := s.create(t, map[string]any{"document_type": "proforma", "proforma_followup": "none", "lines": lines})
			path := s.on(p.ID, "/payments")
			var ids []int64
			for i, on := range []string{"2026-11-03", "2026-11-04"} {
				paid := s.api.PostJSON(path, map[string]any{"paid_on": on, "amount": "121", "mark_as_paid": false}).AssertCreated().JSON[paymentsView]()
				doc := s.api.PostJSON(path+"/"+itoa(paid.Payments[i].ID)+"/tax-document", nil).AssertCreated().JSON[invoiceView]()
				ids = append(ids, doc.ID)
			}
			s.api.PatchJSON(s.on(ids[0], ""), map[string]any{"issued_on": "2026-11-06"}).AssertOK().AssertJSONPath("issued_on", "2026-11-06")
			fields := map[string]any{"issued_on": "2026-11-07", "lines": lines}
			if source == "proforma" {
				fields["proforma_id"] = p.ID
			} else {
				fields["tax_document_ids"] = ids
			}
			final := s.create(t, fields)
			invoicePage(s.web, final.ID).AssertProp("invoice.advances.0.invoice_id", ids[0]).AssertProp("invoice.advances.1.invoice_id", ids[1])
		})
	}
}
