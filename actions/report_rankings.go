package actions

import (
	"context"

	"go.laravel.com/db"

	"app/models"
	"app/support/reportquery"
	"app/support/tax/decimal"
	"app/support/tax/reports"
)

func rankingRows(ctx context.Context, accountID int64, year int, kind models.RankingKind, only bool, limit int) ([]reports.RankRow, error) {
	unit := reportCurrency(ctx)
	var ranking reports.Ranking
	query := reportquery.Ranking{DeductibleOnly: CurrentCapabilities(ctx).IncomeTax, Span: reports.MonthlyWindow(year), Kind: kind, Only: only, Today: models.Today(ctx)}
	switch kind {
	case models.RankingCustomers, models.RankingDebtors:
		customers := kind == models.RankingCustomers
		q := db.Table("invoices as i").WhereEq("i.account_id", accountID).WhereRaw(liveInvoice)
		invoices := query.Invoices(q).Cursor[struct {
			ContactID  *int   `db:"contact_id"`
			Name       string `db:"name"`
			TotalLocal string `db:"total_local"`
			VATLocal   string `db:"vat_total_local"`
			Total      string `db:"total"`
			Payable    string `db:"payable"`
			Advance    string `db:"advance"`
			Rate       string `db:"exchange_rate"`
		}](ctx)
		for i, err := range invoices {
			if err != nil {
				return nil, err
			}
			invoice := reports.RankingInvoice{Currency: unit, TotalLocal: decimal.MustParse(i.TotalLocal), VATLocal: decimal.MustParse(i.VATLocal)}
			var amount decimal.Money
			if customers {
				if !only {
					invoice.Advance = reports.Conversion{Amount: decimal.MustParse(i.Advance), Rate: decimal.MustParse(i.Rate)}
				}
				amount = invoice.Customer()
			} else {
				invoice.Total, invoice.Payable = decimal.MustParse(i.Total), decimal.MustParse(i.Payable)
				amount = invoice.Debtor()
			}
			ranking.Add(reports.Entry{SubjectID: i.ContactID, Name: i.Name, Amount: amount})
		}
		return ranking.Rows(limit), nil
	}
	q := db.Table("expenses as e").WhereEq("e.account_id", accountID).WhereRaw(liveExpense)
	expenses := query.Expenses(q).Cursor[entryRow](ctx)
	for row, err := range expenses {
		if err != nil {
			return nil, err
		}
		ranking.Add(row.entry(reports.EntryExpense, unit))
	}
	return ranking.Rows(limit), nil
}

func RankingOf(ctx context.Context, accountID int64, year int, kind models.RankingKind, only bool, limit int) ([]RankingRow, error) {
	ranked, err := rankingRows(ctx, accountID, year, kind, only, limit)
	if err != nil {
		return nil, err
	}
	out := make([]RankingRow, 0, len(ranked))
	for _, r := range ranked {
		row := RankingRow{Name: r.Name, Amount: fromMoney(r.Amount), Count: r.Count}
		if r.SubjectID != nil {
			id := int64(*r.SubjectID)
			row.ContactID = &id
		}
		out = append(out, row)
	}
	return out, nil
}

func RankingsOf(ctx context.Context, accountID int64, year int, only map[models.RankingKind]bool) (Rankings, error) {
	out := Rankings{Year: year}
	targets := map[models.RankingKind]*[]RankingRow{
		models.RankingCustomers: &out.Customers, models.RankingDebtors: &out.Debtors,
		models.RankingSuppliers: &out.Suppliers, models.RankingCreditors: &out.Creditors,
	}
	for _, kind := range models.RankingKinds {
		rows, err := RankingOf(ctx, accountID, year, kind, only[kind], rankingPreview)
		if err != nil {
			return Rankings{}, err
		}
		*targets[kind] = rows
	}
	return out, nil
}
