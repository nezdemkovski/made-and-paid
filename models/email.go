package models

import (
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/support/tax/country"
)

type PDFBasis string

const (
	PDFStandard     PDFBasis = ""
	PDFTurnover2026 PDFBasis = "turnover_2026"
	PDFExempt       PDFBasis = "exception"
	PDFOutside      PDFBasis = "outside_mandate"
)

type EmailKind string

const (
	EmailInvoice             EmailKind = "invoice"
	EmailProforma            EmailKind = "proforma"
	EmailDueDateReminder     EmailKind = "due_date_reminder"
	EmailReminder            EmailKind = "reminder"
	EmailInvoiceFromProforma EmailKind = "invoice_from_proforma"
	EmailThankYou            EmailKind = "thank_you"
	EmailTaxDocument         EmailKind = "tax_document"
	EmailEstimate            EmailKind = "estimate"
)

var EmailKinds = []EmailKind{
	EmailInvoice, EmailProforma, EmailDueDateReminder, EmailReminder, EmailInvoiceFromProforma, EmailThankYou,
	EmailTaxDocument, EmailEstimate,
}

var InvoiceEmailKinds = EmailKinds[:len(EmailKinds)-1]

func (k EmailKind) DeliversDocument() bool {
	switch k {
	case EmailInvoice, EmailProforma, EmailTaxDocument, EmailInvoiceFromProforma:
		return true
	}
	return false
}

func (k EmailKind) Event() EventName {
	switch k {
	case EmailDueDateReminder:
		return EventInvoiceDueReminderSent
	case EmailReminder:
		return EventInvoiceReminderSent
	case EmailThankYou:
		return EventInvoiceThankYouSent
	case EmailEstimate:
		return EventEstimateEmailed
	}
	return EventInvoiceEmailed
}

func DocumentEmailKind(t DocumentType) EmailKind {
	switch t {
	case DocumentTypeProforma:
		return EmailProforma
	case DocumentTypeTaxDocument:
		return EmailTaxDocument
	}
	return EmailInvoice
}

type EmailStatus string

const (
	EmailScheduled EmailStatus = "scheduled"
	EmailSent      EmailStatus = "sent"
	EmailFailed    EmailStatus = "failed"
	EmailCancelled EmailStatus = "cancelled"
)

var LiveEmailStatuses = []EmailStatus{EmailSent, EmailScheduled}

type PdfAttachmentMode string

const (
	PdfAttachmentsDisabled   PdfAttachmentMode = "disabled"
	PdfAttachmentsAttach     PdfAttachmentMode = "attach"
	PdfAttachmentsDontAttach PdfAttachmentMode = "dont_attach"
)

var PdfAttachmentModes = []PdfAttachmentMode{PdfAttachmentsDisabled, PdfAttachmentsAttach, PdfAttachmentsDontAttach}

type AutomationMode string

const (
	AutomationDisabled AutomationMode = "disabled"
	AutomationSend     AutomationMode = "send"
	AutomationDontSend AutomationMode = "dont_send"
)

var AutomationModes = []AutomationMode{AutomationDisabled, AutomationSend, AutomationDontSend}

type EmailTrigger string

const (
	EmailAutomatic EmailTrigger = "automatic"
	EmailManual    EmailTrigger = "manual"
)

var EmailTriggers = []EmailTrigger{EmailAutomatic, EmailManual}

type EmailSettings struct {
	model.Model

	OZGReAddress *string `db:"ozg_re_address" json:"ozg_re_address,omitempty"`

	ID                       int64                    `json:"-"`
	AccountID                int64                    `json:"-"`
	SenderName               *string                  `json:"sender_name"`
	ReplyTo                  *string                  `json:"reply_to"`
	SmtpHost                 *string                  `json:"smtp_host"`
	SmtpPort                 *int                     `json:"-"`
	SmtpSecure               bool                     `json:"-"`
	SmtpUser                 *string                  `json:"-"`
	SmtpPassword             *crypt.Encrypted[string] `json:"-"`
	SmtpFrom                 *string                  `json:"-"`
	SmtpDomain               *string                  `json:"-"`
	SmtpEnabled              bool                     `json:"-"`
	InvoicePdfAttachments    PdfAttachmentMode        `json:"invoice_pdf_attachments"`
	EstimatePdfAttachments   PdfAttachmentMode        `json:"estimate_pdf_attachments"`
	ScheduledEmailsEnabled   bool                     `json:"scheduled_emails_enabled"`
	SendEmailsSince          string                   `json:"send_emails_since"`
	SendEmailsUntil          string                   `json:"send_emails_until"`
	DueDateReminders         AutomationMode           `json:"due_date_reminders"`
	DueDateReminderDays      int                      `json:"due_date_reminder_days"`
	OverdueReminders         AutomationMode           `json:"overdue_reminders"`
	OverdueReminderDays      int                      `json:"overdue_reminder_days"`
	RepeatedReminders        bool                     `json:"repeated_reminders"`
	InvoiceFromProformaEmail EmailTrigger             `json:"invoice_from_proforma_email"`
	ThankYouEmail            EmailTrigger             `json:"thank_you_email"`
	CreatedAt                time.Time                `json:"-"`
	UpdatedAt                time.Time                `json:"-"`
}

