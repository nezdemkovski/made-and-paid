package isdoc

import (
	"errors"
	"strings"
	"testing"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"

	"app/support/tax/countries/cz/localcurrency"
	"app/support/tax/country"
	"app/support/tax/decimal"
	"app/support/tax/documents"
)

func TestExportPreservesTaxFlagsAndExactLineRate(t *testing.T) {
	t.Parallel()
	plain := write(t, strings.Replace(fullInvoice, `"taxes": [{"cat": "VAT", "percent": "21%"}]`, `"taxes":[]`, 1), documents.Options{})
	expectElements(t, plain, "<VATCalculationMethod>0</VATCalculationMethod>\n<VATApplicable>false</VATApplicable>")
	fractional := write(t, strings.Replace(fullInvoice, "21%", "12.04%", 1), documents.Options{})
	expectElements(t, fractional, "<ClassifiedTaxCategory><Percent>12.04</Percent>", "<TaxAmount>120.40</TaxAmount>")
}

func TestImportDistinguishesOutsideVATFromAZeroRate(t *testing.T) {
	t.Parallel()
	input := strings.Replace(fullInvoice, `"lines": [`, `"lines": [{"quantity":"1","item":{"name":"Zero","price":"100"},"taxes":[{"cat":"VAT","percent":"0%"}]},`, 1)
	xml := write(t, input, documents.Options{})
	if got, ok := Parse([]byte(xml)); !ok || len(got.Lines) != 2 || !got.Lines[0].VatRate.IsZero() {
		t.Fatalf("taxable zero-rated line %+v", got)
	}
	mixed := strings.Replace(xml, "</VATCalculationMethod>", "</VATCalculationMethod><VATApplicable>false</VATApplicable>", 1)
	validate(t, []byte(mixed))
	if got, ok := Parse([]byte(mixed)); !ok || !got.Lines[0].OutsideVAT || got.Lines[1].OutsideVAT {
		t.Fatalf("mixed VAT prefill %+v", got)
	}
	for _, invalid := range []string{
		strings.Replace(mixed, "<VATApplicable>false", "<VATApplicable>0", 1),
		strings.Replace(strings.Replace(mixed, "<VATApplicable>true", "<VATApplicable>false", 1), "</VATCalculationMethod><VATApplicable>false", "</VATCalculationMethod><VATApplicable>true", 1),
		strings.Replace(mixed, "<LineExtensionTaxAmount>0.00", "<LineExtensionTaxAmount>1.00", 1),
	} {
		if got, ok := Parse([]byte(invalid)); ok || got != nil {
			t.Fatalf("invalid VAT combination accepted %+v", got)
		}
	}
}

func TestFallbackIdentitySeparatesSuppliersWithTheSameName(t *testing.T) {
	t.Parallel()
	opts := parseInvoiceOptions(t, fullInvoice)
	opts.Invoice.UUID = ""
	opts.Invoice.Supplier.TaxID = nil
	opts.Invoice.Supplier.Identities = []*org.Identity{{Type: IdentityTypeICO, Code: "12345679"}}
	first := exportInvoiceXML(t, opts)
	opts.Invoice.Supplier.Identities[0].Code = "87654326"
	second := exportInvoiceXML(t, opts)
	if strings.Replace(first, "12345679", "87654326", 1) == second {
		t.Fatal("distinct companies received the same UUID")
	}
}

func TestEachInstalmentKeepsItsDueDateAndAmount(t *testing.T) {
	t.Parallel()
	invoice := strings.Replace(fullInvoice, `{"date": "2026-12-15", "percent": "100%"}`, `{"date":"2026-12-15","amount":"605"},{"date":"2027-01-15","amount":"605"}`, 1)
	invoice = strings.Replace(invoice, `"advances": [{"description": "Uhrazeno", "amount": "200", "meta": {"kind": "payment"}}]`, `"advances":[]`, 1)
	doc := write(t, invoice, documents.Options{})
	if strings.Count(doc, "<PaidAmount>605.00</PaidAmount>") != 2 {
		t.Error("expected two instalments of 605.00")
	}
	expectElements(t, doc, "<PaymentDueDate>2026-12-15</PaymentDueDate>", "<PaymentDueDate>2027-01-15</PaymentDueDate>")
	for _, tc := range []struct{ change, want string }{
		{`"amount":"600"`, "isdoc: instalments do not match payable amount"},
		{`"amount":"605","currency":"GBP"`, "isdoc: incomplete instalment 1"},
	} {
		opts := parseInvoiceOptions(t, strings.Replace(invoice, `"amount":"605"`, tc.change, 1))
		if data, err := Write(opts); err == nil || err.Error() != tc.want || data != nil {
			t.Errorf("got %v, %s", err, data)
		}
	}
}

