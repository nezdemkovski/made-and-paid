package actions

import (
	"cmp"
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/support/apierr"
	"app/support/documents"
)

var (
	ErrEstimateNotFound   = apierr.NotFound("ESTIMATE_NOT_FOUND", "Estimate not found")
	ErrEstimateDeleted    = apierr.BadRequest("ESTIMATE_DELETED", "The estimate is in the trash")
	errEstimateNotTrashed = apierr.BadRequest("ESTIMATE_NOT_DELETED", "The estimate is not in the trash")
	errEstimateDraft      = apierr.BadRequest("ESTIMATE_DRAFT", "A draft cannot change its state")
	errEstimateUnchanged  = apierr.BadRequest("ESTIMATE_STATE_UNCHANGED", "The estimate is already in that state.")
)

type EstimateForm struct {
	EditVersion string `json:"edit_version,omitempty"`
	AutosaveKey string `json:"autosave_key,omitempty"`

	Client         *ClientAddress                   `json:"client,omitempty"`
	Lines          []models.DocumentLine            `json:"lines"`
	LineChanges    []LineChange                     `json:"line_changes,omitempty"`
	IssuedOn       date.Date                        `json:"issued_on"`
	ExpiresOn      validation.Sometimes[*date.Date] `json:"expires_on,omitzero"`
	ContactID      validation.Sometimes[*int64]     `json:"contact_id,omitzero"`
	DocumentType   models.EstimateDocumentType      `json:"document_type,omitempty"`
	Draft          *bool                            `json:"draft,omitempty"`
	Autosave       bool                             `json:"autosave,omitempty"`
	Number         *string                          `json:"number,omitempty"`
	NumberSeriesID validation.Sometimes[*int64]     `json:"number_series_id,omitzero"`
	Currency       string                           `json:"currency,omitempty"`
	ExchangeRate   *numeric.Decimal                 `json:"exchange_rate,omitempty"`
	Language       models.Language                  `json:"language,omitempty"`
	OrderNumber    validation.Sometimes[*string]    `json:"order_number,omitzero"`
	Note           validation.Sometimes[*string]    `json:"note,omitzero"`
	FooterNote     validation.Sometimes[*string]    `json:"footer_note,omitzero"`
	RoundTotal     *bool                            `json:"round_total,omitempty"`
	VatPriceMode   models.VatPriceMode              `json:"vat_price_mode,omitempty"`
	CustomID       validation.Sometimes[*string]    `json:"custom_id,omitzero"`
	PrivateNote    validation.Sometimes[*string]    `json:"private_note,omitzero"`
	DealID         validation.Sometimes[*int64]     `json:"deal_id,omitzero"`
	AttachmentIDs  *[]int64                         `json:"attachment_ids,omitempty"`
	Tags           *[]string                        `json:"tags,omitempty"`
}

func (f *EstimateForm) Rules() validation.Rules {
	return validation.For(f, append(f.rules(rule.Required, nil), rule.Field(&f.AutosaveKey, autosaveKeyRule))...)
}

func (f *EstimateForm) ChangeRules() []validation.FieldRules {
	return f.rules(notNull{}, notNull{})
}

func (f *EstimateForm) rules(required, given validation.Rule) []validation.FieldRules {
	return []validation.FieldRules{
		rule.Field(&f.CustomID, documentCustomIDRule),
		rule.Field(&f.Lines, given, documentLineLimitRule),
		rule.Field(&f.LineChanges, documentLineLimitRule),
		rule.Field(&f.IssuedOn, required),
		rule.Field(&f.ExpiresOn, required),
		rule.Field(&f.DocumentType, given, estimateTypeRule),
		rule.Field(&f.Draft, given),
		rule.Field(&f.Number, documentNumberRule),
		rule.Field(&f.Currency, given, documentCurrencyRule),
		rule.Field(&f.Language, given, documentLanguageRule),
		rule.Field(&f.RoundTotal, given),
		rule.Field(&f.VatPriceMode, given, documentVATPriceModeRule),
		rule.Field(&f.OrderNumber, documentOrderNumberRule),
		rule.Field(&f.AttachmentIDs, given, documentAttachmentIDsRule),
		rule.Field(&f.Tags, given),
		rule.Field(&f.Tags, documentTagRules...),
	}
}

