package vatreport

import (
	"testing"

	"github.com/invopop/gobl/num"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/tax/decimal"
)

var published = map[MonthlyRate]num.Amount{
	{Month: date.Date{Year: 2026, Month: 1, Day: 1}, Currency: "USD"}: num.MakeAmount(11738, 4),
	{Month: date.Date{Year: 2026, Month: 2, Day: 1}, Currency: "USD"}: num.MakeAmount(11824, 4),
}

func TestPriorYearAndStartupThresholdsStayInclusiveUntilFirstCentAbove(t *testing.T) {
	for _, x := range []struct {
		prior, now string
		start      bool
		status     Status
		share      string
		aboveLimit bool
	}{
		{"25000", "100000", false, Warning, "100.00", false},
		{"25000.01", "0", false, Ineligible, "0.00", false},
		{"25000.01", "100001", false, Ineligible, "100.00", true},
		{"0", "25000", true, Warning, "100.00", false},
		{"0", "25000.01", true, Exceeded, "100.00", true},
		{"0", "22500", true, Warning, "90.00", false},
		{"0", "-1", false, Normal, "0.00", false},
	} {
		r := Threshold(2026, x.start, []Receipt{{1, date.Date{Year: 2025, Month: 12, Day: 31}, decimal.MustParse(x.prior)}, {2, date.Date{Year: 2026, Month: 1, Day: 1}, decimal.MustParse(x.now)}})
		if r.Status != x.status || r.Share != x.share || r.AboveLimit != x.aboveLimit || x.status == Ineligible && r.CrossingID != 0 {
			t.Fatalf("%+v => %+v", x, r)
		}
	}
	got := Threshold(2026, false, []Receipt{{2, date.Date{Year: 2026, Month: 1, Day: 3}, decimal.Int(-20000)}, {1, date.Date{Year: 2026, Month: 1, Day: 2}, decimal.Int(100001)}})
	if got.CrossingID != 1 || got.Status != Exceeded || got.Current != "80001.00" || got.AboveLimit {
		t.Fatal(got)
	}
}

func TestThresholdLinksOnlyOneInvoiceOnTheFirstCrossingDay(t *testing.T) {
	day := date.Date{Year: 2026, Month: 1, Day: 2}
	first := Receipt{1, day, decimal.Int(15000)}
	second := Receipt{2, day, decimal.Int(15000)}
	refund := Receipt{3, day.AddDays(1), decimal.Int(-6000)}
	later := Receipt{4, day.AddDays(2), decimal.Int(2000)}
	for _, tc := range []struct {
		receipts []Receipt
		current  string
		id       int64
	}{
		{[]Receipt{first, first}, "30000.00", 1},
		{[]Receipt{second, first, refund}, "24000.00", 0},
		{[]Receipt{first, second, refund, later}, "26000.00", 0},
		{[]Receipt{{1, day, decimal.Int(26000)}, second}, "41000.00", 0},
		{[]Receipt{{1, day, decimal.Int(28000)}, {2, day, decimal.Int(-2000)}}, "26000.00", 0},
	} {
		got := Threshold(2026, true, tc.receipts)
		if got.Status != Exceeded || got.Current != tc.current || got.CrossingID != tc.id {
			t.Errorf("%+v => %+v", tc, got)
		}
	}
}

func TestSameDayRefundRequiresReviewOnlyWhenReceiptsCouldExceedLimit(t *testing.T) {
	day := date.Date{Year: 2026, Month: 1, Day: 2}
	payments := []Receipt{{1, day, decimal.Int(25000)}, {2, day, decimal.Int(-2000)}}
	if got := Threshold(2026, true, payments); got.Status != Warning || got.Current != "23000.00" {
		t.Fatal(got)
	}
	payments[0].Amount = decimal.MustParse("25000.01")
	payments = append(payments, Receipt{3, day.AddDays(1), decimal.Int(-1000)})
	if got := Threshold(2026, true, payments); got.Status != ReviewOrder || got.Current != "22000.01" || got.CrossingID != 0 {
		t.Fatal(got)
	}
}

