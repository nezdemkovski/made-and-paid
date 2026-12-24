package reportquery

import (
	"go.laravel.com/db"

	"app/models"
)

var (
	invoiceAmounts = map[models.ReportVat]string{
		models.ReportWithoutVat: "(i.total_local - i.vat_total_local)",
		models.ReportWithVat:    "i.total_local",
		models.ReportVatOnly:    invoiceVatAfterAdvances,
	}

	invoiceVatAfterAdvances = `(case when jsonb_array_length(coalesce(i.vat_rows_after_advances, '[]'::jsonb)) = 0 then i.vat_total_local
		else (select sum((r->>'vat_local')::numeric) from jsonb_array_elements(i.vat_rows_after_advances) r) end)`

	expenseAmounts = map[models.ReportVat]string{
		models.ReportWithoutVat: "(case when e.transferred_tax_liability then e.total_local else e.total_local - e.vat_total_local end)",
		models.ReportWithVat:    "e.total_local",
		models.ReportVatOnly:    "e.vat_total_local",
		WithoutDeductibleVAT:    "(e.total_local + " + selfAssessedExpenseVat + " - " + deductibleExpenseVat + ")",
	}
)

const (
	WithoutDeductibleVAT   models.ReportVat = "without_deductible_vat"
	deductibleExpenseVat                    = "(case when e.vat_payer then round(round((case when e.vat_car_limit then least(e.vat_total_local, 420000) else e.vat_total_local end) * coalesce(e.vat_deduction_percent, 100) / 100, 2) * coalesce(e.vat_coefficient, 100) / 100, 2) else 0 end)"
	selfAssessedExpenseVat                  = "(case when e.transferred_tax_liability then e.vat_total_local else 0 end)"
)

func (scope Scope) Invoices(q *db.Query, basis models.ReportBasis, vat models.ReportVat) *db.Query {
	return scope.documents(q, "i", basis, invoiceAmounts[vat])
}

func (scope Scope) Expenses(q *db.Query, basis models.ReportBasis, vat models.ReportVat) *db.Query {
	amount := expenseAmounts[vat]
	if scope.IncomeTax {
		amount = "coalesce(e.income_tax_cost, " + amount + ")"
	}
	return scope.documents(q, "e", basis, amount)
}
