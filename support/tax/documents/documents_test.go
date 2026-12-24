package documents

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/tax"
)

const (
	supplier = `{"name": "Jan Novák", "tax_id": {"country": "CZ", "code": "12345679"}}`
	customer = `{"name": "Acme s.r.o.", "tax_id": {"country": "CZ", "code": "09982434"}}`
)

func invoice(extra, lines string) json.RawMessage {
	return json.RawMessage(`{"$schema": "https://gobl.org/draft-0/bill/invoice", "$regime": "CZ",
		"issue_date": "2026-12-01", "code": "2026-0001",
		"supplier": ` + supplier + `, "customer": ` + customer + `,
		"lines": [` + lines + `]` + extra + `}`)
}

func line(qty, price, percent string) string {
	return `{"quantity": "` + qty + `", "item": {"name": "Služba", "price": "` + price + `"},
		"taxes": [{"cat": "VAT", "percent": "` + percent + `"}]}`
}

func decoded(t *testing.T, doc json.RawMessage) *bill.Invoice {
	t.Helper()
	inv := new(bill.Invoice)
	if err := json.Unmarshal(doc, inv); err != nil {
		t.Fatal(err)
	}
	return inv
}

func calculate(t *testing.T, doc json.RawMessage, opts Options) *Calculation {
	t.Helper()
	c, err := CalculateOwned(decoded(t, doc), opts)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func amounts(list ...num.Amount) string {
	out := make([]string, len(list))
	for i, a := range list {
		out[i] = a.String()
	}
	return strings.Join(out, " ")
}

func TestCalculatesVATPerRate(t *testing.T) {
	t.Parallel()
	c := calculate(t, invoice(`, "tax": {"rounding": "currency"}`,
		line("1", "33.33", "21%")+","+line("1", "33.33", "21%")+","+line("1", "100", "12%")), Options{})
	if r := c.VATRates; amounts(r[0].Base, r[0].Amount, r[1].Amount) != "66.66 14.00 12.00" {
		t.Fatalf("rates %+v", r)
	}
	if amounts(c.Lines[0].Total, c.Lines[2].Total) != "40.33 112.00" {
		t.Fatalf("line totals %+v", c.Lines)
	}
	if amounts(c.RateTotals...) != "80.66 112.00" || c.Invoice.Totals.Payable.String() != "192.66" {
		t.Fatalf("rate totals %v payable %s", c.RateTotals, c.Invoice.Totals.Payable)
	}
	if c.Foreign || c.Local != nil {
		t.Fatal("local totals of a CZK document")
	}
}

func TestRoundsTheTotalToWholeUnits(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		validate bool
	}{
		{name: "calculated"}, {name: "validated", validate: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tot := calculate(t, invoice("", line("1", "100.55", "21%")), Options{RoundTotal: true, Validate: tc.validate}).Invoice.Totals
			if amounts(tot.TotalWithTax, *tot.Rounding, tot.Payable) != "121.67 0.33 122.00" {
				t.Fatalf("totals %+v", tot)
			}
		})
	}
}

func TestRoundsTheAmountDueAfterAdvances(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, extra, lines, advance, want string
	}{
		{"advance with haléře", "", line("1", "1000.40", "21%"), "605.30", "1210.48 -0.18 1210.30 605.00"},
		{"half a unit due rounds up", "", line("1", "1000.40", "21%"), "604.98", "1210.48 0.50 1210.98 606.00"},
		{"overpayment of half a unit", "", line("1", "1000.00", "21%"), "1210.50", "1210.00 -0.50 1209.50 -1.00"},
		{"whole amount due", "", line("1", "1000.00", "21%"), "605.00", "1210.00 0.00 1210.00 605.00"},
		{"negative half a unit rounds away from zero", "", line("-1", "83.06", "21%"), "", "-100.50 -0.50 -101.00 -101.00"},
		{"EUR from Germany", `, "$regime": "DE", "currency": "EUR", "supplier": {"name": "Muster GmbH"}, "customer": {"name": "Kunde GmbH"}`, line("1", "100.40", "19%"), "50.10", "119.48 -0.38 119.10 69.00"},
		{"USD from the United States", `, "$regime": "US", "currency": "USD", "supplier": {"name": "Acme Inc."}, "customer": {"name": "Client LLC"}`, `{"quantity": "1", "item": {"name": "Service", "price": "100.40"}}`, "50.10", "100.40 -0.30 100.10 50.00"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			extra := tc.extra
			if tc.advance != "" {
				extra += `, "payment": {"advances": [{"description": "Záloha", "amount": "` + tc.advance + `"}]}`
			}
			tot := calculate(t, invoice(extra, tc.lines), Options{RoundTotal: true, Validate: true}).Invoice.Totals
			rounding, due := num.MakeAmount(0, 2), tot.Payable
			if tot.Rounding != nil {
				rounding = *tot.Rounding
			}
			if tot.Due != nil {
				due = *tot.Due
			}
			if got := amounts(tot.TotalWithTax, rounding, tot.Payable, due); got != tc.want {
				t.Fatalf("total, rounding, payable and due %s, want %s", got, tc.want)
			}
		})
	}
}

func TestRecalculatingARoundedDocumentReplacesItsRounding(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, advance, want string }{
		{"same amount due", "605.30", "-0.18 1210.30 605.00"},
		{"amount due became whole", "605.48", "0 1210.48 605.00"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			extra := `, "totals": {"rounding": "-0.48"}, "payment": {"advances": [{"description": "Záloha", "amount": "` + tc.advance + `"}]}`
			tot := calculate(t, invoice(extra, line("1", "1000.40", "21%")), Options{RoundTotal: true, Validate: true}).Invoice.Totals
			rounding := "0"
			if tot.Rounding != nil {
				rounding = tot.Rounding.String()
			}
			if got := rounding + " " + amounts(tot.Payable, *tot.Due); got != tc.want {
				t.Fatalf("rounding, payable and due %s, want %s", got, tc.want)
			}
		})
	}
}

