package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

type GeneratorChanges struct {
	Name                    validation.Sometimes[string]                `json:"name"`
	LineChanges             []LineChange                                `json:"line_changes"`
	Lines                   validation.Sometimes[[]models.DocumentLine] `json:"lines"`
	ContactID               validation.Sometimes[*int64]                `json:"contact_id"`
	DocumentType            validation.Sometimes[models.DocumentType]   `json:"document_type"`
	PaymentMethod           validation.Sometimes[models.PaymentMethod]  `json:"payment_method"`
	CustomPaymentMethod     validation.Sometimes[*string]               `json:"custom_payment_method"`
	HideBankAccount         validation.Sometimes[*bool]                 `json:"hide_bank_account"`
	Due                     validation.Sometimes[*int]                  `json:"due"`
	Currency                validation.Sometimes[string]                `json:"currency"`
	ExchangeRate            validation.Sometimes[*numeric.Decimal]      `json:"exchange_rate"`
	Language                validation.Sometimes[models.Language]       `json:"language"`
	BankAccountID           validation.Sometimes[*int64]                `json:"bank_account_id"`
	IbanVisibility          validation.Sometimes[models.IbanVisibility] `json:"iban_visibility"`
	OrderNumber             validation.Sometimes[*string]               `json:"order_number"`
	Theme                   validation.Sometimes[models.Theme]          `json:"theme"`
	ShowAlreadyPaidNote     validation.Sometimes[*bool]                 `json:"show_already_paid_note"`
	Fiscalization           validation.Sometimes[*bool]                 `json:"fiscalization"`
	Note                    validation.Sometimes[*string]               `json:"note"`
	FooterNote              validation.Sometimes[*string]               `json:"footer_note"`
	RoundTotal              validation.Sometimes[*bool]                 `json:"round_total"`
	VatPriceMode            validation.Sometimes[models.VatPriceMode]   `json:"vat_price_mode"`
	TransferredTaxLiability validation.Sometimes[*bool]                 `json:"transferred_tax_liability"`
	ReverseChargeCode       validation.Sometimes[*string]               `json:"reverse_charge_code,omitzero"`
	Recurring               validation.Sometimes[*bool]                 `json:"recurring"`
	StartOn                 validation.Sometimes[*date.Date]            `json:"start_on"`
	EndOn                   validation.Sometimes[*date.Date]            `json:"end_on"`
	PeriodUnit              validation.Sometimes[models.RecurrenceUnit] `json:"period_unit"`
	PeriodCount             validation.Sometimes[*int]                  `json:"period_count"`
	LastDayInMonth          validation.Sometimes[*bool]                 `json:"last_day_in_month"`
	SendEmail               validation.Sometimes[*bool]                 `json:"send_email"`
	TaxDateAtEndOfLastMonth validation.Sometimes[*bool]                 `json:"tax_date_at_end_of_last_month"`
}

func (f *GeneratorChanges) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Lines, rule.Max(500)),
		rule.Field(&f.LineChanges, rule.Max(500)),
		rule.Field(&f.DocumentType, rule.In(models.DocumentTypeInvoice, models.DocumentTypeProforma)),
		rule.Field(&f.PaymentMethod, rule.In(models.PaymentMethods...)),
		rule.Field(&f.Due, rule.Min(0), rule.Max(365)),
		rule.Field(&f.Currency, rule.Func(ValidCurrency)),
		rule.Field(&f.Language, rule.In(models.Languages...)),
		rule.Field(&f.IbanVisibility, rule.In(models.IbanVisibilities...)),
		rule.Field(&f.OrderNumber, rule.Max(100)),
		rule.Field(&f.Theme, rule.In(models.Themes...)),
		rule.Field(&f.VatPriceMode, rule.In(models.VatPriceModes...)),
		rule.Field(&f.ReverseChargeCode, rule.Regex(`^[0-9][0-9A-Za-z]{0,2}$`)),
		rule.Field(&f.PeriodUnit, rule.In(models.RecurrenceUnits...)),
		rule.Field(&f.PeriodCount, rule.Min(1), rule.Max(1000)),
	)
}

func ChangeGenerator(ctx context.Context, accountID, id int64, c GeneratorChanges) error {
	return updateGenerator(ctx, accountID, id, c.over)
}

