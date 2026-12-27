package actions

import (
	"cmp"
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/support/apierr"
	"app/support/tax/reports"
)

var (
	ErrInvoiceNotFound = apierr.NotFound("INVOICE_NOT_FOUND", "Invoice not found")
	errInvoiceDeleted  = apierr.BadRequest("INVOICE_DELETED", "The invoice is in the trash")
	errInvoiceLocked   = apierr.BadRequest("INVOICE_LOCKED", "Unlock the invoice first.")
	errNotTrashed      = apierr.BadRequest("INVOICE_NOT_DELETED", "The invoice is not in the trash")
	errHasDocuments    = apierr.BadRequest("PROFORMA_HAS_DOCUMENTS", "The proforma has documents issued from it")
	errHasCorrection   = apierr.BadRequest("INVOICE_HAS_CORRECTION", "The invoice has a corrective tax document")
	errSettled         = apierr.BadRequest("TAX_DOCUMENT_SETTLED", "The tax document is already settled")
	errInvoiceRefused  = apierr.BadRequest("INVOICE_STATE_UNCHANGED", "The invoice does not allow this change.")
)

type InvoiceForm struct {
	EditVersion string `json:"edit_version,omitempty"`
	AutosaveKey string `json:"autosave_key,omitempty"`

	Client                  *ClientAddress                               `json:"client,omitempty"`
	Lines                   []models.DocumentLine                        `json:"lines"`
	LineChanges             []LineChange                                 `json:"line_changes,omitempty"`
	IssuedOn                date.Date                                    `json:"issued_on"`
	ContactID               validation.Sometimes[*int64]                 `json:"contact_id,omitzero"`
	DocumentType            models.DocumentType                          `json:"document_type,omitempty"`
	Draft                   *bool                                        `json:"draft,omitempty"`
	Autosave                bool                                         `json:"autosave,omitempty"`
	NextStep                InvoiceNextStep                              `json:"next_step,omitempty"`
	Number                  *string                                      `json:"number,omitempty"`
	NumberSeriesID          validation.Sometimes[*int64]                 `json:"number_series_id,omitzero"`
	PaymentReference        validation.Sometimes[*string]                `json:"payment_reference,omitzero"`
	TaxableFulfillmentDue   validation.Sometimes[*date.Date]             `json:"taxable_fulfillment_due,omitzero"`
	Due                     *int                                         `json:"due,omitempty"`
	DueOn                   validation.Sometimes[*date.Date]             `json:"due_on,omitzero"`
	PaymentMethod           models.PaymentMethod                         `json:"payment_method,omitempty"`
	CustomPaymentMethod     validation.Sometimes[*string]                `json:"custom_payment_method,omitzero"`
	HideBankAccount         *bool                                        `json:"hide_bank_account,omitempty"`
	Currency                string                                       `json:"currency,omitempty"`
	ExchangeRate            *numeric.Decimal                             `json:"exchange_rate,omitempty"`
	Language                models.Language                              `json:"language,omitempty"`
	BankAccountID           validation.Sometimes[*int64]                 `json:"bank_account_id,omitzero"`
	IbanVisibility          models.IbanVisibility                        `json:"iban_visibility,omitempty"`
	OrderNumber             validation.Sometimes[*string]                `json:"order_number,omitzero"`
	Theme                   models.Theme                                 `json:"theme,omitempty"`
	ShowAlreadyPaidNote     *bool                                        `json:"show_already_paid_note,omitempty"`
	EetTransactionAt        string                                       `json:"eet_transaction_at,omitempty"`
	Fiscalization           *bool                                        `json:"fiscalization,omitempty"`
	Note                    validation.Sometimes[*string]                `json:"note,omitzero"`
	FooterNote              validation.Sometimes[*string]                `json:"footer_note,omitzero"`
	RoundTotal              *bool                                        `json:"round_total,omitempty"`
	VatPriceMode            models.VatPriceMode                          `json:"vat_price_mode,omitempty"`
	TransferredTaxLiability *bool                                        `json:"transferred_tax_liability,omitempty"`
	VATDomesticRC           validation.Sometimes[bool]                   `json:"vat_domestic_rc,omitzero"`
	VATSupplyCount          validation.Sometimes[*int]                   `json:"vat_supply_count,omitzero"`
	VATAdjustmentNotifiedOn validation.Sometimes[*date.Date]             `json:"vat_adjustment_notified_on,omitzero"`
	VATTurnoverClass        validation.Sometimes[*reports.TurnoverClass] `json:"vat_turnover_class,omitzero"`
	VATTurnoverAmount       validation.Sometimes[*numeric.Decimal]       `json:"vat_turnover_amount,omitzero"`
	ReverseChargeCode       validation.Sometimes[*string]                `json:"reverse_charge_code,omitzero"`
	ProformaFollowup        models.ProformaFollowup                      `json:"proforma_followup,omitempty"`
	CustomID                validation.Sometimes[*string]                `json:"custom_id,omitzero"`
	PrivateNote             validation.Sometimes[*string]                `json:"private_note,omitzero"`
	ProformaID              *int64                                       `json:"proforma_id,omitempty"`
	TaxDocumentIDs          *[]int64                                     `json:"tax_document_ids,omitempty"`
	CorrectedInvoiceID      *int64                                       `json:"corrected_invoice_id,omitempty"`
	EstimateID              *int64                                       `json:"estimate_id,omitempty"`
	GeneratorID             *int64                                       `json:"generator_id,omitempty"`
	AttachmentIDs           *[]int64                                     `json:"attachment_ids,omitempty"`
	Tags                    *[]string                                    `json:"tags,omitempty"`

	validateAsIssued bool
}