type BuiltEstimate struct {
	documents.Totals
	ExpiresOn date.Date
	values    db.Values
}

type EstimateRelatedDocument struct {
	ID           int64               `json:"id"`
	Number       *string             `json:"number"`
	DocumentType models.DocumentType `json:"document_type"`
	IssuedOn     date.Date           `json:"issued_on"`
	Description  string              `json:"description"`
	Subtotal     numeric.Decimal     `json:"subtotal"`
	Total        numeric.Decimal     `json:"total"`
	Currency     string              `json:"currency"`
}

type EstimateDetail struct {
	models.EstimateView
	InvoiceNumber       *string                   `json:"invoice_number"`
	InvoiceDocumentType *models.DocumentType      `json:"invoice_document_type"`
	Related             []EstimateRelatedDocument `json:"related"`
	Attachments         []models.FileRef          `json:"attachments"`
	Tags                []models.TagRef           `json:"tags"`
}

func BuildEstimate(ctx context.Context, accountID int64, f EstimateForm, existing *models.Estimate) (BuiltEstimate, error) {
	dc, err := documentContextOf(ctx, accountID)
	if err != nil {
		return BuiltEstimate{}, err
	}
	defaults, local := dc.settings, dc.local
	draft := pickPtr(f.Draft, existing, func(e models.Estimate) bool { return e.Draft }, false)

	contactID := keptID(f.ContactID, existing, func(e models.Estimate) *int64 { return e.ContactID })
	client := models.PartySnapshot{}
	if existing != nil && !cleared(f.ContactID) {
		client = existing.Client.V
	}
	if sentID, ok := f.ContactID.Get(); ok && sentID != nil && (existing == nil || existing.ContactID == nil || *existing.ContactID != *sentID) {
		c, err := Find[models.Contact](ctx, accountID, *sentID)
		if err != nil {
			return BuiltEstimate{}, errClientNotFound
		}
		client = ClientOf(c)
		defaults.Language = ValueOr(c.Language, defaults.Language)
	}
	if contactID != nil {
		f.Client.apply(&client)
	}
	if !draft && contactID == nil {
		return BuiltEstimate{}, errClientRequired
	}

	issuedOn := f.IssuedOn
	currency := pick(f.Currency, existing, func(e models.Estimate) string { return e.Currency }, defaults.Currency)
	rate := f.ExchangeRate
	if rate == nil && existing != nil && existing.Currency == currency {
		rate = &existing.ExchangeRate
	}
	var stored *storedRate
	if existing != nil {
		stored = &storedRate{existing.Currency, existing.IssuedOn, existing.ExchangeRate}
	}
	exchangeRate, err := documentRateOn(ctx, accountID, currency, local, rate, issuedOn, stored)
	if err != nil {
		return BuiltEstimate{}, err
	}
	roundTotal := pickPtr(f.RoundTotal, existing, func(e models.Estimate) bool { return e.RoundTotal }, defaults.RoundTotal)
	vatPriceMode := pick(f.VatPriceMode, existing, func(e models.Estimate) models.VatPriceMode { return e.VatPriceMode }, defaults.VatPriceMode)
	supplier, err := supplierOfCompany(ctx, dc.company)
	if err != nil {
		return BuiltEstimate{}, err
	}
	lines := documents.CleanLines(f.Lines, true)
	totals, err := documents.Calculate(ctx, estimateCalculation(issuedOn, currency, exchangeRate, supplier, client, lines, vatPriceMode, roundTotal))
	if err != nil {
		return BuiltEstimate{}, err
	}

	req := numberRequest{wanted: f.Number, seriesID: f.NumberSeriesID, issuedOn: issuedOn, draft: draft}
	if existing != nil {
		req.stored = assignedNumber{Number: existing.Number, Period: existing.NumberPeriod, SeriesID: existing.NumberSeriesID, Seq: existing.NumberSeq}
		req.except = existing.ID
	}
	assigned, err := assignNumber(ctx, accountID, models.SeriesEstimate, req)
	if err != nil {
		return BuiltEstimate{}, err
	}

	dealID := keptID(f.DealID, existing, func(e models.Estimate) *int64 { return e.DealID })
	if dealID != nil {
		_, err := Find[models.Deal](ctx, accountID, *dealID)
		if err != nil {
			return BuiltEstimate{}, err
		}
	}

	expiresOn := pickPtr(f.ExpiresOn.Value, existing, func(e models.Estimate) date.Date { return e.ExpiresOn }, issuedOn.AddMonths(1))
	values := db.Values{
		"draft":            draft,
		"autosaved":        draft && f.Autosave && (existing == nil || existing.Autosaved),
		"contact_id":       contactID,
		"client":           db.NewJSON(client),
		"supplier":         db.NewJSON(supplier),
		"number":           assigned.Number,
		"number_series_id": assigned.SeriesID,
		"number_period":    assigned.Period,
		"number_seq":       assigned.Seq,
		"issued_on":        issuedOn,
		"expires_on":       expiresOn,
		"document_type":    pick(f.DocumentType, existing, func(e models.Estimate) models.EstimateDocumentType { return e.DocumentType }, models.EstimateTypeEstimate),
		"currency":         currency,
		"exchange_rate":    exchangeRate,
		"language":         pick(f.Language, existing, func(e models.Estimate) models.Language { return e.Language }, defaults.Language),
		"order_number":     kept(f.OrderNumber, existing, func(e models.Estimate) *string { return e.OrderNumber }, nil),
		"note":             kept(f.Note, existing, func(e models.Estimate) *string { return e.Note }, defaults.InvoiceNote),
		"footer_note":      kept(f.FooterNote, existing, func(e models.Estimate) *string { return e.FooterNote }, defaults.FooterNote),
		"round_total":      roundTotal,
		"vat_price_mode":   vatPriceMode,
		"deal_id":          dealID,
		"custom_id":        kept(f.CustomID, existing, func(e models.Estimate) *string { return e.CustomID }, nil),
		"private_note":     kept(f.PrivateNote, existing, func(e models.Estimate) *string { return e.PrivateNote }, nil),
		"lines":            storedLines(lines),
		"line_summaries":   db.NewJSON(totals.LineSummaries),
		"subtotal":         totals.Subtotal,
		"vat_total":        totals.VatTotal,
		"rounding":         totals.Rounding,
		"total":            totals.Total,
		"total_local":      totals.TotalLocal,
		"vat_rows":         db.NewJSON(totals.VatRows),
	}
	return BuiltEstimate{Totals: totals, ExpiresOn: expiresOn, values: values}, nil
}