func (c GeneratorChanges) over(g models.Generator) (GeneratorForm, error) {
	f := generatorFormOf(g)
	change(&f.Name, c.Name)

	change(&f.ContactID, c.ContactID)
	change(&f.DocumentType, c.DocumentType)
	change(&f.PaymentMethod, c.PaymentMethod)
	changeSent(&f.CustomPaymentMethod, c.CustomPaymentMethod)
	change(&f.HideBankAccount, c.HideBankAccount)
	change(&f.Due, c.Due)
	change(&f.Currency, c.Currency)
	if f.Currency != g.Currency {
		f.ExchangeRate = nil
	}
	change(&f.ExchangeRate, c.ExchangeRate)
	change(&f.Language, c.Language)
	change(&f.BankAccountID, c.BankAccountID)
	change(&f.IbanVisibility, c.IbanVisibility)
	changeSent(&f.OrderNumber, c.OrderNumber)
	change(&f.Theme, c.Theme)
	change(&f.ShowAlreadyPaidNote, c.ShowAlreadyPaidNote)
	change(&f.Fiscalization, c.Fiscalization)
	changeSent(&f.Note, c.Note)
	changeSent(&f.FooterNote, c.FooterNote)
	change(&f.RoundTotal, c.RoundTotal)
	change(&f.VatPriceMode, c.VatPriceMode)
	change(&f.TransferredTaxLiability, c.TransferredTaxLiability)
	changeSent(&f.ReverseChargeCode, c.ReverseChargeCode)
	change(&f.Recurring, c.Recurring)
	change(&f.StartOn, c.StartOn)
	change(&f.EndOn, c.EndOn)
	change(&f.PeriodUnit, c.PeriodUnit)
	change(&f.PeriodCount, c.PeriodCount)
	change(&f.LastDayInMonth, c.LastDayInMonth)
	change(&f.SendEmail, c.SendEmail)
	change(&f.TaxDateAtEndOfLastMonth, c.TaxDateAtEndOfLastMonth)
	lines, err := changedLines(f.Lines, c.Lines, c.LineChanges)
	f.Lines = lines
	return f, err
}

type ExpenseGeneratorChanges struct {
	Name                    validation.Sometimes[string]                     `json:"name"`
	ContactID               validation.Sometimes[int64]                      `json:"contact_id"`
	StartOn                 validation.Sometimes[date.Date]                  `json:"start_on"`
	LineChanges             []LineChange                                     `json:"line_changes"`
	Lines                   validation.Sometimes[[]models.DocumentLine]      `json:"lines"`
	Draft                   validation.Sometimes[*bool]                      `json:"draft"`
	DocumentType            validation.Sometimes[models.ExpenseDocumentType] `json:"document_type"`
	OriginalNumber          validation.Sometimes[*string]                    `json:"original_number"`
	PaymentReference        validation.Sometimes[*string]                    `json:"payment_reference"`
	Description             validation.Sometimes[*string]                    `json:"description"`
	LastDayInMonth          validation.Sometimes[*bool]                      `json:"last_day_in_month"`
	PeriodCount             validation.Sometimes[*int]                       `json:"period_count"`
	PeriodUnit              validation.Sometimes[models.RecurrenceUnit]      `json:"period_unit"`
	EndOn                   validation.Sometimes[*date.Date]                 `json:"end_on"`
	Due                     validation.Sometimes[*int]                       `json:"due"`
	RemindDueDate           validation.Sometimes[*bool]                      `json:"remind_due_date"`
	TaxDeductible           validation.Sometimes[*bool]                      `json:"tax_deductible"`
	PaymentMethod           validation.Sometimes[models.PaymentMethod]       `json:"payment_method"`
	CustomPaymentMethod     validation.Sometimes[*string]                    `json:"custom_payment_method"`
	BankAccountNumber       validation.Sometimes[*string]                    `json:"bank_account_number"`
	IBAN                    validation.Sometimes[*string]                    `json:"iban"`
	SwiftBIC                validation.Sometimes[*string]                    `json:"swift_bic"`
	Currency                validation.Sometimes[string]                     `json:"currency"`
	ExchangeRate            validation.Sometimes[*numeric.Decimal]           `json:"exchange_rate"`
	RoundTotal              validation.Sometimes[bool]                       `json:"round_total"`
	VatPriceMode            validation.Sometimes[models.VatPriceMode]        `json:"vat_price_mode"`
	TransferredTaxLiability validation.Sometimes[*bool]                      `json:"transferred_tax_liability"`
	ReverseChargeCode       validation.Sometimes[*string]                    `json:"reverse_charge_code,omitzero"`
	VATDeductionPercent     validation.Sometimes[*int]                       `json:"vat_deduction_percent,omitzero"`
	Active                  validation.Sometimes[*bool]                      `json:"active"`
	Tags                    validation.Sometimes[[]string]                   `json:"tags"`
}