type InvoiceNextStep string

const (
	NextNewInvoice InvoiceNextStep = "new_invoice"
	NextPayment    InvoiceNextStep = "payment"
	NextEmail      InvoiceNextStep = "email"
)

var InvoiceNextSteps = []InvoiceNextStep{NextNewInvoice, NextPayment, NextEmail}

func (f *InvoiceForm) Rules() validation.Rules {
	return validation.For(f, append(f.rules(rule.Required, nil),
		rule.Field(&f.AutosaveKey, autosaveKeyRule),
		rule.Field(&f.NextStep, rule.In(InvoiceNextSteps...)),
	)...)
}

func (f *InvoiceForm) ChangeRules() []validation.FieldRules {
	return f.rules(notNull{}, notNull{})
}

func (f *InvoiceForm) rules(required, given validation.Rule) []validation.FieldRules {
	return []validation.FieldRules{
		rule.Field(&f.VATSupplyCount, vatSupplyCountRule),
		rule.Field(&f.VATTurnoverAmount, vatTurnoverAmountRule),
		rule.Field(&f.VATTurnoverClass, vatTurnoverClassRule),
		rule.Field(&f.CustomID, documentCustomIDRule),
		rule.Field(&f.ReverseChargeCode, reverseChargeCode),
		rule.Field(&f.Lines, given, documentLineLimitRule),
		rule.Field(&f.LineChanges, documentLineLimitRule),
		rule.Field(&f.IssuedOn, required),
		rule.Field(&f.DocumentType, given, invoiceTypeRule),
		rule.Field(&f.Draft, given),
		rule.Field(&f.Number, documentNumberRule),
		rule.Field(&f.PaymentReference, documentPaymentReferenceRules...),
		rule.Field(&f.Due, given),
		rule.Field(&f.Due, invoiceDueRules...),
		rule.Field(&f.PaymentMethod, given, documentPaymentMethodRule),
		rule.Field(&f.HideBankAccount, given),
		rule.Field(&f.Currency, given, documentCurrencyRule),
		rule.Field(&f.Language, given, documentLanguageRule),
		rule.Field(&f.IbanVisibility, given, documentIBANVisibilityRule),
		rule.Field(&f.Theme, given, documentThemeRule),
		rule.Field(&f.ShowAlreadyPaidNote, given),
		rule.Field(&f.EetTransactionAt, given),
		rule.Field(&f.Fiscalization, given),
		rule.Field(&f.RoundTotal, given),
		rule.Field(&f.VatPriceMode, given, documentVATPriceModeRule),
		rule.Field(&f.TransferredTaxLiability, given),
		rule.Field(&f.ProformaFollowup, given, proformaFollowupRule),
		rule.Field(&f.OrderNumber, documentOrderNumberRule),
		rule.Field(&f.TaxDocumentIDs, given, taxDocumentIDsRule),
		rule.Field(&f.AttachmentIDs, given, documentAttachmentIDsRule),
		rule.Field(&f.Tags, given),
		rule.Field(&f.Tags, documentTagRules...),
	}
}

