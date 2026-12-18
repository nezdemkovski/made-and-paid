package models

import (
	"time"

	"go.laravel.com/model"
)

type TransferSide string

const (
	TransferSideOwner    TransferSide = "owner"
	TransferSideNewOwner TransferSide = "new_owner"
)

type OwnershipTransfer struct {
	model.Model

	ID                  int64      `json:"id"`
	AccountID           int64      `json:"-"`
	FromUserID          *int64     `json:"-"`
	Email               string     `json:"email"`
	OwnerTokenHash      string     `json:"-"`
	NewOwnerTokenHash   string     `json:"-"`
	OwnerConfirmedAt    *time.Time `json:"owner_confirmed_at"`
	NewOwnerConfirmedAt *time.Time `json:"new_owner_confirmed_at"`
	ExpiresAt           time.Time  `json:"expires_at"`
	CompletedAt         *time.Time `json:"completed_at"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"-"`

	Account *Account `json:"-" model:"belongs_to"`
}
