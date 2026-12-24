package reportquery

import (
	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
	"app/support/tax/reports"
)

type Ranking struct {
	Span           reports.Span
	Kind           models.RankingKind
	Only           bool
	DeductibleOnly bool
	Today          date.Date
}

func (r Ranking) Invoices(q *db.Query) *db.Query {
	q = q.WhereNe("i.status", models.InvoiceCancelled).WhereBetween("i.issued_on", r.Span.From, r.Span.To).
		Select("i.contact_id").SelectRaw("i.client->>'name' as name, i.total_local::text, i.vat_total_local::text").OrderBy("i.id")
	types := []models.DocumentType{models.DocumentTypeInvoice, models.DocumentTypeCorrection}
	if r.Kind == models.RankingCustomers {
		if r.Only {
			return q.WhereIn("i.document_type", types).WhereEq("i.status", models.InvoicePaid)
		}
		return q.SelectRaw(`i.exchange_rate::text, (case when exists (select 1 from invoices p where p.id = i.proforma_id
 and p.account_id = i.account_id and p.proforma_followup = ?) then i.advances_total else 0 end)::text as advance`, models.FollowupFinalInvoice).
			WhereRaw("(i.document_type in (?, ?) or (i.document_type = ? and i.proforma_followup = ?))", models.DocumentTypeInvoice, models.DocumentTypeCorrection, models.DocumentTypeProforma, models.FollowupFinalInvoice)
	}
	q = q.SelectRaw("i.total::text, i.payable::text").WhereIn("i.document_type", types).
		WhereIn("i.status", []models.InvoiceStatus{models.InvoiceOpen, models.InvoiceSent}).WhereNe("i.payable", 0)
	if r.Only {
		q = q.WhereLt("i.due_on", r.Today)
	}
	return q
}

func (r Ranking) Expenses(q *db.Query) *db.Query {
	q = q.WhereBetween("e.issued_on", r.Span.From, r.Span.To).WhereEqIf(r.DeductibleOnly, "e.tax_deductible", true).
		Select("e.contact_id").SelectRaw("coalesce(e.supplier->>'name', '') as party, e.subtotal_local::text as amount").OrderBy("e.id")
	if r.Kind == models.RankingSuppliers {
		return q.WhereEqIf(r.Only, "e.status", models.ExpensePaid)
	}
	q = q.WhereEq("e.status", models.ExpenseOpen)
	if r.Only {
		q = q.WhereLt("e.due_on", r.Today)
	}
	return q
}