type createdEvent struct {
	name   models.EventName
	detail *string
}

var invoiceCreated = createdEvent{name: models.EventInvoiceCreated}

func StoreInvoice(ctx context.Context, accountID int64, form InvoiceForm) (int64, error) {
	return storeInvoice(ctx, accountID, form, invoiceCreated)
}

func storeInvoice(ctx context.Context, accountID int64, form InvoiceForm, created createdEvent) (int64, error) {
	if form.ProformaID != nil && form.DocumentType != "" && form.DocumentType != models.DocumentTypeInvoice {
		return 0, errInvoiceRefused.On("proforma_id")
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		return insertInvoice(ctx, accountID, form, nil, created)
	})
}

func UpdateInvoice(ctx context.Context, accountID, id int64, form InvoiceForm) error {
	return updateInvoice(ctx, accountID, id, func(models.Invoice) (InvoiceForm, error) { return form, nil })
}

func ChangeInvoice(ctx context.Context, accountID, id int64, form InvoiceForm) error {
	form.EditVersion, form.AutosaveKey, form.Autosave, form.ProformaID = "", "", false, nil
	return updateInvoice(ctx, accountID, id, form.over)
}

func (f InvoiceForm) over(i models.Invoice) (InvoiceForm, error) {
	if f.IssuedOn.IsZero() && f.Due == nil && !f.DueOn.Present {
		f.DueOn = sent(&i.DueOn)
	}
	if !f.ReverseChargeCode.Present {
		f.ReverseChargeCode = sent(i.ReverseChargeCode)
	}
	lines, err := changedLines(i.Lines.V, f.Lines, f.LineChanges)
	f.Lines, f.LineChanges, f.IssuedOn = lines, nil, cmp.Or(f.IssuedOn, i.IssuedOn)
	return f, err
}

