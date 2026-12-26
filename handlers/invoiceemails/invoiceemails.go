package invoiceemails

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/apierr"
	"app/support/documents"
	"app/support/tax/country"
	"app/support/toast"
)

type sendForm struct {
	actions.EmailForm
	LinkAttachmentFormat country.FormatKey `json:"link_attachment_format,omitempty"`
}

func StoreOZGRe(r *web.Request) *web.Response {
	invoice, err := actions.FromRoute[models.Invoice](r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[actions.OZGReSubmission]()
	if err != nil {
		return web.Fail(err)
	}
	m, err := actions.SendOZGRe(r, models.CurrentAccountID(r), invoice.ID, form)
	if err != nil {
		if refusal, ok := errors.AsType[*apierr.Error](err); ok && !r.ExpectsJSON() && refusal.Code == documents.ErrDocumentInvalid.Code {
			codes, _ := refusal.Extra["faults"].([]string)
			if len(codes) > 0 {
				return web.Back().WithError("attachment_format", strings.Join(codes, ",")).WithInput().WithStatus(http.StatusSeeOther)
			}
		}
		return web.Fail(err)
	}
	if m.Status == models.EmailScheduled {
		toast.FlashWith(r, "OZG_RE_SCHEDULED", map[string]any{"scheduled_for": m.ScheduledFor})
	} else if m.Status == models.EmailSent {
		toast.Flash(r, "OZG_RE_SENT")
	} else {
		return web.Fail(actions.ErrEmailNotFound)
	}
	return web.RedirectRoute("invoices.show", &invoice)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[sendForm]()
	if err != nil {
		return web.Fail(err)
	}
	invoice, err := actions.FromRoute[models.Invoice](r)
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	hasLink := strings.Contains(form.Subject, "#link#") || strings.Contains(form.Body, "#link#")
	replaceLink := hasLink && !actions.LinksWork(r)
	if replaceLink && form.AttachmentFormat == "" {
		form.AttachmentFormat = form.LinkAttachmentFormat
	} else if !replaceLink && !form.AttachPdf {
		form.AttachmentFormat = ""
	}
	m, err := actions.SendInvoiceEmail(r, accountID, invoice.ID, form.EmailForm)
	if err != nil {
		if refusal, ok := errors.AsType[*apierr.Error](err); ok && !r.ExpectsJSON() && refusal.Code == documents.ErrDocumentInvalid.Code && refusal.Extra["fault"] == nil {
			codes, _ := refusal.Extra["faults"].([]string)
			if len(codes) == 0 {
				codes = []string{refusal.Code}
			}
			return web.Back().WithError("attachment_format", strings.Join(codes, ",")).WithInput().WithStatus(http.StatusSeeOther)
		}
		return web.Fail(err)
	}
	code, params := m.SentToast()
	toast.FlashWith(r, code, params)
	return web.RedirectRoute("invoices.show", &invoice)
}
