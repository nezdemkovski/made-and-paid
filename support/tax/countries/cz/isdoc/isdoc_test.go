package isdoc

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/num"

	"app/support/tax/country"
	"app/support/tax/decimal"
	"app/support/tax/documents"
)

const fullInvoice = `{"$schema": "https://gobl.org/draft-0/bill/invoice", "$regime": "CZ",
	"code": "2026-0007", "issue_date": "2026-12-01", "op_date": "2026-11-30", "ordering": {"code": "OBJ-42"},
	"tax": {"rounding": "currency"},
	"supplier": {"name": "Jan Novák", "tax_id": {"country": "CZ", "code": "12345679"},
		"identities": [{"type": "ICO", "code": "12345679"}],
		"addresses": [{"street": "Testovací", "num": "12/3", "locality": "Praha", "code": "11000", "country": "CZ"}]},
	"customer": {"name": "Acme s.r.o.", "tax_id": {"country": "CZ", "code": "09982434"}},
	"lines": [{"quantity": "2", "item": {"name": "Konzultace & rada", "price": "500", "unit": "h"},
		"taxes": [{"cat": "VAT", "percent": "21%"}]}],
	"payment": {"terms": {"due_dates": [{"date": "2026-12-15", "percent": "100%"}]},
		"instructions": {"key": "credit-transfer", "ref": "20260007",
			"credit_transfer": [{"number": "123456789", "clearing": "0100", "iban": "CZ6501000000000123456789"}]},
		"advances": [{"description": "Uhrazeno", "amount": "200", "meta": {"kind": "payment"}}]},
	"notes": [{"key": "general", "text": "Děkujeme"}]}`

func hours(k cbc.Key) (string, bool) { return "hod", k == "h" }

func write(t *testing.T, doc string, opts documents.Options, unitNames ...string) string {
	t.Helper()
	inv, err := documents.Prepare(json.RawMessage(doc), opts)
	if err != nil {
		t.Fatal(err)
	}
	data, err := Write(Options{Invoice: inv, UnitNames: unitNames, UnitName: hours})
	if err != nil {
		t.Fatal(err)
	}
	validate(t, data)
	return string(data)
}

func validate(t *testing.T, data []byte) {
	t.Helper()
	cmd := exec.Command("xmllint", "--nonet", "--noout", "--schema", filepath.Join("testdata", "isdoc-invoice-6.0.2.xsd"), "-")
	cmd.Stdin = bytes.NewReader(data)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, output)
	}
}

func TestWritesAnInvoice(t *testing.T) {
	t.Parallel()
	doc := write(t, fullInvoice, documents.Options{})
	var parsed struct{ XMLName xml.Name }
	if err := xml.Unmarshal([]byte(doc), &parsed); err != nil || parsed.XMLName.Local != "Invoice" {
		t.Fatalf("not ISDOC XML: %v", err)
	}
	for _, want := range []string{
		"<DocumentType>1</DocumentType>", "<ID>2026-0007</ID>", "<TaxPointDate>2026-11-30</TaxPointDate>",
		"<VATApplicable>true</VATApplicable>", "<Note>Děkujeme</Note>",
		"<ID>12345679</ID>", "<StreetName>Testovací</StreetName>", "<BuildingNumber>12/3</BuildingNumber>",
		"<CompanyID>CZ09982434</CompanyID>",
		`<InvoicedQuantity unitCode="hod">2</InvoicedQuantity>`, "<Description>Konzultace &amp; rada</Description>",
		"<LineExtensionAmount>1000.00</LineExtensionAmount>", "<LineExtensionAmountTaxInclusive>1210.00</LineExtensionAmountTaxInclusive>",
		"<TaxableAmount>1000.00</TaxableAmount>", "<TaxAmount>210.00</TaxAmount>",
		"<TaxInclusiveAmount>1210.00</TaxInclusiveAmount>", "<PaidDepositsAmount>0.00</PaidDepositsAmount>",
		"<PayableAmount>1210.00</PayableAmount>", "<PaymentDueDate>2026-12-15</PaymentDueDate>",
		"<ID>123456789</ID>", "<BankCode>0100</BankCode>", "<VariableSymbol>20260007</VariableSymbol>",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("missing %s", want)
		}
	}
}

