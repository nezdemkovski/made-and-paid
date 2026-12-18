package models

import (
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type EetSaleStatus string

const (
	EetPending             EetSaleStatus = "pending"
	EetRecorded            EetSaleStatus = "recorded"
	EetRecordedWithWarning EetSaleStatus = "recorded_with_warning"
	EetWaitingCertificate  EetSaleStatus = "waiting_for_certificate"
	EetRejected            EetSaleStatus = "rejected"
	EetCancelled           EetSaleStatus = "cancelled"
)

var EetSaleStatuses = []EetSaleStatus{EetPending, EetRecorded, EetRecordedWithWarning, EetWaitingCertificate, EetRejected, EetCancelled}

var EetUnsentStatuses = []EetSaleStatus{EetPending, EetWaitingCertificate}

var EetConfirmedStatuses = []EetSaleStatus{EetRecorded, EetRecordedWithWarning, EetCancelled}

type EetSaleKind string

const (
	EetSaleKindSale   EetSaleKind = "sale"
	EetSaleKindStorno EetSaleKind = "storno"
)

type EetEnvironment string

const (
	EetPlayground EetEnvironment = "playground"
	EetProduction EetEnvironment = "production"
)

type EetSettings struct {
	model.Model

	ID                   int64                    `json:"-"`
	AccountID            int64                    `json:"-"`
	Certificate          crypt.Encrypted[[]byte]  `json:"-"`
	CertificatePassword  *crypt.Encrypted[string] `json:"-"`
	CertificateSubject   string                   `json:"certificate_subject"`
	CertificateExpiresAt time.Time                `json:"certificate_expires_at"`
	Eic                  string                   `json:"eic"`
	UnitNumber           string                   `json:"unit_number"`
	CashRegister         string                   `json:"cash_register"`
	InvoiceDefault       bool                     `json:"invoice_default"`
	Playground           bool                     `json:"playground"`
	RenewalAckID         *string                  `json:"-"`
	RenewalRequestID     *string                  `json:"-"`
	RenewalPollAt        *time.Time               `json:"-"`
	RenewalError         *string                  `json:"renewal_error"`
	RenewalFailedAt      *time.Time               `json:"-"`
	RenewalWarnedAt      *time.Time               `json:"-"`
	CreatedAt            time.Time                `json:"created_at"`
	UpdatedAt            time.Time                `json:"updated_at"`
}

func (EetSettings) TableName() string { return "eet_settings" }

func (s EetSettings) Environment() EetEnvironment {
	if s.Playground {
		return EetPlayground
	}
	return EetProduction
}

type EetWarning struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type EetSale struct {
	model.Model

	ID            int64                 `json:"id"`
	AccountID     int64                 `json:"-"`
	InvoiceID     int64                 `json:"invoice_id"`
	Kind          EetSaleKind           `json:"kind"`
	Status        EetSaleStatus         `json:"status"`
	Environment   EetEnvironment        `json:"environment"`
	Number        string                `json:"number"`
	Total         numeric.Decimal       `json:"total"`
	SoldAt        time.Time             `json:"sold_at"`
	Eic           string                `json:"eic"`
	UnitNumber    string                `json:"unit_number"`
	CashRegister  string                `json:"cash_register"`
	Attempts      int                   `json:"attempts"`
	Pok           *string               `json:"pok"`
	Warnings      db.JSON[[]EetWarning] `json:"warnings"`
	Error         *string               `json:"error"`
	TransactionID *string               `json:"-"`
	LastAttemptAt *time.Time            `json:"last_attempt_at"`
	RecordedAt    *time.Time            `json:"recorded_at"`
	CreatedAt     time.Time             `json:"created_at"`
	UpdatedAt     time.Time             `json:"updated_at"`
}

func (EetSale) TableName() string { return "eet_sales" }

type EetSaleView struct {
	ID          int64           `json:"id" db:"id"`
	InvoiceID   int64           `json:"invoice_id" db:"invoice_id"`
	Kind        EetSaleKind     `json:"kind" db:"kind"`
	Status      EetSaleStatus   `json:"status" db:"status"`
	Environment EetEnvironment  `json:"environment" db:"environment"`
	Number      string          `json:"number" db:"number"`
	Total       numeric.Decimal `json:"total" db:"total"`
	SoldAt      time.Time       `json:"sold_at" db:"sold_at"`
	Pok         *string         `json:"pok" db:"pok"`
	Error       *string         `json:"error" db:"error"`
	ClientName  *string         `json:"client_name" db:"client_name"`
}

type InvoiceEet struct {
	Status EetSaleStatus `json:"status"`
	Pok    *string       `json:"pok"`
	Error  *string       `json:"error"`
}