func (EmailSettings) TableName() string { return "email_settings" }

func (s EmailSettings) OwnSmtp() bool {
	return s.SmtpEnabled && s.SmtpHost != nil && *s.SmtpHost != ""
}

func (s EmailSettings) ManualKinds() []EmailKind {
	kinds := []EmailKind{}
	if s.DueDateReminders == AutomationDisabled {
		kinds = append(kinds, EmailDueDateReminder)
	}
	if s.OverdueReminders == AutomationDisabled {
		kinds = append(kinds, EmailReminder)
	}
	if s.InvoiceFromProformaEmail == EmailManual {
		kinds = append(kinds, EmailInvoiceFromProforma)
	}
	if s.ThankYouEmail == EmailManual {
		kinds = append(kinds, EmailThankYou)
	}
	return kinds
}

func (s EmailSettings) AttachesPdf(kind EmailKind, c Contact) bool {
	mode, preference := s.InvoicePdfAttachments, c.PdfAttachments
	if kind == EmailEstimate {
		mode, preference = s.EstimatePdfAttachments, c.EstimatePdfAttachments
	}
	if mode == PdfAttachmentsDisabled {
		return false
	}
	if preference != nil {
		return *preference
	}
	return mode == PdfAttachmentsAttach
}

func (c Contact) EmailBody(kind EmailKind) *string {
	switch kind {
	case EmailInvoice:
		return c.CustomEmailText
	case EmailProforma:
		return c.ProformaEmailText
	case EmailDueDateReminder:
		return c.DueDateReminderEmailText
	case EmailReminder:
		return c.OverdueEmailText
	case EmailInvoiceFromProforma:
		return c.InvoiceFromProformaEmailText
	case EmailThankYou:
		return c.ThankYouEmailText
	case EmailEstimate:
		return c.CustomEstimateEmailText
	}
	return nil
}

type EmailTemplate struct {
	model.Model

	ID        int64     `json:"-"`
	AccountID int64     `json:"-"`
	Kind      EmailKind `json:"kind"`
	Language  Language  `json:"language"`
	Subject   string    `json:"subject"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
}

type RetryAttachments struct {
	Inputs string      `json:"inputs"`
	Source string      `json:"source"`
	Files  []RetryFile `json:"files"`
}

type RetryFile struct {
	FileRef
	Digest string `json:"digest"`
}

type EmailMessage struct {
	OZGRe      bool     `db:"ozg_re" json:"ozg_re,omitempty"`
	PDFBasis   PDFBasis `json:"pdf_basis,omitempty"`
	PDFConsent bool     `json:"pdf_consent,omitempty"`

	model.Model

	ApprovedContentHash string                     `json:"-"`
	RetryAttachments    *db.JSON[RetryAttachments] `json:"-"`

	SenderMembershipID *int64            `json:"-"`
	RecipientContactID *int64            `json:"-"`
	SourceID           *int64            `json:"-"`
	ID                 int64             `json:"id"`
	AccountID          int64             `json:"-"`
	InvoiceID          *int64            `json:"invoice_id"`
	EstimateID         *int64            `json:"estimate_id"`
	Kind               EmailKind         `json:"kind"`
	Status             EmailStatus       `json:"status"`
	To                 string            `json:"to"`
	Cc                 *string           `json:"cc"`
	Subject            string            `json:"subject"`
	Body               string            `json:"body"`
	AttachmentFormat   country.FormatKey `json:"attachment_format,omitempty"`
	AttachPdf          bool              `json:"attach_pdf"`
	Automatic          bool              `json:"automatic"`
	ScheduledFor       *time.Time        `json:"scheduled_for"`
	SentAt             *time.Time        `json:"sent_at"`
	Error              *string           `json:"error"`
	Attempts           int               `json:"attempts"`
	CreatedAt          time.Time         `json:"created_at"`
	UpdatedAt          time.Time         `json:"-"`
}

func (m EmailMessage) SentToast() (string, map[string]any) {
	if m.Status == EmailScheduled {
		return "EMAIL_SCHEDULED", map[string]any{"kind": m.Kind, "to": m.To, "scheduled_for": m.ScheduledFor}
	}
	return "EMAIL_SENT", map[string]any{"kind": m.Kind, "to": m.To}
}
