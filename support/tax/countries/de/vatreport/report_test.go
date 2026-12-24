package vatreport

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/tax/decimal"
)

func TestPriorYearAndStartupThresholdsStayInclusiveUntilFirstCentAbove(t *testing.T) {
	for _, x := range []struct {
		prior, now string
		start      bool
		status     Status
		share      string
	}{
		{"25000", "100000", false, Warning, "100.00"}, {"25000.01", "0", false, Ineligible, "0.00"}, {"0", "25000", true, Warning, "100.00"}, {"0", "25000.01", true, Exceeded, "100.00"}, {"0", "22500", true, Warning, "90.00"}, {"0", "-1", false, Normal, "0.00"},
	} {
		r := Threshold(2026, x.start, []Receipt{{1, date.Date{Year: 2025, Month: 12, Day: 31}, decimal.MustParse(x.prior)}, {2, date.Date{Year: 2026, Month: 1, Day: 1}, decimal.MustParse(x.now)}})
		if r.Status != x.status || r.Share != x.share {
			t.Fatalf("%+v => %+v", x, r)
		}
	}
	got := Threshold(2026, false, []Receipt{{2, date.Date{Year: 2026, Month: 1, Day: 3}, decimal.Int(-20000)}, {1, date.Date{Year: 2026, Month: 1, Day: 2}, decimal.Int(100001)}})
	if got.CrossingID != 1 || got.Status != Exceeded || got.Current != "80001.00" {
		t.Fatal(got)
	}
}

func TestAdvanceAndCreditAppearOnlyOnceInTheirTaxPeriods(t *testing.T) {
	jan := date.Date{Year: Year, Month: 1, Day: 5}
	feb := jan.AddMonths(1)
	mar := jan.AddMonths(2)
	doc := func(id int64, kind models.DocumentType, on date.Date, base, tax, total string) models.Invoice {
		i := models.Invoice{ID: id, DocumentType: kind, IssuedOn: on, Total: numeric.MustParse(total)}
		i.Supplier.V.VatPayer = true
		i.VatRows.V = []models.VatRow{{Rate: numeric.FromInt(19), BaseLocal: numeric.MustParse(base), VatLocal: numeric.MustParse(tax)}}
		return i
	}
	proforma := doc(1, models.DocumentTypeProforma, jan, "100", "19", "119")
	final := doc(2, models.DocumentTypeInvoice, feb, "100", "19", "119")
	final.AdvancesTotal = numeric.MustParse("59.50")
	final.Advances.V = []models.InvoiceAdvance{{InvoiceID: 1, Total: final.AdvancesTotal}}
	credit := doc(3, models.DocumentTypeCorrection, mar, "-10", "-1.90", "-11.90")
	for _, cash := range []bool{false, true} {
		for month, want := range []string{"9.50", "9.50", "0.00", "-1.90"} {
			a := New(Period{Year: Year, Month: month + 1, Months: 1, Cash: cash, Worksheet: true})
			a.AddSale(proforma, []Receipt{{1, jan, decimal.MustParse("59.50")}})
			a.AddSale(final, []Receipt{{2, feb, decimal.MustParse("59.50")}})
			a.AddSale(credit, []Receipt{{3, mar.AddMonths(1), decimal.MustParse("-11.90")}})
			r := a.Finish()
			if month == 2 && !cash && (len(r.Issues) != 1 || r.Issues[0] != ReviewPeriod) {
				t.Fatalf("unsettled credit: %+v", r)
			}
			if r.Balance != want {
				t.Fatalf("month %d cash %v: %+v", month+1, cash, r)
			}
		}
	}
}

func TestMonthlyAndQuarterlyPeriodsRejectUnsupportedBoundaries(t *testing.T) {
	for _, p := range []Period{{Year: 2025, Month: 1, Months: 1}, {Year: 2026, Month: 2, Months: 3}, {Year: 2026, Month: 10, Months: 2}, {Year: 2026, Month: 13, Months: 1}} {
		if p.Valid() {
			t.Fatalf("invalid period accepted: %+v", p)
		}
	}
}

func TestFutureAdvanceTaxDocumentCannotEndTheExemptionToday(t *testing.T) {
	i := models.Invoice{ID: 12, DocumentType: models.DocumentTypeTaxDocument, IssuedOn: date.Date{Year: Year, Month: 4, Day: 8}, Total: numeric.FromInt(25001), SubtotalLocal: numeric.FromInt(25001)}
	p := Period{Year: Year, StartYear: true, AsOf: i.IssuedOn.AddDays(-1)}
	calculate := func() Turnover { a := New(p); a.AddSale(i, nil); return a.Finish().Turnover }
	if got := calculate(); got.Status != Normal || got.Current != "0.00" {
		t.Fatalf("before receipt %+v", got)
	}
	p.AsOf = i.IssuedOn
	if got := calculate(); got.Status != Exceeded || got.CrossingID != 12 {
		t.Fatalf("on receipt %+v", got)
	}
}

