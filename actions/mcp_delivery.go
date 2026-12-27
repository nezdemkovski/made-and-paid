package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
	"app/support/apierr"
	"app/support/tax/country"
)

type MCPInvoicePayment struct {
	InvoiceID     int64  `json:"invoice_id"`
	BankAccountID int64  `json:"bank_account_id"`
	PaidOn        string `json:"paid_on" jsonschema:"Payment date YYYY-MM-DD."`
	Amount        string `json:"amount,omitempty" jsonschema:"Signed decimal in document currency. Omit only when outstanding is true."`
	Outstanding   bool   `json:"outstanding,omitempty"`
	AccountAmount string `json:"account_amount,omitempty" jsonschema:"Bank currency amount if different."`
	LocalAmount   string `json:"local_amount,omitempty"`
}

type MCPInvoicePaymentEffect struct {
	Number          string                   `json:"number"`
	Currency        string                   `json:"currency"`
	Amount          string                   `json:"amount"`
	RemainingBefore string                   `json:"remaining_before"`
	BankCurrency    string                   `json:"bank_currency"`
	BankAmount      string                   `json:"bank_amount"`
	LocalCurrency   string                   `json:"local_currency"`
	LocalAmount     string                   `json:"local_amount"`
	Followup        *models.ProformaFollowup `json:"proforma_followup,omitempty"`
}

func (in MCPInvoicePayment) form(ctx context.Context) (InvoicePaymentForm, error) {
	if in.Outstanding == (in.Amount != "") || in.BankAccountID <= 0 || mcpTrim(in.PaidOn) == "" {
		return InvoicePaymentForm{}, apierr.BadRequest("INVALID_PAYMENT", "Provide date, account and an explicit amount or outstanding balance")
	}
	invalid := mcpFormErrors{}
	form := InvoicePaymentForm{
		BankAccountID: &in.BankAccountID,
		PaidOn:        sent(ValueOr(invalid.date("/paid_on", &in.PaidOn), date.Date{})),
		Amount:        invalid.decimalValueChange("/amount", mcpOptional(in.Amount)),
		AccountAmount: invalid.decimal("/account_amount", &in.AccountAmount),
		LocalAmount:   invalid.decimal("/local_amount", &in.LocalAmount),
		SendThankYou:  new(false), SendFinalEmail: new(false), SendTaxDocEmail: new(false),
	}
	return form, validateMCPForm(ctx, &form, invalid)
}

func MCPInvoicePaymentPreview(ctx context.Context, accountID int64, in MCPInvoicePayment) (MCPInvoicePaymentEffect, error) {
	var empty MCPInvoicePaymentEffect
	f, err := in.form(ctx)
	if err != nil {
		return empty, err
	}
	i, err := Find[models.Invoice](ctx, accountID, in.InvoiceID)
	if err != nil {
		return empty, err
	}
	if i.Draft || i.DeletedAt != nil {
		return empty, ErrInvoiceNotFound
	}
	if err = assertInvoiceAllows(ctx, i, func(a models.InvoiceActions) bool { return a.RecordPayment }); err != nil {
		return empty, err
	}
	bank, err := Find[models.BankAccount](ctx, accountID, in.BankAccountID)
	if err != nil {
		return empty, err
	}
	value := orStored(f.Amount, i.Remaining)
	if value.Sign() != i.Remaining.Sign() {
		return empty, errNegativePayment
	}
	a, err := paymentAmountsOf(ctx, accountID, paymentInput{Currency: i.Currency, Rate: i.ExchangeRate, PaidOn: f.PaidOn.Value, Amount: value, Own: i.BankAccountID, Bank: f.BankAccountID, AccountAmount: f.AccountAmount, LocalAmount: f.LocalAmount})
	if err != nil {
		return empty, err
	}
	return MCPInvoicePaymentEffect{Number: ValueOr(i.Number, ""), Currency: i.Currency, Amount: a.Document.String(), RemainingBefore: i.Remaining.String(), BankCurrency: bank.Currency, BankAmount: ValueOr(a.Bank, a.Document).String(), LocalCurrency: CountryCurrency(currentCountry(ctx)), LocalAmount: ValueOr(a.Local, a.Document).String(), Followup: i.ProformaFollowup}, nil
}

