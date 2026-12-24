package reportquery

import (
	"go.laravel.com/db"

	"app/models"
	"app/support/tax/reports"
)

func TurnoverInvoices(q *db.Query, year int) *db.Query {
	span := reports.MonthlyWindow(year)
	return q.WhereIn("i.document_type", []models.DocumentType{models.DocumentTypeInvoice, models.DocumentTypeCorrection}).
		WhereNe("i.status", models.InvoiceCancelled).
		WhereRaw(documentDate("i", models.ReportTaxable)+" between ? and ?", span.From, span.To)
}

func TurnoverGroups(q *db.Query, country string) *db.Query {
	return q.SelectRaw("i.vat_turnover_class, count(*) as documents, sum(i.subtotal_local)::text as amount, sum(i.subtotal_local - coalesce(i.vat_turnover_amount, i.subtotal_local))::text as excluded_part, i.transferred_tax_liability as reverse_charge").
		SelectRaw("coalesce(i.client->>'country', '') not in ('', ?) as abroad", country).
		GroupBy("i.vat_turnover_class", "reverse_charge", "abroad")
}
