package actions

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/languages"
	"app/mails"
	"app/models"
	"app/services"
	"app/support/apierr"
	"app/support/documents"
	"app/support/emails"
	"app/support/smtp"
	"app/support/tax/countries/de/xinvoice"
	"app/support/tax/country"
)

var (
	ErrEmailNotFound       = apierr.NotFound("EMAIL_NOT_FOUND", "Email not found")
	errEmailRequired       = apierr.BadRequest("EMAIL_REQUIRED", "Enter the recipient's email")
	errEmailInvalid        = apierr.BadRequest("EMAIL_INVALID", "Invalid email address")
	errEmailTooMany        = apierr.BadRequest("EMAIL_TOO_MANY", "Too many addresses")
	errDraftNotSent        = apierr.BadRequest("DRAFT_CANNOT_BE_SENT", "A draft cannot be sent")
	errSmtpNotConfigured   = apierr.BadRequest("SMTP_NOT_CONFIGURED", "Set up an SMTP server")
	errEmailFailed         = apierr.BadRequest("EMAIL_FAILED", "The email could not be sent")
	errEmailInProgress     = apierr.Conflict("EMAIL_IN_PROGRESS", "This email is already being sent")
	errAttachmentRefused   = errors.New("automatic invoice attachment refused")
	errEmailCancelled      = apierr.Conflict("EMAIL_CANCELLED", "The email is no longer due")
	errEmailRetryScheduled = apierr.Conflict("EMAIL_RETRY_SCHEDULED", "Delivery failed. We will try again automatically.")
)

type EmailForm struct {
	ozgRe      *OZGReSubmission
	PDFBasis   models.PDFBasis `json:"pdf_basis,omitempty"`
	PDFConsent bool            `json:"pdf_consent,omitempty"`

	deferDelivery    bool
	AttachmentFormat country.FormatKey `json:"attachment_format,omitempty"`
	Kind             models.EmailKind  `json:"kind,omitempty"`
	To               string            `json:"to"`
	Cc               *string           `json:"cc,omitempty"`
	Subject          string            `json:"subject"`
	Body             string            `json:"body"`
	AttachPdf        bool              `json:"attach_pdf"`
}

func (f *EmailForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.In(models.EmailKinds...)),
		rule.Field(&f.To, rule.Max(1000)),
		rule.Field(&f.Cc, rule.Max(1000)),
		rule.Field(&f.Subject, rule.Required, rule.Max(255)),
		rule.Field(&f.Body, rule.Required, rule.Max(20000)),
	)
}

type portalInvoiceSummary struct {
	Number     *string         `json:"number"`
	ClientName string          `json:"client_name"`
	Total      numeric.Decimal `json:"total"`
	Currency   string          `json:"currency"`
	Reference  string          `json:"reference"`
}

type EmailDraft struct {
	OZGRePending         bool                  `json:"ozg_re_pending,omitempty"`
	OZGReEnabled         bool                  `json:"ozg_re_enabled,omitempty"`
	OZGReInvoice         *portalInvoiceSummary `json:"ozg_re_invoice,omitempty"`
	OZGReConfirmation    string                `json:"ozg_re_confirmation,omitempty"`
	OZGReRoute           bool                  `json:"ozg_re_route,omitempty"`
	OZGReConfigured      bool                  `json:"ozg_re_configured,omitempty"`
	FederalRecipient     bool                  `json:"federal_recipient,omitempty"`
	ConsentAddress       string                `json:"consent_address,omitempty"`
	LinkAttachmentFormat country.FormatKey     `json:"link_attachment_format,omitempty"`
	AttachmentFormat     country.FormatKey     `json:"attachment_format,omitempty"`
	Kind                 models.EmailKind      `json:"kind"`
	To                   string                `json:"to"`
	Cc                   string                `json:"cc"`
	Subject              string                `json:"subject"`
	Body                 string                `json:"body"`
	AttachPdf            bool                  `json:"attach_pdf"`
	LinksWork            bool                  `json:"links_work"`
}

type ScheduledEmail struct {
	OZGReUnconfirmed bool `json:"ozg_re_unconfirmed,omitempty"`
	models.EmailMessage
	InvoiceNumber  *string `json:"invoice_number"`
	EstimateNumber *string `json:"estimate_number"`
}

type emailSource struct {
	automatic bool
	id        *int64
}

type emailRefs struct {
	contactID  *int64
	invoiceID  *int64
	estimateID *int64
}

