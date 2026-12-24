package isdoc

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/pay"

	"app/support/tax/country"
	"app/support/tax/decimal"
	"app/support/tax/documents"
)

func exportInvoiceXML(t *testing.T, opts Options) string {
	t.Helper()
	data, err := Write(opts)
	if err != nil {
		t.Fatal(err)
	}
	validate(t, data)
	return string(data)
}

func parseInvoiceOptions(t *testing.T, input string) Options {
	t.Helper()
	inv, err := documents.Prepare([]byte(input), documents.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return Options{Invoice: inv}
}

func expectElements(t *testing.T, doc string, expected ...string) {
	t.Helper()
	for _, want := range expected {
		if !strings.Contains(doc, want) {
			t.Errorf("missing %s", want)
		}
	}
}

func TestPaymentInstructions(t *testing.T) {
	t.Parallel()
	opts := parseInvoiceOptions(t, fullInvoice)
	payment := opts.Invoice.Payment
	transfer := exportInvoiceXML(t, opts)
	expectElements(t, transfer, `<InvoicedQuantity unitCode="">2</InvoicedQuantity>`, "<PaymentMeansCode>42</PaymentMeansCode>", "<VATCalculationMethod>0</VATCalculationMethod>")
	if strings.Contains(transfer, "<LineExtensionAmountCurr>") || strings.Count(transfer, "<TaxSubTotal>") != 1 {
		t.Error("expected one domestic tax group and no foreign line amount")
	}
	payment.Instructions.Key = pay.MeansKeyCash
	payment.Instructions.CreditTransfer = nil
	cash := exportInvoiceXML(t, opts)
	expectElements(t, cash, "<PaymentMeansCode>10</PaymentMeansCode>", "<PaymentDueDate>2026-12-15</PaymentDueDate>")
	if strings.Contains(cash, "<BankCode>0100</BankCode>") {
		t.Error("cash retains stale transfer instructions")
	}
	payment.Terms.DueDates = nil
	if strings.Contains(exportInvoiceXML(t, opts), "<PaymentMeans>") {
		t.Error("unexpected payment without due date")
	}
	payment.Terms = nil
	if strings.Contains(exportInvoiceXML(t, opts), "<PaymentMeans>") {
		t.Error("unexpected payment without terms")
	}
}

func TestPartyIdentificationKeepsRegistrationNumbersSeparateFromOtherCodes(t *testing.T) {
	t.Parallel()
	opts := parseInvoiceOptions(t, fullInvoice)
	opts.Invoice.Supplier.Identities = []*org.Identity{{Type: IdentityTypeICO, Code: "27082440"}}
	opts.Invoice.Customer.Identities = []*org.Identity{
		{Scope: org.IdentityScopeLegal, Code: "HRB 123"},
		{Type: "GLN", Code: "1234567890128"},
	}
	var parties struct {
		Supplier party `xml:"AccountingSupplierParty"`
		Customer party `xml:"AccountingCustomerParty"`
	}
	if err := xml.Unmarshal([]byte(exportInvoiceXML(t, opts)), &parties); err != nil {
		t.Fatal(err)
	}
	if parties.Supplier.ID != "27082440" || parties.Customer.ID != "HRB 123" {
		t.Fatalf("supplier %q, customer %q", parties.Supplier.ID, parties.Customer.ID)
	}
}

func TestPostalCountryAndTaxIdentity(t *testing.T) {
	t.Parallel()
	opts := parseInvoiceOptions(t, fullInvoice)
	opts.Invoice.Supplier.Addresses[0].Country = "SK"
	opts.Invoice.Customer.TaxID.Code = ""
	doc := exportInvoiceXML(t, opts)
	expectElements(t, doc, "<IdentificationCode>SK</IdentificationCode>", "<CompanyID>CZ12345679</CompanyID>", "<IdentificationCode>CZ</IdentificationCode>")
	if strings.Count(doc, "<PartyTaxScheme>") != 1 {
		t.Error("country alone is not a tax ID")
	}
	opts.Invoice.Customer = nil
	if strings.Count(exportInvoiceXML(t, opts), "<PartyTaxScheme>") != 1 {
		t.Error("missing customer must omit customer tax ID")
	}
}

const creditNoteFields = `"type":"credit-note","preceding":[{"code":"2026-0001","issue_date":"2026-11-01"}],`

func TestCorrectionSignsAndReferences(t *testing.T) {
	t.Parallel()
	credit := strings.Replace(fullInvoice, `"lines":`, creditNoteFields+`"lines":`, 1)
	for _, tc := range []struct{ price, quantity, tax string }{
		{"-1500", "-2", "-210.00"},
		{"-1000", "2", "210.00"},
		{"-500", "2", "210.00"},
	} {
		input := strings.Replace(credit, `"lines": [`, `"lines": [{"quantity":"1","item":{"name":"Credit","price":"`+tc.price+`"},"taxes":[{"cat":"VAT","percent":"21%"}]},`, 1)
		doc := write(t, input, documents.Options{})
		expectElements(t, doc, "<OriginalDocumentReference>", "<ID>2026-0001</ID>", `<InvoicedQuantity unitCode="hod">`+tc.quantity+`</InvoicedQuantity>`, "<LineExtensionTaxAmount>"+tc.tax+"</LineExtensionTaxAmount>")
	}
	standard := strings.Replace(fullInvoice, `"lines":`, `"preceding":[{"code":"PF-100"}],"lines":`, 1)
	if strings.Contains(write(t, standard, documents.Options{}), "<OriginalDocumentReferences>") {
		t.Error("ordinary invoices must not identify an advance as a correction")
	}
}

func TestUntaxedAndFractionalLines(t *testing.T) {
	t.Parallel()
	free := strings.NewReplacer(`"taxes": [{"cat": "VAT", "percent": "21%"}]`, `"taxes": []`, `"price": "500"`, `"price": "0"`).Replace(fullInvoice)
	doc := write(t, free, documents.Options{})
	expectElements(t, doc, "<VATApplicable>false</VATApplicable>", "<TaxSubTotal>", "<TaxableAmount>0.00</TaxableAmount>", "<PayableAmount>0.00</PayableAmount>")
	if strings.Contains(doc, "<PaymentMeans>") {
		t.Error("nothing payable")
	}
	fractional := write(t, strings.Replace(fullInvoice, "21%", "7.5%", 1), documents.Options{})
	expectElements(t, fractional, "<ClassifiedTaxCategory><Percent>7.5</Percent>")
}

func TestExplicitDepositsTakePrecedence(t *testing.T) {
	t.Parallel()
	opts := parseInvoiceOptions(t, strings.Replace(fullInvoice, `"kind": "payment"`, `"kind": "deposit"`, 1))
	opts.Advances = []country.Advance{{Number: "PF", Total: decimal.Int(200)}}
	expectElements(t, exportInvoiceXML(t, opts), "<PaidDepositsAmount>200.00</PaidDepositsAmount>", "<PayableAmount>1010.00</PayableAmount>")
	row := country.VATRow{Rate: num.MakePercentage(21, 2), Base: decimal.NewMoney(decimal.Int(100)), VAT: decimal.NewMoney(decimal.Int(21))}
	opts.Advances = []country.Advance{{Number: "T", Total: decimal.Int(121), Rows: []country.VATRow{row}}}
	expectElements(t, exportInvoiceXML(t, opts), "<AlreadyClaimedTaxAmount>21.00</AlreadyClaimedTaxAmount>", "<PayableAmount>1089.00</PayableAmount>")
}

func TestImportedLinePrices(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{`<Invoice xmlns="isdoc">`, `<Receipt xmlns="isdoc"/>`} {
		if _, ok := Parse([]byte(raw)); ok {
			t.Errorf("accepted %s", raw)
		}
	}
	for _, tc := range []struct{ currency, amounts, want string }{
		{"", `<UnitPrice>7</UnitPrice>`, "7"},
		{"EUR", `<UnitPrice>75</UnitPrice>`, "3"},
		{"EUR", `<UnitPrice>75</UnitPrice><LineExtensionAmountCurr>5</LineExtensionAmountCurr>`, "2.5"},
		{"", `<UnitPrice>5</UnitPrice><LineExtensionAmount>7</LineExtensionAmount>`, "3.5"},
	} {
		raw := `<Invoice xmlns="isdoc"><ForeignCurrencyCode>` + tc.currency + `</ForeignCurrencyCode><CurrRate>25</CurrRate><InvoiceLines><InvoiceLine><InvoicedQuantity>2</InvoicedQuantity>` + tc.amounts + `</InvoiceLine></InvoiceLines></Invoice>`
		inv, ok := Parse([]byte(raw))
		if !ok || len(inv.Lines) != 1 {
			t.Fatal("missing invoice line")
		}
		if got := inv.Lines[0].UnitPrice; got.Compare(decimal.MustParse(tc.want)) != 0 {
			t.Errorf("%s %s: got %s want %s", tc.currency, tc.amounts, got, tc.want)
		}
	}
}

func TestUnitlessItemsStayUnitless(t *testing.T) {
	t.Parallel()
	opts := parseInvoiceOptions(t, fullInvoice)
	opts.Invoice.Lines[0].Item.Unit = ""
	opts.UnitName = func(cbc.Key) (string, bool) { return "hours", true }
	expectElements(t, exportInvoiceXML(t, opts), `<InvoicedQuantity unitCode="">2</InvoicedQuantity>`)
}

func TestForeignAdvanceWithoutLocalRows(t *testing.T) {
	t.Parallel()
	input := strings.Replace(fullInvoice, `"lines":`, `"currency":"EUR","lines":`, 1)
	inv, err := documents.Prepare([]byte(input), documents.Options{ExchangeRate: decimal.Int(25)})
	if err != nil {
		t.Fatal(err)
	}
	row := country.VATRow{Rate: num.MakePercentage(21, 2), Base: decimal.NewMoney(decimal.Int(100)), VAT: decimal.NewMoney(decimal.Int(21))}
	opts := Options{Invoice: inv, Advances: []country.Advance{{Number: "T", Total: decimal.Int(121), Rows: []country.VATRow{row}}}}
	expectElements(t, exportInvoiceXML(t, opts), "<TaxableDepositAmount>2500.00</TaxableDepositAmount>", "<TaxInclusiveDepositAmount>3025.00</TaxInclusiveDepositAmount>")
}

func TestForeignResiduals(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, kind, untaxed, want string }{
		{"small untaxed charge", "", "0.01", "<TaxableAmountCurr>0.01</TaxableAmountCurr>"},
		{"credit with an offset", creditNoteFields, "-0.52", "<PaidAmount>-0.01</PaidAmount>"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := strings.NewReplacer(`"lines": [`, tc.kind+`"currency":"PKR","lines":[{"quantity":"1","item":{"name":"Untaxed","price":"`+tc.untaxed+`"}},`, `"price": "500"`, `"price": "0.21"`).Replace(fullInvoice)
			doc := write(t, input, documents.Options{ExchangeRate: num.MakeAmount(6, 2)})
			expectElements(t, doc, tc.want)
			if tc.kind == creditNoteFields {
				expectElements(t, doc, "<PayableAmount>-0.01</PayableAmount>", "<PayableAmountCurr>0.01</PayableAmountCurr>")
			}
		})
	}
}