func updateInvoice(ctx context.Context, accountID, id int64, formOf func(models.Invoice) (InvoiceForm, error)) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		existing, err := db.Table("invoices").WhereEq("account_id", accountID).WhereEq("id", id).
			LockForNoKeyUpdate().First[models.Invoice](ctx)
		if err != nil {
			return notFound[models.Invoice](err)
		}
		if existing.SettledByID != nil {
			return errSettled
		}
		if err := AssertInvoiceUnlocked(existing); err != nil {
			return err
		}
		form, err := formOf(existing)
		if err != nil {
			return err
		}
		if form.Autosave && existing.Draft && form.AutosaveKey == existing.EditVersion.String() {
			return nil
		}
		if err := checkEditVersion(form.EditVersion, existing.EditVersion); err != nil {
			return err
		}
		if !existing.Draft && form.Draft != nil && *form.Draft {
			return errInvoiceRefused.On("draft")
		}
		if form.Currency != "" && form.Currency != existing.Currency && existing.PaidAmount.Sign() != 0 {
			return errInvoiceRefused.On("currency")
		}
		b, err := BuildInvoice(ctx, accountID, form, &existing)
		if err != nil {
			return err
		}
		if err := assertEetKeeps(ctx, existing, b); err != nil {
			return err
		}
		changedPayable := existing.Payable.Cmp(b.Payable) != 0
		existing.Payable = b.Payable
		covered := existing.CoveredBy(existing.PaidAmount)
		cancelled := existing.Status == models.InvoiceCancelled
		if existing.Status == models.InvoicePaid && !covered {
			b.values["status"], b.values["paid_on"] = existing.ReopenedStatus(), nil
		} else if changedPayable && (existing.Unpaid() || cancelled || existing.Status == models.InvoicePaid) {
			b.values["paid_on"] = nil
			if !existing.PaidAmount.IsZero() && covered {
				paidOn, err := paymentCompletionDate(ctx, invoicePaymentKind, id, b.Payable)
				if err != nil {
					return err
				}
				b.values["paid_on"] = paidOn
				if !cancelled {
					b.values["status"] = models.InvoicePaid
				}
			}
		}
		b.values["edit_version"] = nextEditVersion(form.Autosave, form.AutosaveKey)
		if _, err = model.Query[models.Invoice]().WhereEq("id", id).Update(ctx, b.values); err != nil {
			return fmt.Errorf("update invoice %d: %w", id, err)
		}
		if err := syncInvoiceStock(ctx, accountID, id); err != nil {
			return err
		}
		if err := setAttachments(ctx, accountID, InvoiceFiles(id), form.AttachmentIDs); err != nil {
			return err
		}
		if err := setTags(ctx, accountID, &models.Invoice{ID: id}, form.Tags); err != nil {
			return err
		}
		if err := recordEetSale(ctx, accountID, id, form.EetTransactionAt); err != nil {
			return err
		}
		if !b.Draft {
			name := models.EventInvoiceUpdated
			if existing.Draft {
				name = models.EventInvoiceCreated
			}
			updated, err := Find[models.Invoice](ctx, accountID, id)
			if err != nil {
				return err
			}
			if err := invoiceEvent(ctx, updated, name, nil); err != nil {
				return err
			}
		}
		if existing.Draft && !b.Draft && b.EstimateID != nil {
			if err := markEstimateInvoiced(ctx, accountID, *b.EstimateID, id); err != nil {
				return err
			}
		}
		if form.TaxDocumentIDs == nil && !existing.Draft {
			return nil
		}
		return settleTaxDocuments(ctx, id)
	})
}

func TrashInvoice(ctx context.Context, accountID, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		i, err := findForUpdate[models.Invoice](ctx, accountID, id)
		if err != nil {
			return err
		}
		if i.DeletedAt != nil {
			return errInvoiceDeleted
		}
		if err := requireNoPendingOZGRe(ctx, i); err != nil {
			return err
		}
		if err := assertInvoiceAllows(ctx, i, func(a models.InvoiceActions) bool { return a.Delete }); err != nil {
			return err
		}
		if err := assertNoFollowups(ctx, i); err != nil {
			return err
		}
		if err := assertNotInEet(ctx, i.ID); err != nil {
			return err
		}
		if i.SettledByID != nil {
			return errSettled
		}
		if i.DocumentType == models.DocumentTypeTaxDocument && i.ProformaID != nil {
			if _, err := model.Query[models.InvoicePayment]().WhereEq("invoice_id", *i.ProformaID).
				WhereEq("tax_document_id", i.ID).Update(ctx, db.Values{"tax_document_id": nil}); err != nil {
				return err
			}
		}
		if err := moveToTrash[models.Invoice](ctx, i.ID); err != nil {
			return err
		}
		if err := syncInvoiceStock(ctx, accountID, i.ID); err != nil {
			return err
		}
		if _, err = model.Query[models.Invoice]().WhereEq("settled_by_id", i.ID).Update(ctx, db.Values{"settled_by_id": nil}); err != nil {
			return err
		}
		return invoiceEvent(ctx, i, models.EventInvoiceDeleted, nil)
	})
}