func InvoiceEmailDraftOf(ctx context.Context, accountID, id int64, kind models.EmailKind) (EmailDraft, error) {
	i, err := Find[models.Invoice](ctx, accountID, id)
	if err != nil {
		return EmailDraft{}, err
	}
	if !slices.Contains(models.InvoiceEmailKinds, kind) || i.DocumentType == models.DocumentTypeProforma && kind.DeliversDocument() {
		kind = models.DocumentEmailKind(i.DocumentType)
	}
	draft, err := emailDraft(ctx, accountID, kind, i.Language, i.ContactID, i.Client.V.Email, germanInvoiceDelivery(i))
	if err != nil {
		return EmailDraft{}, err
	}
	draft.OZGRePending, err = pendingOZGRe(ctx, i)
	if err != nil || draft.OZGRePending {
		return draft, err
	}
	draft.OZGReRoute = draft.FederalRecipient && ozgReRoute(i)
	if draft.OZGReRoute && draft.OZGReConfigured && kind == models.EmailInvoice {
		draft.OZGReInvoice = &portalInvoiceSummary{Number: i.Number, ClientName: i.Client.V.Name, Total: i.Total, Currency: i.Currency, Reference: ValueOr(i.OrderNumber, "")}
		settings, err := EmailSettingsOf(ctx, accountID)
		if err != nil {
			return EmailDraft{}, err
		}
		address := ValueOr(settings.OZGReAddress, "")
		file, err := ozgReFile(ctx, i, address)
		if err == nil {
			draft.OZGReConfirmation = ozgReConfirmation(file, address)
		} else if _, ok := errors.AsType[*apierr.Error](err); !ok {
			return EmailDraft{}, err
		}
	}
	return draft, nil
}

func EstimateEmailDraftOf(ctx context.Context, accountID, id int64) (EmailDraft, error) {
	e, err := Find[models.Estimate](ctx, accountID, id)
	if err != nil {
		return EmailDraft{}, err
	}
	return emailDraft(ctx, accountID, models.EmailEstimate, e.Language, e.ContactID, e.Client.V.Email, false)
}

func emailDraft(ctx context.Context, accountID int64, kind models.EmailKind, language models.Language, contactID *int64, snapshotEmail *string, germanInvoice bool) (EmailDraft, error) {
	t, err := EmailTemplateOf(ctx, accountID, kind, language)
	if err != nil {
		return EmailDraft{}, err
	}
	s, err := EmailSettingsOf(ctx, accountID)
	if err != nil {
		return EmailDraft{}, err
	}
	var c models.Contact
	if contactID != nil {
		c, err = Find[models.Contact](ctx, accountID, *contactID)
		if err != nil && !errors.Is(err, ErrContactNotFound) {
			return EmailDraft{}, err
		}
	}
	body := ValueOr(c.EmailBody(kind), t.Body)
	links := LinksWork(ctx)
	var format, linkFormat country.FormatKey
	if kind.DeliversDocument() && kind != models.EmailProforma && c.InvoiceEmailFormat != nil {
		if s.InvoicePdfAttachments != models.PdfAttachmentsDisabled && ValueOr(c.PdfAttachments, true) {
			format = *c.InvoiceEmailFormat
		} else if !links {
			linkFormat = *c.InvoiceEmailFormat
		}
	}
	var consentAddress string
	if c.PDFConsent {
		consentAddress = ValueOr(c.Email, "")
	}
	return EmailDraft{
		OZGReEnabled:     germanInvoice && c.FederalRecipient && ozgDomainConfigured(ctx),
		OZGReConfigured:  germanInvoice && c.FederalRecipient && ValidOZGReAddress(ctx, ValueOr(s.OZGReAddress, "")),
		FederalRecipient: c.FederalRecipient && germanInvoice,
		ConsentAddress:   consentAddress,
		AttachmentFormat: format, LinkAttachmentFormat: linkFormat,
		Kind: kind, To: ValueOr(c.Email, ValueOr(snapshotEmail, "")), Cc: ValueOr(c.EmailCopy, ""),
		Subject: t.Subject, Body: body, AttachPdf: format != "" || s.AttachesPdf(kind, c),
		LinksWork: links,
	}, nil
}

func SendInvoiceEmail(ctx context.Context, accountID, id int64, f EmailForm) (models.EmailMessage, error) {
	i, err := Find[models.Invoice](ctx, accountID, id)
	if err != nil {
		return models.EmailMessage{}, err
	}
	if f.Kind == "" || !slices.Contains(models.InvoiceEmailKinds, f.Kind) {
		f.Kind = models.DocumentEmailKind(i.DocumentType)
	}
	return sendInvoiceEmail(ctx, i, f, emailSource{})
}

