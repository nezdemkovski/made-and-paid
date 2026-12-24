package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/tax/decimal"
	"app/support/tax/reports"
)

const (
	ContactPreviewSize = 5
	ContactListLimit   = 500
)

type ContactDetailBasis string

const (
	ContactDetailInvoices ContactDetailBasis = "invoices"
	ContactDetailExpenses ContactDetailBasis = "expenses"
)

type ContactInvoiceScope string

const (
	ContactInvoicesUnpaid       ContactInvoiceScope = "unpaid"
	ContactInvoicesRefunds      ContactInvoiceScope = "refunds"
	ContactInvoicesPaid         ContactInvoiceScope = "paid"
	ContactInvoicesTaxDocuments ContactInvoiceScope = "tax_documents"
	ContactInvoicesCancelled    ContactInvoiceScope = "cancelled"
)

var ContactInvoiceScopes = []ContactInvoiceScope{ContactInvoicesUnpaid, ContactInvoicesRefunds, ContactInvoicesPaid, ContactInvoicesTaxDocuments, ContactInvoicesCancelled}

type ContactExpenseScope string

const (
	ContactExpensesUnpaid ContactExpenseScope = "unpaid"
	ContactExpensesAll    ContactExpenseScope = "all"
)

var ContactExpenseScopes = []ContactExpenseScope{ContactExpensesUnpaid, ContactExpensesAll}

type ContactMonth struct {
	Month  int             `json:"month"`
	Amount numeric.Decimal `json:"amount"`
}

type ContactOverview struct {
	Year                int                `json:"year"`
	Basis               ContactDetailBasis `json:"basis"`
	WithVat             bool               `json:"with_vat"`
	Chart               []ContactMonth     `json:"chart"`
	YearSubtotal        numeric.Decimal    `json:"year_subtotal"`
	YearTotal           numeric.Decimal    `json:"year_total"`
	DocumentCount       int                `json:"document_count"`
	DocumentsSubtotal   numeric.Decimal    `json:"documents_subtotal"`
	DocumentsTotal      numeric.Decimal    `json:"documents_total"`
	AveragePaymentDelay *int               `json:"average_payment_delay"`
}

type ContactInvoiceSection struct {
	Scope ContactInvoiceScope      `json:"scope"`
	Count int                      `json:"count"`
	Total *numeric.Decimal         `json:"total"`
	Items []models.InvoiceListItem `json:"items"`
}

type ContactExpenseSection struct {
	Scope ContactExpenseScope  `json:"scope"`
	Count int                  `json:"count"`
	Total numeric.Decimal      `json:"total"`
	Items []models.ExpenseView `json:"items"`
}

type ContactEstimateSection struct {
	Count int                       `json:"count"`
	Items []models.EstimateListItem `json:"items"`
}

type ContactGenerators struct {
	Recurring []models.GeneratorView `json:"recurring"`
	Templates []models.GeneratorView `json:"templates"`
}

type contactDocument struct {
	IssuedOn string `db:"issued_on"`
	Subtotal string `db:"subtotal"`
	Total    string `db:"total"`
}

func ContactOverviewSection(c models.Contact) models.Section {
	if c.Type == models.ContactSupplier {
		return models.SectionExpenses
	}
	return models.SectionInvoices
}