func TestCorrectionReferenceDates(t *testing.T) {
	t.Parallel()
	opts := parseInvoiceOptions(t, strings.Replace(fullInvoice, `"lines":`, creditNoteFields+`"lines":`, 1))
	expectElements(t, exportInvoiceXML(t, opts), "<OriginalDocumentReference>\n<ID>2026-0001</ID>\n<IssueDate>2026-11-01</IssueDate>")
	opts.Invoice.Preceding[0].IssueDate = nil
	expectElements(t, exportInvoiceXML(t, opts), "<OriginalDocumentReference>\n<ID>2026-0001</ID>\n</OriginalDocumentReference>")
	opts.Invoice.Preceding = nil
	if strings.Contains(exportInvoiceXML(t, opts), "<OriginalDocumentReferences>") {
		t.Error("empty correction reference block")
	}
}

func TestFallbackIdentityUsesTaxIDThenRegistration(t *testing.T) {
	t.Parallel()
	opts := parseInvoiceOptions(t, fullInvoice)
	opts.Invoice.UUID = ""
	for _, supplier := range []string{"CZ12345679", "registration/12345679"} {
		id := country.DocumentUUID("made-and-paid/isdoc/" + supplier + "/2026-12-01/2026-0007")
		expectElements(t, exportInvoiceXML(t, opts), "<UUID>"+strings.ToUpper(id.String())+"</UUID>")
		opts.Invoice.Supplier.TaxID = nil
	}
	opts.Invoice.Supplier.Identities = nil
	first := exportInvoiceXML(t, opts)
	opts.Invoice.Supplier.Addresses[0].Street = "Other street"
	second := exportInvoiceXML(t, opts)
	if strings.Split(first, "</UUID>")[0] == strings.Split(second, "</UUID>")[0] {
		t.Fatal("unidentified suppliers sharing a name cannot share an automatically assigned UUID")
	}
}

