package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type BankAccountKind string

const (
	BankAccountKindBank BankAccountKind = "bank"
	BankAccountKindCash BankAccountKind = "cash"
)

type BalanceVisibility string

const (
	BalanceDoNotRecord BalanceVisibility = "do_not_record"
	BalanceOwnerOnly   BalanceVisibility = "owner"
	BalanceEveryone    BalanceVisibility = "everyone"
)

var BalanceVisibilities = []BalanceVisibility{BalanceDoNotRecord, BalanceOwnerOnly, BalanceEveryone}

type BankAccount struct {
	model.Model

	ID                int64             `json:"id"`
	AccountID         int64             `json:"-"`
	Name              string            `json:"name"`
	Number            *string           `json:"number"`
	IBAN              *string           `json:"iban" db:"iban"`
	SwiftBIC          *string           `json:"swift_bic" db:"swift_bic"`
	Currency          string            `json:"currency"`
	IsDefault         bool              `json:"is_default"`
	Kind              BankAccountKind   `json:"kind"`
	InitialBalance    numeric.Decimal   `json:"initial_balance"`
	BalanceVisibility BalanceVisibility `json:"balance_visibility"`
	Pairing           bool              `json:"pairing"`
	ExpensePairing    bool              `json:"expense_pairing"`
	PaymentAdjustment bool              `json:"payment_adjustment"`
	Active            bool              `json:"active"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`
}

func (BankAccount) TableName() string { return "bank_accounts" }

type ExchangeRate struct {
	model.Model
	ValidFrom  *date.Date `json:"valid_from"`
	ValidUntil *date.Date `json:"valid_until"`

	ID        int64           `json:"id"`
	AccountID int64           `json:"-"`
	Currency  string          `json:"currency"`
	Rate      numeric.Decimal `json:"rate"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}