func TestAdvanceAndCreditAppearOnlyOnceInTheirTaxPeriods(t *testing.T) {
	jan := date.Date{Year: 2026, Month: 1, Day: 5}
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
			a := New(Period{Year: 2026, Month: month + 1, Months: 1, Cash: cash, Worksheet: true})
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
	for _, p := range []Period{{Year: 2025, Month: 1, Months: 1}, {Year: 2026, Month: 2, Months: 3}, {Year: 2026, Month: 10, Months: 2}, {Year: 2026, Month: 13, Months: 1}, {Year: 2028, Month: 1, Months: 1}} {
		if p.Valid() {
			t.Fatalf("invalid period accepted: %+v", p)
		}
	}
	for _, p := range []Period{{Year: 2026, Month: 12, Months: 1}, {Year: 2027, Month: 1, Months: 1}, {Year: 2027, Month: 10, Months: 3}} {
		if !p.Valid() {
			t.Fatalf("supported period rejected: %+v", p)
		}
	}
}

func TestFutureAdvanceTaxDocumentCannotEndTheExemptionToday(t *testing.T) {
	i := models.Invoice{ID: 12, DocumentType: models.DocumentTypeTaxDocument, IssuedOn: date.Date{Year: 2026, Month: 4, Day: 8}, Total: numeric.FromInt(25001), SubtotalLocal: numeric.FromInt(25001)}
	p := Period{Year: 2026, StartYear: true, AsOf: i.IssuedOn.AddDays(-1)}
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
	i := models.Invoice{ID: 1, DocumentType: models.DocumentTypeInvoice, IssuedOn: date.Date{Year: 2026, Month: 3, Day: 8}, Total: numeric.MustParse("24.87")}
	i.Supplier.V.VatPayer = true
	for _, rate := range []int64{19, 7, 19} {
		i.Lines.V = append(i.Lines.V, models.DocumentLine{VatRate: numeric.FromInt(rate)})
	}
	i.VatRows.V = []models.VatRow{{Rate: numeric.FromInt(19), BaseLocal: numeric.MustParse("20.00"), VatLocal: numeric.MustParse("3.80")}, {Rate: numeric.FromInt(7), BaseLocal: numeric.MustParse("1.00"), VatLocal: numeric.MustParse("0.07")}}
	a := New(Period{Year: 2026, Month: 3, Months: 1, Worksheet: true})
	a.AddSale(i, nil)
	r := a.Finish()
	if r.Balance != "3.87" || len(r.Sources) != 2 || len(r.Sources[0].Positions) != 2 || r.Sources[0].Positions[0] != 1 || r.Sources[0].Positions[1] != 3 || r.Sources[1].Position != 2 {
		t.Fatalf("%+v", r)
	}
}

func TestForeignAdvanceAndBalanceUseTheirOwnMonths(t *testing.T) {
	jan := date.Date{Year: 2026, Month: 1, Day: 8}
	i := models.Invoice{ID: 1, DocumentType: models.DocumentTypeInvoice, IssuedOn: jan.AddMonths(1), Currency: "USD", ExchangeRate: numeric.MustParse("0.8457374830852503"), Total: numeric.MustParse("2793.64")}
	i.Supplier.V.VatPayer = true
	i.VatRows.V = []models.VatRow{{Rate: numeric.FromInt(19), Base: numeric.MustParse("2347.60"), Vat: numeric.MustParse("446.04"), BaseLocal: numeric.MustParse("1985.45"), VatLocal: numeric.MustParse("377.24")}}
	payments := []Receipt{{1, jan, decimal.MustParse("1396.82")}, {1, jan.AddMonths(11), decimal.MustParse("1396.82")}}
	for _, tc := range []struct {
		month   int
		cash    bool
		balance string
	}{{1, false, "190.00"}, {2, false, "188.48"}, {1, true, "190.00"}, {2, true, "0.00"}} {
		a := New(Period{Quotes: published, Year: 2026, Month: tc.month, Months: 1, Worksheet: true, Cash: tc.cash})
		a.AddSale(i, payments)
		r := a.Finish()
		if r.Balance != tc.balance || len(r.Issues) > 0 {
			t.Errorf("%+v: %+v", tc, r)
		}
	}
	missing := New(Period{Year: 2026, Month: 1, Months: 1, Worksheet: true, Cash: true})
	missing.AddSale(i, payments)
	if r := missing.Finish(); len(r.Lines) > 0 || len(r.Issues) != 1 || r.Issues[0] != ReviewRate {
		t.Fatal(r)
	}
	i.Currency = "ZZZ"
	a := New(Period{Quotes: published, Year: 2026, Month: 1, Months: 1, Worksheet: true, Cash: true})
	a.AddSale(i, payments)
	if r := a.Finish(); len(r.Lines) > 0 || len(r.Issues) != 1 || r.Issues[0] != ReviewRate {
		t.Fatal(r)
	}
}