func estimateCalculation(issuedOn date.Date, currency string, rate numeric.Decimal, supplier, client models.PartySnapshot, lines []models.DocumentLine, mode models.VatPriceMode, roundTotal bool) documents.Calculation {
	return documents.Calculation{
		IssuedOn: issuedOn, Currency: currency, ExchangeRate: rate, Supplier: supplier, Client: &client,
		Lines: lines, ChargeVat: true, VatPriceMode: mode, RoundTotal: roundTotal,
	}
}

func StoreEstimate(ctx context.Context, accountID int64, f EstimateForm) (int64, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		b, err := BuildEstimate(ctx, accountID, f, nil)
		if err != nil {
			return 0, err
		}
		now := date.Now(ctx)
		b.values["account_id"], b.values["token"], b.values["status"] = accountID, invoiceToken(), models.EstimateOpen
		b.values["created_at"], b.values["updated_at"] = now, now
		if f.Autosave && f.Draft != nil && *f.Draft {
			if id, err := startDraft(ctx, "estimates", accountID, f.AutosaveKey, b.values); err != nil || id != 0 {
				return id, err
			}
		}
		id, err := db.Table("estimates").InsertGetID(ctx, b.values)
		if err != nil {
			return 0, fmt.Errorf("insert estimate: %w", err)
		}
		if err := setAttachments(ctx, accountID, EstimateFiles(id), f.AttachmentIDs); err != nil {
			return 0, err
		}
		return id, setTags(ctx, accountID, &models.Estimate{ID: id}, f.Tags)
	})
}

func UpdateEstimate(ctx context.Context, accountID, id int64, f EstimateForm) error {
	return updateEstimate(ctx, accountID, id, func(models.Estimate) (EstimateForm, error) { return f, nil })
}

