package reportquery

import (
	"go.laravel.com/db"

	"app/models"
	"app/support/tax/reports"
)

const grossPayment = "coalesce(p.local_amount, p.amount)"

func (scope Scope) GrossPayments(q *db.Query) *db.Query {
	q = q.WhereBetween("p.paid_on", scope.Span.From, scope.Span.To)
	if scope.Group != Individual {
		return scope.grouped(q, "p.paid_on", grossPayment)
	}
	return q.SelectRaw("p.paid_on::text as date, " + grossPayment + "::text as amount").OrderBy("p.paid_on").OrderBy("p.id")
}

const paidBusinessCost = `case when e.income_tax_cost is not null then
 (round(e.income_tax_cost * least(1, greatest(0, sum(p.amount) over (partition by e.id order by p.paid_on, p.id rows between unbounded preceding and current row) / nullif(e.total,0))),2)
 -round(e.income_tax_cost * least(1, greatest(0, sum(p.amount) over (partition by e.id order by p.paid_on, p.id rows between unbounded preceding and 1 preceding) / nullif(e.total,0))),2))::text end as income_tax_cost`

func (scope Scope) NetPayments(q *db.Query, kind reports.EntryKind, vat models.ReportVat) *db.Query {
	documentID := models.ExpensePaymentForeignKey
	if kind == reports.EntryInvoice {
		documentID = models.InvoicePaymentForeignKey
	}
	previous := `coalesce(sum(` + grossPayment + `) over (
		partition by p.` + documentID + ` order by p.paid_on, p.id
		rows between unbounded preceding and 1 preceding), 0)`
	documentVAT := "case when e.transferred_tax_liability then 0 else e.vat_total_local end"
	if vat == WithoutDeductibleVAT {
		documentVAT = "case when e.transferred_tax_liability then 0 else " + deductibleExpenseVat + " end"
		q = q.SelectRaw("e.total_local::text as document_total, (" + selfAssessedExpenseVat + " - case when e.transferred_tax_liability then " + deductibleExpenseVat + " else 0 end)::text as self_assessed_cost")
	}
	if kind == reports.EntryInvoice {
		q = q.LeftJoin("invoices as tax_document", "tax_document.id", "=", "p.tax_document_id")
		previous = "case when tax_document.id is null then " + previous + " else 0 end"
		documentVAT = "coalesce(tax_document.vat_total_local, i.vat_total_local)"
		q = q.SelectRaw("case when p.tax_document_id is null and i.document_type = ? then i.total::text end as advance_total", models.DocumentTypeProforma)
		q = q.SelectRaw(`p.amount::text as original_amount, case when p.unspecified_advance then 0 else i.vat_total end::text as original_vat, i.currency as original_currency,
 coalesce(sum(p.amount) over (partition by p.invoice_id order by p.paid_on, p.id rows between unbounded preceding and 1 preceding),0)::text as original_previous`)
		q = q.SelectRaw("case when p.tax_document_id is null then i.vat_rows_after_advances end as after_advances")
	}
	if scope.IncomeTax {
		q = q.SelectRaw(paidBusinessCost)
	}
	payments := q.WhereLe("p.paid_on", scope.Span.To).Select("p.paid_on").
		SelectRaw("p.id as payment_id, " + grossPayment + "::text as amount").
		SelectRaw(previous + "::text as previous, " + documentVAT + "::text as document_vat")
	q = db.TableSub(payments, "payments").WhereGe("paid_on", scope.Span.From).
		SelectRaw(scope.Group.date("paid_on")+"::text as date").Select("amount", "previous", "document_vat")
	if kind == reports.EntryInvoice {
		q = q.Select("after_advances", "advance_total", "original_amount", "original_previous", "original_vat", "original_currency")
	}
	if vat == WithoutDeductibleVAT {
		q = q.Select("document_total", "self_assessed_cost")
	}
	if scope.IncomeTax {
		q = q.Select("income_tax_cost")
	}
	if scope.Group == Individual {
		q = q.Select("id", "tag_id", "contact_id", "party")
	}
	return q.OrderBy("paid_on").OrderBy("payment_id")
}
