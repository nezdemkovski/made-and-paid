package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/apierr"
	"app/support/documents"
)

type MCPExpenseTerms struct {
	ContactID      *int64                     `json:"contact_id,omitempty"`
	OriginalNumber *string                    `json:"original_number,omitempty" jsonschema:"Supplier document number."`
	Description    *string                    `json:"description,omitempty"`
	DocumentType   models.ExpenseDocumentType `json:"document_type,omitempty"`
	PaymentMethod  models.PaymentMethod       `json:"payment_method,omitempty"`
	TaxDeductible  *bool                      `json:"tax_deductible,omitempty"`
	RemindDueDate  *bool                      `json:"remind_due_date,omitempty"`
	Currency       string                     `json:"currency,omitempty"`
	ExchangeRate   string                     `json:"exchange_rate,omitempty" jsonschema:"Decimal local currency per document currency unit."`
	VatPriceMode   models.VatPriceMode        `json:"vat_price_mode,omitempty"`
	RoundTotal     *bool                      `json:"round_total,omitempty"`
	Tags           *[]string                  `json:"tags,omitempty"`
}

type MCPExpenseFields struct {
	MCPExpenseTerms
	IssuedOn              string     `json:"issued_on,omitempty" jsonschema:"Issue date YYYY-MM-DD. Required to create an expense."`
	ReceivedOn            string     `json:"received_on,omitempty"`
	DueOn                 *string    `json:"due_on,omitempty"`
	TaxableFulfillmentDue *string    `json:"taxable_fulfillment_due,omitempty"`
	Lines                 *[]MCPLine `json:"lines,omitempty" jsonschema:"Required for creation. If supplied for an update, replaces all lines."`
}

type MCPExpenseEdit struct {
	ExpenseID int64 `json:"expense_id"`
	MCPExpenseFields
}

type MCPExpenseCalculation struct {
	Currency      string `json:"currency"`
	LocalCurrency string `json:"local_currency"`
	IssuedOn      string `json:"issued_on"`
	ExchangeRate  string `json:"exchange_rate"`
	Subtotal      string `json:"subtotal"`
	VatTotal      string `json:"vat_total"`
	Total         string `json:"total"`
	TotalLocal    string `json:"total_local"`
}

func validateMCPExpenseLines(ctx context.Context, accountID int64, lines []models.DocumentLine) error {
	if len(lines) == 0 || len(documents.CleanLines(lines, true)) != len(lines) {
		return apierr.BadRequest("EXPENSE_LINES_REQUIRED", "Provide at least one expense line and omit empty lines")
	}
	return ValidateMCPInventoryLines(ctx, accountID, lines)
}

func mcpExpenseForm(ctx context.Context, accountID int64, input MCPExpenseFields) (ExpenseForm, error) {
	form, err := MCPForm[ExpenseForm](ctx, input)
	if err != nil {
		return ExpenseForm{}, err
	}
	return form, validateMCPExpenseLines(ctx, accountID, form.Lines)
}

func MCPPreviewExpense(ctx context.Context, accountID int64, input MCPExpenseFields) (MCPExpenseCalculation, error) {
	return MCPPreview(ctx, func(ctx context.Context) (MCPExpenseCalculation, error) {
		form, err := mcpExpenseForm(ctx, accountID, input)
		if err != nil {
			return MCPExpenseCalculation{}, err
		}
		built, err := buildExpenseFor(ctx, accountID, form, nil)
		if err != nil {
			return MCPExpenseCalculation{}, err
		}
		return expenseCalculationOf(ctx, built, form.IssuedOn), nil
	})
}

func MCPPreviewExpenseUpdate(ctx context.Context, accountID int64, input MCPExpenseEdit) (MCPExpenseCalculation, error) {
	return MCPPreview(ctx, func(ctx context.Context) (MCPExpenseCalculation, error) {
		changes, err := mcpExpenseChanges(ctx, accountID, input)
		if err != nil {
			return MCPExpenseCalculation{}, err
		}
		existing, err := Find[models.Expense](ctx, accountID, input.ExpenseID)
		if err != nil {
			return MCPExpenseCalculation{}, err
		}
		if err := AssertExpenseUnlocked(existing); err != nil {
			return MCPExpenseCalculation{}, err
		}
		dc, err := documentContextOf(ctx, accountID)
		if err != nil {
			return MCPExpenseCalculation{}, err
		}
		form, err := changes.over(ExpenseForEdit(existing, dc.company))
		if err != nil {
			return MCPExpenseCalculation{}, err
		}
		built, err := buildExpense(ctx, dc, accountID, form, &existing)
		if err != nil {
			return MCPExpenseCalculation{}, err
		}
		return expenseCalculationOf(ctx, built, form.IssuedOn), nil
	})
}

