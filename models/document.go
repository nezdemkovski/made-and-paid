package models

import (
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/support/tax/country"
)

type DocumentType string

const (
	DocumentTypeInvoice     DocumentType = "invoice"
	DocumentTypeProforma    DocumentType = "proforma"
	DocumentTypeTaxDocument DocumentType = "tax_document"
	DocumentTypeCorrection  DocumentType = "correction"
)

var DocumentTypes = []DocumentType{DocumentTypeInvoice, DocumentTypeProforma, DocumentTypeTaxDocument, DocumentTypeCorrection}

type VatTreatment = country.VATTreatment

const (
	VatExport                 = country.VATExport
	VatIntraCommunity         = country.VATIntraCommunity
	VatExemptWithoutDeduction = country.VATExemptWithoutDeduction
)

const ReverseChargeCodePattern = `^[0-9][0-9A-Za-z]{0,2}$`

type DocumentLine struct {
	OutsideVAT      bool             `json:"outside_vat,omitzero"`
	VATRCCode       string           `json:"vat_rc_code,omitempty"`
	ID              string           `json:"id,omitempty"`
	Name            string           `json:"name"`
	Quantity        numeric.Decimal  `json:"quantity"`
	UnitName        string           `json:"unit_name"`
	UnitPrice       numeric.Decimal  `json:"unit_price"`
	VatRate         numeric.Decimal  `json:"vat_rate"`
	VatTreatment    VatTreatment     `json:"vat_treatment,omitempty"`
	AcquisitionCost *numeric.Decimal `json:"acquisition_cost,omitempty"`
	InventoryItemID *int64           `json:"inventory_item_id,omitempty"`
}

func (l *DocumentLine) Rules() validation.Rules {
	return validation.For(l,
		rule.Field(&l.VATRCCode, rule.Regex(ReverseChargeCodePattern)).Label("validation.fields.line_reverse_charge"),
		rule.Field(&l.VatTreatment, rule.In(VatExport, VatIntraCommunity, VatExemptWithoutDeduction)).Label("validation.fields.line_vat_treatment"),
		rule.Field(&l.ID, rule.When(l.ID != "", rule.UUIDVersion(7))).Label("validation.fields.line_id"),
		rule.Field(&l.Name, rule.When(l.InventoryItemID != nil && l.UnitPrice.IsZero(), rule.Required), rule.Max(1000)).Label("validation.fields.line_description"),
		rule.Field(&l.UnitName, rule.Max(50)).Label("validation.fields.line_unit"),
		rule.Field(&l.Quantity).Label("validation.fields.line_quantity"),
		rule.Field(&l.UnitPrice).Label("validation.fields.line_unit_price"),
		rule.Field(&l.VatRate).Label("validation.fields.line_vat_rate"),
		rule.Field(&l.InventoryItemID).Label("validation.fields.line_stock_item"),
		rule.Field(&l.AcquisitionCost).Label("validation.fields.line_acquisition_cost"),
		rule.Field(&l.OutsideVAT).Label("validation.fields.line_outside_vat"),
	)
}

type PartySnapshot struct {
	Name          string     `json:"name"`
	Street        *string    `json:"street"`
	City          *string    `json:"city"`
	Zip           *string    `json:"zip"`
	Country       *string    `json:"country"`
	Identities    Identities `json:"identities,omitempty"`
	VatNo         *string    `json:"vat_no"`
	Email         *string    `json:"email,omitempty"`
	Phone         *string    `json:"phone,omitempty"`
	Web           *string    `json:"web,omitempty"`
	FullName      *string    `json:"full_name,omitempty"`
	VatPayer      bool       `json:"vat_payer"`
	VatMode       VatMode    `json:"vat_mode,omitempty"`
	SmallBusiness bool       `json:"small_business,omitempty"`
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
