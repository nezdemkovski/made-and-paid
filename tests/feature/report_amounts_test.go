package feature_test

import (
	"testing"

	"github.com/invopop/gobl/num"
	"go.laravel.com/db"

	"app/models"
	"app/support/reportquery"
	"app/support/tax/countries/cz/vat"
	"app/support/tax/decimal"
	"app/support/tax/reports"
	"app/tests"
)

func TestReportDeductionAndCzechControlStatementRoundAtTheirOwnBoundaries(t *testing.T) {
	ctx := tests.New(t).Context()
	if _, err := db.Exec(ctx, `create temporary table purchase_cases (
 id int, issued_on date, vat_payer boolean, transferred_tax_liability boolean,
 total_local numeric, vat_total_local numeric, vat_deduction_percent int, vat_car_limit boolean default false, vat_coefficient int) on commit drop`); err != nil {
		t.Fatal(err)
	}
	scope := reportquery.Scope{Span: reports.MonthlyWindow(2026)}
	amount := func(value string) decimal.Money { return decimal.NewMoney(decimal.MustParse(value)) }
	row := func(rate int64, base, tax string) vat.Row {
		return vat.Row{Rate: num.MakePercentage(rate, 2), Base: amount(base), VAT: amount(tax)}
	}
	for id, tc := range []struct {
		name              string
		rows              []vat.Row
		percent           *int
		deduction, filing string
	}{
		{"half cent", []vat.Row{row(21, "100.05", "21.01")}, new(50), "10.51", "10.51"},
		{"credit", []vat.Row{row(21, "-100.05", "-21.01")}, new(50), "-10.51", "-10.51"},
		{"full by default", []vat.Row{row(21, "100.05", "21.01")}, nil, "21.01", "21.01"},
		{"no deduction", []vat.Row{row(21, "100.05", "21.01")}, new(0), "0.00", "0.00"},
		{"two bands", []vat.Row{row(21, "100.05", "21.01"), row(12, "100.08", "12.01")}, new(50), "16.51", "16.52"},
	} {
		total, tax := decimal.ZeroMoney(), decimal.ZeroMoney()
		for _, r := range tc.rows {
			total = total.Plus(r.Base).Plus(r.VAT)
			tax = tax.Plus(r.VAT)
		}
		if _, err := db.Exec(ctx, `insert into purchase_cases values (?, '2026-03-01', true, false, ?, ?, ?)`, id, total.String(), tax.String(), tc.percent); err != nil {
			t.Fatal(err)
		}
		q := scope.Expenses(db.Table("purchase_cases as e").WhereEq("e.id", id), models.ReportIssued, reportquery.WithoutDeductibleVAT)
		results, err := q.Get[struct {
			Amount string `db:"amount"`
		}](ctx)
		if err != nil || len(results) != 1 {
			t.Fatalf("%s: rows %v, error %v", tc.name, results, err)
		}
		deduction := total.Minus(amount(results[0].Amount)).Round().String()
		doc := vat.Document{Kind: vat.Received, Date: "2026-03-01", PartyCountry: "CZ", PartyVatNo: "CZ12345678", Rows: tc.rows, DeductionPercent: tc.percent}
		bands := vat.ComputeControlStatement([]vat.Document{doc}).B3
		filing := bands.B1.VAT.Plus(bands.B2.VAT).Plus(bands.B3.VAT).Round().String()
		if deduction != tc.deduction || filing != tc.filing {
			t.Errorf("%s: report %s, filing %s, want %s and %s", tc.name, deduction, filing, tc.deduction, tc.filing)
		}
	}
}

func TestReportVATAfterAdvancesMatchesSignedPaymentRows(t *testing.T) {
	ctx := tests.New(t).Context()
	if _, err := db.Exec(ctx, `create temporary table invoice_cases (id int, issued_on date, vat_total_local numeric, vat_rows_after_advances jsonb) on commit drop`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `insert into invoice_cases values
 (1,'2026-03-01',21.00,null),
 (2,'2026-03-02',21.00,'[]'),
 (3,'2026-03-03',21.00,'[{"vat_local":"12.34"},{"vat_local":"-2.14"}]')`); err != nil {
		t.Fatal(err)
	}
	scope := reportquery.Scope{Span: reports.MonthlyWindow(2026)}
	rows, err := scope.Invoices(db.Table("invoice_cases as i"), models.ReportIssued, models.ReportVatOnly).Get[struct {
		Amount string `db:"amount"`
	}](ctx)
	if err != nil || len(rows) != 3 {
		t.Fatalf("rows %v, error %v", rows, err)
	}
	sum := reports.Sum([]decimal.Money{decimal.NewMoney(decimal.MustParse("12.34")), decimal.NewMoney(decimal.MustParse("-2.14"))})
	if rows[0].Amount != "21.00" || rows[1].Amount != "21.00" || rows[2].Amount != "10.20" || rows[2].Amount != sum.String() {
		t.Fatalf("SQL rows %v, Go sum %s", rows, sum.String())
	}
}