func TestISDOCDeductsAppliedDepositsWithoutCountingOrdinaryPayments(t *testing.T) {
	t.Parallel()
	inv := strings.Replace(fullInvoice, `"amount": "200", "meta": {"kind": "payment"}}]`,
		`"amount": "1000", "meta": {"kind": "deposit"}}, {"description": "Uhrazeno", "amount": "500", "meta": {"kind": "payment"}}]`, 1)
	inv = strings.Replace(inv, `"tax": {"rounding": "currency"},`, `"tax": {"rounding": "currency"}, "totals": {"rounding": "0.40"},`, 1)
	doc := write(t, inv, documents.Options{})
	for _, want := range []string{
		"<AlreadyClaimedTaxInclusiveAmount>0.00</AlreadyClaimedTaxInclusiveAmount>",
		"<DifferenceTaxInclusiveAmount>1210.00</DifferenceTaxInclusiveAmount>",
		"<PayableRoundingAmount>0.40</PayableRoundingAmount>",
		"<PaidDepositsAmount>1000.00</PaidDepositsAmount>", "<PayableAmount>210.40</PayableAmount>",
		"<UnitPriceTaxInclusive>605.00</UnitPriceTaxInclusive>",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("missing %s", want)
		}
	}
}

func TestWritesTheTypeOfEachDocument(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, extra, want string
	}{
		{name: "proforma", extra: `"type": "proforma",`, want: "<DocumentType>4</DocumentType>"},
		{name: "credit note", extra: `"type": "credit-note", "preceding": [{"code": "2026-0001", "issue_date": "2026-11-01"}],`, want: "<DocumentType>2</DocumentType>"},
		{name: "prepayment", extra: `"tax": {"tags": ["prepayment"]},`, want: "<DocumentType>5</DocumentType>"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			inv := strings.Replace(fullInvoice, `"code": "2026-0007",`, `"code": "2026-0007", `+tc.extra, 1)
			if strings.Contains(tc.extra, `"tax"`) {
				inv = strings.Replace(inv, `"tax": {"rounding": "currency"},`, "", 1)
			}
			if doc := write(t, inv, documents.Options{}); !strings.Contains(doc, tc.want) {
				t.Errorf("want %s in %.300s", tc.want, doc)
			}
		})
	}
}

func TestWritesAForeignCurrencyDocumentWithGrossPrices(t *testing.T) {
	t.Parallel()
	inv := strings.Replace(fullInvoice, `"tax": {"rounding": "currency"},`, `"currency": "EUR", "tax": {"prices_include": "VAT"},`, 1)
	doc := write(t, inv, documents.Options{ExchangeRate: num.MakeAmount(2441, 2)})
	for _, want := range []string{
		"<LocalCurrencyCode>CZK</LocalCurrencyCode>", "<ForeignCurrencyCode>EUR</ForeignCurrencyCode>", "<CurrRate>24.41</CurrRate>",
		"<LineExtensionAmountTaxInclusiveCurr>1000.00</LineExtensionAmountTaxInclusiveCurr>", "<VATCalculationMethod>1</VATCalculationMethod>",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("missing %s", want)
		}
	}
}

