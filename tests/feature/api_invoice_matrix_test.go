package feature_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"testing"

	"go.laravel.com/numeric"

	"app/actions"
)

type matrixLine struct {
	Name      string `json:"name"`
	Quantity  string `json:"quantity"`
	UnitPrice string `json:"unit_price"`
	VATRate   string `json:"vat_rate"`
}

type matrixInput struct {
	Key          string       `json:"key"`
	IssuedOn     string       `json:"issued_on"`
	Currency     string       `json:"currency"`
	ExchangeRate string       `json:"exchange_rate"`
	VATPriceMode string       `json:"vat_price_mode"`
	RoundTotal   bool         `json:"round_total"`
	Lines        []matrixLine `json:"lines"`
	Payments     []string     `json:"payments"`
}

type invoiceAmounts map[string]string

type recordedMatrixInvoice struct {
	Input       matrixInput    `json:"input"`
	Reference   invoiceAmounts `json:"reference"`
	MadePaid    invoiceAmounts `json:"made_and_paid"`
	Differences []string       `json:"observed_differences,omitempty"`
}

func (in matrixInput) body() map[string]any {
	return map[string]any{
		"issued_on": in.IssuedOn, "taxable_fulfillment_due": in.IssuedOn, "due": 30,
		"currency": in.Currency, "exchange_rate": in.ExchangeRate, "vat_price_mode": in.VATPriceMode,
		"round_total": in.RoundTotal, "lines": in.Lines, "payment_method": "bank",
	}
}

func apiInvoiceAmounts(t *testing.T, api invoicesAPI, in matrixInput) invoiceAmounts {
	t.Helper()
	body := in.body()
	body["contact_id"] = api.buyer.ID
	res := api.api.PostJSON(api.path("/invoices"), body).AssertCreated()
	id := res.JSON[invoiceView]().ID
	for _, payment := range in.Payments {
		api.api.PostJSON(api.on(id, "/payments"), map[string]any{
			"paid_on": in.IssuedOn, "amount": payment,
		}).AssertCreated()
	}
	d := api.api.Get(api.on(id, "")).AssertOK().JSON[actions.InvoiceDetail]()
	if len(d.LineSummaries.V) != len(in.Lines) || len(d.Payments) != len(in.Payments) {
		t.Fatalf("%s: saved %d lines and %d payments, expected %d and %d", in.Key, len(d.LineSummaries.V), len(d.Payments), len(in.Lines), len(in.Payments))
	}
	s := invoiceAmounts{
		"subtotal": d.Subtotal.String(), "total": d.Total.String(), "native_subtotal": d.SubtotalLocal.String(),
		"native_total": d.TotalLocal.String(), "rounding": d.Rounding.String(), "paid": d.PaidAmount.String(),
		"remaining": d.Remaining.String(),
	}
	for i, row := range d.LineSummaries.V {
		s[fmt.Sprintf("line.%d.base", i+1)] = row.Base.String()
	}
	for _, row := range d.VatRows.V {
		s.addVAT(row.Rate.String(), row.Base.String(), row.Vat.String(), row.BaseLocal.String(), row.VatLocal.String())
	}
	for i, payment := range d.Payments {
		s[fmt.Sprintf("payment.%d.amount", i+1)] = payment.Amount.String()
	}
	return s
}

func (s invoiceAmounts) addVAT(rate, base, tax, nativeBase, nativeVAT string) {
	key := "vat." + numeric.MustParse(rate).String()
	s[key+".base"], s[key+".tax"] = base, tax
	s[key+".native_base"], s[key+".native_tax"] = nativeBase, nativeVAT
}

func assertInvoiceAmounts(t *testing.T, got, want invoiceAmounts) {
	t.Helper()
	for key, expected := range want {
		actual, present := got[key]
		a, aErr := numeric.Parse(actual)
		b, bErr := numeric.Parse(expected)
		if !present || aErr != nil || bErr != nil || a.Cmp(b) != 0 {
			t.Errorf("%s: Made & Paid %q, reference %q", key, actual, expected)
		}
	}
}

func TestInvoiceAPIMatrix(t *testing.T) {
	raw, err := os.ReadFile("testdata/invoice-api-matrix.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []recordedMatrixInvoice
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatalf("invalid recorded invoice matrix: %v", err)
	}
	api := newInvoicesAPI(t)
	becomeVatPayer(t, api.web)
	issuedOn := os.Getenv("INVOICE_MATRIX_DATE")
	target := os.Getenv("INVOICE_MATRIX_OUT")
	var results []recordedMatrixInvoice
	for _, c := range cases {
		t.Run(c.Input.Key, func(t *testing.T) {
			if issuedOn != "" {
				c.Input.IssuedOn = issuedOn
			}
			expected := maps.Clone(c.MadePaid)
			maps.Copy(expected, c.Reference)
			for _, field := range c.Differences {
				reference, referenceErr := numeric.Parse(c.Reference[field])
				recorded, recordedErr := numeric.Parse(c.MadePaid[field])
				if referenceErr != nil || recordedErr != nil || reference.Cmp(recorded) == 0 {
					t.Fatalf("invalid recorded difference for %s", field)
				}
				expected[field] = c.MadePaid[field]
			}
			got := apiInvoiceAmounts(t, api, c.Input)
			assertInvoiceAmounts(t, got, expected)
			if target != "" {
				results = append(results, recordedMatrixInvoice{Input: c.Input, MadePaid: got})
			}
		})
	}
	if target != "" {
		raw, err := json.Marshal(results)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, raw, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}