func ContactOverviewOf(ctx context.Context, c models.Contact, year int) (ContactOverview, error) {
	company, err := CompanyOf(ctx, c.AccountID)
	if err != nil {
		return ContactOverview{}, err
	}
	out := ContactOverview{Year: year, Basis: ContactDetailInvoices, WithVat: company.VatPayer(), Chart: make([]ContactMonth, 0, 12)}
	query := `select i.issued_on::text as issued_on, i.subtotal_local::text as subtotal, i.total_local::text as total
		from invoices i where i.account_id = ? and i.contact_id = ? and ` + liveInvoice + ` and i.status <> ? and i.document_type in (?, ?)`
	delay := `select round(avg(i.paid_on - i.due_on))::int from invoices i where i.account_id = ? and i.contact_id = ? and not i.draft
		and i.deleted_at is null and i.status <> ? and i.document_type = ? and i.paid_on is not null`
	args := []any{c.AccountID, c.ID, models.InvoiceCancelled, models.DocumentTypeInvoice}
	if ContactOverviewSection(c) == models.SectionExpenses {
		out.Basis = ContactDetailExpenses
		query = `select e.issued_on::text as issued_on, e.subtotal_local::text as subtotal, e.total_local::text as total
			from expenses e where e.account_id = ? and e.contact_id = ? and ` + liveExpense
		delay = `select round(avg(e.paid_on - coalesce(e.due_on, e.issued_on)))::int from expenses e where e.account_id = ?
			and e.contact_id = ? and ` + liveExpense + ` and e.paid_on is not null`
		args = args[:2]
	}
	documentArgs := args
	if out.Basis == ContactDetailInvoices {
		documentArgs = append(args, models.DocumentTypeCorrection)
	}
	documents, err := db.Select[contactDocument](ctx, query, documentArgs...)
	if err != nil {
		return ContactOverview{}, err
	}
	days, err := db.SelectOne[*int](ctx, delay, args...)
	if err != nil {
		return ContactOverview{}, err
	}
	out.AveragePaymentDelay = days
	bySubtotal, byTotal := make([]reports.Entry, 0, len(documents)), make([]reports.Entry, 0, len(documents))
	subtotals, totals := make([]decimal.Money, 0, len(documents)), make([]decimal.Money, 0, len(documents))
	unit := reportCurrency(ctx)
	for _, d := range documents {
		s, t := decimal.NewMoney(decimal.MustParse(d.Subtotal)).In(unit), decimal.NewMoney(decimal.MustParse(d.Total)).In(unit)
		bySubtotal, byTotal = append(bySubtotal, reports.Entry{Date: d.IssuedOn, Amount: s}), append(byTotal, reports.Entry{Date: d.IssuedOn, Amount: t})
		subtotals, totals = append(subtotals, s), append(totals, t)
	}
	monthly := reports.Monthly(reports.MonthlyOptions{Ledger: reports.Ledger{Income: bySubtotal}, Year: year})
	for _, m := range monthly.Months {
		out.Chart = append(out.Chart, ContactMonth{Month: m.Month, Amount: fromMoney(m.Income)})
	}
	out.YearSubtotal = fromMoney(monthly.Total.Income)
	out.YearTotal = fromMoney(reports.Monthly(reports.MonthlyOptions{Ledger: reports.Ledger{Income: byTotal}, Year: year}).Total.Income)
	out.DocumentCount = len(documents)
	out.DocumentsSubtotal, out.DocumentsTotal = fromMoney(reports.Sum(subtotals)), fromMoney(reports.Sum(totals))
	return out, nil
}

func contactInvoices(c models.Contact, scope ContactInvoiceScope) *model.Builder[models.Invoice] {
	q := model.Query[models.Invoice]().WhereEq("account_id", c.AccountID).WhereEq("contact_id", c.ID).Scope(models.Issued[models.Invoice])
	switch scope {
	case ContactInvoicesUnpaid, ContactInvoicesRefunds:
		q = q.WhereIn("status", models.UnpaidInvoiceStatuses).WhereNe("document_type", models.DocumentTypeTaxDocument)
		if scope == ContactInvoicesRefunds {
			return q.WhereLt("remaining_local", 0)
		}
		return q.WhereGe("remaining_local", 0)
	case ContactInvoicesPaid:
		return q.WhereEq("status", models.InvoicePaid).WhereNe("document_type", models.DocumentTypeTaxDocument).WhereRaw(
			models.WithoutInvoicedProformas,
			models.DocumentTypeProforma, c.AccountID, models.DocumentTypeInvoice)
	case ContactInvoicesTaxDocuments:
		return q.WhereEq("document_type", models.DocumentTypeTaxDocument)
	}
	return q.WhereIn("status", []models.InvoiceStatus{models.InvoiceCancelled, models.InvoiceUncollectible})
}

func ContactInvoiceSectionOf(ctx context.Context, c models.Contact, scope ContactInvoiceScope, limit int) (ContactInvoiceSection, error) {
	column := "subtotal_local"
	if scope == ContactInvoicesUnpaid || scope == ContactInvoicesRefunds {
		column = "remaining_local"
	}
	totals, err := countAndSum(ctx, contactInvoices(c, scope), column)
	if err != nil {
		return ContactInvoiceSection{}, err
	}
	s := ContactInvoiceSection{Scope: scope, Count: totals.Count, Items: []models.InvoiceListItem{}}
	if scope == ContactInvoicesRefunds {
		s.Total = new(totals.Amount.Neg())
	}
	if scope == ContactInvoicesUnpaid || scope == ContactInvoicesPaid {
		s.Total = &totals.Amount
	}
	if s.Count == 0 {
		return s, nil
	}
	rows, err := contactInvoices(c, scope).OrderByDesc("issued_on").OrderByDesc("id").Limit(limit).Get(ctx)
	if err != nil {
		return ContactInvoiceSection{}, err
	}
	followups, err := InvoiceFollowupsOf(ctx, c.AccountID, rows)
	if err != nil {
		return ContactInvoiceSection{}, err
	}
	today := models.Today(ctx)
	for _, i := range rows {
		s.Items = append(s.Items, i.ListItem(today, followups[i.ID]))
	}
	return s, nil
}

