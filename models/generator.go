package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type RecurrenceUnit string

const (
	RecurrenceDay   RecurrenceUnit = "day"
	RecurrenceMonth RecurrenceUnit = "month"
)

var RecurrenceUnits = []RecurrenceUnit{RecurrenceDay, RecurrenceMonth}

type GeneratorState string

const (
	GeneratorActive   GeneratorState = "active"
	GeneratorPaused   GeneratorState = "paused"
	GeneratorFinished GeneratorState = "finished"
)

type Generator struct {
	model.Model

	ID                      int64                   `json:"id"`
	AccountID               int64                   `json:"-"`
	Name                    string                  `json:"name"`
	ContactID               *int64                  `json:"contact_id"`
	DocumentType            DocumentType            `json:"document_type"`
	PaymentMethod           PaymentMethod           `json:"payment_method"`
	CustomPaymentMethod     *string                 `json:"custom_payment_method"`
	HideBankAccount         bool                    `json:"hide_bank_account"`
	Due                     int                     `json:"due"`
	Currency                string                  `json:"currency"`
	ExchangeRate            numeric.Decimal         `json:"exchange_rate"`
	Language                Language                `json:"language"`
	BankAccountID           *int64                  `json:"bank_account_id"`
	IbanVisibility          IbanVisibility          `json:"iban_visibility"`
	OrderNumber             *string                 `json:"order_number"`
	Theme                   Theme                   `json:"theme"`
	ShowAlreadyPaidNote     bool                    `json:"show_already_paid_note"`
	Fiscalization           bool                    `json:"fiscalization"`
	Note                    *string                 `json:"note"`
	FooterNote              *string                 `json:"footer_note"`
	RoundTotal              bool                    `json:"round_total"`
	VatPriceMode            VatPriceMode            `json:"vat_price_mode"`
	TransferredTaxLiability bool                    `json:"transferred_tax_liability"`
	ReverseChargeCode       *string                 `json:"reverse_charge_code"`
	Lines                   db.JSON[[]DocumentLine] `json:"lines"`
	LineSummaries           db.JSON[[]LineSummary]  `json:"line_summaries"`
	SubtotalLocal           numeric.Decimal         `json:"-"`
	TotalLocal              numeric.Decimal         `json:"-"`
	Subtotal                numeric.Decimal         `json:"subtotal"`
	Total                   numeric.Decimal         `json:"total"`
	Recurring               bool                    `json:"recurring"`
	StartOn                 *date.Date              `json:"start_on"`
	NextOccurrenceOn        *date.Date              `json:"next_occurrence_on"`
	EndOn                   *date.Date              `json:"end_on"`
	Active                  bool                    `json:"active"`
	PeriodUnit              RecurrenceUnit          `json:"period_unit"`
	PeriodCount             int                     `json:"period_count"`
	LastDayInMonth          bool                    `json:"last_day_in_month"`
	SendEmail               bool                    `json:"send_email"`
	TaxDateAtEndOfLastMonth bool                    `json:"tax_date_at_end_of_last_month"`
	CreatedAt               time.Time               `json:"created_at"`
	UpdatedAt               time.Time               `json:"updated_at"`

	Account *Account `json:"-" model:"belongs_to"`
	Contact *Contact `json:"-" model:"belongs_to"`
}

type GeneratorView struct {
	Generator
	ContactName *string           `json:"contact_name"`
	State       *GeneratorState   `json:"state"`
	LineAmounts []numeric.Decimal `json:"line_amounts"`
}

func (g Generator) Finished() bool {
	return g.EndOn != nil && g.NextOccurrenceOn != nil && g.NextOccurrenceOn.After(*g.EndOn)
}

func (g Generator) State() *GeneratorState {
	if !g.Recurring {
		return nil
	}
	state := GeneratorPaused
	switch {
	case g.Finished():
		state = GeneratorFinished
	case g.Active:
		state = GeneratorActive
	}
	return &state
}

func (g Generator) View() GeneratorView {
	var contactName *string
	if g.Contact != nil {
		contactName = &g.Contact.Name
	}
	if !g.Recurring {
		g.NextOccurrenceOn = nil
	}
	amounts := make([]numeric.Decimal, 0, len(g.LineSummaries.V))
	for _, l := range g.LineSummaries.V {
		amounts = append(amounts, l.Amount)
	}
	return GeneratorView{Generator: g, ContactName: contactName, State: g.State(), LineAmounts: amounts}
}
