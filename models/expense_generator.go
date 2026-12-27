package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type ExpenseGenerator struct {
	model.Model

	ID                      int64                   `json:"id"`
	AccountID               int64                   `json:"-"`
	Name                    string                  `json:"name"`
	ContactID               *int64                  `json:"contact_id"`
	Draft                   bool                    `json:"draft"`
	DocumentType            ExpenseDocumentType     `json:"document_type"`
	OriginalNumber          *string                 `json:"original_number"`
	PaymentReference        *string                 `json:"payment_reference"`
	Description             *string                 `json:"description"`
	StartOn                 date.Date               `json:"start_on"`
	LastDayInMonth          bool                    `json:"last_day_in_month"`
	PeriodCount             int                     `json:"period_count"`
	PeriodUnit              RecurrenceUnit          `json:"period_unit"`
	EndOn                   *date.Date              `json:"end_on"`
	Due                     int                     `json:"due"`
	RemindDueDate           bool                    `json:"remind_due_date"`
	TaxDeductible           bool                    `json:"tax_deductible"`
	PaymentMethod           PaymentMethod           `json:"payment_method"`
	CustomPaymentMethod     *string                 `json:"custom_payment_method"`
	BankAccountNumber       *string                 `json:"bank_account_number"`
	IBAN                    *string                 `json:"iban" db:"iban"`
	SwiftBIC                *string                 `json:"swift_bic" db:"swift_bic"`
	Currency                string                  `json:"currency"`
	ExchangeRate            numeric.Decimal         `json:"exchange_rate"`
	RoundTotal              bool                    `json:"round_total"`
	Rounding                numeric.Decimal         `json:"rounding"`
	VatPriceMode            VatPriceMode            `json:"vat_price_mode"`
	TransferredTaxLiability bool                    `json:"transferred_tax_liability"`
	ReverseChargeCode       *string                 `json:"reverse_charge_code"`
	EUPurchase              EUPurchase              `json:"eu_purchase,omitzero" db:"eu_purchase"`
	VATDeductionPercent     *int                    `json:"vat_deduction_percent"`
	Lines                   db.JSON[[]DocumentLine] `json:"lines"`
	LineSummaries           db.JSON[[]LineSummary]  `json:"line_summaries"`
	VatRows                 db.JSON[[]VatRow]       `json:"vat_rows"`
	Tags                    db.JSON[[]string]       `json:"tags" db:",default"`
	Subtotal                numeric.Decimal         `json:"subtotal"`
	Total                   numeric.Decimal         `json:"total"`
	Occurrences             int                     `json:"occurrences"`
	NextOccurrenceOn        *date.Date              `json:"next_occurrence_on"`
	Active                  bool                    `json:"active"`
	CreatedAt               time.Time               `json:"created_at"`
	UpdatedAt               time.Time               `json:"updated_at"`

	Account *Account `json:"-" model:"belongs_to"`
	Contact *Contact `json:"-" model:"belongs_to"`
}

type ExpenseGeneratorView struct {
	ExpenseGenerator
	ContactName *string `json:"contact_name"`
}

func (g ExpenseGenerator) View() ExpenseGeneratorView {
	view := ExpenseGeneratorView{ExpenseGenerator: g}
	if g.Contact != nil {
		view.ContactName = &g.Contact.Name
	}
	return view
}