func sendInvoiceEmail(ctx context.Context, i models.Invoice, f EmailForm, source emailSource) (models.EmailMessage, error) {
	if i.DeletedAt != nil {
		return models.EmailMessage{}, errInvoiceDeleted
	}
	if i.Draft {
		return models.EmailMessage{}, errDraftNotSent
	}
	if i.Status == models.InvoiceCancelled {
		return models.EmailMessage{}, errInvoiceRefused
	}
	if f.ozgRe != nil {
		return storeEmail(ctx, i.AccountID, emailRefs{invoiceID: &i.ID, contactID: i.ContactID}, nil, f, source)
	}
	if f.AttachmentFormat != "" && f.AttachmentFormat != mailPDF {
		if !emailFormatSupported(CapabilitiesFor(ValueOr(i.Supplier.V.Country, "")), f.AttachmentFormat) || i.DocumentType == models.DocumentTypeProforma {
			return models.EmailMessage{}, ErrCountryUnsupported.On("attachment_format")
		}
		if !source.automatic {
			if _, _, err := invoiceDocument(ctx, i, f.AttachmentFormat); err != nil {
				return models.EmailMessage{}, err
			}
		}
	}
	if !source.automatic {
		if err := checkInvoiceDelivery(ctx, i, f.deliveryMessage(ctx)); err != nil {
			return models.EmailMessage{}, err
		}
	}
	vars, err := invoiceVariables(ctx, i, f.AttachmentFormat)
	if err != nil {
		return models.EmailMessage{}, err
	}
	return storeEmail(ctx, i.AccountID, emailRefs{invoiceID: &i.ID, contactID: i.ContactID}, vars, f, source)
}

func SendEstimateEmail(ctx context.Context, accountID, id int64, f EmailForm) (models.EmailMessage, error) {
	if f.AttachmentFormat != "" && f.AttachmentFormat != mailPDF {
		return models.EmailMessage{}, ErrCountryUnsupported.On("attachment_format")
	}
	e, err := Find[models.Estimate](ctx, accountID, id)
	if err != nil {
		return models.EmailMessage{}, err
	}
	if e.DeletedAt != nil {
		return models.EmailMessage{}, ErrEstimateDeleted
	}
	if !e.Actions().Email {
		return models.EmailMessage{}, errDraftNotSent
	}
	f.Kind = models.EmailEstimate
	vars, err := estimateVariables(ctx, e)
	if err != nil {
		return models.EmailMessage{}, err
	}
	return storeEmail(ctx, accountID, emailRefs{estimateID: &e.ID, contactID: e.ContactID}, vars, f, emailSource{})
}

func ScheduledEmailsOf(ctx context.Context, accountID int64) ([]ScheduledEmail, error) {
	list, err := db.Table("email_messages").
		LeftJoin("invoices", "invoices.id", "=", "email_messages.invoice_id").
		LeftJoin("estimates", "estimates.id", "=", "email_messages.estimate_id").
		Select("email_messages.*").
		SelectRaw(ozgReUnconfirmed+" as ozg_re_unconfirmed").
		SelectRaw("invoices.number as invoice_number, estimates.number as estimate_number").
		WhereEq("email_messages.account_id", accountID).WhereEq("email_messages.status", models.EmailScheduled).
		OrderBy("email_messages.scheduled_for").OrderBy("email_messages.id").
		Get[ScheduledEmail](ctx)
	for n := range list {
		if list[n].OZGRe {
			list[n].To = ozgReChannel
		}
	}
	return list, err
}

func SendScheduledEmailNow(ctx context.Context, accountID, id int64) error {
	return changeScheduledEmail(ctx, accountID, id, deliverEmail)
}

func CancelScheduledEmail(ctx context.Context, accountID, id int64) error {
	return changeScheduledEmail(ctx, accountID, id, func(ctx context.Context, m models.EmailMessage) error {
		pending, err := db.Table("mail_deliveries").WhereEq("email_message_id", id).Exists(ctx)
		if err != nil {
			return err
		}
		if pending {
			return errEmailInProgress
		}
		return model.Update(ctx, &m, db.Values{"status": models.EmailCancelled})
	})
}

func emailLock(id int64) *cache.AtomicLock {
	return cache.Use("database").Lock(fmt.Sprintf("email:%d", id), 5*time.Minute)
}

func changeScheduledEmail(ctx context.Context, accountID, id int64, change func(context.Context, models.EmailMessage) error) error {
	acquired, err := emailLock(id).Run(ctx, func(ctx context.Context) error {
		m, err := model.Query[models.EmailMessage]().WhereEq("account_id", accountID).WhereEq("id", id).
			WhereEq("status", models.EmailScheduled).First(ctx)
		if db.IsNotFound(err) {
			return ErrEmailNotFound
		}
		if err != nil {
			return err
		}
		if m.OZGRe {
			unconfirmed, err := db.Table("mail_deliveries").WhereEq("email_message_id", id).WhereNull("accepted_at").Exists(ctx)
			if err != nil {
				return err
			}
			if unconfirmed {
				return ErrOZGReUnconfirmed
			}
		}
		return change(ctx, m)
	})
	if err == nil && !acquired {
		return errEmailInProgress
	}
	return err
}

