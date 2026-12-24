package feature_test

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"app/models"
)

func withBankAccount(client *laraveltest.Client) {
	client.Post("/settings/user/confirm-password", url.Values{"password": {factoryPassword}}).AssertValid()
	client.Post("/settings/bank-accounts", url.Values{"name": {"Fio"}, "currency": {"CZK"}, "number": {"2001234567/2010"}, "iban": {"CZ4720100000002001234567"}}).
		AssertRedirect("/settings/bank-accounts").AssertValid()
}

func TestAVatPayersInvoiceAsIsdocAndPeppol(t *testing.T) {
	client, _ := ownerClient(t)
	saveCompany(t, client, map[string]any{"identities": ico("87654326"), "vat_no": "CZ87654326", "street": "Dlouhá 12", "city": "Praha", "zip": "110 00"})
	withBankAccount(client)
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"order_number": "OBJ-42", "lines": []any{line("Služba A", "3", "1000", "21"), line("Služba B", "2", "250.555", "12")}}))

	isdoc := string(client.Get("/invoices/"+itoa(inv.ID)+"/exports/isdoc").AssertOK().
		AssertHeader("Content-Type", "application/xml; charset=utf-8").
		AssertHeader("Content-Disposition", `attachment; filename="2026-0001.isdoc"`).Body)
	for _, want := range []string{
		"<DocumentType>1</DocumentType>", "<ID>2026-0001</ID>", "<IssueDate>2026-11-02</IssueDate>", "<TaxPointDate>2026-11-02</TaxPointDate>",
		"Nová firma s.r.o.", "<StreetName>Dlouhá</StreetName>", "87654326", "CZ87654326", "Asseco Central Europe, a.s.", "24680133", "CZ24680133",
		"<TaxAmount>690.13</TaxAmount>", "<TaxInclusiveAmount>4191.24</TaxInclusiveAmount>", "<PayableAmount>4191.24</PayableAmount>",
		"<VariableSymbol>20260001</VariableSymbol>", "2001234567", "CZ4720100000002001234567",
		"<ExternalOrderID>OBJ-42</ExternalOrderID>",
	} {
		if !strings.Contains(isdoc, want) {
			t.Errorf("the ISDOC lacks %s", want)
		}
	}

	peppol := string(client.Get("/invoices/"+itoa(inv.ID)+"/exports/peppol-ubl").AssertOK().
		AssertHeader("Content-Disposition", `attachment; filename="2026-0001-ubl.xml"`).Body)
	for _, want := range []string{
		"<cbc:ID>2026-0001</cbc:ID>", "Asseco Central Europe, a.s.", "OBJ-42", `<cbc:PayableAmount currencyID="CZK">4191.24</cbc:PayableAmount>`,
	} {
		if !strings.Contains(peppol, want) {
			t.Errorf("the Peppol UBL lacks %s", want)
		}
	}
	legal := regexp.MustCompile(`<cac:AccountingCustomerParty>(?s:.*)<cac:PartyLegalEntity>\s*<cbc:RegistrationName>Asseco Central Europe, a.s.</cbc:RegistrationName>\s*<cbc:CompanyID>24680133</cbc:CompanyID>`)
	if !legal.MatchString(peppol) {
		t.Error("the Peppol UBL lacks the client's registration number as its legal entity ID")
	}

	client.GetJSON("/invoices/"+itoa(inv.ID)+"/exports/pdf").AssertNotFound().AssertJSONPath("code", "FORMAT_NOT_FOUND")
}

func TestAnEInvoiceTakesTheAddressAddedToTheContactAfterIssue(t *testing.T) {
	client, _ := ownerClient(t)
	saveCompany(t, client, map[string]any{"identities": ico("87654326"), "vat_no": "CZ87654326", "street": "Dlouhá 12", "city": "Praha", "zip": "110 00"})
	buyer := addContact(t, client, map[string]any{"name": "Bez adresy"})
	inv := issue(t, client, invoiceForm(buyer.ID, nil))
	path := "/invoices/" + itoa(inv.ID) + "/exports/peppol-ubl"
	client.GetJSON(path).AssertUnprocessable().AssertJSONPath("faults", []any{"CONTACT_ADDRESS_REQUIRED"})

	submit(t, client, http.MethodPut, "/contacts/"+itoa(buyer.ID), map[string]any{"name": "Bez adresy", "street": "Nová 7", "city": "Brno", "zip": "602 00"}).
		AssertRedirect("/contacts/" + itoa(buyer.ID))
	peppol := string(client.Get(path).AssertOK().Body)
	for _, want := range []string{"<cbc:StreetName>Nová 7</cbc:StreetName>", "<cbc:CityName>Brno</cbc:CityName>"} {
		if !strings.Contains(peppol, want) {
			t.Errorf("the Peppol UBL lacks %s", want)
		}
	}
	client.Get("/invoices/" + itoa(inv.ID) + "/html").AssertOK().AssertDontSee("Nová 7")

	moved := addContact(t, client, map[string]any{"name": "Přestěhovaný"})
	movedPath := "/invoices/" + itoa(issue(t, client, invoiceForm(moved.ID, nil)).ID) + "/exports/peppol-ubl"
	submit(t, client, http.MethodPut, "/contacts/"+itoa(moved.ID), map[string]any{"name": "Přestěhovaný", "country": "SK", "street": "Hlavná 1", "city": "Košice", "zip": "040 01"}).
		AssertRedirect("/contacts/" + itoa(moved.ID))
	client.GetJSON(movedPath).AssertUnprocessable().AssertJSONPath("faults", []any{"CONTACT_ADDRESS_REQUIRED"})

	partial := addContact(t, client, map[string]any{"name": "Bez PSČ", "street": "Stará 3", "city": "Olomouc"})
	partialPath := "/invoices/" + itoa(issue(t, client, invoiceForm(partial.ID, nil)).ID) + "/exports/peppol-ubl"
	submit(t, client, http.MethodPut, "/contacts/"+itoa(partial.ID), map[string]any{"name": "Bez PSČ", "street": "Nová 9", "city": "Ostrava", "zip": "702 00"}).
		AssertRedirect("/contacts/" + itoa(partial.ID))
	partialPeppol := string(client.Get(partialPath).AssertOK().Body)
	for _, want := range []string{"<cbc:StreetName>Stará 3</cbc:StreetName>", "<cbc:CityName>Olomouc</cbc:CityName>"} {
		if !strings.Contains(partialPeppol, want) {
			t.Errorf("the Peppol UBL lacks the issued %s", want)
		}
	}
	for _, unwanted := range []string{"Nová 9", "Ostrava", "70200"} {
		if strings.Contains(partialPeppol, unwanted) {
			t.Errorf("the Peppol UBL mixes the current %s into the issued address", unwanted)
		}
	}
}

