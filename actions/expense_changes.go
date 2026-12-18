package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

type ExpenseChanges struct {
	LineChanges             []LineChange                                     `json:"line_changes"`
	Lines                   validation.Sometimes[[]models.DocumentLine]      `json:"lines"`
	IssuedOn                validation.Sometimes[date.Date]                  `json:"issued_on"`
	ContactID               validation.Sometimes[*int64]                     `json:"contact_id"`
	Draft                   validation.Sometimes[*bool]                      `json:"draft"`
	Number                  validation.Sometimes[*string]                    `json:"number"`
	NumberSeriesID          validation.Sometimes[*int64]                     `json:"number_series_id"`
	OriginalNumber          validation.Sometimes[*string]                    `json:"original_number"`
	PaymentReference        validation.Sometimes[*string]                    `json:"payment_reference"`
	Description             validation.Sometimes[*string]                    `json:"description"`
	DocumentType            validation.Sometimes[models.ExpenseDocumentType] `json:"document_type"`
	ReceivedOn              validation.Sometimes[*date.Date]                 `json:"received_on"`
	TaxableFulfillmentDue   validation.Sometimes[*date.Date]                 `json:"taxable_fulfillment_due"`
	DueOn                   validation.Sometimes[*date.Date]                 `json:"due_on"`
	PaymentMethod           validation.Sometimes[models.PaymentMethod]       `json:"payment_method"`
	CustomPaymentMethod     validation.Sometimes[*string]                    `json:"custom_payment_method"`
	RemindDueDate           validation.Sometimes[*bool]                      `json:"remind_due_date"`
	TaxDeductible           validation.Sometimes[*bool]                      `json:"tax_deductible"`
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
	CustomID                validation.Sometimes[*string]                    `json:"custom_id"`
	PrivateNote             validation.Sometimes[*string]                    `json:"private_note"`
	AttachmentIDs           validation.Sometimes[*[]int64]                   `json:"attachment_ids"`
	Tags                    validation.Sometimes[*[]string]                  `json:"tags"`
}

func (f *ExpenseChanges) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CustomID, rule.Max(255)),

		rule.Field(&f.ReverseChargeCode, rule.Regex(`^[0-9][0-9A-Za-z]{0,2}$`)),
		rule.Field(&f.VATDeductionPercent, rule.Between(0, 100)),
		rule.Field(&f.Lines, rule.Max(500)),
		rule.Field(&f.LineChanges, rule.Max(500)),
		rule.Field(&f.IssuedOn, rule.Required),
		rule.Field(&f.ReceivedOn, rule.Required),
		rule.Field(&f.Number, rule.Max(50)),
		rule.Field(&f.OriginalNumber, rule.Max(100)),
		rule.Field(&f.IBAN, rule.Func(ValidIBAN)),
		rule.Field(&f.SwiftBIC, rule.Func(ValidBIC)),
		rule.Field(&f.PaymentReference, rule.Max(10), rule.Regex(`^\d*$`)),
		rule.Field(&f.DocumentType, rule.In(models.ExpenseDocumentTypes...)),
		rule.Field(&f.PaymentMethod, rule.In(models.PaymentMethods...)),
		rule.Field(&f.Currency, rule.Func(ValidCurrency)),
		rule.Field(&f.VatPriceMode, rule.In(models.VatPriceModes...)),
		rule.Field(&f.AttachmentIDs, rule.Max(MaxAttachments)),
		rule.Field(&f.Tags, rule.Max(MaxDocumentTags), rule.Each(rule.Max(TagNameMaxLength))),
	)
}

func ChangeExpense(ctx context.Context, accountID, id int64, c ExpenseChanges) error {
	return updateExpense(ctx, accountID, id, c.over)
}

func (c ExpenseChanges) over(e models.Expense) (ExpenseForm, error) {
	rate := e.ExchangeRate
	f := ExpenseForm{
		Lines: e.Lines.V, IssuedOn: e.IssuedOn, ContactID: e.ContactID, NumberSeriesID: c.NumberSeriesID,
		OriginalNumber: sent(e.OriginalNumber), PaymentReference: sent(e.PaymentReference), Description: sent(e.Description),
		DocumentType: e.DocumentType, ReceivedOn: sent(e.ReceivedOn), TaxableFulfillmentDue: e.TaxableFulfillmentDue, DueOn: e.DueOn,
		PaymentMethod: e.PaymentMethod, CustomPaymentMethod: sent(e.CustomPaymentMethod),
		RemindDueDate: &e.RemindDueDate, TaxDeductible: &e.TaxDeductible,
		BankAccountNumber: sent(e.BankAccountNumber), IBAN: sent(e.IBAN), SwiftBIC: sent(e.SwiftBIC),
		Currency: e.Currency, ExchangeRate: &rate, RoundTotal: e.RoundTotal, VatPriceMode: e.VatPriceMode,
		TransferredTaxLiability: &e.TransferredTaxLiability, ReverseChargeCode: e.ReverseChargeCode, VATDeductionPercent: e.VATDeductionPercent, PrivateNote: sent(e.PrivateNote),
	}

	change(&f.IssuedOn, c.IssuedOn)
	change(&f.ContactID, c.ContactID)
	change(&f.Draft, c.Draft)
	change(&f.Number, c.Number)
	changeSent(&f.OriginalNumber, c.OriginalNumber)
	changeSent(&f.PaymentReference, c.PaymentReference)
	changeSent(&f.Description, c.Description)
	change(&f.DocumentType, c.DocumentType)
	changeSent(&f.ReceivedOn, c.ReceivedOn)
	change(&f.TaxableFulfillmentDue, c.TaxableFulfillmentDue)
	change(&f.DueOn, c.DueOn)
	change(&f.PaymentMethod, c.PaymentMethod)
	changeSent(&f.CustomPaymentMethod, c.CustomPaymentMethod)
	change(&f.RemindDueDate, c.RemindDueDate)
	change(&f.TaxDeductible, c.TaxDeductible)
	changeSent(&f.BankAccountNumber, c.BankAccountNumber)
	changeSent(&f.IBAN, c.IBAN)
	changeSent(&f.SwiftBIC, c.SwiftBIC)
	change(&f.Currency, c.Currency)
	if f.Currency != e.Currency {
		f.ExchangeRate = nil
	}
	change(&f.ExchangeRate, c.ExchangeRate)
	change(&f.RoundTotal, c.RoundTotal)
	change(&f.VatPriceMode, c.VatPriceMode)
	change(&f.TransferredTaxLiability, c.TransferredTaxLiability)
	change(&f.ReverseChargeCode, c.ReverseChargeCode)
	change(&f.VATDeductionPercent, c.VATDeductionPercent)
	changeSent(&f.CustomID, c.CustomID)
	changeSent(&f.PrivateNote, c.PrivateNote)
	change(&f.AttachmentIDs, c.AttachmentIDs)
	change(&f.Tags, c.Tags)
	lines, err := changedLines(f.Lines, c.Lines, c.LineChanges)
	f.Lines = lines
	return f, err
}