func storeEmail(ctx context.Context, accountID int64, refs emailRefs, vars map[string]string, f EmailForm, source emailSource) (models.EmailMessage, error) {
	to, err := parseRecipients(f.To, "to")
	if err != nil {
		return models.EmailMessage{}, err
	}
	if len(to) == 0 {
		return models.EmailMessage{}, errEmailRequired.On("to")
	}
	cc, err := parseRecipients(ValueOr(f.Cc, ""), "cc")
	if err != nil {
		return models.EmailMessage{}, err
	}
	s, err := EmailSettingsOf(ctx, accountID)
	if err != nil {
		return models.EmailMessage{}, err
	}
	if err := assertCanSend(ctx, s); err != nil {
		return models.EmailMessage{}, err
	}
	if f.ozgRe != nil && !ozgReTransport(ctx, s) {
		return models.EmailMessage{}, errSmtpNotConfigured
	}
	if f.ozgRe == nil && ozgReRecipients(ctx, to, cc) {
		return models.EmailMessage{}, errOZGReUnavailable
	}
	delivery := f.deliveryMessage(ctx)
	now := date.Now(ctx)
	window := emails.Window{Enabled: s.ScheduledEmailsEnabled, Since: s.SendEmailsSince, Until: s.SendEmailsUntil}
	sendAt := emails.NextSendTime(window, now, models.AccountLocation(ctx))
	m := models.EmailMessage{
		OZGRe: f.ozgRe != nil, AccountID: accountID, RecipientContactID: refs.contactID, InvoiceID: refs.invoiceID, EstimateID: refs.estimateID, Kind: f.Kind, Status: models.EmailScheduled,
		To: strings.Join(to, ", "), Subject: emails.Fill(f.Subject, vars), Body: emails.Fill(f.Body, vars),
		PDFConsent: delivery.PDFConsent, PDFBasis: delivery.PDFBasis, AttachmentFormat: delivery.AttachmentFormat, AttachPdf: delivery.AttachPdf, Automatic: source.automatic, CreatedAt: now, UpdatedAt: now,
	}
	if member, ok := models.CurrentMembership(ctx); !m.Automatic && ok && member.ID > 0 {
		if member.AccountID != accountID {
			return models.EmailMessage{}, ErrEmailNotFound
		}
		m.SenderMembershipID = &member.ID
	}

	if len(cc) > 0 {
		m.Cc = new(strings.Join(cc, ", "))
	}
	if f.deferDelivery || sendAt.After(now) {
		m.ScheduledFor = &sendAt
	}
	if source.id != nil {
		var created bool
		m, created, err = model.FirstOrCreate[models.EmailMessage](ctx, db.Values{
			"account_id": accountID, "invoice_id": refs.invoiceID, "kind": f.Kind, "source_id": *source.id,
		}, db.Values{
			"automatic": true, "recipient_contact_id": m.RecipientContactID, "status": m.Status, "to": m.To, "cc": m.Cc, "subject": m.Subject, "body": m.Body,
			"attachment_format": m.AttachmentFormat, "attach_pdf": m.AttachPdf, "scheduled_for": m.ScheduledFor,
		})
		if err == nil && !created && (f.Kind == models.EmailReminder || f.Kind == models.EmailDueDateReminder) {
			return models.EmailMessage{}, nil
		}
	} else {
		err = db.Transaction(ctx, func(ctx context.Context) error {
			if err := model.Create(ctx, &m); err != nil {
				if m.OZGRe && db.IsUniqueViolation(err) {
					return errOZGReDuplicate
				}
				return err
			}
			if m.OZGRe {
				i, err := findForUpdate[models.Invoice](ctx, accountID, *m.InvoiceID)
				if err != nil {
					return err
				}
				if m.SenderMembershipID == nil || i.Draft || i.DeletedAt != nil || i.Status == models.InvoiceCancelled || m.To != ValueOr(s.OZGReAddress, "") {
					return errOZGReUnavailable
				}
				file, err := ozgReFile(ctx, i, m.To)
				if err != nil {
					return err
				}
				if ozgReConfirmation(file, m.To) != f.ozgRe.Confirmation {
					return errOZGReStale
				}
				return archiveInvoiceEmail(ctx, m, i, file, documentSource{name: file.Name, contentType: file.ContentType, data: file.Data})
			}
			return nil
		})
	}
	if err != nil {
		return models.EmailMessage{}, err
	}
	if m.Status != models.EmailScheduled || m.ScheduledFor != nil {
		return m, nil
	}
	if err := DeliverEmail(ctx, m.AccountID, m.ID); err != nil {
		accepted, lookupErr := db.Table("mail_deliveries").WhereEq("email_message_id", m.ID).Value[*time.Time](ctx, "accepted_at")
		if lookupErr != nil || accepted == nil {
			return models.EmailMessage{}, err
		}
		laravel.Report(ctx, fmt.Errorf("record accepted email %d: %w", m.ID, err))
		m.Status, m.SentAt = models.EmailSent, accepted
		return m, nil
	}
	return model.Find[models.EmailMessage](ctx, m.ID)
}

func parseRecipients(value, field string) ([]string, error) {
	list, err := emails.ParseAddresses(value, emails.MaxCopies)
	if invalid, ok := errors.AsType[*emails.InvalidAddressError](err); ok {
		return nil, errEmailInvalid.On(field).With("address", invalid.Address)
	}
	if err != nil {
		return nil, errEmailTooMany.On(field)
	}
	return list, nil
}

