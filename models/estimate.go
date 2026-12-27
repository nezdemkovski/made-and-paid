package models

import (
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type EstimateStatus string

const (
	EstimateOpen     EstimateStatus = "open"
	EstimateOrdered  EstimateStatus = "ordered"
	EstimateInvoiced EstimateStatus = "invoiced"
	EstimateRejected EstimateStatus = "rejected"
)

type EstimateDocumentType string

const (
	EstimateTypeEstimate EstimateDocumentType = "estimate"
	EstimateTypeQuote    EstimateDocumentType = "quote"
)

var EstimateDocumentTypes = []EstimateDocumentType{EstimateTypeEstimate, EstimateTypeQuote}

type EstimateDisplayStatus string

const (
	EstimateDisplayDraft    EstimateDisplayStatus = "draft"
	EstimateDisplayOpen     EstimateDisplayStatus = "open"
	EstimateDisplaySent     EstimateDisplayStatus = "sent"
	EstimateDisplayOrdered  EstimateDisplayStatus = "ordered"
	EstimateDisplayInvoiced EstimateDisplayStatus = "invoiced"
	EstimateDisplayExpired  EstimateDisplayStatus = "expired"
	EstimateDisplayRejected EstimateDisplayStatus = "rejected"
)

type EstimateFilter string

const (
	EstimateFilterAll      EstimateFilter = "all"
	EstimateFilterActive   EstimateFilter = "active"
	EstimateFilterOrdered  EstimateFilter = "ordered"
	EstimateFilterInvoiced EstimateFilter = "invoiced"
	EstimateFilterExpired  EstimateFilter = "expired"
	EstimateFilterRejected EstimateFilter = "rejected"
)

var EstimateFilters = []EstimateFilter{EstimateFilterAll, EstimateFilterActive, EstimateFilterOrdered, EstimateFilterInvoiced, EstimateFilterExpired, EstimateFilterRejected}

type Estimate struct {
	model.Model

	EditVersion    uuid.UUID               `json:"-" db:",default"`
	ID             int64                   `json:"id"`
	AccountID      int64                   `json:"-"`
	ContactID      *int64                  `json:"contact_id"`
	Draft          bool                    `json:"draft"`
	Autosaved      bool                    `json:"autosaved"`
	Number         *string                 `json:"number"`
	NumberSeriesID *int64                  `json:"number_series_id"`
	NumberPeriod   *string                 `json:"-"`
	NumberSeq      *int                    `json:"-"`
	Status         EstimateStatus          `json:"status"`
	DocumentType   EstimateDocumentType    `json:"document_type"`
	IssuedOn       date.Date               `json:"issued_on"`
	ExpiresOn      date.Date               `json:"expires_on"`
	SentAt         *time.Time              `json:"sent_at"`
	OrderedAt      *time.Time              `json:"ordered_at"`
	RejectedAt     *time.Time              `json:"rejected_at"`
	InvoicedAt     *time.Time              `json:"invoiced_at"`
	ViewedAt       *time.Time              `json:"viewed_at"`
	InvoiceID      *int64                  `json:"invoice_id"`
	DealID         *int64                  `json:"deal_id"`
	Currency       string                  `json:"currency"`
	ExchangeRate   numeric.Decimal         `json:"exchange_rate"`
	Language       Language                `json:"language"`
	OrderNumber    *string                 `json:"order_number"`
	Note           *string                 `json:"note"`
	FooterNote     *string                 `json:"footer_note"`
	RoundTotal     bool                    `json:"round_total"`
	VatPriceMode   VatPriceMode            `json:"vat_price_mode"`
	Lines          db.JSON[[]DocumentLine] `json:"lines"`
	LineSummaries  db.JSON[[]LineSummary]  `json:"line_summaries"`
	Supplier       db.JSON[PartySnapshot]  `json:"supplier"`
	Client         db.JSON[PartySnapshot]  `json:"client"`
	Subtotal       numeric.Decimal         `json:"subtotal"`
	VatTotal       numeric.Decimal         `json:"vat_total"`
	Rounding       numeric.Decimal         `json:"rounding"`
	Total          numeric.Decimal         `json:"total"`
	TotalLocal     numeric.Decimal         `json:"total_local"`
	VatRows        db.JSON[[]VatRow]       `json:"vat_rows"`
	Token          string                  `json:"token"`
	CustomID       *string                 `json:"custom_id"`
	PrivateNote    *string                 `json:"private_note"`
	DeletedAt      *time.Time              `json:"deleted_at"`
	CreatedAt      time.Time               `json:"created_at"`
	UpdatedAt      time.Time               `json:"updated_at"`

	Account     *Account `json:"-" model:"belongs_to"`
	Attachments []File   `json:"-" model:"has_many"`
	Tags        []Tag    `json:"-" model:"belongs_to_many,scope=InDocumentOrder"`
}

type EstimateActions struct {
	MarkAsSent  bool `json:"mark_as_sent"`
	Order       bool `json:"order"`
	CancelOrder bool `json:"cancel_order"`
	Reject      bool `json:"reject"`
	UndoReject  bool `json:"undo_reject"`
	Email       bool `json:"email"`
	Invoice     bool `json:"invoice"`
}

type EstimateView struct {
	Estimate
	DisplayStatus EstimateDisplayStatus `json:"display_status"`
	StatusDate    date.Date             `json:"status_date"`
	Actions       EstimateActions       `json:"actions"`
	PublicURL     string                `json:"public_url"`
}

type EstimateListItem struct {
	CustomID      *string               `json:"custom_id"`
	ID            int64                 `json:"id"`
	Number        *string               `json:"number"`
	Status        EstimateStatus        `json:"status"`
	DisplayStatus EstimateDisplayStatus `json:"display_status"`
	DocumentType  EstimateDocumentType  `json:"document_type"`
	IssuedOn      date.Date             `json:"issued_on"`
	ExpiresOn     date.Date             `json:"expires_on"`
	StatusDate    date.Date             `json:"status_date"`
	Viewed        bool                  `json:"viewed"`
	ContactID     *int64                `json:"contact_id"`
	ClientName    string                `json:"client_name"`
	Currency      string                `json:"currency"`
	Total         numeric.Decimal       `json:"total"`
	InvoiceID     *int64                `json:"invoice_id"`
	Token         string                `json:"token"`
	Actions       EstimateActions       `json:"actions"`
	DeletedAt     *time.Time            `json:"deleted_at"`
	Tags          []TagRef              `json:"tags,omitzero"`
}

func (e Estimate) DisplayStatus(today date.Date) EstimateDisplayStatus {
	switch {
	case e.Draft:
		return EstimateDisplayDraft
	case e.Status != EstimateOpen:
		return EstimateDisplayStatus(e.Status)
	case e.ExpiresOn.Before(today):
		return EstimateDisplayExpired
	case e.SentAt != nil:
		return EstimateDisplaySent
	}
	return EstimateDisplayOpen
}

func (e Estimate) StatusDate(today date.Date, loc *time.Location) date.Date {
	at := func(t *time.Time) date.Date {
		if t == nil {
			return e.IssuedOn
		}
		return date.Of(t.In(loc))
	}
	switch e.DisplayStatus(today) {
	case EstimateDisplaySent:
		return at(e.SentAt)
	case EstimateDisplayOrdered:
		return at(e.OrderedAt)
	case EstimateDisplayRejected:
		return at(e.RejectedAt)
	case EstimateDisplayInvoiced:
		return at(e.InvoicedAt)
	case EstimateDisplayExpired:
		return e.ExpiresOn
	}
	return e.IssuedOn
}

func (e Estimate) Actions() EstimateActions {
	live := !e.Draft && e.DeletedAt == nil
	open := live && e.Status == EstimateOpen
	return EstimateActions{
		MarkAsSent:  open && e.SentAt == nil,
		Order:       open,
		CancelOrder: live && e.Status == EstimateOrdered,
		Reject:      open,
		UndoReject:  live && e.Status == EstimateRejected,
		Email:       live && e.Status != EstimateRejected,
		Invoice:     e.DeletedAt == nil && e.Status == EstimateOrdered,
	}
}

func (e Estimate) View(today date.Date, loc *time.Location) EstimateView {
	return EstimateView{Estimate: e, DisplayStatus: e.DisplayStatus(today), StatusDate: e.StatusDate(today, loc), Actions: e.Actions()}
}

func (e Estimate) ListItem(today date.Date, loc *time.Location) EstimateListItem {
	actions := e.Actions()
	actions.Email = actions.Email && e.Status != EstimateInvoiced
	return EstimateListItem{
		CustomID: e.CustomID,
		ID:       e.ID, Number: e.Number, Status: e.Status, DisplayStatus: e.DisplayStatus(today), DocumentType: e.DocumentType,
		IssuedOn: e.IssuedOn, ExpiresOn: e.ExpiresOn, StatusDate: e.StatusDate(today, loc), Viewed: e.ViewedAt != nil,
		ContactID: e.ContactID, ClientName: e.Client.V.Name, Currency: e.Currency, Total: e.Total, InvoiceID: e.InvoiceID,
		Token: e.Token, Actions: actions, DeletedAt: e.DeletedAt,
	}
}

func EstimatesIn(f EstimateFilter, today date.Date) func(*model.Builder[Estimate]) *model.Builder[Estimate] {
	return func(q *model.Builder[Estimate]) *model.Builder[Estimate] {
		q = q.Scope(Issued[Estimate])
		switch f {
		case EstimateFilterActive:
			return q.WhereEq("status", EstimateOpen).WhereGe("expires_on", today)
		case EstimateFilterExpired:
			return q.WhereEq("status", EstimateOpen).WhereLt("expires_on", today)
		case EstimateFilterOrdered:
			return q.WhereEq("status", EstimateOrdered)
		case EstimateFilterInvoiced:
			return q.WhereEq("status", EstimateInvoiced)
		case EstimateFilterRejected:
			return q.WhereEq("status", EstimateRejected)
		}
		return q
	}
}

func EstimatesMatching(search string) func(*model.Builder[Estimate]) *model.Builder[Estimate] {
	p := Containing(search)
	return func(q *model.Builder[Estimate]) *model.Builder[Estimate] {
		return q.WhereRaw("(number ilike ? or client->>'name' ilike ? or "+IdentityCodeLike("client->'identities'")+" or note ilike ? or lines::text ilike ?)", p, p, p, p, p)
	}
}
