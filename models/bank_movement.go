package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type MovementOrigin string

const (
	MovementManual  MovementOrigin = "manual"
	MovementPayment MovementOrigin = "payment"
	MovementImport  MovementOrigin = "import"
)

type PairingState string

const (
	PairingNone      PairingState = "none"
	PairingPaired    PairingState = "paired"
	PairingUnpaired  PairingState = "unpaired"
	PairingDismissed PairingState = "dismissed"
)

type StatementFormat string

const (
	StatementCsv   StatementFormat = "csv"
	StatementGpc   StatementFormat = "gpc"
	StatementCAMT  StatementFormat = "camt.053"
	StatementMT940 StatementFormat = "mt940"
)

type PaymentDocumentType string

const (
	PaymentDocumentInvoice PaymentDocumentType = "invoice"
	PaymentDocumentExpense PaymentDocumentType = "expense"
)

type PaymentDirection string

const (
	PaymentIncoming PaymentDirection = "incoming"
	PaymentOutgoing PaymentDirection = "outgoing"
)

var PaymentDirections = []PaymentDirection{PaymentIncoming, PaymentOutgoing}

type BankMovement struct {
	model.Model

	ID                      int64           `json:"id"`
	AccountID               int64           `json:"-"`
	BankAccountID           int64           `json:"bank_account_id"`
	Origin                  MovementOrigin  `json:"origin"`
	PaidOn                  date.Date       `json:"paid_on"`
	Amount                  numeric.Decimal `json:"amount"`
	PaymentReference        *string         `json:"payment_reference"`
	Note                    *string         `json:"note"`
	Counterparty            *string         `json:"counterparty"`
	CounterpartyAccount     *string         `json:"counterparty_account"`
	ContactID               *int64          `json:"contact_id"`
	InvoicePaymentID        *int64          `json:"-"`
	ExpensePaymentID        *int64          `json:"-"`
	StatementID             *int64          `json:"-"`
	ExternalID              *string         `json:"-"`
	PairingState            PairingState    `json:"pairing_state"`
	MatchedInvoicePaymentID *int64          `json:"-"`
	MatchedExpensePaymentID *int64          `json:"-"`
	CreatedAt               time.Time       `json:"-"`
	UpdatedAt               time.Time       `json:"-"`
}

func (m BankMovement) Incoming() bool { return m.Amount.Sign() > 0 }

func (m BankMovement) Unpaired() bool {
	return m.Origin == MovementImport && (m.PairingState == PairingUnpaired ||
		(m.PairingState == PairingPaired && m.MatchedInvoicePaymentID == nil && m.MatchedExpensePaymentID == nil))
}

type BankStatement struct {
	model.Model

	ID            int64           `json:"id"`
	AccountID     int64           `json:"-"`
	BankAccountID int64           `json:"bank_account_id"`
	Format        StatementFormat `json:"format"`
	FileName      string          `json:"file_name"`
	Imported      int             `json:"imported"`
	Duplicates    int             `json:"duplicates"`
	Paired        int             `json:"paired"`
	Unpaired      int             `json:"unpaired"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}