func TestCreditLinesWithZeroAndNegativePrices(t *testing.T) {
	t.Parallel()
	input := strings.NewReplacer(`"lines": [`, creditNoteFields+`"lines":[{"quantity":"2","item":{"name":"Free","price":"0"}},`, `"price": "500"`, `"price": "-500"`).Replace(fullInvoice)
	doc := write(t, input, documents.Options{})
	expectElements(t, doc, `<InvoicedQuantity unitCode="">-2</InvoicedQuantity>`, "<UnitPrice>500.00</UnitPrice>\n<UnitPriceTaxInclusive>605.00</UnitPriceTaxInclusive>")
}

func TestCreditNoteSubtractsTheCollectionFeeFromTheRefund(t *testing.T) {
	t.Parallel()
	input := strings.NewReplacer(
		`"lines": [`, creditNoteFields+`"lines": [
			{"quantity":"1","item":{"name":"Collection","price":"120"},"taxes":[{"cat":"VAT","percent":"21%"}]},`,
		`"price": "500"`, `"price": "-500"`,
	).Replace(fullInvoice)
	doc := write(t, input, documents.Options{Validate: true})
	expectElements(t, doc,
		"<LineExtensionAmountTaxInclusive>-145.20</LineExtensionAmountTaxInclusive>",
		"<LineExtensionAmountTaxInclusive>1210.00</LineExtensionAmountTaxInclusive>",
		"<TaxInclusiveAmount>1064.80</TaxInclusiveAmount>",
	)
}