func RestoreInvoice(ctx context.Context, accountID, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		i, err := findTrashed(ctx, accountID, id)
		if err != nil {
			return err
		}
		if i.DocumentType == models.DocumentTypeCorrection {
			original, err := correctionOriginal(ctx, accountID, i.CorrectedInvoiceID)
			if err != nil {
				return err
			}
			if original.Currency != i.Currency || ValueOr(original.ContactID, 0) != ValueOr(i.ContactID, 0) {
				return errInvoiceRefused
			}
		}
		if !i.CanRestore() {
			return errInvoiceRefused
		}
		if !i.Draft {
			if err := verifyUntaxedAdvance(ctx, i); err != nil {
				return err
			}
		}
		if err := restoreFromTrash[models.Invoice](ctx, i.ID); err != nil {
			return err
		}
		if err := syncInvoiceStock(ctx, accountID, i.ID); err != nil {
			return err
		}
		return invoiceEvent(ctx, i, models.EventInvoiceRestored, nil)
	})
}

func DeleteInvoice(ctx context.Context, accountID, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		i, err := findTrashed(ctx, accountID, id)
		if err != nil {
			return err
		}
		if err := requireNoPendingOZGRe(ctx, i); err != nil {
			return err
		}
		return purge[models.Invoice](ctx, i.ID, InvoiceFiles(i.ID))
	})
}

func DuplicateInvoice(ctx context.Context, accountID, id int64) (int64, error) {
	src, err := Find[models.Invoice](ctx, accountID, id)
	if err != nil {
		return 0, err
	}
	draft := false
	form := invoiceFormOf(src)
	form.IssuedOn, form.Draft, form.NumberSeriesID = models.Today(ctx), &draft, sent(src.NumberSeriesID)
	if src.ProformaFollowup != nil {
		form.ProformaFollowup = *src.ProformaFollowup
	}
	tags, err := model.Related[models.Tag](&src, "tags").Pluck[string](ctx, "tags.name")
	if err != nil {
		return 0, err
	}
	form.Tags = &tags
	return StoreInvoice(ctx, accountID, form)
}

func invoiceFormOf(src models.Invoice) InvoiceForm {
	return InvoiceForm{
		Lines: src.Lines.V, IssuedOn: src.IssuedOn, ContactID: sent(src.ContactID), DocumentType: src.DocumentType, Due: &src.Due,
		PaymentMethod: src.PaymentMethod, CustomPaymentMethod: sent(src.CustomPaymentMethod), HideBankAccount: &src.HideBankAccount,
		Currency: src.Currency, ExchangeRate: &src.ExchangeRate, Language: src.Language, BankAccountID: sent(src.BankAccountID),
		IbanVisibility: src.IbanVisibility, OrderNumber: sent(src.OrderNumber), Theme: src.Theme,
		ShowAlreadyPaidNote: &src.ShowAlreadyPaidNote, Note: sent(src.Note), FooterNote: sent(src.FooterNote),
		RoundTotal: &src.RoundTotal, VatPriceMode: src.VatPriceMode, TransferredTaxLiability: &src.TransferredTaxLiability, ReverseChargeCode: sent(src.ReverseChargeCode),
	}
}

func LockInvoice(ctx context.Context, accountID, id int64) error {
	return changeInvoice(ctx, accountID, id, models.EventInvoiceLocked, func(a models.InvoiceActions) bool { return a.Lock }, func(ctx context.Context, _ models.Invoice) (db.Values, error) {
		return db.Values{"locked_at": date.Now(ctx)}, nil
	})
}

func UnlockInvoice(ctx context.Context, accountID, id int64) error {
	return changeInvoice(ctx, accountID, id, models.EventInvoiceUnlocked, func(a models.InvoiceActions) bool { return a.Unlock }, func(context.Context, models.Invoice) (db.Values, error) {
		return db.Values{"locked_at": nil}, nil
	})
}