func expenseCalculationOf(ctx context.Context, built BuiltExpense, issuedOn date.Date) MCPExpenseCalculation {
	return MCPExpenseCalculation{
		Currency: built.values["currency"].(string), LocalCurrency: CountryCurrency(currentCountry(ctx)), IssuedOn: issuedOn.String(),
		ExchangeRate: built.values["exchange_rate"].(numeric.Decimal).String(), Subtotal: built.Subtotal.String(), VatTotal: built.VatTotal.String(),
		Total: built.Total.String(), TotalLocal: built.TotalLocal.String(),
	}
}

func MCPCreateExpense(ctx context.Context, accountID int64, input MCPExpenseFields) (int64, error) {
	form, err := mcpExpenseForm(ctx, accountID, input)
	if err != nil {
		return 0, err
	}
	return StoreExpense(ctx, accountID, &models.CurrentUser(ctx).ID, form)
}

func mcpExpenseChanges(ctx context.Context, accountID int64, input MCPExpenseEdit) (ExpenseChanges, error) {
	if input.MCPExpenseFields == (MCPExpenseFields{}) {
		return ExpenseChanges{}, errExpenseRefused
	}
	changes, err := MCPForm[ExpenseChanges](ctx, input.MCPExpenseFields)
	if err == nil && input.Lines != nil {
		err = validateMCPExpenseLines(ctx, accountID, changes.Lines.Value)
	}
	return changes, err
}

func MCPUpdateExpense(ctx context.Context, accountID int64, input MCPExpenseEdit) (int64, error) {
	changes, err := mcpExpenseChanges(ctx, accountID, input)
	if err != nil {
		return 0, err
	}
	return input.ExpenseID, ChangeExpense(ctx, accountID, input.ExpenseID, changes)
}

type MCPExpensePaymentFields struct {
	PaidOn        string `json:"paid_on" jsonschema:"Payment date YYYY-MM-DD."`
	Amount        string `json:"amount" jsonschema:"Positive decimal amount in the expense currency."`
	BankAccountID int64  `json:"bank_account_id" jsonschema:"Account to debit."`
	AccountAmount string `json:"account_amount,omitempty" jsonschema:"Required in bank currency when different from the expense currency."`
	LocalAmount   string `json:"local_amount,omitempty" jsonschema:"Local equivalent if the document and bank account are both foreign."`
}

type MCPExpensePaymentInput struct {
	ExpenseID int64 `json:"expense_id"`
	MCPExpensePaymentFields
}

type MCPExpensePaymentPreview struct {
	Currency        string `json:"currency"`
	Amount          string `json:"amount"`
	RemainingBefore string `json:"remaining_before"`
	BankCurrency    string `json:"bank_currency"`
	Debit           string `json:"debit"`
	LocalCurrency   string `json:"local_currency"`
	LocalAmount     string `json:"local_amount"`
}

func mcpExpensePaymentForm(ctx context.Context, input MCPExpensePaymentInput) (ExpensePaymentForm, error) {
	form, err := MCPForm[ExpensePaymentForm](ctx, input.MCPExpensePaymentFields)
	if err != nil {
		return form, err
	}
	if form.BankAccountID == nil || *form.BankAccountID <= 0 {
		return form, errPaymentBankAccount
	}
	return form, nil
}

func MCPPreviewExpensePayment(ctx context.Context, accountID int64, input MCPExpensePaymentInput) (MCPExpensePaymentPreview, error) {
	form, err := mcpExpensePaymentForm(ctx, input)
	if err != nil {
		return MCPExpensePaymentPreview{}, err
	}
	e, err := Find[models.Expense](ctx, accountID, input.ExpenseID)
	if err != nil {
		return MCPExpensePaymentPreview{}, err
	}
	bank, err := Find[models.BankAccount](ctx, accountID, input.BankAccountID)
	if err != nil {
		return MCPExpensePaymentPreview{}, err
	}
	amounts, err := expensePaymentAmounts(ctx, e, form, form.PaidOn.Value, form.Amount.Value)
	if err != nil {
		return MCPExpensePaymentPreview{}, err
	}
	return MCPExpensePaymentPreview{
		Currency: e.Currency, Amount: amounts.Document.String(), RemainingBefore: e.Remaining.String(),
		BankCurrency: bank.Currency, Debit: ValueOr(amounts.Bank, amounts.Document).String(),
		LocalCurrency: CountryCurrency(currentCountry(ctx)), LocalAmount: ValueOr(amounts.Local, amounts.Document).String(),
	}, nil
}