func TestOnlyServicesSplitEarlyPaymentsAndSmallBusinessesNeverDeduct(t *testing.T) {
	jan := date.Date{Year: 2026, Month: 1, Day: 8}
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
			a := New(Period{Year: 2026, Month: month + 1, Months: 1, Worksheet: true, SmallBusiness: tc.small})
			a.AddPurchase(e, []Receipt{{0, jan, decimal.Int(40)}})
			if r := a.Finish(); r.Balance != want || len(r.Issues) > 0 {
				t.Errorf("%+v month %d: %+v", tc, month+1, r)
			}
		}
	}
}

func TestSplitDeductionReconcilesToQuarterAndKeepsBothDates(t *testing.T) {
	jan := date.Date{Year: 2026, Month: 1, Day: 8}
	e := models.Expense{ID: 1, IssuedOn: jan.AddMonths(1), TransferredTaxLiability: true, Currency: "EUR", Total: numeric.FromInt(10), VatPayer: true, VATDeductionPercent: new(50), EUPurchase: models.EUService}
	e.VatRows.V = []models.VatRow{{Rate: numeric.FromInt(19), BaseLocal: numeric.FromInt(10), VatLocal: numeric.MustParse("1.90")}}
	for idx, p := range [][2]int{{1, 1}, {2, 1}, {1, 3}} {
		a := New(Period{Year: 2026, Month: p[0], Months: p[1], Worksheet: true})
		a.AddPurchase(e, []Receipt{{0, jan, decimal.Int(5)}})
		r := a.Finish()
		if r.Balance != []string{"0.47", "0.48", "0.95"}[idx] || idx == 2 && (len(r.Sources) != 4 || r.Sources[2].Date != "2026-01-08" || r.Sources[3].Date != "2026-02-08") {
			t.Errorf("%+v", r)
		}
	}
}

func TestOrdinaryInputRequiresDomesticEvidenceAndUsesLaterReceipt(t *testing.T) {
	jan := date.Date{Year: 2026, Month: 1, Day: 8}
	feb := jan.AddMonths(1)
	e := models.Expense{IssuedOn: jan, ReceivedOn: &feb, VatPayer: true, VatTotalLocal: numeric.FromInt(19), VATDeductionPercent: new(50)}
	check := func(month int, balance string, issue Issue, source Box) {
		t.Helper()
		a := New(Period{Year: 2026, Month: month, Months: 1, Worksheet: true})
		a.AddPurchase(e, nil)
		r := a.Finish()
		if r.Balance != balance || issue != "" && (len(r.Issues) != 1 || r.Issues[0] != issue) || issue == "" && len(r.Issues) > 0 || source != "" && (len(r.Sources) != 1 || r.Sources[0].Box != source) || source == "" && len(r.Lines) > 0 {
			t.Fatal(r)
		}
	}
	check(2, "0.00", ReviewPurchase, "")
	e.Supplier = &db.JSON[models.PartySnapshot]{V: models.PartySnapshot{Country: new("AT")}}
	check(2, "0.00", ReviewPurchase, "")
	e.Supplier.V.Country = new("DE")
	check(1, "0.00", "", "")
	check(2, "-9.50", "", Input)
	e.ReceivedOn = nil
	check(1, "-9.50", ReviewPurchase, Input)
	e.VatTotalLocal = numeric.FromInt(0)
	check(1, "0.00", "", "")
}