func MarkInvoiceSent(ctx context.Context, accountID, id int64) error {
	return changeInvoice(ctx, accountID, id, models.EventInvoiceSent, func(a models.InvoiceActions) bool { return a.Email }, func(ctx context.Context, i models.Invoice) (db.Values, error) {
		if err := requireNoPendingOZGRe(ctx, i); err != nil {
			return nil, err
		}
		values := db.Values{"sent_at": date.Now(ctx)}
		if i.Status == models.InvoiceOpen {
			values["status"] = models.InvoiceSent
		}
		return values, nil
	})
}

type InvoiceCancellation struct {
	RefundedAt string `json:"refunded_at,omitempty"`
}

func CancelInvoice(ctx context.Context, accountID, id int64) error {
	return (InvoiceCancellation{}).Cancel(ctx, accountID, id)
}

func (f InvoiceCancellation) Cancel(ctx context.Context, accountID, id int64) error {
	return changeInvoice(ctx, accountID, id, models.EventInvoiceCancelled, func(a models.InvoiceActions) bool { return a.Cancel }, func(ctx context.Context, i models.Invoice) (db.Values, error) {
		return db.Values{"status": models.InvoiceCancelled, "cancelled_at": date.Now(ctx)}, recordEetStorno(ctx, i, f.RefundedAt)
	})
}

func UncancelInvoice(ctx context.Context, accountID, id int64) error {
	return changeInvoice(ctx, accountID, id, models.EventInvoiceUncancelled, func(a models.InvoiceActions) bool { return a.UndoCancel }, func(ctx context.Context, i models.Invoice) (db.Values, error) {
		status := i.ReopenedStatus()
		if i.PaidOn != nil {
			status = models.InvoicePaid
		}
		return db.Values{"status": status, "cancelled_at": nil}, assertNotInEet(ctx, i.ID)
	})
}

func MarkInvoiceUncollectible(ctx context.Context, accountID, id int64) error {
	return changeInvoice(ctx, accountID, id, models.EventInvoiceUncollectible, func(a models.InvoiceActions) bool { return a.Uncollectible }, func(context.Context, models.Invoice) (db.Values, error) {
		return db.Values{"status": models.InvoiceUncollectible}, nil
	})
}

func MarkInvoiceCollectible(ctx context.Context, accountID, id int64) error {
	return changeInvoice(ctx, accountID, id, models.EventInvoiceReopened, func(a models.InvoiceActions) bool { return a.UndoUncollectible }, func(_ context.Context, i models.Invoice) (db.Values, error) {
		return db.Values{"status": i.ReopenedStatus(), "cancelled_at": nil}, nil
	})
}

func changeInvoice(ctx context.Context, accountID, id int64, event models.EventName, allowed func(models.InvoiceActions) bool, change func(context.Context, models.Invoice) (db.Values, error)) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		i, err := findForUpdate[models.Invoice](ctx, accountID, id)
		if err != nil {
			return err
		}
		if i.DeletedAt != nil {
			return errInvoiceDeleted
		}
		if err := assertInvoiceAllows(ctx, i, allowed); err != nil {
			return err
		}
		values, err := change(ctx, i)
		if err != nil {
			return err
		}
		if _, err = model.Query[models.Invoice]().WhereEq("id", id).Update(ctx, values); err != nil {
			return err
		}
		return invoiceEvent(ctx, i, event, nil)
	})
}

func assertInvoiceAllows(ctx context.Context, i models.Invoice, allowed func(models.InvoiceActions) bool) error {
	if err := model.LoadExists(ctx, &i, "corrections", "followups"); err != nil {
		return err
	}
	today := models.Today(ctx)
	if allowed(i.Actions(today)) {
		return nil
	}
	unlocked, alone := i, i
	unlocked.LockedAt = nil
	alone.HasCorrection, alone.HasFollowup = false, false
	switch {
	case i.LockedAt != nil && allowed(unlocked.Actions(today)):
		return errInvoiceLocked
	case allowed(alone.Actions(today)) && i.DocumentType == models.DocumentTypeProforma:
		return errHasDocuments
	case allowed(alone.Actions(today)):
		return errHasCorrection
	}
	return errInvoiceRefused
}

