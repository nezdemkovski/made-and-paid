package models

import (
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/support/tax/reports"
)

type InvoiceStatus string

const (
	InvoiceOpen          InvoiceStatus = "open"
	InvoiceSent          InvoiceStatus = "sent"
	InvoicePaid          InvoiceStatus = "paid"
	InvoiceCancelled     InvoiceStatus = "cancelled"
	InvoiceUncollectible InvoiceStatus = "uncollectible"
)

var InvoiceStatuses = []InvoiceStatus{InvoiceOpen, InvoiceSent, InvoicePaid, InvoiceCancelled, InvoiceUncollectible}

var UnpaidInvoiceStatuses = []InvoiceStatus{InvoiceOpen, InvoiceSent}

type DisplayStatus string

const (
	DisplayOpen          DisplayStatus = "open"
	DisplaySent          DisplayStatus = "sent"
	DisplayOverdue       DisplayStatus = "overdue"
	DisplayPaid          DisplayStatus = "paid"
	DisplayCancelled     DisplayStatus = "cancelled"
	DisplayUncollectible DisplayStatus = "uncollectible"
	DisplayDraft         DisplayStatus = "draft"
)

type ProformaFollowup string

const (
	FollowupFinalInvoicePaid ProformaFollowup = "final_invoice_paid"
	FollowupFinalInvoice     ProformaFollowup = "final_invoice"
	FollowupTaxDocument      ProformaFollowup = "tax_document"
	FollowupNone             ProformaFollowup = "none"
)

var ProformaFollowups = []ProformaFollowup{FollowupFinalInvoicePaid, FollowupFinalInvoice, FollowupTaxDocument, FollowupNone}

func (f ProformaFollowup) IssuesDocument(vatPayer, settled bool) bool {
	switch f {
	case FollowupTaxDocument:
		return vatPayer
	case FollowupFinalInvoicePaid:
		return settled
	}
	return false
}

type IbanVisibility string

const (
	IbanAutomatically IbanVisibility = "automatically"
	IbanAlways        IbanVisibility = "always"
)

var IbanVisibilities = []IbanVisibility{IbanAutomatically, IbanAlways}

type InvoiceAdvance struct {
	ReceiptDate      *date.Date      `json:"receipt_date,omitempty"`
	InvoiceID        int64           `json:"invoice_id"`
	Number           *string         `json:"number"`
	IssuedOn         date.Date       `json:"issued_on"`
	PaymentReference *string         `json:"payment_reference"`
	Total            numeric.Decimal `json:"total"`
	ExchangeRate     numeric.Decimal `json:"exchange_rate"`
	VatRows          []AdvanceVatRow `json:"vat_rows"`
}

