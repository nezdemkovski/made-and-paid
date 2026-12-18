package models

import (
	"time"

	"go.laravel.com/model"
)

type TaxpayerType string

const (
	TaxpayerNaturalPerson TaxpayerType = "natural_person"
	TaxpayerLegalPerson   TaxpayerType = "legal_person"
)

var TaxpayerTypes = []TaxpayerType{TaxpayerNaturalPerson, TaxpayerLegalPerson}

type VatFileKind string

const (
	VatFileReturn           VatFileKind = "vat-return"
	VatFileControlStatement VatFileKind = "control-statement"
	VatFileRecapitulative   VatFileKind = "recapitulative-statement"
	VatFileOverview         VatFileKind = "overview"
)

var VatFileKinds = []VatFileKind{VatFileReturn, VatFileControlStatement, VatFileRecapitulative}

type VatFilingProfile struct {
	model.Model

	ID                int64         `json:"-"`
	AccountID         int64         `json:"-"`
	TaxpayerType      *TaxpayerType `json:"taxpayer_type"`
	TaxOffice         *string       `json:"tax_office"`
	TaxOfficeBranch   *string       `json:"tax_office_branch"`
	ActivityCode      *string       `json:"activity_code"`
	ReverseChargeCode string        `json:"reverse_charge_code"`
	CreatedAt         time.Time     `json:"-"`
	UpdatedAt         time.Time     `json:"-"`
}