func TestAZeroRatedExportIsClassifiedInPeppol(t *testing.T) {
	client, _ := ownerClient(t)
	saveCompany(t, client, map[string]any{"identities": ico("87654326"), "vat_no": "CZ87654326", "street": "Dlouhá 12", "city": "Praha", "zip": "110 00"})
	withBankAccount(client)
	for _, tc := range []struct {
		name, country, vatNo, category, reason string
		treatment                              models.VatTreatment
	}{
		{"Acme Inc.", "US", "", "<cbc:ID>G</cbc:ID>", "VATEX-EU-G", models.VatExport},
		{"Muster GmbH", "DE", "DE123456788", "<cbc:ID>K</cbc:ID>", "VATEX-EU-IC", models.VatIntraCommunity},
	} {
		buyer := addContact(t, client, map[string]any{"name": tc.name, "country": tc.country, "vat_no": tc.vatNo, "street": "Main 1", "city": "Town", "zip": "12345"})
		goods := line("Zboží", "1", "1000", "0")
		goods["vat_treatment"] = tc.treatment
		inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"lines": []any{goods}}))
		peppol := string(client.Get("/invoices/" + itoa(inv.ID) + "/exports/peppol-ubl").AssertOK().Body)
		for _, want := range []string{tc.category, tc.reason, `<cbc:PayableAmount currencyID="CZK">1000.00</cbc:PayableAmount>`} {
			if !strings.Contains(peppol, want) {
				t.Errorf("%s: the Peppol UBL lacks %s", tc.country, want)
			}
		}
	}
}

func TestACorrectionsIsdocNamesTheCorrectedInvoice(t *testing.T) {
	client, _ := ownerClient(t)
	becomeVatPayer(t, client)
	buyer := asseco(t, client)
	original := issue(t, client, invoiceForm(buyer.ID, map[string]any{"number": "FA-2026-17", "issued_on": "2026-10-01", "lines": []any{line("Služba", "1", "1000", "21")}}))
	fix := issue(t, client, invoiceForm(buyer.ID, map[string]any{
		"document_type": "correction", "corrected_invoice_id": original.ID, "note": "Sleva po reklamaci", "lines": []any{line("Sleva", "1", "-100", "21")},
	}))

	isdoc := string(client.Get("/invoices/" + itoa(fix.ID) + "/exports/isdoc").AssertOK().Body)
	for _, want := range []string{"<DocumentType>2</DocumentType>", "<OriginalDocumentReferences>", "<OriginalDocumentReference>", "<ID>FA-2026-17</ID>", "<IssueDate>2026-10-01</IssueDate>", "<PayableAmount>121.00</PayableAmount>"} {
		if !strings.Contains(isdoc, want) {
			t.Errorf("the correction's ISDOC lacks %s", want)
		}
	}
}

func TestOrdinaryInvoicePaymentsDoNotChangeISDOCTotals(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"lines": []any{line("Služba", "1", "1000", "0")}}))
	onInvoice(t, client, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "400"})

	isdoc := string(client.Get("/invoices/" + itoa(inv.ID) + "/exports/isdoc").AssertOK().Body)
	for _, want := range []string{"<PaidDepositsAmount>0.00</PaidDepositsAmount>", "<PayableAmount>1000.00</PayableAmount>"} {
		if !strings.Contains(isdoc, want) {
			t.Errorf("the ISDOC lacks %s", want)
		}
	}
}

func TestOrdinaryExpensePaymentsDoNotChangeISDOCTotals(t *testing.T) {
	client, _ := ownerClient(t)
	supplier := asseco(t, client)
	expense := record(t, client, expenseForm(supplier.ID, nil))
	onExpense(t, client, http.MethodPost, expense.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "400"}, "PAYMENT_RECORDED").
		AssertProp("expense.remaining", "600.00")

	isdoc := string(client.Get("/expenses/" + itoa(expense.ID) + "/isdoc").AssertOK().Body)
	for _, want := range []string{"<PaidDepositsAmount>0.00</PaidDepositsAmount>", "<PayableAmount>1000.00</PayableAmount>"} {
		if !strings.Contains(isdoc, want) {
			t.Errorf("the ISDOC lacks %s", want)
		}
	}
}

func TestAnotherAccountsInvoiceCannotBeExported(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, nil))

	stranger(client).GetJSON("/invoices/"+itoa(inv.ID)+"/exports/isdoc").AssertNotFound().AssertJSONPath("code", "INVOICE_NOT_FOUND")
}