func assertCanSend(ctx context.Context, s models.EmailSettings) error {
	if !s.OwnSmtp() && !services.HasSystemMail(ctx) {
		return errSmtpNotConfigured
	}
	return nil
}

func DeliverEmail(ctx context.Context, accountID, id int64) error {
	_, err := emailLock(id).Run(ctx, func(ctx context.Context) error {
		m, err := model.Query[models.EmailMessage]().WhereEq("account_id", accountID).WhereEq("id", id).First(ctx)
		if db.IsNotFound(err) {
			return nil
		}
		if err != nil || m.Status != models.EmailScheduled || m.ScheduledFor != nil && m.ScheduledFor.After(date.Now(ctx)) {
			return err
		}
		err = deliverEmail(ctx, m)
		if errors.Is(err, errEmailRetryScheduled) || errors.Is(err, errEmailCancelled) || errors.Is(err, errAttachmentRefused) {
			return nil
		}
		return err
	})
	return err
}

func deliverEmail(ctx context.Context, m models.EmailMessage) error {
	return deliverOnce(ctx, db.Values{"email_message_id": m.ID}, func() error {
		s, err := EmailSettingsOf(ctx, m.AccountID)
		if err != nil {
			return err
		}
		doc, due, err := emailDocumentFor(ctx, m, s)
		if err != nil {
			return err
		}
		var from sender
		if due {
			from, err = senderOf(ctx, s)
			if err != nil {
				return err
			}
		}
		if due && m.ApprovedContentHash != "" {
			digest, err := doc.prepareApprovedEmail(ctx, m, from)
			if refusal, ok := errors.AsType[*apierr.Error](err); ok && refusal.Code == documents.ErrDocumentInvalid.Code {
				due = false
			} else if err != nil {
				return err
			} else {
				due = digest == m.ApprovedContentHash
			}
		}
		var retry *models.RetryAttachments
		var preparationErr error
		if due && m.Automatic && m.AttachPdf {
			retry, preparationErr = doc.prepareRetryAttachments(ctx, m)
			if retry == nil && preparationErr != nil {
				return preparationErr
			}
			due = retry != nil
		}
		if !due {
			if err := model.Update(ctx, &m, db.Values{"status": models.EmailCancelled}); err != nil {
				return err
			}
			if err := announceChange(ctx, m.AccountID); err != nil {
				return err
			}
			return errEmailCancelled
		}
		if err := recordEmailAttempt(ctx, &m, retry); err != nil {
			return err
		}
		err = preparationErr
		if err == nil {
			err = sendEmail(ctx, m, s, doc, from)
		}
		if err != nil {
			if errors.Is(err, smtp.ErrDeliveryUnknown) {
				if m.OZGRe {
					if failure := announceChange(ctx, m.AccountID); failure != nil {
						laravel.Report(ctx, failure)
					}
					return errors.Join(ErrOZGReUnconfirmed, smtp.ErrDeliveryUnknown)
				}
				return errors.Join(errEmailInProgress, err)
			}
			if refusal, ok := errors.AsType[*apierr.Error](err); m.Automatic && ok && refusal.Code == documents.ErrDocumentInvalid.Code {
				if failure := failEmail(ctx, m, s, err); failure != nil {
					return failure
				}
				return errors.Join(errEmailFailed.With("reason", err.Error()), errAttachmentRefused)
			}
			if _, again := emails.Retries(m.Attempts); m.Automatic && again {
				return retryEmail(ctx, m, s, err)
			}
			if failure := failEmail(ctx, m, s, err); failure != nil {
				return errors.Join(err, failure)
			}
			if m.OZGRe {
				return errEmailFailed
			}
			return errEmailFailed.With("reason", err.Error())
		}
		return nil
	}, func(ctx context.Context, now time.Time) error {
		if err := model.Update(ctx, &m, db.Values{"status": models.EmailSent, "sent_at": now, "error": nil}); err != nil {
			return err
		}
		if err := announceChange(ctx, m.AccountID); err != nil {
			return err
		}
		if m.EstimateID != nil {
			return markEstimateEmailed(ctx, m.AccountID, *m.EstimateID, now)
		}
		if m.InvoiceID == nil {
			return nil
		}
		i, err := findForUpdate[models.Invoice](ctx, m.AccountID, *m.InvoiceID)
		if err != nil {
			return err
		}
		if m.AttachPdf {
			if err := markInvoiceEmailSent(ctx, m, now); err != nil {
				return err
			}
			current, err := preparedVersionMatches(ctx, m, i)
			if err != nil || !current {
				return err
			}
		}
		if m.Kind.DeliversDocument() {
			values := db.Values{"sent_at": now}
			if i.Status == models.InvoiceOpen {
				values["status"] = models.InvoiceSent
			}
			if err := model.Update(ctx, &i, values); err != nil {
				return err
			}
		}
		return invoiceEvent(ctx, i, m.Kind.Event(), deliveryDetail(m))
	})
}