func TestForeignSettlementSeparatesAdvancesAndKeepsTheOriginalLocalTax(t *testing.T) {
	t.Parallel()
	input := strings.Replace(fullInvoice, `"tax": {`, `"currency": "EUR", "tax": {`, 1)
	inv, err := documents.Prepare(json.RawMessage(input), documents.Options{ExchangeRate: num.MakeAmount(25, 0)})
	if err != nil {
		t.Fatal(err)
	}
	row := func(base, vat int) country.VATRow {
		return country.VATRow{
			Rate: num.MakePercentage(21, 2), Base: decimal.NewMoney(decimal.Int(base)), VAT: decimal.NewMoney(decimal.Int(vat)),
		}
	}
	taxed := country.Advance{Number: "DDP-1", Reference: "123", Total: decimal.Int(121), Rows: []country.VATRow{row(100, 21)}, LocalRows: []country.VATRow{row(2400, 504)}}
	untaxed := country.Advance{Number: "PF-1", Reference: "1234", Total: decimal.Int(30)}
	type reference struct{ ID, VariableSymbol string }
	for _, tc := range []struct {
		name           string
		advances       []country.Advance
		taxed, untaxed *reference
		eur, czk       string
	}{
		{"taxed", []country.Advance{taxed}, &reference{"DDP-1", "123"}, nil, "1089.00", "27225.00"},
		{"untaxed", []country.Advance{untaxed}, nil, &reference{"PF-1", "1234"}, "1180.00", "29500.00"},
		{"combined", []country.Advance{taxed, untaxed}, &reference{"DDP-1", "123"}, &reference{"PF-1", "1234"}, "1059.00", "26475.00"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := Write(Options{Invoice: inv, Advances: tc.advances})
			if err != nil {
				t.Fatal(err)
			}
			var out struct {
				Taxed   []reference                                       `xml:"TaxedDeposits>TaxedDeposit"`
				Untaxed []reference                                       `xml:"NonTaxedDeposits>NonTaxedDeposit"`
				Totals  struct{ PayableAmount, PayableAmountCurr string } `xml:"LegalMonetaryTotal"`
			}
			if err := xml.Unmarshal(data, &out); err != nil {
				t.Fatal(err)
			}
			check := func(got []reference, want *reference) {
				t.Helper()
				if want == nil {
					if len(got) != 0 {
						t.Errorf("unexpected deposits %v", got)
					}
					return
				}
				if len(got) != 1 || got[0] != *want {
					t.Errorf("deposits %v, want %v", got, *want)
				}
			}
			check(out.Taxed, tc.taxed)
			check(out.Untaxed, tc.untaxed)
			if out.Totals.PayableAmountCurr != tc.eur || out.Totals.PayableAmount != tc.czk {
				t.Errorf("unexpected payable amounts %+v", out.Totals)
			}
			validate(t, data)
			if tc.taxed == nil || tc.untaxed == nil {
				return
			}
			for _, expected := range []string{
				"<DepositAmountCurr>30.00</DepositAmountCurr>\n<DepositAmount>750.00</DepositAmount>",
				"<AlreadyClaimedTaxAmountCurr>21.00</AlreadyClaimedTaxAmountCurr>\n<AlreadyClaimedTaxAmount>504.00</AlreadyClaimedTaxAmount>",
				"<DifferenceTaxableAmount>22500.00</DifferenceTaxableAmount>",
				"<DifferenceTaxAmount>4725.00</DifferenceTaxAmount>",
			} {
				if !strings.Contains(string(data), expected) {
					t.Errorf("missing %s", expected)
				}
			}
		})
	}
}

func TestWritesTheUnitOfEachLine(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name      string
		unitNames []string
		want      string
	}{
		{name: "the name entered", unitNames: []string{" hodiny "}, want: `<InvoicedQuantity unitCode="hodiny">`},
		{name: "the local name of the GOBL unit", unitNames: []string{""}, want: `<InvoicedQuantity unitCode="hod">`},
		{name: "a unit without a local name", unitNames: nil, want: `<InvoicedQuantity unitCode="">`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			doc := fullInvoice
			if tc.unitNames == nil {
				doc = strings.Replace(doc, `"unit": "h"`, `"unit": "kg"`, 1)
			}
			if got := write(t, doc, documents.Options{}, tc.unitNames...); !strings.Contains(got, tc.want) {
				t.Errorf("want %s", tc.want)
			}
		})
	}
}

