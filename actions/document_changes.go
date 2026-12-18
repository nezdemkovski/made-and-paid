package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

type InvoiceChanges struct {
	Client                  *ClientAddress                                `json:"client,omitempty"`
	LineChanges             []LineChange                                  `json:"line_changes"`
	Lines                   validation.Sometimes[[]models.DocumentLine]   `json:"lines"`
	IssuedOn                validation.Sometimes[date.Date]               `json:"issued_on"`
	ContactID               validation.Sometimes[*int64]                  `json:"contact_id"`
	DocumentType            validation.Sometimes[models.DocumentType]     `json:"document_type"`
	Draft                   validation.Sometimes[*bool]                   `json:"draft"`
	Number                  validation.Sometimes[*string]                 `json:"number"`
	NumberSeriesID          validation.Sometimes[*int64]                  `json:"number_series_id"`
	PaymentReference        validation.Sometimes[*string]                 `json:"payment_reference"`
	TaxableFulfillmentDue   validation.Sometimes[*date.Date]              `json:"taxable_fulfillment_due"`
	Due                     validation.Sometimes[*int]                    `json:"due"`
	DueOn                   validation.Sometimes[*date.Date]              `json:"due_on"`
	PaymentMethod           validation.Sometimes[models.PaymentMethod]    `json:"payment_method"`
	CustomPaymentMethod     validation.Sometimes[*string]                 `json:"custom_payment_method"`
	HideBankAccount         validation.Sometimes[*bool]                   `json:"hide_bank_account"`
	Currency                validation.Sometimes[string]                  `json:"currency"`
	ExchangeRate            validation.Sometimes[*numeric.Decimal]        `json:"exchange_rate"`
	Language                validation.Sometimes[models.Language]         `json:"language"`
	BankAccountID           validation.Sometimes[*int64]                  `json:"bank_account_id"`
	IbanVisibility          validation.Sometimes[models.IbanVisibility]   `json:"iban_visibility"`
	OrderNumber             validation.Sometimes[*string]                 `json:"order_number"`
	Theme                   validation.Sometimes[models.Theme]            `json:"theme"`
	ShowAlreadyPaidNote     validation.Sometimes[*bool]                   `json:"show_already_paid_note"`
	Fiscalization           validation.Sometimes[*bool]                   `json:"fiscalization"`
	Note                    validation.Sometimes[*string]                 `json:"note"`
	FooterNote              validation.Sometimes[*string]                 `json:"footer_note"`
	RoundTotal              validation.Sometimes[*bool]                   `json:"round_total"`
	VatPriceMode            validation.Sometimes[models.VatPriceMode]     `json:"vat_price_mode"`
	TransferredTaxLiability validation.Sometimes[*bool]                   `json:"transferred_tax_liability"`
	ReverseChargeCode       validation.Sometimes[*string]                 `json:"reverse_charge_code,omitzero"`
	ProformaFollowup        validation.Sometimes[models.ProformaFollowup] `json:"proforma_followup"`
	CustomID                validation.Sometimes[*string]                 `json:"custom_id"`
	PrivateNote             validation.Sometimes[*string]                 `json:"private_note"`
	TaxDocumentIDs          validation.Sometimes[*[]int64]                `json:"tax_document_ids"`
	CorrectedInvoiceID      validation.Sometimes[*int64]                  `json:"corrected_invoice_id"`
	EstimateID              validation.Sometimes[*int64]                  `json:"estimate_id"`
	GeneratorID             validation.Sometimes[*int64]                  `json:"generator_id"`
	AttachmentIDs           validation.Sometimes[*[]int64]                `json:"attachment_ids"`
	Tags                    validation.Sometimes[*[]string]               `json:"tags"`
}