func MCPRecordExpensePayment(ctx context.Context, accountID int64, input MCPExpensePaymentInput) (int64, error) {
	form, err := mcpExpensePaymentForm(ctx, input)
	if err != nil {
		return 0, err
	}
	return RecordExpensePayment(ctx, accountID, input.ExpenseID, form)
}

type MCPRecurringExpenseFields struct {
	MCPExpenseTerms
	Name           string                `json:"name,omitempty"`
	StartOn        string                `json:"start_on,omitempty"`
	EndOn          *string               `json:"end_on,omitempty"`
	PeriodCount    *int                  `json:"period_count,omitempty"`
	PeriodUnit     models.RecurrenceUnit `json:"period_unit,omitempty"`
	LastDayInMonth *bool                 `json:"last_day_in_month,omitempty"`
	Due            *int                  `json:"due,omitempty"`
	Draft          *bool                 `json:"draft,omitempty" jsonschema:"Whether generated expenses are drafts. Defaults to true."`
	Lines          *[]MCPLine            `json:"lines,omitempty"`
}

type MCPRecurringExpenseInput struct {
	ExpenseGeneratorID *int64 `json:"expense_generator_id,omitempty" jsonschema:"Supply an ID to update. Omit for a new schedule."`
	MCPRecurringExpenseFields
}

func MCPSaveRecurringExpense(ctx context.Context, accountID int64, input MCPRecurringExpenseInput) (int64, error) {
	if input.ExpenseGeneratorID == nil {
		form, err := MCPForm[ExpenseGeneratorForm](ctx, input.MCPRecurringExpenseFields)
		if err != nil {
			return 0, err
		}
		if err := validateMCPExpenseLines(ctx, accountID, form.Lines); err != nil {
			return 0, err
		}
		return StoreExpenseGenerator(ctx, accountID, form)
	}
	if input.MCPRecurringExpenseFields == (MCPRecurringExpenseFields{}) {
		return 0, errExpenseRefused
	}
	changes, err := MCPForm[ExpenseGeneratorChanges](ctx, input.MCPRecurringExpenseFields)
	if err != nil {
		return 0, err
	}
	if input.Lines != nil {
		if err := validateMCPExpenseLines(ctx, accountID, changes.Lines.Value); err != nil {
			return 0, err
		}
	}
	return *input.ExpenseGeneratorID, ChangeExpenseGenerator(ctx, accountID, *input.ExpenseGeneratorID, changes)
}

type MCPExpenseSchedule struct {
	ExpenseGeneratorID int64  `json:"expense_generator_id"`
	Active             bool   `json:"active"`
	NextOccurrenceOn   string `json:"next_occurrence_on,omitempty" jsonschema:"Optional restart date YYYY-MM-DD, only when resuming."`
}

func MCPSetRecurringExpenseSchedule(ctx context.Context, accountID int64, input MCPExpenseSchedule) (int64, error) {
	if !input.Active {
		if input.NextOccurrenceOn != "" {
			return 0, apierr.BadRequest("INVALID_RESUME_DATE", "Supply a date only when resuming")
		}
		return input.ExpenseGeneratorID, PauseExpenseGenerator(ctx, accountID, input.ExpenseGeneratorID)
	}
	form, err := MCPForm[ResumeForm](ctx, map[string]string{"next_occurrence_on": input.NextOccurrenceOn})
	if err != nil {
		return 0, err
	}
	return input.ExpenseGeneratorID, ResumeExpenseGenerator(ctx, accountID, input.ExpenseGeneratorID, form)
}

type MCPInboxNote struct {
	FileID int64  `json:"file_id"`
	Note   string `json:"note" jsonschema:"Replacement note. Empty clears the current note."`
}

func MCPUpdateInboxNote(ctx context.Context, accountID int64, input MCPInboxNote) (int64, error) {
	form, err := MCPForm[InboxNoteForm](ctx, map[string]string{"note": input.Note})
	if err != nil {
		return 0, err
	}
	return input.FileID, UpdateInboxNote(ctx, accountID, input.FileID, form.Note)
}

type MCPInboxAttachment struct {
	FileID    int64 `json:"file_id"`
	ExpenseID int64 `json:"expense_id"`
}

func MCPAttachInboxFile(ctx context.Context, accountID int64, input MCPInboxAttachment) (int64, error) {
	form := InboxAttachmentForm{ExpenseID: input.ExpenseID}
	if err := MCPValidate(ctx, &form); err != nil {
		return 0, err
	}
	return input.FileID, AttachInboxFile(ctx, accountID, input.FileID, input.ExpenseID)
}
