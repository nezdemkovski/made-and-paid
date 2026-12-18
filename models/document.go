package models

import (
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type DocumentType string

const (
	DocumentTypeInvoice     DocumentType = "invoice"
	DocumentTypeProforma    DocumentType = "proforma"
	DocumentTypeTaxDocument DocumentType = "tax_document"
	DocumentTypeCorrection  DocumentType = "correction"
)

var DocumentTypes = []DocumentType{DocumentTypeInvoice, DocumentTypeProforma, DocumentTypeTaxDocument, DocumentTypeCorrection}

type DocumentFormat string

const (
	DocumentFormatIsdoc     DocumentFormat = "isdoc"
	DocumentFormatPeppolUbl DocumentFormat = "peppol-ubl"
)

var DocumentFormats = []DocumentFormat{DocumentFormatIsdoc, DocumentFormatPeppolUbl}

func (f DocumentFormat) FileName(number string) string {
	if f == DocumentFormatIsdoc {
		return number + ".isdoc"
	}
	return number + "-ubl.xml"
}

type DocumentLine struct {
	ID              string          `json:"id,omitempty"`
	Name            string          `json:"name"`
	Quantity        numeric.Decimal `json:"quantity"`
	UnitName        string          `json:"unit_name"`
	UnitPrice       numeric.Decimal `json:"unit_price"`
	VatRate         numeric.Decimal `json:"vat_rate"`
	InventoryItemID *int64          `json:"inventory_item_id,omitempty"`
}

func (l *DocumentLine) Rules() validation.Rules {
	return validation.For(l, rule.Field(&l.ID, rule.When(l.ID != "", rule.UUIDVersion(7))), rule.Field(&l.Name, rule.When(l.InventoryItemID != nil && l.UnitPrice.IsZero(), rule.Required), rule.Max(1000)), rule.Field(&l.UnitName, rule.Max(50)))
}

type PartySnapshot struct {
	Name           string  `json:"name"`
	Street         *string `json:"street"`
	City           *string `json:"city"`
	Zip            *string `json:"zip"`
	Country        *string `json:"country"`
	RegistrationNo *string `json:"registration_no"`
	VatNo          *string `json:"vat_no"`
	LocalTaxID     *string `json:"local_tax_id,omitempty"`
	Email          *string `json:"email,omitempty"`
	Phone          *string `json:"phone,omitempty"`
	Web            *string `json:"web,omitempty"`
	FullName       *string `json:"full_name,omitempty"`
	VatPayer       bool    `json:"vat_payer"`
	VatMode        VatMode `json:"vat_mode,omitempty"`
}

type VatRow struct {
	Rate      numeric.Decimal `json:"rate"`
	Base      numeric.Decimal `json:"base"`
	Vat       numeric.Decimal `json:"vat"`
	Total     numeric.Decimal `json:"total"`
	BaseLocal numeric.Decimal `json:"base_local"`
	VatLocal  numeric.Decimal `json:"vat_local"`
}

type AdvanceVatRow struct {
	Rate      numeric.Decimal `json:"rate"`
	Base      numeric.Decimal `json:"base"`
	Vat       numeric.Decimal `json:"vat"`
	BaseLocal numeric.Decimal `json:"base_local"`
	VatLocal  numeric.Decimal `json:"vat_local"`
}

type LineSummary struct {
	Amount       numeric.Decimal `json:"amount"`
	Base         numeric.Decimal `json:"base"`
	NetUnitPrice numeric.Decimal `json:"net_unit_price"`
	WithVat      numeric.Decimal `json:"with_vat"`
}

type SummaryCard struct {
	Count  int             `json:"count"`
	Amount numeric.Decimal `json:"amount"`
}