func insertInvoice(ctx context.Context, accountID int64, form InvoiceForm, set db.Values, created createdEvent) (int64, error) {
	b, err := BuildInvoice(ctx, accountID, form, nil)
	if err != nil {
		return 0, err
	}
	now := date.Now(ctx)
	b.values["account_id"], b.values["token"], b.values["status"] = accountID, invoiceToken(), models.InvoiceOpen
	b.values["created_at"], b.values["updated_at"] = now, now
	for k, v := range set {
		b.values[k] = v
	}
	if form.Autosave && b.Draft {
		if previous, err := startDraft(ctx, "invoices", accountID, form.AutosaveKey, b.values); err != nil || previous != 0 {
			return previous, err
		}
	}
	id, err := db.Table("invoices").InsertGetID(ctx, b.values)
	if err != nil {
		return 0, fmt.Errorf("insert invoice: %w", err)
	}
	if err := syncInvoiceStock(ctx, accountID, id); err != nil {
		return 0, err
	}
	if err := setAttachments(ctx, accountID, InvoiceFiles(id), form.AttachmentIDs); err != nil {
		return 0, err
	}
	if err := setTags(ctx, accountID, &models.Invoice{ID: id}, form.Tags); err != nil {
		return 0, err
	}
	if !b.Draft {
		if err := createdInvoiceEvents(ctx, accountID, id, created); err != nil {
			return 0, err
		}
	}
	if !b.Draft && b.EstimateID != nil {
		if err := markEstimateInvoiced(ctx, accountID, *b.EstimateID, id); err != nil {
			return 0, err
		}
	}
	if err := recordEetSale(ctx, accountID, id, form.EetTransactionAt); err != nil {
		return 0, err
	}
	return id, settleTaxDocuments(ctx, id)
}

func createdInvoiceEvents(ctx context.Context, accountID, id int64, created createdEvent) error {
	i, err := Find[models.Invoice](ctx, accountID, id)
	if err != nil {
		return err
	}
	if err := invoiceEvent(ctx, i, created.name, created.detail); err != nil {
		return err
	}
	for name, origin := range map[models.EventName]*int64{models.EventInvoiceCorrected: i.CorrectedInvoiceID, models.EventInvoiceIssuedFromProforma: i.ProformaID} {
		if origin == nil {
			continue
		}
		if err := LogEvent(ctx, accountID, name, EventRefs{InvoiceID: origin, ContactID: i.ContactID, Detail: i.Number}); err != nil {
			return err
		}
	}
	return nil
}

func findTrashed(ctx context.Context, accountID, id int64) (models.Invoice, error) {
	i, err := findForUpdate[models.Invoice](ctx, accountID, id)
	if err != nil {
		return models.Invoice{}, err
	}
	if i.DeletedAt == nil {
		return models.Invoice{}, errNotTrashed
	}
	return i, nil
}

func AssertInvoiceUnlocked(i models.Invoice) error {
	if i.DeletedAt != nil {
		return errInvoiceDeleted
	}
	if i.LockedAt != nil {
		return errInvoiceLocked
	}
	return nil
}

func assertNoFollowups(ctx context.Context, i models.Invoice) error {
	if i.DocumentType != models.DocumentTypeProforma {
		return nil
	}
	has, err := model.Query[models.Invoice]().WhereEq("proforma_id", i.ID).WhereNull("deleted_at").Exists(ctx)
	return errIf(err, has, errHasDocuments)
}

func seriesTypeOf(t models.DocumentType) models.NumberSeriesType {
	switch t {
	case models.DocumentTypeProforma:
		return models.SeriesProforma
	case models.DocumentTypeTaxDocument:
		return models.SeriesTaxDocument
	}
	return models.SeriesInvoice
}

func invoiceToken() string {
	return str.Random(32)
}

func errIf(err error, cond bool, otherwise error) error {
	if err != nil {
		return err
	}
	if cond {
		return otherwise
	}
	return nil
}