func TestAcquisitionDateIsBoundedAndUnsupportedBandsStayOutOfDeduction(t *testing.T) {
	jan := date.Date{Year: 2026, Month: 1, Day: 8}
	e := models.Expense{IssuedOn: jan.AddMonths(2), TaxableFulfillmentDue: &jan, TransferredTaxLiability: true, EUPurchase: models.EUGoods, VatPayer: true, Total: numeric.FromInt(200)}
	e.VatRows.V = []models.VatRow{{Rate: numeric.FromInt(7), BaseLocal: numeric.FromInt(100), VatLocal: numeric.FromInt(7)}, {Rate: numeric.FromInt(20), BaseLocal: numeric.FromInt(100), VatLocal: numeric.FromInt(20)}}
	a := New(Period{Year: 2026, Month: 2, Months: 1, Worksheet: true})
	a.AddPurchase(e, nil)
	r := a.Finish()
	if len(r.Issues) != 1 || r.Issues[0] != ReviewPurchase || len(r.Lines) != 2 || r.Lines[0].Box != ReducedAcquisition || r.Lines[0].Tax != "7.00" || r.Lines[1].Tax != "7.00" || r.Sources[0].Date != "2026-02-28" || r.Balance != "0.00" {
		t.Fatal(r)
	}
}

func TestPrepaidZeroRateSupplyKeepsFullBaseAndIgnoresAdvanceDocuments(t *testing.T) {
	jan := date.Date{Year: 2026, Month: 1, Day: 8}
	i := models.Invoice{IssuedOn: jan, TaxableFulfillmentDue: new(jan.AddMonths(1)), DocumentType: models.DocumentTypeInvoice, Currency: "EUR", Total: numeric.FromInt(120), AdvancesTotal: numeric.FromInt(60)}
	i.Supplier.V.VatPayer = true
	i.Supplier.V.VatNo = new("DE111111125")
	i.Client.V.Country = new("AT")
	i.Client.V.VatNo = new("ATU12345675")
	i.Lines.V = []models.DocumentLine{{VatTreatment: models.VatIntraCommunity}}
	i.LineSummaries.V = []models.LineSummary{{Base: i.Total}}
	i.VatRows.V = []models.VatRow{{BaseLocal: i.Total}}
	i.VatRowsAfterAdvances = &db.JSON[[]models.AdvanceVatRow]{V: []models.AdvanceVatRow{{BaseLocal: i.AdvancesTotal}}}
	a := New(Period{Year: 2026, Month: 2, Months: 1, Worksheet: true})
	a.AddSale(i, nil)
	i.TransferredTaxLiability = true
	a.AddSale(i, nil)
	i.DocumentType = models.DocumentTypeTaxDocument
	a.AddSale(i, nil)
	r := a.Finish()
	if len(r.ZM) != 2 || r.ZM[0].Kind != Delivery || r.ZM[1].Kind != B2BService || r.ZM[0].Base != "120" || r.ZM[1].Base != "120" || len(r.Issues) > 0 {
		t.Fatal(r)
	}
}

func TestMixedExemptionsSplitOnlyWithKnownLocalLineAmounts(t *testing.T) {
	i := models.Invoice{IssuedOn: date.Date{Year: 2026, Month: 1, Day: 8}, DocumentType: models.DocumentTypeInvoice, Currency: "EUR", Total: numeric.FromInt(90)}
	i.Supplier.V.VatPayer = true
	i.Supplier.V.VatNo = new("DE111111125")
	i.Client.V.Country = new("AT")
	i.Client.V.VatNo = new("ATU12345675")
	i.Lines.V = []models.DocumentLine{{VatTreatment: models.VatIntraCommunity}, {VatTreatment: models.VatExport}, {}, {OutsideVAT: true}}
	for range i.Lines.V {
		i.LineSummaries.V = append(i.LineSummaries.V, models.LineSummary{Base: numeric.FromInt(30)})
	}
	i.VatRows.V = []models.VatRow{{BaseLocal: i.Total}}
	run := func() Report {
		a := New(Period{Year: 2026, Month: 1, Months: 1, Worksheet: true})
		a.AddSale(i, nil)
		return a.Finish()
	}
	if r := run(); len(r.Lines) != 2 || r.Lines[0].Box != Goods || r.Lines[1].Box != Export || r.Lines[1].Base != "30" || len(r.ZM) != 1 || r.ZM[0].Base != "30" || len(r.Issues) != 1 || r.Issues[0] != ReviewSupply {
		t.Fatal(r)
	}
	i.Currency = "USD"
	if r := run(); len(r.Lines) > 0 || len(r.Issues) != 1 || r.Issues[0] != ReviewSupply {
		t.Fatal(r)
	}
	i.Currency = "EUR"
	i.LineSummaries.V = nil
	if r := run(); len(r.Lines) > 0 || len(r.Issues) != 1 || r.Issues[0] != ReviewSupply {
		t.Fatal(r)
	}
}

