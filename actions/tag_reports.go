package actions

import (
	"context"
	"strconv"

	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/reportquery"
	"app/support/tax/reports"
)

type TagReportMonth struct {
	Key      string          `json:"key"`
	Label    string          `json:"label"`
	Income   numeric.Decimal `json:"income"`
	Expenses numeric.Decimal `json:"expenses"`
	Profit   numeric.Decimal `json:"profit"`
}

type TagReportDocument struct {
	Kind        reports.EntryKind `json:"kind"`
	ID          int64             `json:"id"`
	Date        string            `json:"date"`
	AmountLocal numeric.Decimal   `json:"amount_local"`
}

type TagReport struct {
	Year      int                      `json:"year"`
	Period    models.ReportPeriod      `json:"period"`
	Basis     models.ReportBasis       `json:"basis"`
	Vat       models.ReportVat         `json:"vat"`
	Tag       *models.TagRef           `json:"tag"`
	Months    []TagReportMonth         `json:"months"`
	Totals    PeriodTotals             `json:"totals"`
	Tags      []TagSum                 `json:"tags"`
	Documents []TagReportDocument      `json:"documents"`
	Invoices  []models.InvoiceListItem `json:"invoices"`
	Expenses  []models.ExpenseView     `json:"expenses"`
}

const UntaggedReport = "none"

func TagReportOf(ctx context.Context, accountID int64, year int, period models.ReportPeriod, tagParam string, opts ReportOptions) (TagReport, error) {
	var tag *models.Tag
	if tagParam != "" && tagParam != UntaggedReport {
		id, err := strconv.ParseInt(tagParam, 10, 64)
		if err != nil {
			return TagReport{}, ErrTagNotFound
		}
		t, err := Find[models.Tag](ctx, accountID, id)
		if err != nil {
			return TagReport{}, err
		}
		tag = &t
	}
	scope := reportquery.Scope{Span: reports.TagWindow(year, reports.Period(period))}
	var tagID *int
	if tag != nil {
		id := int(tag.ID)
		tagID, scope.Tagged = &id, &tag.ID
	}
	ledger, err := ledgerOf(ctx, accountID, opts, scope)
	if err != nil {
		return TagReport{}, err
	}

	y := reports.Tag(reports.TagOptions{Ledger: ledger, Year: year, Period: reports.Period(period), TagID: tagID})
	out := TagReport{
		Year: year, Period: period, Basis: opts.Basis, Vat: opts.Vat, Totals: periodTotals(y.Totals),
		Months: make([]TagReportMonth, 0, len(y.Months)), Documents: make([]TagReportDocument, 0, len(y.Documents)),
		Invoices: []models.InvoiceListItem{}, Expenses: []models.ExpenseView{},
	}
	if tag != nil {
		ref := tag.Ref()
		out.Tag = &ref
	}
	for _, m := range y.Months {
		out.Months = append(out.Months, TagReportMonth{Key: m.Key, Label: m.Label, Income: fromMoney(m.Income), Expenses: fromMoney(m.Expenses), Profit: fromMoney(m.Profit)})
	}
	if out.Tags, err = namedTagSums(ctx, accountID, y.Tags); err != nil {
		return TagReport{}, err
	}
	var invoiceIDs, expenseIDs []int64
	for _, d := range y.Documents {
		out.Documents = append(out.Documents, TagReportDocument{Kind: d.Kind, ID: int64(d.ID), Date: d.Date, AmountLocal: fromMoney(d.AmountLocal)})
		if d.Kind == reports.EntryInvoice {
			invoiceIDs = append(invoiceIDs, int64(d.ID))
		} else {
			expenseIDs = append(expenseIDs, int64(d.ID))
		}
	}
	return out, tagReportDocuments(ctx, accountID, &out, invoiceIDs, expenseIDs)
}

func tagReportDocuments(ctx context.Context, accountID int64, out *TagReport, invoiceIDs, expenseIDs []int64) error {
	today := models.Today(ctx)
	if len(invoiceIDs) > 0 {
		invoices, err := model.Query[models.Invoice]().WhereEq("account_id", accountID).WhereIn("id", invoiceIDs).Get(ctx)
		if err != nil {
			return err
		}
		tags, err := InvoiceTagsOf(ctx, invoiceIDs...)
		if err != nil {
			return err
		}
		followups, err := InvoiceFollowupsOf(ctx, accountID, invoices)
		if err != nil {
			return err
		}
		byID := map[int64]models.Invoice{}
		for _, i := range invoices {
			byID[i.ID] = i
		}
		for _, id := range invoiceIDs {
			if i, ok := byID[id]; ok {
				item := i.ListItem(today, followups[id])
				item.Tags = tags[id]
				out.Invoices = append(out.Invoices, item)
			}
		}
	}
	if len(expenseIDs) == 0 {
		return nil
	}
	expenses, err := model.Query[models.Expense]().WhereEq("account_id", accountID).WhereIn("id", expenseIDs).Get(ctx)
	if err != nil {
		return err
	}
	tags, err := ExpenseTagsOf(ctx, expenseIDs...)
	if err != nil {
		return err
	}
	byID := map[int64]models.Expense{}
	for _, e := range expenses {
		byID[e.ID] = e
	}
	for _, id := range expenseIDs {
		if e, ok := byID[id]; ok {
			view := e.View(today)
			view.Tags = tags[id]
			out.Expenses = append(out.Expenses, view)
		}
	}
	return nil
}

func namedTagSums(ctx context.Context, accountID int64, sums []reports.TagSum) ([]TagSum, error) {
	tags, err := TagsOf(ctx, accountID)
	if err != nil {
		return nil, err
	}
	byID := map[int64]models.TagRef{}
	for _, t := range tags {
		byID[t.ID] = t
	}
	out := make([]TagSum, 0, len(sums))
	for _, s := range sums {
		row := TagSum{
			Income: fromMoney(s.Income), Expenses: fromMoney(s.Expenses),
			IncomeShare: fromMoney(s.IncomeShare), ExpenseShare: fromMoney(s.ExpenseShare),
		}
		if s.TagID != nil {
			id := int64(*s.TagID)
			row.TagID = &id
			if t, ok := byID[id]; ok {
				row.Name, row.Color = &t.Name, &t.Color
			}
		}
		out = append(out, row)
	}
	return out, nil
}