func TestISDOCDateValidatesTheEntireCalendarValue(t *testing.T) {
	t.Parallel()
	for _, s := range []string{"10000-01-01", "2024-02-29+14:00", "2024-02-29Z", "2024-02-29T23:59:59-05:00"} {
		if d := day(s); d == nil || !strings.HasPrefix(s, d.String()) {
			t.Errorf("lost %s: %v", s, d)
		}
	}
	for _, s := range []string{"2026-01-01garbage", "2026-02-29", "2026-01-01+14:01", "0000-01-01", "02026-01-01", "2026-01-01T25:00:00"} {
		if d := day(s); d != nil {
			t.Errorf("accepted %s as %s", s, d)
		}
	}
}

func TestProformaImportSkipsAnEarlierPaymentWithoutBankDetails(t *testing.T) {
	t.Parallel()
	opts := parseInvoiceOptions(t, fullInvoice)
	opts.Invoice.Type = bill.InvoiceTypeProforma
	xml := exportInvoiceXML(t, opts)
	expectElements(t, xml, "<DocumentType>4</DocumentType>")
	received := strings.Replace(xml, "<PaymentMeans>", "<PaymentMeans><Payment><PaidAmount>0.00</PaidAmount><PaymentMeansCode>10</PaymentMeansCode></Payment>", 1)
	validate(t, []byte(received))
	got, ok := Parse([]byte(received))
	if !ok || got.PaymentReference == nil || *got.PaymentReference != "20260007" || got.DueOn == nil || got.DueOn.String() != "2026-12-15" {
		t.Fatalf("missing second payment instructions: %+v", got)
	}
}

func TestForeignExportRefusesMissingInvoiceAndPartialRefundRates(t *testing.T) {
	t.Parallel()
	input := strings.Replace(fullInvoice, `"lines":`, `"currency":"EUR","lines":`, 1)
	inv, err := documents.Prepare([]byte(input), documents.Options{ExchangeRate: decimal.Int(25)})
	if err != nil {
		t.Fatal(err)
	}
	row := country.VATRow{Rate: num.MakePercentage(21, 2), Base: decimal.NewMoney(decimal.Int(2000)), VAT: decimal.NewMoney(decimal.Int(420))}
	advance := country.Advance{Number: "T", Total: decimal.Int(2420), Rows: []country.VATRow{row}}
	if data, err := Write(Options{Invoice: inv, Advances: []country.Advance{advance}}); !errors.Is(err, localcurrency.ErrNoExchangeRate) || len(data) != 0 {
		t.Fatalf("missing historical rate: %v, %d bytes", err, len(data))
	}
	inv.ExchangeRates = nil
	if data, err := Write(Options{Invoice: inv}); !errors.Is(err, localcurrency.ErrNoExchangeRate) || len(data) != 0 {
		t.Fatalf("missing invoice rate: %v, %d bytes", err, len(data))
	}
}

func TestForeignZeroBalanceStillNeedsAQuoteAndGrossLinesNeedConvertiblePrices(t *testing.T) {
	t.Parallel()
	input := strings.NewReplacer(`"lines":`, `"currency":"EUR","lines":`, `"price": "500"`, `"price":"0"`, `"taxes": [{"cat": "VAT", "percent": "21%"}]`, `"taxes":[]`).Replace(fullInvoice)
	inv, err := documents.Prepare([]byte(input), documents.Options{ExchangeRate: decimal.Int(25)})
	if err != nil {
		t.Fatal(err)
	}
	inv.ExchangeRates = nil
	if data, err := Write(Options{Invoice: inv}); err == nil || err.Error() != "isdoc: exchange rate from EUR to CZK is missing" || len(data) != 0 {
		t.Fatalf("missing zero balance quote: %v, %d bytes", err, len(data))
	}
	gross := parseInvoiceOptions(t, strings.Replace(fullInvoice, `"rounding": "currency"`, `"rounding":"currency","prices_include":"VAT"`, 1))
	gross.Invoice.Lines[0].Item.Currency = "USD"
	var refusal *documents.RefusedError
	if data, err := Write(gross); !errors.As(err, &refusal) || refusal.Err.Error() != "lines: 0: item: no exchange rate found from 'USD' to 'CZK'" || len(data) != 0 {
		t.Fatalf("missing unit price quote: %v, %d bytes", err, len(data))
	}
}
