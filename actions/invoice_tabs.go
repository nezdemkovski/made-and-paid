package actions

import (
	"context"
	"strings"

	"go.laravel.com/db"

	"app/models"
)

type InvoiceTabs map[models.InvoiceFilter]models.SummaryCard

var invoiceTabWindows = map[models.InvoiceFilter]struct {
	recent bool
	amount string
}{
	models.InvoiceFilterAll:       {true, "total_local"},
	models.InvoiceFilterUnpaid:    {false, "remaining_local"},
	models.InvoiceFilterOverdue:   {false, "remaining_local"},
	models.InvoiceFilterPaid:      {true, "total_local"},
	models.InvoiceFilterProforma:  {false, "total_local"},
	models.InvoiceFilterCancelled: {true, "total_local"},
	models.InvoiceFilterDrafts:    {false, "total_local"},
}

func InvoiceTabsOf(ctx context.Context, match DocumentListMatch) (InvoiceTabs, error) {
	match.Period, match.DateFrom, match.DateTo = "", nil, nil
	today := models.Today(ctx)
	q := matchingInvoices(ctx, match).Select("total_local", "remaining_local")
	var counts, amounts []string
	for _, f := range models.InvoiceFilters {
		w := invoiceTabWindows[f]
		where, args := f.Condition(models.CurrentAccountID(ctx), today)
		if w.recent {
			where += " and issued_on >= ?"
			args = append(args, today.AddMonths(-summaryMonths))
		}
		column := "matches_" + string(f)
		q = q.SelectRaw("("+where+") as "+column, args...)
		counts = append(counts, "count(*) filter (where "+column+")")
		amounts = append(amounts, "coalesce(sum("+w.amount+") filter (where "+column+"), 0.00)")
	}
	rows, err := db.TableSub(q, "matched").
		SelectRaw("unnest(array[" + strings.Join(counts, ", ") + "]) as count").
		SelectRaw("unnest(array[" + strings.Join(amounts, ", ") + "]) as amount").
		Get[summaryRow](ctx)
	if err != nil {
		return nil, err
	}
	tabs := make(InvoiceTabs, len(rows))
	for i, row := range rows {
		tabs[models.InvoiceFilters[i]] = models.SummaryCard{Count: row.Count, Amount: row.Amount}
	}
	return tabs, nil
}