func MCPRecordInvoicePayment(ctx context.Context, accountID int64, in MCPInvoicePayment) (int64, error) {
	f, err := in.form(ctx)
	if err != nil {
		return 0, err
	}
	if err = RecordInvoicePayment(ctx, accountID, in.InvoiceID, f); err != nil {
		return 0, err
	}
	return db.Table("invoice_payments").WhereEq("invoice_id", in.InvoiceID).OrderByDesc("id").Value[int64](ctx, "id")
}

type MCPTaxPayment struct {
	InvoiceID int64 `json:"invoice_id"`
	PaymentID int64 `json:"payment_id"`
}
type MCPTaxPaymentEffect struct {
	Number   string `json:"proforma_number"`
	PaidOn   string `json:"paid_on"`
	Currency string `json:"currency"`
	Amount   string `json:"paid_amount"`
}

func MCPTaxPaymentPreview(ctx context.Context, accountID int64, in MCPTaxPayment) (MCPTaxPaymentEffect, error) {
	i, p, err := paymentForUpdate(ctx, accountID, in.InvoiceID, in.PaymentID)
	if err != nil {
		return MCPTaxPaymentEffect{}, err
	}
	company, err := CompanyOf(ctx, accountID)
	if err != nil {
		return MCPTaxPaymentEffect{}, err
	}
	if !company.VatPayer() || !taxableProforma(i) || p.UnspecifiedAdvance || p.Amount.Sign() <= 0 || p.TaxDocumentID != nil {
		return MCPTaxPaymentEffect{}, errInvoiceRefused
	}
	if !splitsIntoTaxDocument(i, p.Amount) {
		return MCPTaxPaymentEffect{}, errTaxRatesMixed
	}
	return MCPTaxPaymentEffect{Number: ValueOr(i.Number, ""), PaidOn: p.PaidOn.String(), Currency: i.Currency, Amount: p.Amount.String()}, assertNoFinalInvoice(ctx, i.ID)
}
func MCPIssuePaymentTaxDocument(ctx context.Context, accountID int64, in MCPTaxPayment) (int64, error) {
	return IssuePaymentTaxDocument(ctx, accountID, in.InvoiceID, in.PaymentID)
}

type MCPDeliveryTarget struct {
	InvoiceID  int64 `json:"invoice_id,omitempty"`
	EstimateID int64 `json:"estimate_id,omitempty"`
}

func (in MCPDeliveryTarget) valid() bool {
	return in.InvoiceID > 0 && in.EstimateID == 0 || in.EstimateID > 0 && in.InvoiceID == 0
}

var errMCPDocument = apierr.BadRequest("INVALID_DOCUMENT", "Select exactly one invoice or estimate")

func MCPMarkSent(ctx context.Context, accountID int64, in MCPDeliveryTarget) (int64, error) {
	if !in.valid() {
		return 0, errMCPDocument
	}
	if in.InvoiceID > 0 {
		return in.InvoiceID, MarkInvoiceSent(ctx, accountID, in.InvoiceID)
	}
	return in.EstimateID, MarkEstimateSent(ctx, accountID, in.EstimateID)
}

type MCPEstimateTransition string

const (
	mcpOrder         MCPEstimateTransition = "order"
	mcpReject        MCPEstimateTransition = "reject"
	mcpCancelOrder   MCPEstimateTransition = "cancel_order"
	mcpUndoRejection MCPEstimateTransition = "undo_rejection"
)

type MCPEstimateOutcome struct {
	EstimateID int64                 `json:"estimate_id"`
	Outcome    MCPEstimateTransition `json:"outcome" jsonschema:"order, reject, cancel_order or undo_rejection."`
}

func MCPSetEstimateOutcome(ctx context.Context, accountID int64, in MCPEstimateOutcome) (int64, error) {
	switch in.Outcome {
	case mcpOrder:
		return in.EstimateID, OrderEstimate(ctx, accountID, in.EstimateID)
	case mcpReject:
		return in.EstimateID, RejectEstimate(ctx, accountID, in.EstimateID)
	case mcpCancelOrder:
		return in.EstimateID, CancelEstimateOrder(ctx, accountID, in.EstimateID)
	case mcpUndoRejection:
		return in.EstimateID, UndoEstimateRejection(ctx, accountID, in.EstimateID)
	}
	return 0, apierr.BadRequest("INVALID_ESTIMATE_OUTCOME", "Unknown transition")
}