func ContactInvoiceSectionsOf(ctx context.Context, c models.Contact) ([]ContactInvoiceSection, error) {
	out := []ContactInvoiceSection{}
	for _, scope := range ContactInvoiceScopes {
		s, err := ContactInvoiceSectionOf(ctx, c, scope, ContactPreviewSize)
		if err != nil {
			return nil, err
		}
		if s.Count > 0 {
			out = append(out, s)
		}
	}
	return out, nil
}

func contactExpenses(c models.Contact, scope ContactExpenseScope) *model.Builder[models.Expense] {
	q := model.Query[models.Expense]().WhereEq("account_id", c.AccountID).WhereEq("contact_id", c.ID).Scope(models.Issued[models.Expense])
	if scope == ContactExpensesUnpaid {
		q = q.WhereEq("status", models.ExpenseOpen)
	}
	return q
}

func ContactExpenseSectionOf(ctx context.Context, c models.Contact, scope ContactExpenseScope, limit int) (ContactExpenseSection, error) {
	column := "total_local"
	if scope == ContactExpensesUnpaid {
		column = "remaining_local"
	}
	totals, err := countAndSum(ctx, contactExpenses(c, scope), column)
	if err != nil {
		return ContactExpenseSection{}, err
	}
	s := ContactExpenseSection{Scope: scope, Count: totals.Count, Total: totals.Amount, Items: []models.ExpenseView{}}
	if s.Count == 0 {
		return s, nil
	}
	rows, err := contactExpenses(c, scope).OrderByDesc("issued_on").OrderByDesc("id").Limit(limit).Get(ctx)
	if err != nil {
		return ContactExpenseSection{}, err
	}
	today := models.Today(ctx)
	for _, e := range rows {
		s.Items = append(s.Items, e.View(today))
	}
	return s, nil
}

func ContactExpenseSectionsOf(ctx context.Context, c models.Contact) ([]ContactExpenseSection, error) {
	out := []ContactExpenseSection{}
	for _, scope := range ContactExpenseScopes {
		s, err := ContactExpenseSectionOf(ctx, c, scope, ContactPreviewSize)
		if err != nil {
			return nil, err
		}
		if s.Count > 0 {
			out = append(out, s)
		}
	}
	return out, nil
}

func ContactEstimateSectionOf(ctx context.Context, c models.Contact, limit int) (ContactEstimateSection, error) {
	query := func() *model.Builder[models.Estimate] {
		return model.Query[models.Estimate]().WhereEq("account_id", c.AccountID).WhereEq("contact_id", c.ID).WhereNull("deleted_at")
	}
	count, err := query().Count(ctx)
	if err != nil {
		return ContactEstimateSection{}, err
	}
	s := ContactEstimateSection{Count: count, Items: []models.EstimateListItem{}}
	if s.Count == 0 {
		return s, nil
	}
	rows, err := query().OrderByDesc("issued_on").OrderByDesc("id").Limit(limit).Get(ctx)
	if err != nil {
		return ContactEstimateSection{}, err
	}
	today, loc := models.Today(ctx), models.AccountLocation(ctx)
	for _, e := range rows {
		s.Items = append(s.Items, e.ListItem(today, loc))
	}
	return s, nil
}

func ContactDealsOf(ctx context.Context, c models.Contact) ([]DealListItem, error) {
	return dealList(ctx, c.AccountID, func(q *db.Query) *db.Query { return newestDeals(q.WhereEq("deals.contact_id", c.ID)) })
}

func ContactGeneratorsOf(ctx context.Context, c models.Contact) (ContactGenerators, error) {
	list, err := model.Query[models.Generator]().WhereEq("account_id", c.AccountID).WhereEq("contact_id", c.ID).OrderBy("name").OrderBy("id").Get(ctx)
	if err != nil {
		return ContactGenerators{}, err
	}
	views, err := GeneratorViews(ctx, c.AccountID, list)
	if err != nil {
		return ContactGenerators{}, err
	}
	out := ContactGenerators{Recurring: []models.GeneratorView{}, Templates: []models.GeneratorView{}}
	for i, g := range list {
		if g.Recurring {
			out.Recurring = append(out.Recurring, views[i])
		} else {
			out.Templates = append(out.Templates, views[i])
		}
	}
	return out, nil
}

func countAndSum[T any](ctx context.Context, q *model.Builder[T], column string) (summaryRow, error) {
	return q.Select().SelectRaw("count(*) as count, coalesce(sum(" + column + "), 0) as amount").First[summaryRow](ctx)
}