func TestWritesTheCustomersOrderNumber(t *testing.T) {
	t.Parallel()
	doc := write(t, fullInvoice, documents.Options{})
	want := "</AccountingCustomerParty>\n<OrderReferences>\n<OrderReference>\n<SalesOrderID>OBJ-42</SalesOrderID>\n" +
		"<ExternalOrderID>OBJ-42</ExternalOrderID>\n</OrderReference>\n</OrderReferences>\n<InvoiceLines>"
	if !strings.Contains(doc, want) {
		t.Errorf("want %s", want)
	}

	without := write(t, strings.Replace(fullInvoice, ` "ordering": {"code": "OBJ-42"},`, "", 1), documents.Options{})
	if strings.Contains(without, "<OrderReferences>") {
		t.Error("an invoice without an order number has OrderReferences")
	}
}

func TestISDOCWritesAmountsAtTheCurrencyPrecision(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, currency, price, quantity string
		rate                            num.Amount
		want                            []string
	}{
		{"three-decimal dinar", "KWD", "1.234", "1", decimal.Int(75), []string{
			"<LineExtensionAmountCurr>1.234</LineExtensionAmountCurr>", "<LineExtensionAmountTaxInclusiveCurr>1.493</LineExtensionAmountTaxInclusiveCurr>",
			"<TaxableAmountCurr>1.234</TaxableAmountCurr>", "<TaxAmountCurr>0.259</TaxAmountCurr>", "<TaxInclusiveAmountCurr>1.493</TaxInclusiveAmountCurr>",
			"<TaxExclusiveAmountCurr>1.234</TaxExclusiveAmountCurr>", "<PayableAmountCurr>1.493</PayableAmountCurr>",
			"<LineExtensionAmount>92.55</LineExtensionAmount>", "<UnitPrice>92.55</UnitPrice>",
		}},
		{"whole yen", "JPY", "1000", "3", decimal.MustParse("0.155"), []string{
			"<LineExtensionAmountCurr>3000</LineExtensionAmountCurr>", "<TaxAmountCurr>630</TaxAmountCurr>",
			"<TaxInclusiveAmountCurr>3630</TaxInclusiveAmountCurr>", "<PayableAmountCurr>3630</PayableAmountCurr>",
			"<LineExtensionAmount>465.00</LineExtensionAmount>", "<UnitPrice>155.00</UnitPrice>",
		}},
		{"euro unit price beyond cents", "EUR", "10.335", "2", decimal.MustParse("25.3"), []string{
			"<LineExtensionAmountCurr>20.67</LineExtensionAmountCurr>", "<UnitPrice>261.4755</UnitPrice>", "<UnitPriceTaxInclusive>316.3765</UnitPriceTaxInclusive>",
		}},
		{"crown unit price beyond hellers", "", "10.335", "2", decimal.Int(1), []string{
			"<LineExtensionAmount>20.67</LineExtensionAmount>", "<UnitPrice>10.335</UnitPrice>", "<UnitPriceTaxInclusive>12.505</UnitPriceTaxInclusive>",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := strings.NewReplacer(`"price": "500"`, `"price": "`+tc.price+`"`, `"quantity": "2"`, `"quantity": "`+tc.quantity+`"`,
				`"advances": [{"description": "Uhrazeno", "amount": "200", "meta": {"kind": "payment"}}]`, `"advances": []`).Replace(fullInvoice)
			opts := documents.Options{}
			if tc.currency != "" {
				input = strings.Replace(input, `"lines":`, `"currency":"`+tc.currency+`","lines":`, 1)
				opts.ExchangeRate = tc.rate
			}
			expectElements(t, write(t, input, opts), tc.want...)
		})
	}
}
