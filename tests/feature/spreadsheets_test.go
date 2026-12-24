package feature_test

import (
	"net/http"
	"strings"
	"testing"
)

func TestTheYearsStatisticsDownloadAsASpreadsheet(t *testing.T) {
	client, _ := ownerClient(t)
	preferCzechNotices(t, client)
	client.TravelTo(day(t, "2026-12-03"))
	issue(t, client, invoiceForm(asseco(t, client).ID, map[string]any{"lines": []any{line("Vývoj", "1", "1500", "0")}}))

	sheet := zipped(t, client.Get("/reports/sheet?year=2026").AssertOK().
		AssertHeader("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet").
		AssertHeader("Content-Disposition", `attachment; filename="statistiky-2026-months.xlsx"`).Body)
	assertContains(t, sheet["xl/workbook.xml"], `<sheet name="Statistiky 2026"`)
	assertContains(t, sheet["xl/worksheets/sheet1.xml"], "Období", "Meziročně (%)", "Listopad 2026", "<v>1500.00</v>", "Celkem")

	english := zipped(t, client.Get("/reports/sheet?year=2026&period=quarters&basis=paid&lang=en").AssertOK().
		AssertHeader("Content-Disposition", `attachment; filename="statistics-2026-quarters-paid.xlsx"`).Body)
	assertContains(t, english["xl/worksheets/sheet1.xml"], "Revenue", "Q4 2026", "Total")

	austrian := zipped(t, client.Get("/reports/sheet?year=2026&period=quarters&lang=de-AT").AssertOK().
		AssertHeader("Content-Disposition", `attachment; filename="auswertung-2026-quarters.xlsx"`).Body)
	assertContains(t, austrian["xl/workbook.xml"], `<sheet name="Auswertung 2026"`)
	assertContains(t, austrian["xl/worksheets/sheet1.xml"], "Vorjahresvergleich (%)", "4. Quartal 2026", "Gesamt")

	other := stranger(client)
	if body := zipped(t, other.Get("/reports/sheet?year=2026").AssertOK().Body)["xl/worksheets/sheet1.xml"]; strings.Contains(body, "1500.00") {
		t.Fatal("another account's invoice is in the statistics")
	}
}

func TestAnExpenseDownloadsAsIsdoc(t *testing.T) {
	client, _ := ownerClient(t)
	e := record(t, client, expenseForm(asseco(t, client).ID, map[string]any{"original_number": "FV-2026-77", "lines": []any{line("Nájem", "1", "1000", "0")}}))

	doc := client.Get("/expenses/"+itoa(e.ID)+"/isdoc").AssertOK().
		AssertHeader("Content-Disposition", `attachment; filename="`+*e.Number+`.isdoc"`).Body
	assertContains(t, doc, `<Invoice xmlns="http://isdoc.cz/namespace/2013" version="6.0.2">`, "<ID>FV-2026-77</ID>",
		"Asseco Central Europe, a.s.", "<PayableAmount>1000.00</PayableAmount>")
	assertErrorPage(stranger(client).Get("/expenses/"+itoa(e.ID)+"/isdoc"), http.StatusNotFound)
}