func TestTaxSourcesKeepAllAndOnlyTheLinesOfTheirGOBLBands(t *testing.T) {
	i := models.Invoice{ID: 1, DocumentType: models.DocumentTypeInvoice, IssuedOn: date.Date{Year: Year, Month: 3, Day: 8}, Total: numeric.MustParse("24.87")}
	i.Supplier.V.VatPayer = true
	for _, rate := range []int64{19, 7, 19} {
		i.Lines.V = append(i.Lines.V, models.DocumentLine{VatRate: numeric.FromInt(rate)})
	}
	i.VatRows.V = []models.VatRow{{Rate: numeric.FromInt(19), BaseLocal: numeric.MustParse("20.00"), VatLocal: numeric.MustParse("3.80")}, {Rate: numeric.FromInt(7), BaseLocal: numeric.MustParse("1.00"), VatLocal: numeric.MustParse("0.07")}}
	a := New(Period{Year: Year, Month: 3, Months: 1, Worksheet: true})
	a.AddSale(i, nil)
	r := a.Finish()
	if r.Balance != "3.87" || len(r.Sources) != 2 || len(r.Sources[0].Positions) != 2 || r.Sources[0].Positions[0] != 1 || r.Sources[0].Positions[1] != 3 || r.Sources[1].Position != 2 {
		t.Fatalf("%+v", r)
	}
}

func TestForeignAdvanceAndBalanceUseTheirOwnMonths(t *testing.T) {
	jan := date.Date{Year: Year, Month: 1, Day: 8}
	i := models.Invoice{ID: 1, DocumentType: models.DocumentTypeInvoice, IssuedOn: jan.AddMonths(1), Currency: "USD", Total: numeric.MustParse("2793.64")}
	i.Supplier.V.VatPayer = true
	i.VatRows.V = []models.VatRow{{Rate: numeric.FromInt(19), Base: numeric.MustParse("2347.60"), Vat: numeric.MustParse("446.04"), BaseLocal: numeric.MustParse("1985.45"), VatLocal: numeric.MustParse("377.24")}}
	payments := []Receipt{{1, jan, decimal.MustParse("1396.82")}, {1, jan.AddMonths(11), decimal.MustParse("1396.82")}}
	for _, tc := range []struct {
		month   int
		cash    bool
		balance string
	}{{1, false, "190.00"}, {2, false, "188.48"}, {1, true, "190.00"}, {2, true, "0.00"}} {
		a := New(Period{Year: Year, Month: tc.month, Months: 1, Worksheet: true, Cash: tc.cash})
		a.AddSale(i, payments)
		r := a.Finish()
		if r.Balance != tc.balance || len(r.Issues) > 0 {
			t.Errorf("%+v: %+v", tc, r)
		}
	}
	i.Currency = "ZZZ"
	a := New(Period{Year: Year, Month: 1, Months: 1, Worksheet: true, Cash: true})
	a.AddSale(i, payments)
	if r := a.Finish(); len(r.Lines) > 0 || len(r.Issues) != 1 || r.Issues[0] != ReviewRate {
		t.Fatal(r)
	}
}

func TestOnlyServicesSplitEarlyPaymentsAndSmallBusinessesNeverDeduct(t *testing.T) {
	jan := date.Date{Year: Year, Month: 1, Day: 8}
	e := models.Expense{ID: 1, IssuedOn: jan.AddMonths(1), TransferredTaxLiability: true, Currency: "EUR", Total: numeric.FromInt(100), VatPayer: true, VATDeductionPercent: new(50)}
	e.VatRows.V = []models.VatRow{{Rate: numeric.FromInt(19), BaseLocal: numeric.FromInt(100), VatLocal: numeric.FromInt(19)}}
	for _, tc := range []struct {
		kind          models.EUPurchase
		small         bool
		first, second string
	}{
		{models.EUGoods, false, "0.00", "9.50"}, {models.EUService, false, "3.80", "5.70"}, {models.EUService, true, "7.60", "11.40"},
	} {
		e.EUPurchase = tc.kind
		e.VatPayer = !tc.small
		for month, want := range []string{tc.first, tc.second} {
			a := New(Period{Year: Year, Month: month + 1, Months: 1, Worksheet: true, SmallBusiness: tc.small})
			a.AddPurchase(e, []Receipt{{0, jan, decimal.Int(40)}})
			if r := a.Finish(); r.Balance != want || len(r.Issues) > 0 {
				t.Errorf("%+v month %d: %+v", tc, month+1, r)
			}
		}
	}
}
