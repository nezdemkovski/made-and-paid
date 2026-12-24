package feature_test

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"go.laravel.com/numeric"

	"app/actions"
	"app/models"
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

var (
	matrixHundred = numeric.FromInt(100)
	matrixZero    = numeric.FromInt(0)
)

func matrixRound(d numeric.Decimal, places int) numeric.Decimal {
	return d.Round(places)
}

func matrixPercentOf(amount, rate numeric.Decimal) numeric.Decimal {
	return matrixRound(amount.Mul(rate).Div(matrixHundred, amount.Scale()+rate.Scale()+2), 2)
}

func matrixIncludedVAT(total, rate numeric.Decimal) numeric.Decimal {
	return total.Mul(rate).Div(matrixHundred.Add(rate), 2)
}

func expectedInvoiceAmounts(in matrixInput) invoiceAmounts {
	gross := models.VatPriceMode(in.VATPriceMode) == models.VatPriceFromTotalWithVat
	foreign := in.Currency != "CZK"
	exchangeRate := numeric.MustParse(in.ExchangeRate)
	want := invoiceAmounts{}
	var rates []string
	sums := map[string]numeric.Decimal{}
	for i, l := range in.Lines {
		rate := numeric.MustParse(l.VATRate)
		quantity, price := numeric.MustParse(l.Quantity), numeric.MustParse(l.UnitPrice)
		amount := matrixRound(quantity.Mul(price), 2)
		base := amount
		if gross {
			prior := sums[l.VATRate]
			increment := matrixIncludedVAT(prior.Add(amount), rate).Sub(matrixIncludedVAT(prior, rate))
			base = amount.Sub(increment)
		}
		want[fmt.Sprintf("line.%d.base", i+1)] = base.String()
		if _, seen := sums[l.VATRate]; !seen {
			rates = append(rates, l.VATRate)
			sums[l.VATRate] = matrixZero
		}
		sums[l.VATRate] = sums[l.VATRate].Add(amount)
	}
	subtotal, vat, nativeSubtotal, nativeVAT := matrixZero, matrixZero, matrixZero, matrixZero
	for _, r := range rates {
		rate, base := numeric.MustParse(r), sums[r]
		tax := matrixPercentOf(base, rate)
		if gross {
			tax = matrixIncludedVAT(base, rate)
			base = base.Sub(tax)
		}
		nativeBase, nativeTax := base, tax
		if foreign && gross {
			nativeGross := matrixRound(sums[r].Mul(exchangeRate), 2)
			nativeTax = matrixIncludedVAT(nativeGross, rate)
			nativeBase = nativeGross.Sub(nativeTax)
		} else if foreign {
			nativeBase = matrixRound(base.Mul(exchangeRate), 2)
			nativeTax = matrixPercentOf(nativeBase, rate)
		}
		key := "vat." + r
		want[key+".base"], want[key+".tax"] = base.String(), tax.String()
		want[key+".native_base"], want[key+".native_tax"] = nativeBase.String(), nativeTax.String()
		subtotal, vat = subtotal.Add(base), vat.Add(tax)
		nativeSubtotal, nativeVAT = nativeSubtotal.Add(nativeBase), nativeVAT.Add(nativeTax)
	}
	payable := subtotal.Add(vat)
	rounding := matrixZero
	if in.RoundTotal {
		rounding = matrixRound(payable, 0).Sub(payable)
	}
	nativeRounding := rounding
	if foreign {
		nativeRounding = matrixRound(rounding.Mul(exchangeRate), 2)
	}
	total := payable.Add(rounding)
	paid := matrixZero
	for i, p := range in.Payments {
		amount := numeric.MustParse(p)
		want[fmt.Sprintf("payment.%d.amount", i+1)] = amount.String()
		paid = paid.Add(amount)
	}
	remaining := total.Sub(paid)
	if remaining.Sign() < 0 {
		remaining = matrixZero
	}
	want["subtotal"], want["rounding"], want["total"] = subtotal.String(), rounding.String(), total.String()
	want["native_subtotal"] = nativeSubtotal.String()
	want["native_total"] = nativeSubtotal.Add(nativeVAT).Add(nativeRounding).String()
	want["paid"], want["remaining"] = paid.String(), remaining.String()
	return want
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
		fields := map[string]any{"paid_on": in.IssuedOn, "amount": payment}
		if in.Currency != "CZK" {
			fields["local_amount"] = matrixRound(numeric.MustParse(payment).Mul(numeric.MustParse(in.ExchangeRate)), 2).String()
		}
		api.api.PostJSON(api.on(id, "/payments"), fields).AssertCreated()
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
		key := "vat." + row.Rate.String()
		s[key+".base"], s[key+".tax"] = row.Base.String(), row.Vat.String()
		s[key+".native_base"], s[key+".native_tax"] = row.BaseLocal.String(), row.VatLocal.String()
	}
	for i, payment := range d.Payments {
		s[fmt.Sprintf("payment.%d.amount", i+1)] = payment.Amount.String()
	}
	return s
}

func assertInvoiceAmounts(t *testing.T, got, want invoiceAmounts) {
	t.Helper()
	for key, expected := range want {
		actual, present := got[key]
		a, aErr := numeric.Parse(actual)
		b, bErr := numeric.Parse(expected)
		if !present || aErr != nil || bErr != nil || a.Cmp(b) != 0 {
			t.Errorf("%s: API %q, expected %q", key, actual, expected)
		}
	}
}

func TestInvoiceAPIMatrix(t *testing.T) {
	raw, err := os.ReadFile("testdata/invoice-api-matrix.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []matrixInput
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatalf("invalid invoice matrix: %v", err)
	}
	api := newInvoicesAPI(t)
	becomeVatPayer(t, api.web)
	for _, in := range cases {
		t.Run(in.Key, func(t *testing.T) {
			want := expectedInvoiceAmounts(in)
			got := apiInvoiceAmounts(t, api, in)
			if len(got) != len(want) {
				t.Errorf("API returned %d amounts, expected %d", len(got), len(want))
			}
			assertInvoiceAmounts(t, got, want)
		})
	}
}

func TestGrossInvoiceLineAndRateShareTheSameHalfHeller(t *testing.T) {
	api := newInvoicesAPI(t)
	becomeVatPayer(t, api.web)
	got := apiInvoiceAmounts(t, api, matrixInput{
		IssuedOn: "2026-03-10", Currency: "CZK", ExchangeRate: "1", VATPriceMode: string(models.VatPriceFromTotalWithVat),
		Lines: []matrixLine{{Name: "Gross item", Quantity: "1", UnitPrice: "0.14", VATRate: "12"}},
	})
	assertInvoiceAmounts(t, got, invoiceAmounts{"line.1.base": "0.12", "vat.12.base": "0.12", "vat.12.tax": "0.02", "subtotal": "0.12", "total": "0.14", "remaining": "0.14"})
}