type MCPDocumentEmail struct {
	PDFBasis   models.PDFBasis `json:"pdf_basis,omitempty"`
	PDFConsent bool            `json:"pdf_consent,omitempty"`

	AttachmentFormat country.FormatKey `json:"attachment_format,omitempty" jsonschema:"Attach the invoice in this exact format: pdf, xrechnung or zugferd. Electronic formats require issuer support."`
	MCPDeliveryTarget
	To        string `json:"to"`
	Cc        string `json:"cc,omitempty"`
	Subject   string `json:"subject"`
	Body      string `json:"body" jsonschema:"Write #link# where the link to the document belongs. Without a public address the customer gets the selected attachment, defaulting to PDF."`
	AttachPDF bool   `json:"attach_pdf" jsonschema:"Attach a PDF unless attachment_format selects a different document format. Document attachments are included."`
}

func (in MCPDocumentEmail) schedule(ctx context.Context, accountID int64) (models.EmailMessage, error) {
	if !in.valid() {
		return models.EmailMessage{}, errMCPDocument
	}
	f := EmailForm{
		To: mcpTrim(in.To), Cc: mcpText(&in.Cc), Subject: mcpTrim(in.Subject),
		Body: mcpTrim(in.Body), AttachPdf: in.AttachPDF,
		PDFBasis: mcpTrim(in.PDFBasis), PDFConsent: in.PDFConsent,
		AttachmentFormat: mcpTrim(in.AttachmentFormat),
		deferDelivery:    true,
	}
	if err := validateMCPForm(ctx, &f, nil); err != nil {
		return models.EmailMessage{}, err
	}
	if in.InvoiceID > 0 {
		return SendInvoiceEmail(ctx, accountID, in.InvoiceID, f)
	}
	return SendEstimateEmail(ctx, accountID, in.EstimateID, f)
}

type MCPMailEffect struct {
	PDFBasis   models.PDFBasis `json:"pdf_basis,omitempty"`
	PDFConsent bool            `json:"pdf_consent,omitempty"`

	contentHash      string
	AttachmentFormat country.FormatKey `json:"attachment_format,omitempty"`
	To               string            `json:"to"`
	Cc               *string           `json:"cc,omitempty"`
	Subject          string            `json:"subject"`
	Body             string            `json:"body"`
	ScheduledFor     *time.Time        `json:"scheduled_for,omitempty"`
	NextDelivery     bool              `json:"next_delivery"`
	AttachPDF        bool              `json:"attach_pdf"`
	Attachments      []models.FileRef  `json:"attachments,omitempty"`
}

func MCPMailPreview(ctx context.Context, accountID int64, in MCPDocumentEmail) (MCPMailEffect, error) {
	return MCPPreview(ctx, func(ctx context.Context) (MCPMailEffect, error) {
		m, err := in.schedule(ctx, accountID)
		if err != nil {
			return MCPMailEffect{}, err
		}
		out := MCPMailEffect{PDFConsent: m.PDFConsent, PDFBasis: m.PDFBasis, AttachmentFormat: m.AttachmentFormat, To: m.To, Cc: m.Cc, Subject: m.Subject, Body: m.Body, AttachPDF: m.AttachPdf, NextDelivery: true}
		if m.ScheduledFor != nil && m.ScheduledFor.After(date.Now(ctx)) {
			out.ScheduledFor = m.ScheduledFor
			out.NextDelivery = false
		}
		settings, err := EmailSettingsOf(ctx, accountID)
		if err != nil {
			return MCPMailEffect{}, err
		}
		doc, due, err := emailDocumentFor(ctx, m, settings)
		if err != nil {
			return MCPMailEffect{}, err
		}
		if !due {
			return MCPMailEffect{}, errMCPUnavailable
		}
		from, err := senderOf(ctx, settings)
		if err != nil {
			return MCPMailEffect{}, err
		}
		out.contentHash, err = doc.prepareApprovedEmail(ctx, m, from)
		for _, file := range doc.files {
			out.Attachments = append(out.Attachments, file.ref)
		}
		return out, err
	})
}
func MCPSendDocumentEmail(ctx context.Context, accountID int64, in MCPDocumentEmail) (int64, error) {
	m, err := in.schedule(ctx, accountID)
	return m.ID, err
}
