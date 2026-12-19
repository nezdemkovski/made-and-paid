package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type VatMode string

const (
	VatModeNonPayer         VatMode = "non_vat_payer"
	VatModeIdentifiedPerson VatMode = "identified_person"
	VatModeVatPayer         VatMode = "vat_payer"
)

var DefaultVatModes = []VatMode{VatModeNonPayer, VatModeVatPayer}

type Company struct {
	model.Model

	ID               int64               `json:"-"`
	AccountID        int64               `json:"-"`
	FullName         *string             `json:"full_name"`
	Street           *string             `json:"street"`
	City             *string             `json:"city"`
	Zip              *string             `json:"zip"`
	Country          string              `json:"country"`
	TimeZone         string              `json:"time_zone"`
	Identities       db.JSON[Identities] `json:"identities"`
	VatNo            *string             `json:"vat_no"`
	VatMode          VatMode             `json:"vat_mode"`
	RegistrationNote *string             `json:"registration_note"`
	Email            *string             `json:"email"`
	Phone            *string             `json:"phone"`
	Web              *string             `json:"web"`
	CreatedAt        time.Time           `json:"-"`
	UpdatedAt        time.Time           `json:"-"`
}

func (c Company) VatPayer() bool { return c.VatMode == VatModeVatPayer }

func (c Company) CanReverseCharge() bool { return c.VatMode != VatModeNonPayer }