func ChangeEstimate(ctx context.Context, accountID, id int64, f EstimateForm) error {
	f.EditVersion, f.AutosaveKey, f.Autosave = "", "", false
	return updateEstimate(ctx, accountID, id, f.over)
}

func (f EstimateForm) over(e models.Estimate) (EstimateForm, error) {
	lines, err := changedLines(e.Lines.V, f.Lines, f.LineChanges)
	f.Lines, f.LineChanges, f.IssuedOn = lines, nil, cmp.Or(f.IssuedOn, e.IssuedOn)
	return f, err
}

func updateEstimate(ctx context.Context, accountID, id int64, formOf func(models.Estimate) (EstimateForm, error)) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		existing, err := db.Table("estimates").WhereEq("account_id", accountID).WhereEq("id", id).
			LockForNoKeyUpdate().First[models.Estimate](ctx)
		if err != nil {
			return notFound[models.Estimate](err)
		}
		if existing.DeletedAt != nil {
			return ErrEstimateDeleted
		}
		f, err := formOf(existing)
		if err != nil {
			return err
		}
		if f.Autosave && existing.Draft && f.AutosaveKey == existing.EditVersion.String() {
			return nil
		}
		if err := checkEditVersion(f.EditVersion, existing.EditVersion); err != nil {
			return err
		}
		if !existing.Draft && f.Draft != nil && *f.Draft {
			return errEstimateUnchanged.On("draft")
		}
		b, err := BuildEstimate(ctx, accountID, f, &existing)
		if err != nil {
			return err
		}
		b.values["edit_version"] = nextEditVersion(f.Autosave, f.AutosaveKey)
		if _, err = model.Query[models.Estimate]().WhereEq("id", id).Update(ctx, b.values); err != nil {
			return err
		}
		if err := setAttachments(ctx, accountID, EstimateFiles(id), f.AttachmentIDs); err != nil {
			return err
		}
		return setTags(ctx, accountID, &models.Estimate{ID: id}, f.Tags)
	})
}

func TrashEstimate(ctx context.Context, accountID, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		e, err := Find[models.Estimate](ctx, accountID, id)
		if err != nil {
			return err
		}
		if e.DeletedAt != nil {
			return ErrEstimateDeleted
		}
		return moveToTrash[models.Estimate](ctx, e.ID)
	})
}

func RestoreEstimate(ctx context.Context, accountID, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		e, err := findTrashedEstimate(ctx, accountID, id)
		if err != nil {
			return err
		}
		return restoreFromTrash[models.Estimate](ctx, e.ID)
	})
}

func DeleteEstimate(ctx context.Context, accountID, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		e, err := findTrashedEstimate(ctx, accountID, id)
		if err != nil {
			return err
		}
		return purge[models.Estimate](ctx, e.ID, EstimateFiles(e.ID))
	})
}

func MarkEstimateSent(ctx context.Context, accountID, id int64) error {
	return changeEstimate(ctx, accountID, id, models.EventEstimateSent, func(a models.EstimateActions) bool { return a.MarkAsSent }, func(now time.Time) db.Values {
		return db.Values{"sent_at": now}
	})
}

func OrderEstimate(ctx context.Context, accountID, id int64) error {
	return changeEstimate(ctx, accountID, id, models.EventEstimateOrdered, func(a models.EstimateActions) bool { return a.Order }, func(now time.Time) db.Values {
		return db.Values{"status": models.EstimateOrdered, "ordered_at": now, "rejected_at": nil}
	})
}

func CancelEstimateOrder(ctx context.Context, accountID, id int64) error {
	return changeEstimate(ctx, accountID, id, models.EventEstimateOrderCancelled, func(a models.EstimateActions) bool { return a.CancelOrder }, func(time.Time) db.Values {
		return db.Values{"status": models.EstimateOpen, "ordered_at": nil}
	})
}

func RejectEstimate(ctx context.Context, accountID, id int64) error {
	return changeEstimate(ctx, accountID, id, models.EventEstimateRejected, func(a models.EstimateActions) bool { return a.Reject }, func(now time.Time) db.Values {
		return db.Values{"status": models.EstimateRejected, "rejected_at": now, "ordered_at": nil}
	})
}

