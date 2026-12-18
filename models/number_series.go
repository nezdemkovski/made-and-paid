package models

import (
	"time"

	"go.laravel.com/model"
)

type NumberSeriesType string

const (
	SeriesInvoice     NumberSeriesType = "invoice"
	SeriesProforma    NumberSeriesType = "proforma"
	SeriesTaxDocument NumberSeriesType = "tax_document"
	SeriesEstimate    NumberSeriesType = "estimate"
	SeriesExpense     NumberSeriesType = "expense"
)

var NumberSeriesTypes = []NumberSeriesType{SeriesInvoice, SeriesProforma, SeriesTaxDocument, SeriesEstimate, SeriesExpense}

var DefaultNumberFormats = map[NumberSeriesType]string{
	SeriesInvoice:     "#yyyy#-#dddd#",
	SeriesProforma:    "1-#yyyy#-#dddd#",
	SeriesTaxDocument: "DDP#yyyy#-#dddd#",
	SeriesEstimate:    "NB#yyyy#-#dddd#",
	SeriesExpense:     "N#yyyy##mm##dd#",
}

type NumberSeries struct {
	model.Model

	ID        int64            `json:"id"`
	AccountID int64            `json:"-"`
	Type      NumberSeriesType `json:"type"`
	Format    string           `json:"format"`
	IsDefault bool             `json:"is_default"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
}
