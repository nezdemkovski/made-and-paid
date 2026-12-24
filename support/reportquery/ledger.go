package reportquery

import (
	"go.laravel.com/db"

	"app/models"
	"app/support/tax/reports"
)

const (
	firstInvoiceTag = "(select dt.tag_id from invoice_tag dt where dt.invoice_id = i.id order by dt.position, dt.tag_id limit 1)"
	firstExpenseTag = "(select dt.tag_id from expense_tag dt where dt.expense_id = e.id order by dt.position, dt.tag_id limit 1)"
	invoiceHasTag   = "exists (select 1 from invoice_tag dt where dt.invoice_id = i.id and dt.tag_id = ?)"
	expenseHasTag   = "exists (select 1 from expense_tag dt where dt.expense_id = e.id and dt.tag_id = ?)"
)

type Grouping int

const (
	Individual Grouping = iota
	Daily
	Monthly
)

func (group Grouping) date(column string) string {
	if group == Monthly {
		return "date_trunc('month', " + column + ")::date"
	}
	return column
}

type Scope struct {
	IncomeTax bool
	Span      reports.Span
	Tagged    *int64
	Group     Grouping
}

func tagColumn(first, has string, tagged *int64) (string, []any) {
	if tagged == nil {
		return first + " as tag_id", nil
	}
	return "case when " + has + " then ?::bigint else " + first + " end as tag_id", []any{*tagged, *tagged}
}

func documentDate(alias string, basis models.ReportBasis) string {
	if basis == models.ReportTaxable {
		return "coalesce(" + alias + ".taxable_fulfillment_due, " + alias + ".issued_on)"
	}
	return alias + ".issued_on"
}

func (scope Scope) InvoiceTags(q *db.Query) *db.Query {
	tag, args := tagColumn(firstInvoiceTag, invoiceHasTag, scope.Tagged)
	return q.Select("i.id", "i.contact_id").SelectRaw("i.client->>'name' as party").SelectRaw(tag, args...)
}

func (scope Scope) ExpenseTags(q *db.Query) *db.Query {
	tag, args := tagColumn(firstExpenseTag, expenseHasTag, scope.Tagged)
	return q.Select("e.id", "e.contact_id").SelectRaw("coalesce(e.supplier->>'name', '') as party").SelectRaw(tag, args...)
}

func (scope Scope) documents(q *db.Query, alias string, basis models.ReportBasis, amount string) *db.Query {
	on := documentDate(alias, basis)
	q = q.WhereRaw(on+" between ? and ?", scope.Span.From, scope.Span.To)
	if scope.Group != Individual {
		return scope.grouped(q, on, amount)
	}
	return q.OrderBy(alias + ".id").SelectRaw(on + "::text as date, " + amount + "::text as amount")
}

func (scope Scope) grouped(q *db.Query, on, amount string) *db.Query {
	return q.SelectRaw("(" + scope.Group.date(on) + ")::text as date, sum(" + amount + ")::text as amount").GroupBy("date").OrderBy("date")
}