func TestCurrencyPairsHaveOneCompanionInSchemaOrder(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		foreign, localFirst bool
		want                string
	}{
		{false, true, "<Amount>25.00</Amount>\n"},
		{false, false, "<Amount>25.00</Amount>\n"},
		{true, true, "<Amount>25.00</Amount>\n<AmountCurr>1.00</AmountCurr>\n"},
		{true, false, "<AmountCurr>1.00</AmountCurr>\n<Amount>25.00</Amount>\n"},
	} {
		var w writer
		moneyFields{foreign: tc.foreign}.write(&w, "Amount", amountPair{local: decimal.Int(25), document: decimal.Int(1)}, tc.localFirst)
		if got := w.b.String(); got != tc.want {
			t.Errorf("foreign %t, local first %t: got %q", tc.foreign, tc.localFirst, got)
		}
	}
}

func TestExportSelectsMatchingCurrencyPair(t *testing.T) {
	t.Parallel()
	input := strings.Replace(fullInvoice, `"lines":`, `"currency":"EUR","lines":`, 1)
	inv, err := documents.Prepare([]byte(input), documents.Options{ExchangeRate: decimal.Int(25)})
	if err != nil {
		t.Fatal(err)
	}
	inv.ExchangeRates = append(inv.ExchangeRates, &currency.ExchangeRate{From: "USD", To: "CZK", Amount: decimal.Int(23)}, &currency.ExchangeRate{From: "EUR", To: "GBP", Amount: decimal.MustParse("0.85")})
	expectElements(t, exportInvoiceXML(t, Options{Invoice: inv}), "<CurrRate>25</CurrRate>", "<LineExtensionAmount>25000.00</LineExtensionAmount>")
}