func TestReverseChargeDistinguishesDomesticForeignAndIncompleteEUIdentifiers(t *testing.T) {
	i := models.Invoice{IssuedOn: date.Date{Year: 2026, Month: 1, Day: 8}, DocumentType: models.DocumentTypeInvoice, TransferredTaxLiability: true, Total: numeric.FromInt(100)}
	i.Supplier.V.VatPayer = true
	i.VatRows.V = []models.VatRow{{BaseLocal: i.Total}}
	for _, tc := range []struct {
		country string
		box     Box
	}{{"DE", DomesticRC}, {"US", Foreign}, {"AT", Review}} {
		i.Client.V.Country = &tc.country
		a := New(Period{Year: 2026, Month: 1, Months: 1, Worksheet: true})
		a.AddSale(i, nil)
		r := a.Finish()
		if len(r.ZM) > 0 || len(r.Sources) != 1 || r.Sources[0].Box != tc.box || tc.box == Review && (len(r.Issues) != 1 || r.Issues[0] != ReviewVATID) {
			t.Fatal(r)
		}
	}
	a := New(Period{Year: 2026, Month: 2, Months: 1, Worksheet: true})
	a.AddSale(i, nil)
	if r := a.Finish(); len(r.Issues)+len(r.Sources) > 0 {
		t.Fatal(r)
	}
}

func TestPayerChangesFlagPastDocumentsAndNeverCreateNewCredit(t *testing.T) {
	jan := date.Date{Year: 2026, Month: 1, Day: 8}
	i := models.Invoice{IssuedOn: jan, DocumentType: models.DocumentTypeInvoice, Total: numeric.FromInt(119)}
	i.Supplier.V.VatPayer = true
	for _, month := range []int{1, 2} {
		a := New(Period{Year: 2026, Month: month, Months: 1, Worksheet: true, SmallBusiness: true})
		a.AddSale(i, []Receipt{{1, jan.AddMonths(1), decimal.Int(119)}})
		if r := a.Finish(); len(r.Issues) != 1 || r.Issues[0] != ReviewStatus || len(r.Lines) != 0 {
			t.Fatal(r)
		}
	}
	a := New(Period{Year: 2026, Month: 1, Months: 1, Worksheet: true, SmallBusiness: true})
	a.AddPurchase(models.Expense{IssuedOn: jan, VatPayer: true, VatTotalLocal: numeric.FromInt(19)}, nil)
	if r := a.Finish(); len(r.Issues) != 1 || r.Issues[0] != ReviewStatus || len(r.Lines) != 0 {
		t.Fatal(r)
	}
	i.Supplier.V.VatPayer = false
	a = New(Period{Year: 2026, Month: 1, Months: 1, Worksheet: true})
	a.AddSale(i, nil)
	if r := a.Finish(); len(r.Issues) != 1 || r.Issues[0] != ReviewSupply || len(r.Lines) != 0 {
		t.Fatal(r)
	}
}