type Invoice struct {
	model.Model

	EditVersion             uuid.UUID                 `json:"-" db:",default"`
	ID                      int64                     `json:"id"`
	AccountID               int64                     `json:"-"`
	ContactID               *int64                    `json:"contact_id"`
	DocumentType            DocumentType              `json:"document_type"`
	Draft                   bool                      `json:"draft"`
	Autosaved               bool                      `json:"autosaved"`
	Number                  *string                   `json:"number"`
	NumberSeriesID          *int64                    `json:"number_series_id"`
	NumberPeriod            *string                   `json:"-"`
	NumberSeq               *int                      `json:"-"`
	PaymentReference        *string                   `json:"payment_reference"`
	Status                  InvoiceStatus             `json:"status"`
	IssuedOn                date.Date                 `json:"issued_on"`
	TaxableFulfillmentDue   *date.Date                `json:"taxable_fulfillment_due"`
	DueOn                   date.Date                 `json:"due_on"`
	PaidOn                  *date.Date                `json:"paid_on"`
	SentAt                  *time.Time                `json:"sent_at"`
	ViewedAt                *time.Time                `json:"viewed_at"`
	CancelledAt             *time.Time                `json:"cancelled_at"`
	LockedAt                *time.Time                `json:"locked_at"`
	DeletedAt               *time.Time                `json:"deleted_at"`
	PaymentMethod           PaymentMethod             `json:"payment_method"`
	CustomPaymentMethod     *string                   `json:"custom_payment_method"`
	HideBankAccount         bool                      `json:"hide_bank_account"`
	Due                     int                       `json:"due"`
	Currency                string                    `json:"currency"`
	ExchangeRate            numeric.Decimal           `json:"exchange_rate"`
	Language                Language                  `json:"language"`
	BankAccountID           *int64                    `json:"bank_account_id"`
	BankAccountNumber       *string                   `json:"bank_account_number"`
	IBAN                    *string                   `json:"iban" db:"iban"`
	SwiftBIC                *string                   `json:"swift_bic" db:"swift_bic"`
	IbanVisibility          IbanVisibility            `json:"iban_visibility"`
	OrderNumber             *string                   `json:"order_number"`
	Theme                   Theme                     `json:"theme"`
	LogoFileID              *int64                    `json:"-"`
	SignatureFileID         *int64                    `json:"-"`
	Appearance              *db.JSON[InvoiceLook]     `json:"-"`
	ShowAlreadyPaidNote     bool                      `json:"show_already_paid_note"`
	Fiscalization           bool                      `json:"fiscalization"`
	Note                    *string                   `json:"note"`
	FooterNote              *string                   `json:"footer_note"`
	RoundTotal              bool                      `json:"round_total"`
	VatPriceMode            VatPriceMode              `json:"vat_price_mode"`
	TransferredTaxLiability bool                      `json:"transferred_tax_liability"`
	VATDomesticRC           bool                      `json:"vat_domestic_rc,omitempty"`
	VATSupplyCount          *int                      `json:"vat_supply_count,omitempty"`
	VATAdjustmentNotifiedOn *date.Date                `json:"vat_adjustment_notified_on,omitempty"`
	VATTurnoverClass        *reports.TurnoverClass    `json:"vat_turnover_class,omitempty"`
	VATTurnoverAmount       *numeric.Decimal          `json:"vat_turnover_amount,omitempty"`
	ReverseChargeCode       *string                   `json:"reverse_charge_code,omitempty"`
	Lines                   db.JSON[[]DocumentLine]   `json:"lines"`
	LineSummaries           db.JSON[[]LineSummary]    `json:"line_summaries"`
	Supplier                db.JSON[PartySnapshot]    `json:"supplier"`
	Client                  db.JSON[PartySnapshot]    `json:"client"`
	Subtotal                numeric.Decimal           `json:"subtotal"`
	VatTotal                numeric.Decimal           `json:"vat_total"`
	Rounding                numeric.Decimal           `json:"rounding"`
	Total                   numeric.Decimal           `json:"total"`
	VatRows                 db.JSON[[]VatRow]         `json:"vat_rows"`
	VatRowsAfterAdvances    *db.JSON[[]AdvanceVatRow] `json:"vat_rows_after_advances"`
	PaidAmount              numeric.Decimal           `json:"paid_amount"`
	ProformaFollowup        *ProformaFollowup         `json:"proforma_followup"`
	ProformaID              *int64                    `json:"proforma_id"`
	SettledByID             *int64                    `json:"settled_by_id"`
	CorrectedInvoiceID      *int64                    `json:"corrected_invoice_id"`
	EstimateID              *int64                    `json:"estimate_id"`
	GeneratorID             *int64                    `json:"generator_id"`
	Advances                db.JSON[[]InvoiceAdvance] `json:"advances"`
	AdvancesTotal           numeric.Decimal           `json:"advances_total"`
	Payable                 numeric.Decimal           `json:"payable" db:",default"`
	Remaining               numeric.Decimal           `json:"remaining" db:",default"`
	Overpayment             numeric.Decimal           `json:"overpayment" db:",default"`
	SubtotalLocal           numeric.Decimal           `json:"subtotal_local"`
	VatTotalLocal           numeric.Decimal           `json:"vat_total_local"`
	TotalLocal              numeric.Decimal           `json:"total_local"`
	RemainingLocal          numeric.Decimal           `json:"remaining_local" db:",default"`
	PaidPercent             int                       `json:"paid_percent" db:",default"`
	Token                   string                    `json:"token"`
	CustomID                *string                   `json:"custom_id"`
	PrivateNote             *string                   `json:"private_note"`
	CreatedAt               time.Time                 `json:"created_at"`
	UpdatedAt               time.Time                 `json:"updated_at"`

	Account *Account `json:"-" model:"belongs_to"`
	Tags    []Tag    `json:"-" model:"belongs_to_many,scope=InDocumentOrder"`

	Corrections   []Invoice `json:"-" model:"has_many,foreign_key=corrected_invoice_id,scope=Kept"`
	Followups     []Invoice `json:"-" model:"has_many,foreign_key=proforma_id,scope=Kept"`
	HasCorrection bool      `json:"-" model:"exists=corrections"`
	HasFollowup   bool      `json:"-" model:"exists=followups"`
}

