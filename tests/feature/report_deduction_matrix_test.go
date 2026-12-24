package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/models"
	"app/support/reportquery"
	"app/support/tax/decimal"
	"app/support/tax/reports"
	"app/tests"
)

func TestReportCostsIncludeSelfAssessedVATOnceAndReverseOnCredit(t *testing.T) {
	ctx := tests.New(t).Context()
	if _, err := db.Exec(ctx, `create temporary table cost_matrix on commit drop as
 select row_number() over () as id, date '2026-03-01' as issued_on,
 false as vat_car_limit, null::integer as vat_coefficient, payer as vat_payer, reverse_charge as transferred_tax_liability,
 sign * (case when reverse_charge then 100.05 else 121.06 end) as total_local,
 sign * 21.01 as vat_total_local, pct as vat_deduction_percent
 from (values (true),(false)) p(payer)
 cross join (values (true),(false)) r(reverse_charge)
 cross join (values (1),(-1)) s(sign)
 cross join (values (null::integer),(0),(1),(40),(50),(99),(100)) f(pct)`); err != nil {
		t.Fatal(err)
	}
	scope := reportquery.Scope{Span: reports.MonthlyWindow(2026)}
	query := db.Table("cost_matrix as e").Select("e.vat_payer", "e.transferred_tax_liability", "e.vat_deduction_percent").SelectRaw("e.total_local < 0 as credit")
	rows, err := scope.Expenses(query, models.ReportIssued, reportquery.WithoutDeductibleVAT).Get[struct {
		Payer   bool   `db:"vat_payer"`
		Reverse bool   `db:"transferred_tax_liability"`
		Percent *int   `db:"vat_deduction_percent"`
		Credit  bool   `db:"credit"`
		Amount  string `db:"amount"`
	}](ctx)
	if err != nil || len(rows) != 56 {
		t.Fatalf("costs: %d rows, error %v", len(rows), err)
	}
	costs := map[int]string{0: "121.06", 1: "120.85", 40: "112.66", 50: "110.55", 99: "100.26", 100: "100.05"}
	for _, row := range rows {
		pct := 100
		if row.Percent != nil {
			pct = *row.Percent
		}
		if !row.Payer {
			pct = 0
		}
		want := costs[pct]
		if row.Credit {
			want = "-" + want
		}
		if decimal.MustParse(row.Amount).Compare(decimal.MustParse(want)) != 0 {
			t.Errorf("payer %t, reverse charge %t, credit %t, effective deduction %d%%: cost %s, want %s", row.Payer, row.Reverse, row.Credit, pct, row.Amount, want)
		}
	}
}