func (f *InvoiceChanges) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CustomID, rule.Max(255)),

		rule.Field(&f.ReverseChargeCode, rule.Regex(`^[0-9][0-9A-Za-z]{0,2}$`)),
		rule.Field(&f.Lines, rule.Max(500)),
		rule.Field(&f.LineChanges, rule.Max(500)),
		rule.Field(&f.IssuedOn, rule.Required),
		rule.Field(&f.DocumentType, rule.In(models.DocumentTypes...)),
		rule.Field(&f.Number, rule.Max(50)),
		rule.Field(&f.PaymentReference, rule.Max(10), rule.Regex(`^\d*$`)),
		rule.Field(&f.Due, rule.Min(0), rule.Max(365)),
		rule.Field(&f.PaymentMethod, rule.In(models.PaymentMethods...)),
		rule.Field(&f.Currency, rule.Func(ValidCurrency)),
		rule.Field(&f.Language, rule.In(models.Languages...)),
		rule.Field(&f.IbanVisibility, rule.In(models.IbanVisibilities...)),
		rule.Field(&f.Theme, rule.In(models.Themes...)),
		rule.Field(&f.VatPriceMode, rule.In(models.VatPriceModes...)),
		rule.Field(&f.ProformaFollowup, rule.In(models.ProformaFollowups...)),
		rule.Field(&f.OrderNumber, rule.Max(100)),
		rule.Field(&f.TaxDocumentIDs, rule.Max(50)),
		rule.Field(&f.AttachmentIDs, rule.Max(MaxAttachments)),
		rule.Field(&f.Tags, rule.Max(MaxDocumentTags), rule.Each(rule.Max(TagNameMaxLength))),
	)
}

func ChangeInvoice(ctx context.Context, accountID, id int64, c InvoiceChanges) error {
	return updateInvoice(ctx, accountID, id, c.over)
}

func (c InvoiceChanges) over(i models.Invoice) (InvoiceForm, error) {
	f := InvoiceForm{Client: c.Client, Lines: i.Lines.V, IssuedOn: i.IssuedOn, ReverseChargeCode: i.ReverseChargeCode}
	if !c.IssuedOn.Present && !c.Due.Present {
		f.DueOn = new(i.DueOn)
	}

	change(&f.IssuedOn, c.IssuedOn)
	changeSent(&f.ContactID, c.ContactID)
	change(&f.DocumentType, c.DocumentType)
	change(&f.Draft, c.Draft)
	change(&f.Number, c.Number)
	changeSent(&f.NumberSeriesID, c.NumberSeriesID)
	f.PaymentReference = c.PaymentReference
	changeSent(&f.TaxableFulfillmentDue, c.TaxableFulfillmentDue)
	change(&f.Due, c.Due)
	change(&f.DueOn, c.DueOn)
	change(&f.PaymentMethod, c.PaymentMethod)
	changeSent(&f.CustomPaymentMethod, c.CustomPaymentMethod)
	change(&f.HideBankAccount, c.HideBankAccount)
	change(&f.Currency, c.Currency)
	change(&f.ExchangeRate, c.ExchangeRate)
	change(&f.Language, c.Language)
	changeSent(&f.BankAccountID, c.BankAccountID)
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
	change(&f.ReverseChargeCode, c.ReverseChargeCode)
	change(&f.ProformaFollowup, c.ProformaFollowup)
	changeSent(&f.CustomID, c.CustomID)
	changeSent(&f.PrivateNote, c.PrivateNote)
	change(&f.TaxDocumentIDs, c.TaxDocumentIDs)
	change(&f.CorrectedInvoiceID, c.CorrectedInvoiceID)
	change(&f.EstimateID, c.EstimateID)
	change(&f.GeneratorID, c.GeneratorID)
	change(&f.AttachmentIDs, c.AttachmentIDs)
	change(&f.Tags, c.Tags)
	lines, err := changedLines(f.Lines, c.Lines, c.LineChanges)
	f.Lines = lines
	return f, err
}