func (Invoice) Kept(q *model.Builder[Invoice]) *model.Builder[Invoice] {
	return q.WhereNull("deleted_at")
}

const InvoicePaymentForeignKey = "invoice_id"

type InvoicePayment struct {
	model.Model
	UnspecifiedAdvance bool `json:"unspecified_advance,omitempty"`

	ID               int64            `json:"id"`
	InvoiceID        int64            `json:"-"`
	PaidOn           date.Date        `json:"paid_on"`
	Amount           numeric.Decimal  `json:"amount"`
	LocalAmount      *numeric.Decimal `json:"local_amount,omitempty"`
	RateProvider     *string          `json:"rate_provider,omitempty"`
	RatePublishedOn  *date.Date       `json:"rate_published_on,omitempty"`
	UnitsPerEuro     *numeric.Decimal `json:"units_per_euro,omitempty"`
	PaymentReference *string          `json:"payment_reference"`
	BankAccountID    *int64           `json:"bank_account_id"`
	TaxDocumentID    *int64           `json:"tax_document_id"`
}

func (InvoicePayment) TableName() string { return "invoice_payments" }

type RelatedInvoice struct {
	ID            int64           `json:"id"`
	Number        *string         `json:"number"`
	DocumentType  DocumentType    `json:"document_type"`
	IssuedOn      date.Date       `json:"issued_on"`
	Total         numeric.Decimal `json:"total"`
	Currency      string          `json:"currency"`
	DisplayStatus DisplayStatus   `json:"display_status"`
}

type InvoiceActions struct {
	Restore            bool       `json:"restore"`
	Email              bool       `json:"email"`
	EmailKind          *EmailKind `json:"email_kind"`
	RecordPayment      bool       `json:"record_payment"`
	Edit               bool       `json:"edit"`
	Lock               bool       `json:"lock"`
	Unlock             bool       `json:"unlock"`
	Unpay              bool       `json:"unpay"`
	Pay                bool       `json:"pay"`
	Correct            bool       `json:"correct"`
	CorrectAfterUnlock bool       `json:"correct_after_unlock"`
	UndoCancel         bool       `json:"undo_cancel"`
	Cancel             bool       `json:"cancel"`
	UndoUncollectible  bool       `json:"undo_uncollectible"`
	Uncollectible      bool       `json:"uncollectible"`
	Delete             bool       `json:"delete"`
}

type InvoiceView struct {
	Invoice
	DisplayStatus DisplayStatus `json:"display_status"`
	OverdueDays   int           `json:"overdue_days"`
	DaysUntilDue  *int          `json:"days_until_due"`
	DueIsCustom   bool          `json:"due_is_custom"`
	PublicURL     string        `json:"public_url"`
}

type InvoiceListItem struct {
	VATTurnoverAmount  *numeric.Decimal  `json:"vat_turnover_amount,omitempty"`
	CustomID           *string           `json:"custom_id"`
	ID                 int64             `json:"id"`
	DocumentType       DocumentType      `json:"document_type"`
	Number             *string           `json:"number"`
	Status             InvoiceStatus     `json:"status"`
	DisplayStatus      DisplayStatus     `json:"display_status"`
	IssuedOn           date.Date         `json:"issued_on"`
	DueOn              date.Date         `json:"due_on"`
	PaidOn             *date.Date        `json:"paid_on"`
	OverdueDays        int               `json:"overdue_days"`
	DaysUntilDue       *int              `json:"days_until_due"`
	ContactID          *int64            `json:"contact_id"`
	ClientName         string            `json:"client_name"`
	Currency           string            `json:"currency"`
	Subtotal           numeric.Decimal   `json:"subtotal"`
	VatTotal           numeric.Decimal   `json:"vat_total"`
	Total              numeric.Decimal   `json:"total"`
	TotalLocal         numeric.Decimal   `json:"total_local"`
	PaidAmount         numeric.Decimal   `json:"paid_amount"`
	PaidPercent        int               `json:"paid_percent"`
	PartiallyPaid      bool              `json:"partially_paid"`
	Remaining          numeric.Decimal   `json:"remaining"`
	Unpaid             bool              `json:"unpaid"`
	ProformaID         *int64            `json:"proforma_id"`
	CorrectedInvoiceID *int64            `json:"corrected_invoice_id"`
	Token              string            `json:"token"`
	Sent               bool              `json:"sent"`
	Viewed             bool              `json:"viewed"`
	Locked             bool              `json:"locked"`
	Actions            InvoiceActions    `json:"actions"`
	DeletedAt          *time.Time        `json:"deleted_at"`
	Tags               []TagRef          `json:"tags,omitzero"`
	EetSale            *InvoiceEet       `json:"eet_sale,omitzero"`
	ProformaFollowup   *ProformaFollowup `json:"proforma_followup"`
}