func sendEmail(ctx context.Context, m models.EmailMessage, s models.EmailSettings, doc emailDocument, from sender) error {
	mailer, sender := accountMail(s, from)
	if m.OZGRe {
		file, err := ozgReAttachment(ctx, m, s, doc)
		if err != nil {
			return err
		}
		return mailer.To(mail.Addr(m.To)).Send(ctx, mails.Document{Sender: sender, Kind: m.Kind, Subject: ozgReChannel, Text: ozgReChannel, Files: []mail.Attachment{file}})
	}
	to, err := emails.ParseAddresses(m.To, emails.MaxCopies)
	if err != nil {
		return err
	}
	cc, err := emails.ParseAddresses(ValueOr(m.Cc, ""), emails.MaxCopies)
	if err != nil {
		return err
	}
	if ozgReRecipients(ctx, to, cc) {
		return errOZGReUnavailable
	}
	if doc.invoice != nil {
		if err := checkInvoiceDelivery(ctx, *doc.invoice, m); err != nil {
			return err
		}
	}
	document := mails.Document{Sender: sender, Kind: m.Kind, Subject: m.Subject, Text: m.Body}
	if m.AttachPdf {
		if document.Files, err = emailAttachments(ctx, m, doc); err != nil {
			return err
		}
	}
	for _, a := range to {
		mailer = mailer.To(mail.Addr(a))
	}
	for _, a := range cc {
		mailer = mailer.CC(mail.Addr(a))
	}
	return mailer.Send(ctx, document)
}

func ownSmtpServer(s models.EmailSettings) *smtp.Server {
	if !s.OwnSmtp() {
		return nil
	}
	server := &smtp.Server{
		Host: *s.SmtpHost, Port: smtpPort(s), Secure: s.SmtpSecure, User: ValueOr(s.SmtpUser, ""), Domain: ValueOr(s.SmtpDomain, ""),
	}
	if s.SmtpPassword != nil {
		server.Password = s.SmtpPassword.Value
	}
	return server
}

func accountMail(s models.EmailSettings, from sender) (*mail.Mailer, mails.Sender) {
	sender := mails.Sender{From: mail.Addr(from.address, from.name), Smtp: ownSmtpServer(s)}
	if from.replyTo != nil {
		sender.ReplyTo = new(mail.Addr(*from.replyTo))
	}
	if s.OwnSmtp() {
		return mail.Use("smtp"), sender
	}
	return mail.To(), sender
}

func smtpPort(s models.EmailSettings) int {
	return ValueOr(s.SmtpPort, smtp.DefaultPort(s.SmtpSecure))
}

type emailDocument struct {
	invoice  *models.Invoice
	estimate *models.Estimate
	primary  *documentSource
	files    []emailFile
}

func emailDocumentFor(ctx context.Context, m models.EmailMessage, s models.EmailSettings) (emailDocument, bool, error) {
	if (!m.Automatic || m.ApprovedContentHash != "") && m.SenderMembershipID == nil {
		return emailDocument{}, false, nil
	}
	if m.SenderMembershipID != nil {
		sender, err := model.Query[models.Membership]().WhereEq("account_id", m.AccountID).WhereEq("id", *m.SenderMembershipID).WhereNotNull("accepted_at").WhereNotNull("user_id").First(ctx)
		if db.IsNotFound(err) {
			return emailDocument{}, false, nil
		}
		if err != nil {
			return emailDocument{}, false, err
		}
		if m.ApprovedContentHash != "" {
			allowed, err := approvedMailAllowed(ctx, m, sender)
			if err != nil || !allowed {
				return emailDocument{}, false, err
			}
		}
		if models.ChangeSection(models.SectionInvoices)(models.WithMembership(ctx, sender), &models.User{ID: *sender.UserID}) != nil {
			return emailDocument{}, false, nil
		}
	}
	if m.InvoiceID != nil {
		i, err := Find[models.Invoice](ctx, m.AccountID, *m.InvoiceID)
		if err != nil || i.DeletedAt != nil || i.Draft || i.Status == models.InvoiceCancelled || ValueOr(i.ContactID, 0) != ValueOr(m.RecipientContactID, 0) {
			return emailDocument{}, false, err
		}
		if !m.Automatic && m.ScheduledFor != nil {
			switch m.Kind {
			case models.EmailDueDateReminder, models.EmailReminder:
				if !i.Unpaid() {
					return emailDocument{}, false, nil
				}
			case models.EmailThankYou:
				if i.Status != models.InvoicePaid {
					return emailDocument{}, false, nil
				}
			}
		}
		if !m.Automatic && m.Attempts > 0 {
			current, err := preparedVersionMatches(ctx, m, i)
			if err != nil || !current {
				return emailDocument{}, false, err
			}
		}
		due, err := automaticEmailDue(ctx, m, s)
		return emailDocument{invoice: &i}, due, err
	}
	if m.EstimateID != nil {
		e, err := Find[models.Estimate](ctx, m.AccountID, *m.EstimateID)
		if err != nil || !e.Actions().Email || ValueOr(e.ContactID, 0) != ValueOr(m.RecipientContactID, 0) {
			return emailDocument{}, false, err
		}
		return emailDocument{estimate: &e}, true, nil
	}
	return emailDocument{}, false, nil
}