func TestReportPaymentWindowKeepsEarlierConvertedPaymentsAndRefunds(t *testing.T) {
	ctx := tests.New(t).Context()
	if _, err := db.Exec(ctx, `create temporary table payment_cases (
 id int, invoice_id int, paid_on date, amount numeric, local_amount numeric, tax_document_id bigint, unspecified_advance boolean default false) on commit drop`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `insert into payment_cases values
 (1,1,'2025-12-31',1.00,24.50,null),
 (2,2,'2025-12-31',999.00,null,null),
 (3,1,'2026-01-01',-0.50,-12.25,null),
 (4,1,'2026-01-01',10.00,null,null),
 (5,1,'2026-01-02',20.00,null,null)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `create temporary table document_cases on commit drop as
 select id, ?::text as document_type, 121.00::numeric as total, 21.00::numeric as vat_total, 'CZK'::text as currency, 121.00::numeric as total_local, 21.00::numeric as vat_total_local, null::jsonb as vat_rows_after_advances from (values (1), (2)) d(id)`, models.DocumentTypeInvoice); err != nil {
		t.Fatal(err)
	}
	scope := reportquery.Scope{Span: reports.Span{From: "2026-01-01", To: "2026-01-01"}, Group: reportquery.Daily}
	q := db.Table("document_cases as i").Join("payment_cases as p", "p.invoice_id", "=", "i.id")
	rows, err := scope.NetPayments(q, reports.EntryInvoice, models.ReportWithoutVat).Get[struct {
		Amount      string `db:"amount"`
		Previous    string `db:"previous"`
		DocumentVAT string `db:"document_vat"`
	}](ctx)
	if err != nil || len(rows) != 2 {
		t.Fatalf("rows %v, error %v", rows, err)
	}
	previous := decimal.NewMoney(decimal.MustParse("24.50"))
	for i, want := range []string{"-12.25", "10.00"} {
		if rows[i].Previous != previous.String() || rows[i].Amount != want || rows[i].DocumentVAT != "21.00" {
			t.Fatalf("row %d: %+v, want payment %s after %s with 21 VAT", i, rows[i], want, previous.String())
		}
		previous = previous.Plus(decimal.NewMoney(decimal.MustParse(want)))
	}
	scope.Group = reportquery.Individual
	gross, err := scope.GrossPayments(q).Get[struct {
		Amount string `db:"amount"`
	}](ctx)
	if err != nil || len(gross) != 2 || gross[0].Amount != "-12.25" || gross[1].Amount != "10.00" {
		t.Fatalf("gross rows %v, error %v", gross, err)
	}
}

func TestReportNetSalesMatchRankingAndDailyTotalsIncludingCorrections(t *testing.T) {
	ctx := tests.New(t).Context()
	if _, err := db.Exec(ctx, `create temporary table sales_cases (
 id int, issued_on date, total_local numeric, vat_total_local numeric) on commit drop`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `insert into sales_cases values
 (1,'2026-03-01',121.00,21.00), (2,'2026-03-01',-12.10,-2.10),
 (3,'2026-03-02',12.10,2.10)`); err != nil {
		t.Fatal(err)
	}
	scope := reportquery.Scope{Span: reports.MonthlyWindow(2026), Group: reportquery.Daily}
	rows, err := scope.Invoices(db.Table("sales_cases as i"), models.ReportIssued, models.ReportWithoutVat).Get[struct {
		Date   string `db:"date"`
		Amount string `db:"amount"`
	}](ctx)
	if err != nil || len(rows) != 2 {
		t.Fatalf("rows %v, error %v", rows, err)
	}
	var entries []reports.Entry
	for _, sale := range []struct{ on, gross, tax string }{
		{"2026-03-01", "121.00", "21.00"}, {"2026-03-01", "-12.10", "-2.10"}, {"2026-03-02", "12.10", "2.10"},
	} {
		invoice := reports.RankingInvoice{Currency: "CZK", TotalLocal: decimal.MustParse(sale.gross), VATLocal: decimal.MustParse(sale.tax)}
		entries = reports.AppendByDateOwned(entries, reports.Entry{Date: sale.on, Amount: invoice.Customer()})
	}
	if len(entries) != len(rows) {
		t.Fatalf("SQL %v, Go %v", rows, entries)
	}
	for i, want := range []string{"90.00", "10.00"} {
		if rows[i].Date != entries[i].Date || rows[i].Amount != want || entries[i].Amount.String() != want {
			t.Errorf("SQL %+v, Go %+v, want %s", rows[i], entries[i], want)
		}
	}
}
