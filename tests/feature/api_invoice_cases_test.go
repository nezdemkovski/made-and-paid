package feature_test

import (
	"cmp"
	"encoding/json"
	"os"
	"testing"
)

type invoiceCaseAmounts struct {
	Key   string
	Input struct {
		IssuedOn        string
		Currency        string
		ExchangeRate    json.Number
		VATPriceMode    string
		RoundTotal      bool
		DocumentType    string
		DiscountPercent json.Number
		Lines           []struct {
			Name      string
			Quantity  json.Number
			UnitPrice json.Number
			VATRate   json.Number
		}
		Payments []struct{ Amount json.Number }
	}
	Observed struct {
		Subtotal   json.Number
		Total      json.Number
		TotalLocal json.Number
		Rounding   json.Number
		PaidAmount json.Number
		Remaining  json.Number
		LineTotals []json.Number
		VATRows    []struct {
			Rate     json.Number
			Base     json.Number
			VAT      json.Number
			VATLocal json.Number
		}
	}
	Ours json.RawMessage
}

func TestInvoiceAPIComputesTheDocumentCaseAmounts(t *testing.T) {
	raw, err := os.ReadFile(documentCasesFile)
	if err != nil {
		t.Fatal(err)
	}
	var recorded struct {
		Invoices []invoiceCaseAmounts
		VATPayer struct{ Invoices []invoiceCaseAmounts }
	}
	if err := json.Unmarshal(raw, &recorded); err != nil {
		t.Fatal(err)
	}
	for _, group := range []struct {
		name  string
		cases []invoiceCaseAmounts
	}{{"non-payer", recorded.Invoices}, {"payer", recorded.VATPayer.Invoices}} {
		t.Run(group.name, func(t *testing.T) {
			api := newInvoicesAPI(t)
			if group.name == "payer" {
				becomeVatPayer(t, api.web)
			}
			for _, c := range group.cases {
				x, f := c.Input, c.Observed

				if x.DocumentType != "" || x.DiscountPercent != "" || len(c.Ours) != 0 {
					continue
				}
				t.Run(c.Key, func(t *testing.T) {
					in := matrixInput{
						Key: c.Key, IssuedOn: x.IssuedOn, Currency: cmp.Or(x.Currency, "CZK"), ExchangeRate: cmp.Or(x.ExchangeRate.String(), "1"),
						VATPriceMode: cmp.Or(x.VATPriceMode, "without_vat"), RoundTotal: x.RoundTotal,
					}
					for _, l := range x.Lines {
						in.Lines = append(in.Lines, matrixLine{l.Name, l.Quantity.String(), l.UnitPrice.String(), l.VATRate.String()})
					}
					for _, p := range x.Payments {
						in.Payments = append(in.Payments, p.Amount.String())
					}
					want := invoiceAmounts{}
					for key, value := range map[string]json.Number{
						"subtotal": f.Subtotal, "total": f.Total, "native_total": f.TotalLocal,
						"rounding": f.Rounding, "paid": f.PaidAmount, "remaining": f.Remaining,
					} {
						if value != "" {
							want[key] = value.String()
						}
					}
					for i, base := range f.LineTotals {
						want["line."+itoa(int64(i+1))+".base"] = base.String()
					}
					for _, v := range f.VATRows {
						for key, value := range map[string]json.Number{"base": v.Base, "tax": v.VAT, "native_tax": v.VATLocal} {
							if value != "" {
								want["vat."+v.Rate.String()+"."+key] = value.String()
							}
						}
					}
					assertInvoiceAmounts(t, apiInvoiceAmounts(t, api, in), want)
				})
			}
		})
	}
}
