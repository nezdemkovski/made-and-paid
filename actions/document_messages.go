package actions

import (
	"context"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/support/tax/country"
)

type MessageForm struct {
	PDFBasis   models.PDFBasis `json:"pdf_basis,omitempty"`
	PDFConsent bool            `json:"pdf_consent,omitempty"`

	AttachmentFormat country.FormatKey `json:"attachment_format,omitempty"`
	Kind             models.EmailKind  `json:"kind,omitempty"`
	To               *string           `json:"to,omitempty"`
	Cc               *string           `json:"cc,omitempty"`
	Subject          *string           `json:"subject,omitempty"`
	Body             *string           `json:"body,omitempty"`
	AttachPdf        *bool             `json:"attach_pdf,omitempty"`
}

func (f *MessageForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.In(models.EmailKinds...)),
		rule.Field(&f.To, rule.Max(1000)),
		rule.Field(&f.Cc, rule.Max(1000)),
		rule.Field(&f.Subject, rule.Filled, rule.Max(255)),
		rule.Field(&f.Body, rule.Filled, rule.Max(20000)),
	)
}

func (f MessageForm) over(d EmailDraft) EmailForm {
	e := EmailForm{PDFConsent: f.PDFConsent, PDFBasis: f.PDFBasis, Kind: d.Kind, To: d.To, Subject: d.Subject, Body: d.Body, AttachPdf: d.AttachPdf}
	if d.Cc != "" {
		e.Cc = &d.Cc
	}
	if f.To != nil {
		e.To = *f.To
	}
	if f.Cc != nil {
		e.Cc = f.Cc
	}
	if f.Subject != nil {
		e.Subject = *f.Subject
	}
	if f.Body != nil {
		e.Body = *f.Body
	}
	e.AttachmentFormat = d.AttachmentFormat
	if f.AttachPdf != nil && !*f.AttachPdf {
		e.AttachmentFormat = ""
	}
	if f.AttachmentFormat != "" {
		e.AttachmentFormat = f.AttachmentFormat
	}
	if f.AttachPdf != nil {
		e.AttachPdf = *f.AttachPdf
	}
	if e.AttachmentFormat == "" && !d.LinksWork && (strings.Contains(e.Subject, "#link#") || strings.Contains(e.Body, "#link#")) {
		e.AttachmentFormat = d.LinkAttachmentFormat
		if e.AttachmentFormat == "" && !ValueOr(f.AttachPdf, true) {
			e.AttachmentFormat = d.AttachmentFormat
		}
	}
	return e
}

func SendInvoiceMessage(ctx context.Context, accountID, id int64, f MessageForm) (models.EmailMessage, error) {
	d, err := InvoiceEmailDraftOf(ctx, accountID, id, f.Kind)
	if err != nil {
		return models.EmailMessage{}, err
	}
	return SendInvoiceEmail(ctx, accountID, id, f.over(d))
}

func SendEstimateMessage(ctx context.Context, accountID, id int64, f MessageForm) (models.EmailMessage, error) {
	d, err := EstimateEmailDraftOf(ctx, accountID, id)
	if err != nil {
		return models.EmailMessage{}, err
	}
	return SendEstimateEmail(ctx, accountID, id, f.over(d))
}