func TestCashOverpaymentCapsRevenueAndFlagsZeroOrUnsupportedBands(t *testing.T) {
	jan := date.Date{Year: 2026, Month: 1, Day: 8}
	i := models.Invoice{IssuedOn: jan, DocumentType: models.DocumentTypeInvoice, Total: numeric.FromInt(119)}
	i.Supplier.V.VatPayer = true
	i.VatRows.V = []models.VatRow{{Rate: numeric.FromInt(19), BaseLocal: numeric.FromInt(100), VatLocal: numeric.FromInt(19)}, {}}
	payment := []Receipt{{1, jan, decimal.Int(130)}}
	a := New(Period{Year: 2026, Month: 1, Months: 1, Worksheet: true, Cash: true})
	a.AddSale(i, payment)
	if r := a.Finish(); len(r.Issues) != 1 || r.Issues[0] != ReviewReceipts || r.Balance != "19.00" {
		t.Fatal(r)
	}
	a = New(Period{Year: 2026})
	a.AddSale(i, payment)
	i.TransferredTaxLiability = true
	i.Client.V.Country = new("AT")
	a.AddSale(i, payment)
	if r := a.Finish(); r.Turnover.Current != "100.00" {
		t.Fatal(r)
	}
	i.TransferredTaxLiability = false
	i.Total = numeric.FromInt(0)
	i.VatRows.V[0].Rate = numeric.FromInt(20)
	a = New(Period{Year: 2026, Month: 1, Months: 1, Worksheet: true, Cash: true})
	a.AddSale(i, payment)
	if r := a.Finish(); len(r.Issues) != 2 || r.Issues[0] != ReviewSupply || r.Issues[1] != ReviewReceipts || r.Balance != "0.00" {
		t.Fatal(r)
	}
}

func TestForeignAdvanceTaxDocumentAndFinalBalanceUseTheirOwnStoredRates(t *testing.T) {
	jan := date.Date{Year: 2026, Month: 1, Day: 8}
	i := models.Invoice{IssuedOn: jan, DocumentType: models.DocumentTypeTaxDocument, Total: numeric.FromInt(119), Currency: "USD"}
	i.Supplier.V.VatPayer = true
	i.VatRows.V = []models.VatRow{{Rate: numeric.FromInt(19), Base: numeric.FromInt(100), Vat: numeric.FromInt(19), BaseLocal: numeric.FromInt(90), VatLocal: numeric.MustParse("17.10")}}
	a := New(Period{Year: 2026, Month: 1, Months: 3, Worksheet: true})
	a.AddSale(i, nil)
	i.DocumentType = models.DocumentTypeInvoice
	i.IssuedOn = jan.AddMonths(1)
	i.ExchangeRate = numeric.MustParse("0.8")
	i.Total = numeric.FromInt(238)
	i.AdvancesTotal = numeric.FromInt(119)
	i.VatRowsAfterAdvances = &db.JSON[[]models.AdvanceVatRow]{V: []models.AdvanceVatRow{{Rate: numeric.FromInt(19), Base: numeric.FromInt(100), Vat: numeric.FromInt(19), BaseLocal: numeric.FromInt(70), VatLocal: numeric.MustParse("13.30")}}}
	a.AddSale(i, nil)
	if r := a.Finish(); r.Balance != "32.30" || len(r.Sources) != 2 || r.Sources[1].Base != "80.00" || r.Sources[1].Tax != "15.20" {
		t.Fatal(r)
	}
}

func TestZeroGrossCorrectionKeepsBothVATBandsForCashPeriodReview(t *testing.T) {
	on := date.Date{Year: 2026, Month: 3, Day: 12}
	i := models.Invoice{ID: 42, DocumentType: models.DocumentTypeCorrection, IssuedOn: on, Currency: "EUR"}
	i.Supplier.V.VatPayer = true
	i.Lines.V = []models.DocumentLine{{VatRate: numeric.FromInt(19)}, {VatRate: numeric.FromInt(7)}}
	i.VatRows.V = []models.VatRow{
		{Rate: numeric.FromInt(19), BaseLocal: numeric.FromInt(-107), VatLocal: numeric.MustParse("-20.33")},
		{Rate: numeric.FromInt(7), BaseLocal: numeric.FromInt(119), VatLocal: numeric.MustParse("8.33")},
	}
	report := func(month int, cash bool) Report {
		a := New(Period{Year: 2026, Month: month, Months: 1, Cash: cash, Worksheet: true})
		a.AddSale(i, nil)
		return a.Finish()
	}
	cash := report(3, true)
	if cash.Balance != "0.00" || len(cash.Lines) != 0 || len(cash.Issues) != 1 || cash.Issues[0] != ReviewPeriod || len(cash.Sources) != 2 {
		t.Fatalf("cash basis without a set-off date: %+v", cash)
	}
	for j, want := range []Line{{Box: Review, Base: "-107.00", Tax: "-20.33"}, {Box: Review, Base: "119.00", Tax: "8.33"}} {
		s := cash.Sources[j]
		if s.ID != i.ID || s.Position != j+1 || s.Date != on.String() || s.Line != want {
			t.Fatalf("correction source: %+v", s)
		}
	}
	if next := report(4, true); len(next.Sources) != 0 || len(next.Issues) != 0 {
		t.Fatalf("unrelated month: %+v", next)
	}
	if accrual := report(3, false); accrual.Balance != "-12.00" || len(accrual.Lines) != 2 || len(accrual.Issues) != 1 || accrual.Issues[0] != ReviewPeriod {
		t.Fatalf("accrual basis: %+v", accrual)
	}
}

