package feature_test

import (
	"strings"
	"testing"
)

func TestRankingsUseOpenDocumentValues(t *testing.T) {
	c, _ := ownerClient(t)
	c.TravelTo(day(t, "2026-12-20"))
	b := asseco(t, c)
	i := issue(t, c, invoiceForm(b.ID, map[string]any{"lines": []any{line("Work", "1", "1000", "0")}}))
	e := record(t, c, expenseForm(b.ID, nil))
	payment := map[string]any{"paid_on": "2026-11-05", "amount": "900"}
	onInvoice(t, c, "POST", i.ID, "/payments", payment).AssertProp("invoice.remaining", "100.00")
	onExpense(t, c, "POST", e.ID, "/payments", payment, "PAYMENT_RECORDED").AssertProp("expense.remaining", "100.00")
	page := c.Get("/reports/rankings?year=2026").AssertOK()
	for _, kind := range []string{"debtors", "creditors"} {
		rows := page.Prop[[]rankingRow]("rankings." + kind)
		if len(rows) != 1 || rows[0].Amount != "1000.00" {
			t.Errorf("%s: want one open document worth 1000.00, got %+v", kind, rows)
		}
	}
}

func TestHistoricalRateInVATWorkbook(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2024-02-13"))
	becomeVatPayer(t, client)
	setFilingTaxOffice(t, client)
	buyer := asseco(t, client)
	original := issue(t, client, invoiceForm(buyer.ID, map[string]any{
		"issued_on": "2023-12-15", "lines": []any{line("Service", "1", "20000", "15")},
	}))
	issue(t, client, invoiceForm(buyer.ID, map[string]any{
		"issued_on": "2024-01-05", "document_type": "correction", "corrected_invoice_id": original.ID,
		"note": "Cancelled service", "lines": []any{line("Service", "1", "-20000", "15")},
	}))
	sheet := zipped(t, client.Get("/vat-statements/2024/overview?period=1m").AssertOK().Body)["xl/worksheets/sheet1.xml"]
	assertContains(t, sheet, "<v>-20000.00</v>", "<v>-3000.00</v>")
	if !strings.Contains(sheet, "DPH 15 %") {
		t.Errorf("15%% correction missing its rate heading, 12%% heading present: %t", strings.Contains(sheet, "DPH 12 %"))
	}
}