type EstimateChanges struct {
	Client         *ClientAddress                                    `json:"client,omitempty"`
	LineChanges    []LineChange                                      `json:"line_changes"`
	Lines          validation.Sometimes[[]models.DocumentLine]       `json:"lines"`
	IssuedOn       validation.Sometimes[date.Date]                   `json:"issued_on"`
	ExpiresOn      validation.Sometimes[*date.Date]                  `json:"expires_on"`
	ContactID      validation.Sometimes[*int64]                      `json:"contact_id"`
	DocumentType   validation.Sometimes[models.EstimateDocumentType] `json:"document_type"`
	Draft          validation.Sometimes[*bool]                       `json:"draft"`
	Number         validation.Sometimes[*string]                     `json:"number"`
	NumberSeriesID validation.Sometimes[*int64]                      `json:"number_series_id"`
	Currency       validation.Sometimes[string]                      `json:"currency"`
	ExchangeRate   validation.Sometimes[*numeric.Decimal]            `json:"exchange_rate"`
	Language       validation.Sometimes[models.Language]             `json:"language"`
	OrderNumber    validation.Sometimes[*string]                     `json:"order_number"`
	Note           validation.Sometimes[*string]                     `json:"note"`
	FooterNote     validation.Sometimes[*string]                     `json:"footer_note"`
	RoundTotal     validation.Sometimes[*bool]                       `json:"round_total"`
	VatPriceMode   validation.Sometimes[models.VatPriceMode]         `json:"vat_price_mode"`
	CustomID       validation.Sometimes[*string]                     `json:"custom_id"`
	PrivateNote    validation.Sometimes[*string]                     `json:"private_note"`
	DealID         validation.Sometimes[*int64]                      `json:"deal_id"`
	AttachmentIDs  validation.Sometimes[*[]int64]                    `json:"attachment_ids"`
	Tags           validation.Sometimes[*[]string]                   `json:"tags"`
}

func (f *EstimateChanges) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CustomID, rule.Max(255)),
		rule.Field(&f.Lines, rule.Max(500)),
		rule.Field(&f.LineChanges, rule.Max(500)),
		rule.Field(&f.IssuedOn, rule.Required),
		rule.Field(&f.ExpiresOn, rule.Required),
		rule.Field(&f.DocumentType, rule.In(models.EstimateDocumentTypes...)),
		rule.Field(&f.Number, rule.Max(50)),
		rule.Field(&f.Currency, rule.Func(ValidCurrency)),
		rule.Field(&f.Language, rule.In(models.Languages...)),
		rule.Field(&f.VatPriceMode, rule.In(models.VatPriceModes...)),
		rule.Field(&f.OrderNumber, rule.Max(100)),
		rule.Field(&f.AttachmentIDs, rule.Max(MaxAttachments)),
		rule.Field(&f.Tags, rule.Max(MaxDocumentTags), rule.Each(rule.Max(TagNameMaxLength))),
	)
}

func ChangeEstimate(ctx context.Context, accountID, id int64, c EstimateChanges) error {
	return updateEstimate(ctx, accountID, id, c.over)
}

func (c EstimateChanges) over(e models.Estimate) (EstimateForm, error) {
	f := EstimateForm{Client: c.Client, Lines: e.Lines.V, IssuedOn: e.IssuedOn}

	change(&f.IssuedOn, c.IssuedOn)
	changeSent(&f.ExpiresOn, c.ExpiresOn)
	changeSent(&f.ContactID, c.ContactID)
	change(&f.DocumentType, c.DocumentType)
	change(&f.Draft, c.Draft)
	change(&f.Number, c.Number)
	changeSent(&f.NumberSeriesID, c.NumberSeriesID)
	change(&f.Currency, c.Currency)
	change(&f.ExchangeRate, c.ExchangeRate)
	change(&f.Language, c.Language)
	changeSent(&f.OrderNumber, c.OrderNumber)
	changeSent(&f.Note, c.Note)
	changeSent(&f.FooterNote, c.FooterNote)
	change(&f.RoundTotal, c.RoundTotal)
	change(&f.VatPriceMode, c.VatPriceMode)
	changeSent(&f.CustomID, c.CustomID)
	changeSent(&f.PrivateNote, c.PrivateNote)
	changeSent(&f.DealID, c.DealID)
	change(&f.AttachmentIDs, c.AttachmentIDs)
	change(&f.Tags, c.Tags)
	lines, err := changedLines(f.Lines, c.Lines, c.LineChanges)
	f.Lines = lines
	return f, err
}
