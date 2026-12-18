package statements

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/statements"
	"app/support/toast"
)

const maxStatementKilobytes = 10 * 1024

type StatementUpload struct {
	File                *web.Upload `json:"file"`
	Date                *int        `json:"date_column,omitempty"`
	Amount              *int        `json:"amount_column,omitempty"`
	Credit              *int        `json:"credit_column,omitempty"`
	Debit               *int        `json:"debit_column,omitempty"`
	PaymentReference    *int        `json:"payment_reference_column,omitempty"`
	Counterparty        *int        `json:"counterparty_column,omitempty"`
	CounterpartyAccount *int        `json:"counterparty_account_column,omitempty"`
	Note                *int        `json:"note_column,omitempty"`
	ExternalID          *int        `json:"external_id_column,omitempty"`
}

func (f *StatementUpload) Rules() validation.Rules {
	columns := []**int{&f.Date, &f.Amount, &f.Credit, &f.Debit, &f.PaymentReference, &f.Counterparty, &f.CounterpartyAccount, &f.Note, &f.ExternalID}
	fields := []validation.FieldRules{rule.Field(&f.File, rule.Required, rule.File, rule.Max(maxStatementKilobytes))}
	for _, c := range columns {
		fields = append(fields, rule.Field(c, rule.Min(0)))
	}
	return validation.For(f, fields...)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StatementUpload]()
	if err != nil {
		return web.Fail(err)
	}
	ledger, err := actions.FromRoute[models.BankAccount](r)
	if err != nil {
		return web.Fail(err)
	}
	result, err := actions.ImportStatement(r, models.CurrentAccountID(r), ledger.ID, form.File, statements.CsvColumns{
		Date: form.Date, Amount: form.Amount, Credit: form.Credit, Debit: form.Debit, PaymentReference: form.PaymentReference,
		Counterparty: form.Counterparty, CounterpartyAccount: form.CounterpartyAccount, Note: form.Note, ExternalID: form.ExternalID,
	})
	if err != nil {
		return web.Fail(err)
	}
	toast.FlashWith(r, "STATEMENT_IMPORTED", map[string]any{
		"format": result.Format, "imported": result.Imported, "duplicates": result.Duplicates, "paired": result.Paired, "unpaired": result.Unpaired,
	})
	return web.RedirectRoute("ledger-accounts.show", &ledger)
}