func TestCashVouchersSpellTheAmount(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	e := record(t, client, expenseForm(buyer.ID, map[string]any{"lines": []any{line("Papír", "1", "920.50", "0")}}))
	onExpense(t, client, http.MethodPost, e.ID, "/payments", map[string]any{"paid_on": "2026-11-02", "amount": "920.50", "bank_account_id": cashRegister(t, client).ID}, "PAYMENT_RECORDED")
	expensePage(client, e.ID).AssertPropMissing("cashVoucher").ReloadOnly("cashVoucher").
		AssertProp("cashVoucher.amount", "920.50").AssertProp("cashVoucher.date", "2026-11-02").
		AssertProp("cashVoucher.amount_in_words", "Devět set dvacet korun českých a 50 haléřů").
		AssertProp("cashVoucher.issuer.name", "Moje firma").AssertProp("cashVoucher.stamp", nil)

	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"language": "en", "lines": []any{line("Work", "1", "1", "0")}}))
	onInvoice(t, client, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2026-11-20", "amount": "1", "bank_account_id": cashRegister(t, client).ID})
	invoicePage(client, inv.ID).ReloadOnly("cashReceipt").AssertProp("cashReceipt.amount", "1.00").
		AssertProp("cashReceipt.amount_in_words", "One Czech crown").AssertProp("cashReceipt.date", "2026-11-20").
		AssertProp("cashReceipt.issuer.name", "Moje firma").AssertProp("cashReceipt.stamp", nil)

	becomeVatPayer(t, client)
	for language, words := range map[string]string{"cs": "Mínus tisíc pět set korun českých a 50 haléřů", "en": "Minus one thousand five hundred Czech crowns and 50/100"} {
		original := issue(t, client, invoiceForm(buyer.ID, map[string]any{"language": language, "lines": []any{line("Work", "1", "2000", "0")}}))
		refund := issue(t, client, invoiceForm(buyer.ID, map[string]any{"language": language, "document_type": "correction", "corrected_invoice_id": original.ID, "note": "Refund", "lines": []any{line("Work", "1", "-1500.50", "0")}}))
		onInvoice(t, client, http.MethodPost, refund.ID, "/payments", map[string]any{"paid_on": "2026-11-02", "amount": "-1500.50", "bank_account_id": cashRegister(t, client).ID})
		invoicePage(client, refund.ID).ReloadOnly("cashReceipt").AssertProp("cashReceipt.amount", "-1500.50").AssertProp("cashReceipt.amount_in_words", words)
	}
}

func TestRecurringExpensesDownloadAsASpreadsheet(t *testing.T) {
	client, _ := ownerClient(t)
	preferCzechNotices(t, client)
	client.TravelTo(day(t, "2026-12-03"))
	saveExpenseGenerator(t, client, expenseGeneratorForm(asseco(t, client).ID, map[string]any{"draft": true}))

	sheet := zipped(t, client.Get("/expense-generators/export").AssertOK().
		AssertHeader("Content-Disposition", `attachment; filename="pravidelne-naklady.xlsx"`).Body)
	assertContains(t, sheet["xl/workbook.xml"], `<sheet name="Pravidelné náklady"`)
	assertContains(t, sheet["xl/worksheets/sheet1.xml"], "Pronájem kanceláře", "Asseco Central Europe, a.s.", "Koncept", ">měsíc<", "<v>15000.00</v>")
	if strings.Contains(zipped(t, stranger(client).Get("/expense-generators/export").AssertOK().Body)["xl/worksheets/sheet1.xml"], "Pronájem") {
		t.Fatal("another account's recurring expense is exported")
	}
}

func TestLargeCashVoucher(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	e := record(t, client, expenseForm(buyer.ID, map[string]any{"lines": []any{line("Paper", "1000", "1000000", "0")}}))
	onExpense(t, client, http.MethodPost, e.ID, "/payments", map[string]any{"paid_on": "2026-11-02", "amount": "1000000000", "bank_account_id": cashRegister(t, client).ID}, "PAYMENT_RECORDED")
	expensePage(client, e.ID).ReloadOnly("cashVoucher").AssertProp("cashVoucher.amount", "1000000000.00").AssertProp("cashVoucher.amount_in_words", "Miliarda korun českých")

	for language, words := range map[string]string{"cs": "Dvě miliardy jedna korun českých a 50 haléřů", "sk": ""} {
		inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"language": language, "lines": []any{line("Work", "2000", "1000000", "0"), line("Extra", "1", "1.50", "0")}}))
		onInvoice(t, client, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2026-11-02", "amount": "2000000001.50", "bank_account_id": cashRegister(t, client).ID})
		invoicePage(client, inv.ID).ReloadOnly("cashReceipt").AssertProp("cashReceipt.amount", "2000000001.50").AssertProp("cashReceipt.amount_in_words", words)
	}
}
