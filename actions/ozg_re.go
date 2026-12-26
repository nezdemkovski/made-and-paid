package actions

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"github.com/invopop/gobl/l10n"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/mail"

	"app/models"
	"app/services"
	"app/support/apierr"
	"app/support/smtp"
	"app/support/tax/countries/de/xinvoice"
)

var (
	ErrOZGReUnconfirmed = apierr.Conflict("OZG_RE_UNCONFIRMED", "The mail server has not confirmed this submission. Check OZG-RE before taking further action.")
	errOZGRePending     = apierr.Conflict("OZG_RE_PENDING", "An OZG-RE submission is pending. Check scheduled emails before continuing.")
	errOZGReStale       = apierr.Conflict("OZG_RE_STALE", "Reopen the invoice to review the current submission")
	errOZGReMarked      = apierr.Conflict("OZG_RE_MARKED_SENT", "This invoice is marked as sent")
	errOZGReUnavailable = apierr.BadRequest("OZG_RE_UNAVAILABLE", "Check the OZG-RE address, federal recipient and invoice before submitting")
	errOZGReDuplicate   = apierr.Conflict("OZG_RE_DUPLICATE", "This invoice is already scheduled or sent")
)

const ozgReChannel = "OZG-RE"

const ozgReUnconfirmed = `email_messages.ozg_re and exists
	(select 1 from mail_deliveries where email_message_id = email_messages.id and accepted_at is null)`

const scheduledOZGRe = "email_messages.ozg_re and email_messages.status = ?"

func requireNoPendingOZGRe(ctx context.Context, i models.Invoice) error {
	pending, err := pendingOZGRe(ctx, i)
	if err != nil {
		return err
	}
	if pending {
		return errOZGRePending
	}
	return nil
}

func pendingOZGRe(ctx context.Context, i models.Invoice) (bool, error) {
	return db.Table("email_messages").WhereEq("account_id", i.AccountID).WhereEq("invoice_id", i.ID).
		WhereRaw(scheduledOZGRe, models.EmailScheduled).Exists(ctx)
}

type OZGReSubmission struct {
	Confirmation string `json:"ozg_re_confirmation"`
}

func ozgReConfirmation(file ExportedDocument, address string) string {
	h := sha256.New()
	h.Write([]byte(address + "\x00" + file.Name + "\x00"))
	h.Write(file.Data)
	return hex.EncodeToString(h.Sum(nil))
}

func SendOZGRe(ctx context.Context, accountID, id int64, submission OZGReSubmission) (models.EmailMessage, error) {
	i, err := Find[models.Invoice](ctx, accountID, id)
	if err != nil {
		return models.EmailMessage{}, err
	}
	s, err := EmailSettingsOf(ctx, accountID)
	if err != nil {
		return models.EmailMessage{}, err
	}
	if !ValidOZGReAddress(ctx, ValueOr(s.OZGReAddress, "")) {
		return models.EmailMessage{}, errOZGReUnavailable
	}
	f := EmailForm{Kind: models.EmailInvoice, AttachmentFormat: xinvoice.FormatXRechnung, To: ValueOr(s.OZGReAddress, ""), Subject: ozgReChannel, Body: ozgReChannel, ozgRe: &submission}
	return sendInvoiceEmail(ctx, i, f, emailSource{})
}

func ozgReTransport(ctx context.Context, s models.EmailSettings) bool {
	return s.OwnSmtp() || config.From(ctx).Mail.Mailer == smtp.Mailer && services.HasSystemMail(ctx)
}

func ozgReRecipients(ctx context.Context, to, cc []string) bool {
	if !ozgDomainConfigured(ctx) {
		return false
	}
	domain := services.From(ctx).OZGReEmailDomain
	for _, addresses := range [][]string{to, cc} {
		for _, address := range addresses {
			if _, host, ok := strings.Cut(address, "@"); ok && strings.EqualFold(strings.TrimSuffix(host, "."), domain) {
				return true
			}
		}
	}
	return false
}

func ozgReRoute(i models.Invoice) bool {
	reference := strings.TrimSpace(ValueOr(i.OrderNumber, ""))
	return strings.HasPrefix(reference, "991-") || strings.HasPrefix(reference, "992-")
}

func ozgReFile(ctx context.Context, i models.Invoice, address string) (ExportedDocument, error) {
	if i.SentAt != nil || i.Status == models.InvoiceSent {
		return ExportedDocument{}, errOZGReMarked
	}
	if !ValidOZGReAddress(ctx, address) || ValueOr(i.Supplier.V.Country, "") != l10n.DE.String() || i.ContactID == nil || !ozgReRoute(i) {
		return ExportedDocument{}, errOZGReUnavailable
	}
	format, file, err := invoiceDocumentForDelivery(ctx, i, xinvoice.FormatXRechnung, true)
	if err != nil {
		return ExportedDocument{}, err
	}
	if len(file.Data) == 0 || len(file.Data) > 10_000_000 {
		return ExportedDocument{}, errOZGReUnavailable
	}
	return ExportedDocument{Data: file.Data, Name: format.FileName(numberOr(i.Number, i.ID)), ContentType: format.ContentType}, nil
}

func ozgReAttachment(ctx context.Context, m models.EmailMessage, s models.EmailSettings, doc emailDocument) (mail.Attachment, error) {
	if !ozgReTransport(ctx, s) {
		return mail.Attachment{}, errSmtpNotConfigured
	}
	if doc.invoice == nil || m.SenderMembershipID == nil || m.To != ValueOr(s.OZGReAddress, "") || m.Cc != nil || m.Kind != models.EmailInvoice || !m.AttachPdf || m.AttachmentFormat != xinvoice.FormatXRechnung {
		return mail.Attachment{}, errOZGReUnavailable
	}
	current, err := ozgReFile(ctx, *doc.invoice, m.To)
	if err != nil {
		return mail.Attachment{}, err
	}
	saved, err := archivedInvoiceEmail(ctx, m)
	if err != nil {
		return mail.Attachment{}, err
	}
	if saved == nil || !bytes.Equal(saved.Data, current.Data) || saved.Name != current.Name || saved.ContentType != current.ContentType {
		return mail.Attachment{}, errOZGReUnavailable
	}
	return mail.AttachData(saved.Data, saved.Name).WithMime(saved.ContentType), nil
}

func deliveryDetail(m models.EmailMessage) *string {
	if m.OZGRe {
		return new(ozgReChannel)
	}
	return &m.To
}