type emailFile struct {
	ref  models.FileRef
	data []byte
}

func (doc emailDocument) loadFiles(ctx context.Context) ([]emailFile, error) {
	var owner FileOwner
	if doc.invoice != nil {
		owner = InvoiceFiles(doc.invoice.ID)
	} else {
		owner = EstimateFiles(doc.estimate.ID)
	}
	files, err := model.Query[models.File]().WhereEq(owner.column(), owner.id).Oldest().OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]emailFile, len(files))
	var readErr error
	for i, f := range files {
		out[i].ref = f.Ref()
		raw, err := storage.GetWithLimit(ctx, f.Path, attachmentsMaxBytes)
		if err != nil {
			readErr = errors.Join(readErr, fmt.Errorf("read attachment %d: %w", f.ID, err))
			continue
		}
		out[i].data = raw
	}
	return out, readErr
}

func (doc *emailDocument) approvalDocument() any {
	if doc.invoice != nil {
		i := *doc.invoice
		i.ViewedAt = nil
		return i
	}
	e := *doc.estimate
	e.ViewedAt = nil
	return e
}

func (doc *emailDocument) prepareApprovedEmail(ctx context.Context, m models.EmailMessage, from sender) (string, error) {
	hash := sha256.New()
	encoder := json.NewEncoder(hash)
	if err := encoder.Encode([]any{from.name, from.address, from.replyTo, m.Kind, m.To, m.Cc, m.Subject, m.Body, m.AttachPdf, m.AttachmentFormat, m.InvoiceID, m.EstimateID, doc.approvalDocument()}); err != nil {
		return "", err
	}
	if m.AttachPdf {
		var source documentSource
		var err error
		if doc.invoice != nil {
			source, err = invoiceEmailSource(ctx, m, *doc.invoice)
		} else {
			source, err = estimatePDFSource(ctx, *doc.estimate)
		}
		if err != nil {
			return "", err
		}
		doc.primary = &source
		if err := encoder.Encode([]any{source.name, source.contentType, sha256.Sum256(source.data), sha256.Sum256(source.html)}); err != nil {
			return "", err
		}
		doc.files, err = doc.loadFiles(ctx)
		if err != nil {
			return "", err
		}
		for _, f := range doc.files {
			if err := encoder.Encode(f.ref); err != nil {
				return "", err
			}
			sum := sha256.Sum256(f.data)
			hash.Write(sum[:])
		}
	}
	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

func (doc *emailDocument) prepareRetryAttachments(ctx context.Context, m models.EmailMessage) (*models.RetryAttachments, error) {
	var previous *models.RetryAttachments
	if m.Attempts > 0 {
		if m.RetryAttachments == nil {
			return nil, nil
		}
		previous = &m.RetryAttachments.V
	}
	next := &models.RetryAttachments{}
	var sourceErr error
	if doc.invoice != nil {
		source, err := invoiceEmailSource(ctx, m, *doc.invoice)
		next.Inputs = source.inputs
		if err == nil && previous != nil && previous.Source == "" && (previous.Inputs == "" || previous.Inputs != next.Inputs) {
			return nil, nil
		}
		if err == nil {
			doc.primary = &source
			next.Source = source.fingerprint()
			if previous != nil && previous.Source != "" && previous.Source != next.Source {
				return nil, nil
			}
		} else {
			if previous != nil {
				next.Inputs, next.Source = previous.Inputs, previous.Source
			}
			sourceErr = err
		}
	}
	files, err := doc.loadFiles(ctx)
	if files == nil {
		return nil, err
	}
	if previous != nil && len(previous.Files) != len(files) {
		return nil, nil
	}
	next.Files = make([]models.RetryFile, len(files))
	for i, file := range files {
		saved := models.RetryFile{FileRef: file.ref}
		if previous != nil {
			saved = previous.Files[i]
			if file.ref != saved.FileRef {
				return nil, nil
			}
		}
		if file.data != nil {
			digest := fmt.Sprintf("%x", sha256.Sum256(file.data))
			if saved.Digest != "" && saved.Digest != digest {
				return nil, nil
			}
			saved.Digest = digest
		}
		next.Files[i] = saved
	}
	doc.files = files
	return next, errors.Join(sourceErr, err)
}

func emailAttachments(ctx context.Context, m models.EmailMessage, doc emailDocument) ([]mail.Attachment, error) {
	var file ExportedDocument
	var err error
	switch {
	case doc.invoice != nil:
		file, err = invoiceEmailAttachment(ctx, m, *doc.invoice, doc.primary)
	case doc.primary != nil:
		file, err = doc.primary.render(ctx, nil)
	case doc.estimate != nil:
		file.Data, file.Name, err = EstimatePDF(ctx, *doc.estimate)
		file.ContentType = "application/pdf"
	default:
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if doc.files == nil {
		doc.files, err = doc.loadFiles(ctx)
		if err != nil {
			return nil, err
		}
	}
	out := []mail.Attachment{mail.AttachData(file.Data, file.Name).WithMime(file.ContentType)}
	for _, f := range doc.files {
		out = append(out, mail.AttachData(f.data, f.ref.Name).WithMime(f.ref.MimeType))
	}
	return out, nil
}

func recordEmailAttempt(ctx context.Context, m *models.EmailMessage, retry *models.RetryAttachments) error {
	attempts := m.Attempts + 1
	values := db.Values{"attempts": attempts}
	if retry != nil {
		values["retry_attachments"] = new(db.NewJSON(*retry))
	}
	if pause, again := emails.Retries(attempts); m.Automatic && again {
		values["scheduled_for"] = date.Now(ctx).Add(pause)
	}
	return model.Update(ctx, m, values)
}

func retryEmail(ctx context.Context, m models.EmailMessage, s models.EmailSettings, cause error) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := disableRejectedSmtp(ctx, s, cause); err != nil {
			return err
		}
		_, err := model.Query[models.EmailMessage]().WhereEq("id", m.ID).Update(ctx, db.Values{"error": cause.Error()})
		return err
	})
	if err != nil {
		return err
	}
	laravel.Report(ctx, fmt.Errorf("email %d, attempt %d, is retried: %w", m.ID, m.Attempts, cause))
	return errEmailRetryScheduled
}

