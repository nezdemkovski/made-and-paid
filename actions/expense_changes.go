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
	IncomeTaxCost           validation.Sometimes[*numeric.Decimal]           `json:"income_tax_cost,omitzero"`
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
	EUPurchase              validation.Sometimes[models.EUPurchase]          `json:"eu_purchase,omitzero"`
	VATSpecialService       validation.Sometimes[bool]                       `json:"vat_special_service,omitzero"`
	VATCarLimit             validation.Sometimes[bool]                       `json:"vat_car_limit,omitzero"`
	VATCarUsedOn            validation.Sometimes[*date.Date]                 `json:"vat_car_used_on,omitzero"`
	VATCoefficient          validation.Sometimes[*int]                       `json:"vat_coefficient,omitzero"`
	VATDeductionPercent     validation.Sometimes[*int]                       `json:"vat_deduction_percent,omitzero"`
	CustomID                validation.Sometimes[*string]                    `json:"custom_id"`
	PrivateNote             validation.Sometimes[*string]                    `json:"private_note"`
	AttachmentIDs           validation.Sometimes[*[]int64]                   `json:"attachment_ids"`
	Tags                    validation.Sometimes[*[]string]                  `json:"tags"`
}

func (f *ExpenseChanges) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IncomeTaxCost, expenseIncomeTaxCostRule),
		rule.Field(&f.CustomID, documentCustomIDRule),
		rule.Field(&f.ReverseChargeCode, reverseChargeCode),
		rule.Field(&f.VATDeductionPercent, expenseVATDeductionPercentRule),
		rule.Field(&f.Lines, documentLineLimitRule),
		rule.Field(&f.IssuedOn, rule.Required),
		rule.Field(&f.ReceivedOn, rule.Required),
		rule.Field(&f.Number, documentNumberRule),
		rule.Field(&f.OriginalNumber, expenseOriginalNumberRule),
		rule.Field(&f.IBAN, expenseIBANRule),
		rule.Field(&f.SwiftBIC, expenseBICRule),
		rule.Field(&f.PaymentReference, documentPaymentReferenceRules...),
		rule.Field(&f.DocumentType, expenseTypeRule),
		rule.Field(&f.PaymentMethod, documentPaymentMethodRule),
		rule.Field(&f.Currency, documentCurrencyRule),
		rule.Field(&f.VatPriceMode, documentVATPriceModeRule),
		rule.Field(&f.AttachmentIDs, documentAttachmentIDsRule),
		rule.Field(&f.Tags, documentTagRules...),
		rule.Field(&f.LineChanges, documentLineLimitRule),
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
		RemindDueDate: &e.RemindDueDate, TaxDeductible: &e.TaxDeductible, IncomeTaxCost: e.IncomeTaxCost,
		BankAccountNumber: sent(e.BankAccountNumber), IBAN: sent(e.IBAN), SwiftBIC: sent(e.SwiftBIC),
		Currency: e.Currency, ExchangeRate: &rate, RoundTotal: e.RoundTotal, VatPriceMode: e.VatPriceMode,
		TransferredTaxLiability: &e.TransferredTaxLiability, ReverseChargeCode: e.ReverseChargeCode, VATDeductionPercent: e.VATDeductionPercent, VATCarLimit: e.VATCarLimit, VATCarUsedOn: e.VATCarUsedOn, VATCoefficient: e.VATCoefficient, EUPurchase: e.EUPurchase, VATSpecialService: e.VATSpecialService, PrivateNote: sent(e.PrivateNote),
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
	change(&f.IncomeTaxCost, c.IncomeTaxCost)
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
	change(&f.EUPurchase, c.EUPurchase)
	change(&f.VATSpecialService, c.VATSpecialService)
	change(&f.VATCarLimit, c.VATCarLimit)
	change(&f.VATCarUsedOn, c.VATCarUsedOn)
	change(&f.VATCoefficient, c.VATCoefficient)
	changeSent(&f.CustomID, c.CustomID)
	changeSent(&f.PrivateNote, c.PrivateNote)
	change(&f.AttachmentIDs, c.AttachmentIDs)
	change(&f.Tags, c.Tags)
	lines, err := changedLines(f.Lines, sentLines(c.Lines), c.LineChanges)
	f.Lines = lines
	return f, err
}