func TestForeignAdvanceLeavesUnroundedSupplyShareBeforeEuroConversion(t *testing.T) {
	jan := date.Date{Year: 2026, Month: 1, Day: 8}
	feb := jan.AddMonths(1)
	n := numeric.MustParse
	i := models.Invoice{ID: 1, DocumentType: models.DocumentTypeInvoice, IssuedOn: feb, Currency: "USD", Total: n("98.48"), ExchangeRate: n("0.8457374830852503")}
	i.Supplier.V.VatPayer = true
	i.VatRows.V = []models.VatRow{{Rate: n("19"), Base: n("82.76"), Vat: n("15.72"), BaseLocal: n("69.99"), VatLocal: n("13.29")}}
	run := func(amount string) Report {
		a := New(Period{Year: 2026, Month: 2, Months: 1, Worksheet: true, Quotes: published})
		a.AddSale(i, []Receipt{{1, jan, decimal.MustParse(amount)}})
		return a.Finish()
	}
	if r := run("49.24"); r.Balance != "6.65" || len(r.Issues) > 0 || len(r.Sources) != 1 || r.Sources[0].Base != "35.00" || r.Sources[0].Tax != "6.65" {
		t.Fatal(r)
	}
	i.ExchangeRate = n("0")
	if r := run("49.24"); len(r.Issues) != 1 || r.Issues[0] != ReviewRate || len(r.Lines) > 0 {
		t.Fatal(r)
	}
	if r := run("98.48"); len(r.Issues)+len(r.Lines) > 0 {
		t.Fatal(r)
	}
}

func TestForeignCashVATIsIndependentOfReceiptOrderWithinMonth(t *testing.T) {
	jan := date.Date{Year: 2026, Month: 1, Day: 8}
	n := numeric.MustParse
	i := models.Invoice{ID: 1, DocumentType: models.DocumentTypeInvoice, IssuedOn: jan, Currency: "USD", Total: n("1396.82"), ExchangeRate: n("0.8519338899301414")}
	i.Supplier.V.VatPayer = true
	i.VatRows.V = []models.VatRow{{Rate: n("19"), Base: n("1173.80"), Vat: n("223.02"), BaseLocal: n("1000"), VatLocal: n("190")}}
	for _, amounts := range [][]string{{"1396.82"}, {"101", "123", "1172.82"}, {"123", "101", "1172.82"}} {
		a := New(Period{Year: 2026, Month: 1, Months: 1, Worksheet: true, Cash: true, Quotes: published})
		var ps []Receipt
		for _, v := range amounts {
			ps = append(ps, Receipt{1, jan, decimal.MustParse(v)})
		}
		a.AddSale(i, ps)
		r := a.Finish()
		if r.Balance != "190.00" || len(r.Issues) != 0 || len(r.Lines) != 1 || r.Lines[0].Base != "1000" || len(r.Sources) != len(ps) {
			t.Errorf("%v: %+v", amounts, r)
		}
	}
	a := New(Period{Year: 2026, Month: 1, Months: 3, Worksheet: true, Cash: true, Quotes: published})
	half := decimal.MustParse("698.41")
	a.AddSale(i, []Receipt{{1, jan, half}, {1, jan.AddMonths(1), half}})
	if r := a.Finish(); len(r.Issues) != 0 || len(r.Sources) != 2 || r.Sources[0].Base != "500.00" || r.Sources[1].Base != "496.36" || r.Sources[1].Tax != "94.31" || r.Balance != "189.24" {
		t.Fatal(r)
	}
}
