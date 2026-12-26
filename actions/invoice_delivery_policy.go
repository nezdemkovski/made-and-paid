package actions

import (
	"context"
	"strings"
	"time"

	"github.com/invopop/gobl/l10n"
	"go.laravel.com/date"

	"app/models"
	"app/support/documents"
	"app/support/tax/countries/de"
)

func (f EmailForm) deliveryMessage(ctx context.Context) models.EmailMessage {
	key := f.AttachmentFormat
	if key == "" && (f.AttachPdf || !LinksWork(ctx) && (strings.Contains(f.Subject, "#link#") || strings.Contains(f.Body, "#link#"))) {
		key = mailPDF
	}
	m := models.EmailMessage{Kind: f.Kind, To: f.To, Cc: f.Cc, AttachmentFormat: key, AttachPdf: key != ""}
	if key == mailPDF {
		m.PDFConsent = f.PDFConsent
		m.PDFBasis = f.PDFBasis
	}
	return m
}

func germanInvoiceDelivery(i models.Invoice) bool {
	return ValueOr(i.Supplier.V.Country, "") == l10n.DE.String() && i.DocumentType != models.DocumentTypeProforma
}

func checkInvoiceDelivery(ctx context.Context, i models.Invoice, m models.EmailMessage) error {
	if !germanInvoiceDelivery(i) {
		return nil
	}
	var c models.Contact
	if i.ContactID != nil {
		var err error
		c, err = Find[models.Contact](ctx, i.AccountID, *i.ContactID)
		if err != nil {
			return err
		}
	}
	if c.FederalRecipient {
		return documents.ErrDocumentInvalid.With("fault", "DE_FEDERAL_PORTAL")
	}
	if !m.AttachPdf || m.AttachmentFormat != "" && m.AttachmentFormat != mailPDF {
		return nil
	}
	consent := m.PDFConsent || c.PDFConsent && strings.TrimSpace(ValueOr(m.Cc, "")) == "" && strings.EqualFold(strings.TrimSpace(m.To), ValueOr(c.Email, ""))
	supply := ValueOr(i.TaxableFulfillmentDue, i.IssuedOn)
	facts := de.PDFFacts{SupplyDate: supply.In(time.UTC), DeliveryDate: date.Now(ctx), Scope: de.PDFDomesticB2B, Consent: &consent}
	switch m.PDFBasis {
	case models.PDFStandard:
	case models.PDFTurnover2026:
		facts.PriorYearWithinLimit = new(true)
	case models.PDFExempt:
		facts.Scope = de.PDFException
	case models.PDFOutside:
		facts.Scope = de.PDFOutsideMandate
	default:
		return documents.ErrDocumentInvalid.With("fault", "DE_PDF_SCOPE")
	}
	switch de.AssessOrdinaryPDF(facts) {
	case de.PDFAllowed:
		return nil
	case de.PDFConsentRequired:
		return documents.ErrDocumentInvalid.With("fault", "DE_PDF_CONSENT")
	case de.PDFTurnoverUnknown:
		return documents.ErrDocumentInvalid.With("fault", "DE_PDF_TURNOVER")
	case de.PDFStructuredRequired:
		return documents.ErrDocumentInvalid.With("fault", "DE_PDF_STRUCTURED")
	default:
		return documents.ErrDocumentInvalid.With("fault", "DE_PDF_DATES")
	}
}
