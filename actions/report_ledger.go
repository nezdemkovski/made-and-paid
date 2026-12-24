package actions

import (
	"context"
	"slices"
	"strings"

	"github.com/invopop/gobl/currency"
	"go.laravel.com/db"

	"app/models"
	"app/support/reportquery"
	"app/support/tax/decimal"
	"app/support/tax/reports"
)

type entryRow struct {
	IncomeTaxCost    *string                  `db:"income_tax_cost"`
	ID               int64                    `db:"id"`
	TagID            *int64                   `db:"tag_id"`
	ContactID        *int64                   `db:"contact_id"`
	Party            string                   `db:"party"`
	Date             string                   `db:"date"`
	Amount           string                   `db:"amount"`
	Previous         string                   `db:"previous"`
	OriginalTotal    string                   `db:"original_total"`
	OriginalAmount   string                   `db:"original_amount"`
	OriginalPrevious string                   `db:"original_previous"`
	OriginalVAT      string                   `db:"original_vat"`
	OriginalCurrency string                   `db:"original_currency"`
	AdvanceTotal     *string                  `db:"advance_total"`
	DocumentVAT      string                   `db:"document_vat"`
	DocumentTotal    *string                  `db:"document_total"`
	SelfAssessedCost *string                  `db:"self_assessed_cost"`
	AfterAdvances    *db.JSON[[]vatAmountRow] `db:"after_advances"`
}

func reportCurrency(ctx context.Context) currency.Code {
	return currency.Code(CountryCurrency(currentCountry(ctx)))
}

func (e entryRow) entry(kind reports.EntryKind, unit currency.Code) reports.Entry {
	out := reports.Entry{Kind: kind, ID: int(e.ID), Date: e.Date, Amount: decimal.NewMoney(decimal.MustParse(e.Amount)).In(unit), Party: e.Party, Name: e.Party}
	if e.ContactID != nil {
		id := int(*e.ContactID)
		out.SubjectID = &id
	}
	if e.TagID != nil {
		id := int(*e.TagID)
		out.TagID = &id
	}
	return out
}

func byPayments(basis models.ReportBasis) bool {
	return basis == models.ReportPaid || basis == models.ReportCashflow
}

func placeholders(n int) string { return strings.TrimSuffix(strings.Repeat("?, ", n), ", ") }

func entryVat(opts ReportOptions) models.ReportVat {
	if opts.Basis == models.ReportCashflow {
		return models.ReportWithVat
	}
	return opts.Vat
}

var issuedIncomeTypes = []models.DocumentType{models.DocumentTypeInvoice, models.DocumentTypeCorrection}

func incomeEntries(ctx context.Context, accountID int64, opts ReportOptions, scope reportquery.Scope) ([]reports.Entry, error) {
	vat := entryVat(opts)
	types := slices.Clone(issuedIncomeTypes)
	q := db.Table("invoices as i").WhereEq("i.account_id", accountID).WhereRaw(liveInvoice).WhereNe("i.status", models.InvoiceCancelled)
	if byPayments(opts.Basis) {
		types = append(types, models.DocumentTypeProforma)
	} else if vat == models.ReportVatOnly {
		types = append(types, models.DocumentTypeTaxDocument)
	}
	q = q.WhereIn("i.document_type", types)
	if scope.Group == reportquery.Individual {
		q = scope.InvoiceTags(q)
	}
	if byPayments(opts.Basis) {
		return paymentEntries(ctx, q, scope, vat, reports.EntryInvoice)
	}
	return entriesOf(ctx, reports.EntryInvoice, scope.Invoices(q, opts.Basis, vat))
}

func expenseEntries(ctx context.Context, accountID int64, opts ReportOptions, scope reportquery.Scope) ([]reports.Entry, error) {
	vat := entryVat(opts)
	q := db.Table("expenses as e").WhereEq("e.account_id", accountID).WhereRaw(liveExpense)
	if scope.IncomeTax {
		q = q.WhereEq("e.vat_car_limit", false)
	}
	if opts.Basis != models.ReportCashflow && CurrentCapabilities(ctx).IncomeTax {
		q = q.WhereEq("e.tax_deductible", true)
	}
	if scope.Group == reportquery.Individual {
		q = scope.ExpenseTags(q)
	}
	if byPayments(opts.Basis) {
		return paymentEntries(ctx, q, scope, vat, reports.EntryExpense)
	}
	return entriesOf(ctx, reports.EntryExpense, scope.Expenses(q, opts.Basis, vat))
}

func entriesOf(ctx context.Context, kind reports.EntryKind, q *db.Query) ([]reports.Entry, error) {
	rows, err := q.Get[entryRow](ctx)
	if err != nil {
		return nil, err
	}
	unit := reportCurrency(ctx)
	out := make([]reports.Entry, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.entry(kind, unit))
	}
	return out, nil
}

func ledgerOf(ctx context.Context, accountID int64, opts ReportOptions, scope reportquery.Scope) (reports.Ledger, error) {
	income, err := incomeEntries(ctx, accountID, opts, scope)
	if err != nil {
		return reports.Ledger{}, err
	}
	costs, err := expenseEntries(ctx, accountID, opts, scope)
	if err != nil {
		return reports.Ledger{}, err
	}
	return reports.Ledger{Income: income, Costs: costs}, nil
}