func (i Invoice) CoveredBy(paid numeric.Decimal) bool {
	if i.Payable.Sign() < 0 {
		return paid.Cmp(i.Payable) <= 0
	}
	return paid.Cmp(i.Payable) >= 0
}

func (i Invoice) Unpaid() bool {
	return !i.Draft && (i.Status == InvoiceOpen || i.Status == InvoiceSent)
}

func (i Invoice) DisplayStatus(today date.Date) DisplayStatus {
	switch {
	case i.Draft:
		return DisplayDraft
	case i.Unpaid() && i.DueOn.Before(today):
		return DisplayOverdue
	}
	return DisplayStatus(i.Status)
}

func (i Invoice) OverdueDays(today date.Date) int {
	if i.DisplayStatus(today) != DisplayOverdue {
		return 0
	}
	return i.DueOn.DaysUntil(today)
}

func (i Invoice) DaysUntilDue(today date.Date) *int {
	if !i.Unpaid() {
		return nil
	}
	days := today.DaysUntil(i.DueOn)
	return &days
}

func (i Invoice) ReopenedStatus() InvoiceStatus {
	if i.SentAt != nil {
		return InvoiceSent
	}
	return InvoiceOpen
}

func (i Invoice) TaxDocumentIDs() []int64 {
	var ids []int64
	for _, advance := range i.Advances.V {
		if i.ProformaID == nil || advance.InvoiceID != *i.ProformaID {
			ids = append(ids, advance.InvoiceID)
		}
	}
	return ids
}

func (i Invoice) CanRestore() bool {
	return i.DeletedAt != nil && i.DocumentType != DocumentTypeTaxDocument && (i.Draft || len(i.TaxDocumentIDs()) == 0)
}

func (i Invoice) Actions(today date.Date) InvoiceActions {
	locked := i.LockedAt != nil
	unpaid := i.Unpaid()
	status := i.DisplayStatus(today)
	taxDocument := i.DocumentType == DocumentTypeTaxDocument
	proformaWithDocuments := i.DocumentType == DocumentTypeProforma && i.HasFollowup
	canCorrect := i.Supplier.V.VatPayer && i.DocumentType == DocumentTypeInvoice && !i.Draft
	keepsHistory := locked || canCorrect || i.HasCorrection
	var emailKind *EmailKind
	switch {
	case status == DisplayOverdue:
		emailKind = new(EmailReminder)
	case i.SentAt != nil && status == DisplaySent:
		emailKind = new(EmailDueDateReminder)
	}
	return InvoiceActions{
		Restore:            i.CanRestore(),
		Email:              !i.Draft && i.Status != InvoiceCancelled,
		EmailKind:          emailKind,
		RecordPayment:      unpaid && !taxDocument,
		Edit:               !locked && i.SettledByID == nil,
		Lock:               !i.Draft && !locked,
		Unlock:             locked,
		Unpay:              status == DisplayPaid && !proformaWithDocuments && !taxDocument,
		Pay:                unpaid,
		Correct:            canCorrect && !locked,
		CorrectAfterUnlock: canCorrect && locked,
		UndoCancel:         !keepsHistory && i.Status == InvoiceCancelled,
		Cancel:             !taxDocument && i.SettledByID == nil && !keepsHistory && i.Status != InvoiceCancelled && !i.Draft,
		UndoUncollectible:  i.Status == InvoiceUncollectible,
		Uncollectible:      i.DisplayStatus(today) == DisplayOverdue,
		Delete:             !locked && !i.HasCorrection,
	}
}