func (f *ExpenseGeneratorChanges) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.ContactID, rule.Required),
		rule.Field(&f.StartOn, rule.Required),
		rule.Field(&f.Lines, rule.Max(500)),
		rule.Field(&f.LineChanges, rule.Max(500)),
		rule.Field(&f.DocumentType, rule.In(models.ExpenseDocumentTypes...)),
		rule.Field(&f.OriginalNumber, rule.Max(100)),
		rule.Field(&f.IBAN, rule.Func(ValidIBAN)),
		rule.Field(&f.SwiftBIC, rule.Func(ValidBIC)),
		rule.Field(&f.PaymentReference, rule.Max(10), rule.Regex(`^\d*$`)),
		rule.Field(&f.PeriodCount, rule.Min(1), rule.Max(999)),
		rule.Field(&f.PeriodUnit, rule.In(models.RecurrenceUnits...)),
		rule.Field(&f.Due, rule.Min(0), rule.Max(999)),
		rule.Field(&f.PaymentMethod, rule.In(models.PaymentMethods...)),
		rule.Field(&f.Currency, rule.Func(ValidCurrency)),
		rule.Field(&f.ReverseChargeCode, rule.Regex(`^[0-9][0-9A-Za-z]{0,2}$`)),
		rule.Field(&f.VATDeductionPercent, rule.Between(0, 100)),
		rule.Field(&f.VatPriceMode, rule.In(models.VatPriceModes...)),
		rule.Field(&f.Tags, rule.Max(MaxDocumentTags), rule.Each(rule.Max(TagNameMaxLength))),
	)
}

func ChangeExpenseGenerator(ctx context.Context, accountID, id int64, c ExpenseGeneratorChanges) error {
	return updateExpenseGenerator(ctx, accountID, id, c.over)
}

func (c ExpenseGeneratorChanges) over(g models.ExpenseGenerator) (ExpenseGeneratorForm, error) {
	f := expenseGeneratorFormOf(g)
	change(&f.Name, c.Name)
	change(&f.ContactID, c.ContactID)
	change(&f.StartOn, c.StartOn)

	change(&f.Draft, c.Draft)
	change(&f.DocumentType, c.DocumentType)
	changeSent(&f.OriginalNumber, c.OriginalNumber)
	changeSent(&f.PaymentReference, c.PaymentReference)
	changeSent(&f.Description, c.Description)
	change(&f.LastDayInMonth, c.LastDayInMonth)
	change(&f.PeriodCount, c.PeriodCount)
	change(&f.PeriodUnit, c.PeriodUnit)
	change(&f.EndOn, c.EndOn)
	change(&f.Due, c.Due)
	change(&f.RemindDueDate, c.RemindDueDate)
	change(&f.TaxDeductible, c.TaxDeductible)
	change(&f.PaymentMethod, c.PaymentMethod)
	changeSent(&f.CustomPaymentMethod, c.CustomPaymentMethod)
	changeSent(&f.BankAccountNumber, c.BankAccountNumber)
	changeSent(&f.IBAN, c.IBAN)
	changeSent(&f.SwiftBIC, c.SwiftBIC)
	change(&f.Currency, c.Currency)
	if f.Currency != g.Currency {
		f.ExchangeRate = nil
	}
	change(&f.ExchangeRate, c.ExchangeRate)
	change(&f.RoundTotal, c.RoundTotal)
	change(&f.VatPriceMode, c.VatPriceMode)
	change(&f.TransferredTaxLiability, c.TransferredTaxLiability)
	change(&f.ReverseChargeCode, c.ReverseChargeCode)
	change(&f.VATDeductionPercent, c.VATDeductionPercent)
	change(&f.Active, c.Active)
	change(&f.Tags, c.Tags)
	lines, err := changedLines(f.Lines, c.Lines, c.LineChanges)
	f.Lines = lines
	return f, err
}
