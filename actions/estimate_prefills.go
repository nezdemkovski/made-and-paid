package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/models"
)

type EstimatePrefillQuery struct {
	From      int64 `json:"from,omitempty"`
	ContactID int64 `json:"contact_id,omitempty"`
	DealID    int64 `json:"deal_id,omitempty"`
}

type EstimateValues struct {
	ContactID      *int64                      `json:"contact_id"`
	DealID         *int64                      `json:"deal_id"`
	DocumentType   models.EstimateDocumentType `json:"document_type"`
	Number         *string                     `json:"number"`
	NumberSeriesID *int64                      `json:"number_series_id"`
	IssuedOn       date.Date                   `json:"issued_on"`
	ExpiresOn      *date.Date                  `json:"expires_on,omitempty"`
	Currency       string                      `json:"currency"`
	ExchangeRate   numeric.Decimal             `json:"exchange_rate"`
	Language       models.Language             `json:"language"`
	OrderNumber    *string                     `json:"order_number"`
	Note           *string                     `json:"note"`
	FooterNote     *string                     `json:"footer_note"`
	RoundTotal     bool                        `json:"round_total"`
	VatPriceMode   models.VatPriceMode         `json:"vat_price_mode"`
	Lines          []models.DocumentLine       `json:"lines"`
	Tags           []string                    `json:"tags"`
	Attachments    []models.FileRef            `json:"attachments"`
}

func EstimatePrefillOf(ctx context.Context, accountID int64, q EstimatePrefillQuery) (EstimateValues, error) {
	dc, err := formContextOf(ctx, accountID)
	if err != nil {
		return EstimateValues{}, err
	}
	defaults := dc.settings

	rate, err := initialDocumentRate(ctx, accountID, dc.local, defaults.Currency)
	if err != nil {
		return EstimateValues{}, err
	}
	line := models.DocumentLine{Quantity: numeric.FromInt(1)}
	if defaults.UnitName != nil {
		line.UnitName = *defaults.UnitName
	}
	if dc.company.VatPayer() {
		line.VatRate = defaults.DefaultVatRate.Percent()
	}
	p := EstimateValues{
		DocumentType: models.EstimateTypeEstimate, IssuedOn: models.Today(ctx), Currency: defaults.Currency,
		ExchangeRate: rate, Language: defaults.Language, Note: defaults.InvoiceNote, FooterNote: defaults.FooterNote,
		RoundTotal: defaults.RoundTotal, VatPriceMode: defaults.VatPriceMode, Lines: []models.DocumentLine{line},
		Tags: []string{}, Attachments: []models.FileRef{},
	}
	if q.From != 0 {
		src, err := Find[models.Estimate](ctx, accountID, q.From)
		if err != nil {
			return EstimateValues{}, err
		}
		lines := p.Lines
		p = estimateValuesOf(src)
		p.DealID, p.Number, p.NumberSeriesID, p.IssuedOn, p.ExpiresOn = nil, nil, nil, models.Today(ctx), nil
		if len(p.Lines) == 0 {
			p.Lines = lines
		}
	}
	if q.ContactID != 0 {
		p.ContactID = &q.ContactID
	}
	if q.DealID != 0 {
		deal, err := Find[models.Deal](ctx, accountID, q.DealID)
		if err != nil {
			return EstimateValues{}, err
		}
		p.DealID = &deal.ID
		if q.From == 0 {
			p.Currency, p.ExchangeRate = deal.Currency, deal.ExchangeRate
		}
		if p.ContactID == nil {
			p.ContactID = &deal.ContactID
		}
	}
	if q.From == 0 && p.ContactID != nil {
		p.Language, err = contactDocumentLanguage(ctx, accountID, *p.ContactID, defaults.Language)
		if err != nil {
			return EstimateValues{}, err
		}
	}
	return p, nil
}

func EstimateValuesOf(d EstimateDetail) EstimateValues {
	v := estimateValuesOf(d.Estimate)
	v.Attachments, v.Tags = d.Attachments, tagNames(d.Tags)
	return v
}

func estimateValuesOf(e models.Estimate) EstimateValues {
	return EstimateValues{
		ContactID: e.ContactID, DealID: e.DealID, DocumentType: e.DocumentType, Number: e.Number,
		NumberSeriesID: e.NumberSeriesID, IssuedOn: e.IssuedOn, ExpiresOn: &e.ExpiresOn, Currency: e.Currency,
		ExchangeRate: e.ExchangeRate, Language: e.Language, OrderNumber: e.OrderNumber, Note: e.Note,
		FooterNote: e.FooterNote, RoundTotal: e.RoundTotal, VatPriceMode: e.VatPriceMode, Lines: e.Lines.V,
		Tags: []string{}, Attachments: []models.FileRef{},
	}
}
