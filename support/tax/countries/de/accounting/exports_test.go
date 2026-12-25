package accounting

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/tax/decimal"
)

func TestPostingFailuresLeaveNoPartialEntriesOrTotals(t *testing.T) {
	a := decimal.MustParse
	b := Batch{Settings: Settings{Chart: SKR03, Advisor: "1234", Client: "1", Start: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}}
	if !b.Valid() {
		t.Fatal("valid client rejected")
	}
	base := Document{Contact: 29999, Number: "A-1", Date: "2026-01-01", Total: a("119"), Splits: []Split{{"19", a("119"), a("19")}}}
	for _, change := range []func(*Document){
		func(d *Document) { d.Contact = 30000 },
		func(d *Document) { d.Date = "2026-02-01" },
		func(d *Document) { d.Small = true },
		func(d *Document) { d.Total = a("118.99") },
		func(d *Document) {
			d.Total = a("224")
			d.Splits = append(d.Splits, Split{"5", a("105"), a("5")})
		},
		func(d *Document) {
			d.Total = a("119.001")
			d.Splits = append(d.Splits, Split{"19", a("0.001"), a("0")})
		},
	} {
		d := base
		change(&d)
		if b.Add(d) || b.Count != 0 || !b.Sales.IsZero() || b.rows.Len() != 0 {
			t.Fatal(d)
		}
	}
	base.Splits = append(base.Splits, Split{"7", a("0"), a("0")})
	if !b.Add(base) || b.Count != 1 || b.Sales.Compare(a("119")) != 0 {
		t.Fatal(b.Count, b.Sales)
	}
}

func TestExpensesWithoutInputCreditPostGrossAndSmallSalesUseTheirOwnAccount(t *testing.T) {
	a := decimal.MustParse
	n := numeric.FromInt
	b := Batch{Settings: Settings{Chart: SKR04, Start: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}}
	d := Document{Contact: 1, Number: "1", Date: "2026-01-31", Total: a("119"), Expense: true, Splits: PostingSplits([]models.VatRow{{Rate: n(19), Total: n(119), Vat: n(19)}}, n(119), n(19))}
	if !b.Add(d) {
		t.Fatal(d)
	}
	d.Splits = PostingSplits(nil, n(119), n(0))
	if !b.Add(d) {
		t.Fatal(d)
	}
	d.Expense, d.Small = false, true
	if !b.Add(d) {
		t.Fatal(d)
	}
	raw, err := b.Encode(b.Start)
	if err != nil || strings.Count(string(raw), ";70001;6300;;") != 2 || !strings.Contains(string(raw), ";10001;4185;;") {
		t.Fatal(err, string(raw))
	}
	if len(PostingSplits(nil, n(119), n(19))) != 0 {
		t.Fatal("missing taxable bands posted at zero")
	}
}

func TestCashLedgerRetainsUntaggedCostsAndRejectsUnknownExpenseCodes(t *testing.T) {
	if _, ok := ExpenseField([]string{"EUR-111"}); ok {
		t.Fatal("income tag used for expense")
	}
	field, ok := ExpenseField([]string{"travel"})
	if !ok || field != "" {
		t.Fatal(field)
	}
	a := decimal.MustParse
	var s Statement
	s.Add(Cash{Field: field, Gross: a("19"), Paid: a("19")}, true)
	s.Add(Cash{Field: Taxable, Gross: a("119"), Paid: a("119"), VAT: a("19")}, false)
	report := s.Worksheet(2026)
	for _, want := range []string{"ohne Zuordnung - prüfen;19,00", "140;Vereinnahmte Umsatzsteuer;19,00", "Vorläufiger Überschuss;100,00"} {
		if !strings.Contains(report, want) {
			t.Fatal(report)
		}
	}
	for _, tc := range []struct {
		month time.Month
		day   int
		flag  bool
	}{{1, 10, true}, {1, 11, false}, {12, 21, false}, {12, 22, true}} {
		if ReviewPaymentDate(date.Date{Year: 2026, Month: tc.month, Day: tc.day}) != tc.flag {
			t.Fatal(tc)
		}
	}
}

func TestOnlyDomesticNonzeroVATCanBypassSupplierReview(t *testing.T) {
	for _, country := range []string{"", "DE", "AT"} {
		if !DomesticInputVAT(country, decimal.Zero()) || DomesticInputVAT(country, decimal.Int(-19)) != (country == "DE") {
			t.Fatal(country)
		}
	}
}
