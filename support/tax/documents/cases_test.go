package documents_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/tax"

	apptax "app/support/tax"
	"app/support/tax/country"
	"app/support/tax/documents"
)

type documentCase struct {
	Title   string `json:"title"`
	Request struct {
		Invoice      json.RawMessage `json:"invoice"`
		RoundTotal   bool            `json:"round_total"`
		ExchangeRate string          `json:"exchange_rate"`
		UnitNames    []string        `json:"unit_names"`
		Validate     bool            `json:"validate"`
	} `json:"request"`
	Expected struct {
		Total      string `json:"total"`
		Rounding   string `json:"rounding"`
		Payable    string `json:"payable"`
		TotalLocal string `json:"total_local"`
		VAT        []struct {
			Percent     float64 `json:"percent"`
			Base        string  `json:"base"`
			Amount      string  `json:"amount"`
			LocalAmount string  `json:"local_amount"`
		} `json:"vat"`
		LineSums   []string `json:"line_sums"`
		LinePrices []string `json:"line_prices"`
	} `json:"expected"`
}

func TestDocumentCases(t *testing.T) {
	t.Parallel()
	registry := apptax.NewRegistry()
	files, err := filepath.Glob("testdata/cases/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no cases: %v", err)
	}
	for _, file := range files {
		t.Run(strings.TrimSuffix(filepath.Base(file), ".json"), func(t *testing.T) {
			t.Parallel()
			var c documentCase
			data, err := os.ReadFile(file)
			if err == nil {
				err = json.Unmarshal(data, &c)
			}
			if err != nil {
				t.Fatal(err)
			}
			inv := new(bill.Invoice)
			if err := json.Unmarshal(c.Request.Invoice, inv); err != nil {
				t.Fatal(err)
			}
			rate, err := num.AmountFromString(c.Request.ExchangeRate)
			if err != nil {
				t.Fatal(err)
			}
			calc, err := documents.CalculateOwned(inv, documents.Options{
				RoundTotal: c.Request.RoundTotal, ExchangeRate: rate,
				UnitNames: c.Request.UnitNames, Validate: c.Request.Validate, LocalTotals: registry.LocalTotals,
			})
			if err != nil {
				t.Fatal(err)
			}
			same := func(what, want string, have num.Amount) {
				t.Helper()
				if want != "" && !equal(want, have) {
					t.Errorf("%s: want %s, have %s (%s)", what, want, have, c.Title)
				}
			}
			totals := calc.Invoice.Totals
			same("total", c.Expected.Total, totals.Total)
			same("payable", c.Expected.Payable, totals.Payable)
			if c.Expected.Rounding != "" {
				same("rounding", c.Expected.Rounding, amountOrZero(totals.Rounding))
			}
			if c.Expected.TotalLocal != "" {
				same("total in the local currency", c.Expected.TotalLocal, localTotal(calc, c.Expected.Payable == ""))
			}
			if c.Expected.VAT != nil {
				if len(calc.VATRates) != len(c.Expected.VAT) {
					t.Fatalf("%d VAT rows, want %d", len(calc.VATRates), len(c.Expected.VAT))
				}
				local := localRates(calc.Local)
				for i, want := range c.Expected.VAT {
					have := calc.VATRates[i]
					if p := percent(have.Percent); p != want.Percent {
						t.Errorf("VAT row %d: rate %v, want %v", i, p, want.Percent)
					}
					same("VAT base", want.Base, have.Base)
					same("VAT", want.Amount, have.Amount)
					if want.LocalAmount != "" && i < len(local) {
						same("VAT in the local currency", want.LocalAmount, local[i].Amount)
					}
				}
			}
			for i, want := range c.Expected.LineSums {
				same("line sum "+strconv.Itoa(i+1), want, calc.Lines[i].Sum)
			}
			for i, want := range c.Expected.LinePrices {
				same("net unit price "+strconv.Itoa(i+1), want, calc.Lines[i].Price)
			}
		})
	}
}

func equal(want string, have num.Amount) bool {
	w, err := num.AmountFromString(want)
	return err == nil && w.Compare(have) == 0
}

func amountOrZero(a *num.Amount) num.Amount {
	if a == nil {
		return num.MakeAmount(0, 0)
	}
	return *a
}

func percent(p *num.Percentage) float64 {
	if p == nil {
		return 0
	}
	f, _ := strconv.ParseFloat(p.Amount().String(), 64)
	return f
}

func localTotal(calc *documents.Calculation, selfAssessed bool) num.Amount {
	sum, payable := calc.Invoice.Totals.Total, calc.Invoice.Totals.Payable
	if calc.Local != nil {
		sum, payable = calc.Local.Sum, calc.Local.Payable
	}
	if selfAssessed {
		return sum
	}
	return payable
}

func localRates(l *country.LocalTotals) []*tax.RateTotal {
	if l == nil || l.Taxes == nil {
		return nil
	}
	if vat := l.Taxes.Category(tax.CategoryVAT); vat != nil {
		return vat.Rates
	}
	return nil
}