func failEmail(ctx context.Context, m models.EmailMessage, s models.EmailSettings, cause error) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := disableRejectedSmtp(ctx, s, cause); err != nil {
			return err
		}
		if err := model.Update(ctx, &m, db.Values{"status": models.EmailFailed, "error": cause.Error()}); err != nil {
			return err
		}
		if err := announceChange(ctx, m.AccountID); err != nil {
			return err
		}
		if m.InvoiceID == nil {
			return nil
		}
		i, err := Find[models.Invoice](ctx, m.AccountID, *m.InvoiceID)
		if err != nil {
			return err
		}
		return invoiceEvent(ctx, i, models.EventInvoiceEmailFailed, deliveryDetail(m))
	})
}

func disableRejectedSmtp(ctx context.Context, s models.EmailSettings, cause error) error {
	if !s.OwnSmtp() || !smtp.IsAuthFailure(cause) {
		return nil
	}
	if err := model.Update(ctx, &s, db.Values{"smtp_enabled": false}); err != nil {
		return err
	}
	return LogEvent(ctx, s.AccountID, models.EventSmtpDisabled, EventRefs{Detail: s.SmtpHost})
}

func markEstimateEmailed(ctx context.Context, accountID, id int64, now time.Time) error {
	e, err := Find[models.Estimate](ctx, accountID, id)
	if err != nil {
		return err
	}
	if e.SentAt == nil {
		if _, err := model.Query[models.Estimate]().WhereEq("id", id).Update(ctx, db.Values{"sent_at": now}); err != nil {
			return err
		}
	}
	return estimateEvent(ctx, e, models.EventEstimateEmailed)
}

func invoiceVariables(ctx context.Context, i models.Invoice, format country.FormatKey) (map[string]string, error) {
	link, err := emailedLink(ctx, i.Language, "public-invoices.show", i.Token)
	if err != nil {
		return nil, err
	}
	if format == xinvoice.FormatXRechnung && !LinksWork(ctx) {
		link = lang.Get(languages.In(ctx, i.Language.Tag()), "emails.attached_xrechnung")
	}
	bank := ValueOr(i.BankAccountNumber, "")
	if bank == "" {
		bank = ValueOr(i.IBAN, "")
	}
	return map[string]string{
		"no": ValueOr(i.Number, ""), "link": link, "payment_reference": ValueOr(i.PaymentReference, ""),
		"price": documents.FormatMoney(i.Total, i.Currency, i.Language), "due": documents.FormatDate(i.DueOn, i.Language),
		"overdue": strconv.Itoa(i.OverdueDays(models.Today(ctx))), "bank": bank, "note": ValueOr(i.Note, ""),
	}, nil
}

func estimateVariables(ctx context.Context, e models.Estimate) (map[string]string, error) {
	link, err := emailedLink(ctx, e.Language, "public-estimates.show", e.Token)
	if err != nil {
		return nil, err
	}
	return map[string]string{
		"no": ValueOr(e.Number, ""), "link": link, "expiration": documents.FormatDate(e.ExpiresOn, e.Language),
		"price": documents.FormatMoney(e.Total, e.Currency, e.Language), "note": ValueOr(e.Note, ""),
	}, nil
}