func TestLeavesAWholeTotalUnrounded(t *testing.T) {
	t.Parallel()
	if tot := calculate(t, invoice("", line("2", "50", "21%")), Options{RoundTotal: true}).Invoice.Totals; tot.Rounding != nil {
		t.Fatalf("rounding %s", tot.Rounding)
	}
}

func TestCalculatesADraftWithoutValidatingIt(t *testing.T) {
	t.Parallel()
	c := calculate(t, json.RawMessage(`{"$schema": "https://gobl.org/draft-0/bill/invoice", "$regime": "CZ",
		"issue_date": "2026-12-01", "supplier": {"name": "Jan Novák"}, "lines": [`+line("2", "50", "21%")+`]}`), Options{})
	if c.Invoice.Totals.Payable.String() != "121.00" {
		t.Fatalf("totals %+v", c.Invoice.Totals)
	}
}

func TestRefusals(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		doc     json.RawMessage
		opts    Options
		refused bool
		msg     string
	}{
		{name: "a document that fails its regime", doc: json.RawMessage(strings.Replace(string(invoice("", line("1", "100", "21%"))), "12345679", "12345678", 1)),
			opts: Options{Validate: true}, refused: true},
		{name: "unit names that do not match the lines", doc: invoice("", line("1", "100", "21%")),
			opts: Options{UnitNames: []string{"ks", "h"}}, msg: "unit_names do not match the lines"},
		{name: "an empty document", doc: json.RawMessage(`{"$schema": "https://gobl.org/draft-0/bill/invoice", "$regime": "CZ"}`), opts: Options{Validate: true}, refused: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := CalculateOwned(decoded(t, tc.doc), tc.opts)
			var input *InputError
			var refused *RefusedError
			switch {
			case tc.refused && !errors.As(err, &refused):
				t.Fatalf("err %v, want a refusal", err)
			case !tc.refused && (!errors.As(err, &input) || input.Message != tc.msg):
				t.Fatalf("err %v, want %s", err, tc.msg)
			}
		})
	}
}

func czechUnits(country, name string) (cbc.Key, bool) {
	if country != "CZ" || name != "ks" {
		return "", false
	}
	return "piece", true
}

func TestSetsTheUnitsOfTheLinesFromTheirNames(t *testing.T) {
	t.Parallel()
	withUnit := `{"quantity": "1", "item": {"name": "Služba", "price": "100", "unit": "h"}, "taxes": [{"cat": "VAT", "percent": "21%"}]}`
	for _, tc := range []struct {
		name  string
		doc   json.RawMessage
		names []string
		want  string
	}{
		{name: "a name the country knows", doc: invoice("", line("1", "100", "21%")), names: []string{"ks"}, want: "piece"},
		{name: "a name it does not know", doc: invoice("", line("1", "100", "21%")), names: []string{"balík"}, want: ""},
		{name: "a line with a unit already", doc: invoice("", withUnit), names: []string{"ks"}, want: "h"},
		{name: "the regime from the supplier", doc: json.RawMessage(strings.Replace(string(invoice("", line("1", "100", "21%"))), `"$regime": "CZ",`, "", 1)),
			names: []string{"ks"}, want: "piece"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			inv, err := PrepareOwned(decoded(t, tc.doc), Options{UnitNames: tc.names, UnitKey: czechUnits})
			if err != nil {
				t.Fatal(err)
			}
			if got := inv.Lines[0].Item.Unit.String(); got != tc.want {
				t.Fatalf("unit %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRefusesAnInvalidDocument(t *testing.T) {
	t.Parallel()
	var input *InputError
	var cause *json.UnmarshalTypeError
	got, err := Prepare(json.RawMessage(`"notjson"`), Options{})
	if got != nil || !errors.As(err, &input) || !errors.As(err, &cause) || cause.Value != "string" || err.Error() != "documents: invalid invoice: "+cause.Error() {
		t.Fatalf("err %v, want invalid invoice", err)
	}
}

func TestTakesTheRegimeFromTheSupplier(t *testing.T) {
	t.Parallel()
	inv := decoded(t, invoice("", line("1", "100", "21%")))
	inv.Regime = tax.Regime{}
	prepared, err := PrepareOwned(inv, Options{UnitNames: []string{"ks"}, UnitKey: czechUnits})
	if err != nil {
		t.Fatal(err)
	}
	if prepared.GetRegime() != "CZ" || prepared.Lines[0].Item.Unit != "piece" {
		t.Fatalf("regime %q, unit %q", prepared.GetRegime(), prepared.Lines[0].Item.Unit)
	}
}

func TestGSTContributesToPayableWithoutCreatingVATGroups(t *testing.T) {
	t.Parallel()
	c := calculate(t, json.RawMessage(`{"$regime":"AU","currency":"AUD","issue_date":"2026-12-01",
		"supplier":{"name":"Studio","tax_id":{"country":"AU"}},
		"lines":[{"quantity":"2","item":{"name":"Design","price":"50"},"taxes":[{"cat":"GST","percent":"10%"}]}]}`), Options{})
	if amounts(c.Invoice.Totals.Tax, c.Invoice.Totals.Payable) != "10.00 110.00" || len(c.VATRates) != 0 || len(c.RateTotals) != 0 {
		t.Fatalf("totals %+v, VAT groups %+v, rate totals %v", c.Invoice.Totals, c.VATRates, c.RateTotals)
	}
}