func UndoEstimateRejection(ctx context.Context, accountID, id int64) error {
	return changeEstimate(ctx, accountID, id, models.EventEstimateRejectionCancelled, func(a models.EstimateActions) bool { return a.UndoReject }, func(time.Time) db.Values {
		return db.Values{"status": models.EstimateOpen, "rejected_at": nil}
	})
}

func markEstimateInvoiced(ctx context.Context, accountID, estimateID, invoiceID int64) error {
	e, err := Find[models.Estimate](ctx, accountID, estimateID)
	if err != nil {
		return err
	}
	now := date.Now(ctx)
	if _, err := model.Query[models.Estimate]().WhereEq("id", e.ID).
		Update(ctx, db.Values{"status": models.EstimateInvoiced, "invoice_id": invoiceID, "invoiced_at": now}); err != nil {
		return err
	}
	return estimateEvent(ctx, e, models.EventEstimateInvoiced)
}

func EstimateDetailOf(ctx context.Context, accountID, id int64) (EstimateDetail, error) {
	e, err := Find[models.Estimate](ctx, accountID, id)
	if err != nil {
		return EstimateDetail{}, err
	}
	return EstimateDetailFrom(ctx, e)
}

func EstimateDetailFrom(ctx context.Context, e models.Estimate) (EstimateDetail, error) {
	invoices, err := model.Query[models.Invoice]().WhereEq("account_id", e.AccountID).WhereEq("estimate_id", e.ID).
		Scope(models.Issued[models.Invoice]).OrderBy("issued_on").OrderBy("id").Get(ctx)
	if err != nil {
		return EstimateDetail{}, err
	}
	attachments, err := AttachmentsOf(ctx, EstimateFiles(e.ID))
	if err != nil {
		return EstimateDetail{}, err
	}
	if err := model.Load(ctx, &e, "tags"); err != nil {
		return EstimateDetail{}, err
	}
	view, err := EstimateViewOf(ctx, e)
	if err != nil {
		return EstimateDetail{}, err
	}
	d := EstimateDetail{EstimateView: view, Related: make([]EstimateRelatedDocument, 0, len(invoices)), Attachments: attachments, Tags: tagRefs(e.Tags)}
	for _, i := range invoices {
		description := ""
		if len(i.Lines.V) > 0 {
			description = i.Lines.V[0].Name
		}
		d.Related = append(d.Related, EstimateRelatedDocument{
			ID: i.ID, Number: i.Number, DocumentType: i.DocumentType, IssuedOn: i.IssuedOn, Description: description,
			Subtotal: i.Subtotal, Total: i.Total, Currency: i.Currency,
		})
		if e.InvoiceID != nil && *e.InvoiceID == i.ID {
			d.InvoiceNumber, d.InvoiceDocumentType = i.Number, &i.DocumentType
		}
	}
	return d, nil
}

func EstimateViewOf(ctx context.Context, e models.Estimate) (models.EstimateView, error) {
	v := e.View(models.Today(ctx), models.AccountLocation(ctx))
	var err error
	v.PublicURL, err = sharedRoute(ctx, "public-estimates.show", "token", e.Token)
	return v, err
}

func changeEstimate(ctx context.Context, accountID, id int64, event models.EventName, allowed func(models.EstimateActions) bool, change func(now time.Time) db.Values) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		e, err := findForUpdate[models.Estimate](ctx, accountID, id)
		if err != nil {
			return err
		}
		switch {
		case e.DeletedAt != nil:
			return ErrEstimateDeleted
		case e.Draft:
			return errEstimateDraft
		case !allowed(e.Actions()):
			return errEstimateUnchanged
		}
		now := date.Now(ctx)
		values := change(now)
		if _, err := model.Query[models.Estimate]().WhereEq("id", id).Update(ctx, values); err != nil {
			return err
		}
		return estimateEvent(ctx, e, event)
	})
}

func findTrashedEstimate(ctx context.Context, accountID, id int64) (models.Estimate, error) {
	e, err := findForUpdate[models.Estimate](ctx, accountID, id)
	if err != nil {
		return models.Estimate{}, err
	}
	if e.DeletedAt == nil {
		return models.Estimate{}, errEstimateNotTrashed
	}
	return e, nil
}