func (i Invoice) View(today date.Date) InvoiceView {
	return InvoiceView{
		Invoice: i, DisplayStatus: i.DisplayStatus(today), OverdueDays: i.OverdueDays(today),
		DaysUntilDue: i.DaysUntilDue(today), DueIsCustom: i.DueOn != i.IssuedOn.AddDays(i.Due),
	}
}

func (i Invoice) ListItem(today date.Date) InvoiceListItem {
	return InvoiceListItem{
		CustomID: i.CustomID, VATTurnoverAmount: i.VATTurnoverAmount,
		ID: i.ID, DocumentType: i.DocumentType, Number: i.Number, Status: i.Status, DisplayStatus: i.DisplayStatus(today),
		IssuedOn: i.IssuedOn, DueOn: i.DueOn, PaidOn: i.PaidOn, OverdueDays: i.OverdueDays(today), DaysUntilDue: i.DaysUntilDue(today),
		ContactID: i.ContactID, ClientName: i.Client.V.Name, Currency: i.Currency, Subtotal: i.Subtotal, VatTotal: i.VatTotal,
		Total: i.Total, TotalLocal: i.TotalLocal, PaidAmount: i.PaidAmount, PaidPercent: i.PaidPercent,
		PartiallyPaid: i.Unpaid() && i.PaidAmount.Sign() > 0, Remaining: i.Remaining, Unpaid: i.Unpaid(),
		ProformaID: i.ProformaID, ProformaFollowup: i.ProformaFollowup, CorrectedInvoiceID: i.CorrectedInvoiceID, Token: i.Token,
		Sent: i.SentAt != nil, Viewed: i.ViewedAt != nil, Locked: i.LockedAt != nil, Actions: i.Actions(today),
		DeletedAt: i.DeletedAt,
	}
}

func (i Invoice) Related(today date.Date) RelatedInvoice {
	return RelatedInvoice{ID: i.ID, Number: i.Number, DocumentType: i.DocumentType, IssuedOn: i.IssuedOn, Total: i.Total, Currency: i.Currency, DisplayStatus: i.DisplayStatus(today)}
}

type InvoiceFilter string

const (
	InvoiceFilterAll       InvoiceFilter = "all"
	InvoiceFilterUnpaid    InvoiceFilter = "unpaid"
	InvoiceFilterOverdue   InvoiceFilter = "overdue"
	InvoiceFilterPaid      InvoiceFilter = "paid"
	InvoiceFilterProforma  InvoiceFilter = "proforma"
	InvoiceFilterCancelled InvoiceFilter = "cancelled"
	InvoiceFilterDrafts    InvoiceFilter = "drafts"
)

var InvoiceFilters = []InvoiceFilter{InvoiceFilterAll, InvoiceFilterUnpaid, InvoiceFilterOverdue, InvoiceFilterPaid, InvoiceFilterProforma, InvoiceFilterCancelled, InvoiceFilterDrafts}

const WithoutInvoicedProformas = `(document_type <> ? or id not in (
	select proforma_id from invoices where account_id = ? and document_type = ?
	and proforma_id is not null and deleted_at is null))`

func (f InvoiceFilter) Condition(accountID int64, today date.Date) (string, []any) {
	switch f {
	case InvoiceFilterDrafts:
		return "draft", nil
	case InvoiceFilterUnpaid:
		return "not draft and status in (?)", []any{db.In(UnpaidInvoiceStatuses)}
	case InvoiceFilterOverdue:
		return "not draft and status in (?) and due_on < ?", []any{db.In(UnpaidInvoiceStatuses), today}
	case InvoiceFilterPaid:
		return "not draft and status = ?", []any{InvoicePaid}
	case InvoiceFilterProforma:
		return "not draft and document_type = ?", []any{DocumentTypeProforma}
	case InvoiceFilterCancelled:
		return "not draft and status in (?, ?)", []any{InvoiceCancelled, InvoiceUncollectible}
	}
	return "not draft and " + WithoutInvoicedProformas, []any{DocumentTypeProforma, accountID, DocumentTypeInvoice}
}

func InvoicesMatching(search string) func(*model.Builder[Invoice]) *model.Builder[Invoice] {
	p := Containing(search)
	return func(q *model.Builder[Invoice]) *model.Builder[Invoice] {
		return q.WhereRaw("(number ilike ? or client->>'name' ilike ? or "+IdentityCodeLike("client->'identities'")+" or payment_reference ilike ? or note ilike ? or lines::text ilike ?)", p, p, p, p, p, p)
	}
}
