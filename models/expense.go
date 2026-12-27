package models

import (
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/support/tax/country"
)

type EUPurchase string

const (
	EUUnclassified EUPurchase = ""
	EUGoods        EUPurchase = "goods"
	EUService      EUPurchase = "service"
)

type ExpenseStatus string

const (
	ExpenseOpen ExpenseStatus = "open"
	ExpensePaid ExpenseStatus = "paid"
)

type ExpenseDocumentType string

const (
	ExpenseTypeInvoice ExpenseDocumentType = "invoice"
	ExpenseTypeBill    ExpenseDocumentType = "bill"
	ExpenseTypeOther   ExpenseDocumentType = "other"
)

var ExpenseDocumentTypes = []ExpenseDocumentType{ExpenseTypeInvoice, ExpenseTypeBill, ExpenseTypeOther}

type ExpenseDisplayStatus string

const (
	ExpenseDisplayOpen    ExpenseDisplayStatus = "open"
	ExpenseDisplayOverdue ExpenseDisplayStatus = "overdue"
	ExpenseDisplayPaid    ExpenseDisplayStatus = "paid"
)

type ExpenseFilter string

const (
	ExpenseFilterAll       ExpenseFilter = "all"
	ExpenseFilterThisMonth ExpenseFilter = "this_month"
	ExpenseFilterLastMonth ExpenseFilter = "last_month"
	ExpenseFilterUnpaid    ExpenseFilter = "unpaid"
	ExpenseFilterOverdue   ExpenseFilter = "overdue"
	ExpenseFilterUnlocked  ExpenseFilter = "unlocked"
	ExpenseFilterPaid      ExpenseFilter = "paid"
)

var ExpenseFilters = []ExpenseFilter{ExpenseFilterAll, ExpenseFilterThisMonth, ExpenseFilterLastMonth, ExpenseFilterUnpaid, ExpenseFilterOverdue, ExpenseFilterUnlocked, ExpenseFilterPaid}

type Expense struct {
	model.Model

	EditVersion             uuid.UUID                       `json:"-" db:",default"`
	ID                      int64                           `json:"id"`
	AccountID               int64                           `json:"-"`
	ContactID               *int64                          `json:"contact_id"`
	Draft                   bool                            `json:"draft"`
	GeneratorID             *int64                          `json:"generator_id"`
	Number                  *string                         `json:"number"`
	NumberSeriesID          *int64                          `json:"number_series_id"`
	NumberPeriod            *string                         `json:"-"`
	NumberSeq               *int                            `json:"-"`
	OriginalNumber          *string                         `json:"original_number"`
	PaymentReference        *string                         `json:"payment_reference"`
	Description             *string                         `json:"description"`
	Status                  ExpenseStatus                   `json:"status"`
	DocumentType            ExpenseDocumentType             `json:"document_type"`
	IssuedOn                date.Date                       `json:"issued_on"`
	ReceivedOn              *date.Date                      `json:"received_on"`
	TaxableFulfillmentDue   *date.Date                      `json:"taxable_fulfillment_due"`
	DueOn                   *date.Date                      `json:"due_on"`
	PaidOn                  *date.Date                      `json:"paid_on"`
	PaymentMethod           PaymentMethod                   `json:"payment_method"`
	CustomPaymentMethod     *string                         `json:"custom_payment_method"`
	RemindDueDate           bool                            `json:"remind_due_date"`
	IncomeTaxCost           *numeric.Decimal                `json:"income_tax_cost,omitempty"`
	TaxDeductible           bool                            `json:"tax_deductible"`
	BankAccountNumber       *string                         `json:"bank_account_number"`
	IBAN                    *string                         `json:"iban" db:"iban"`
	SwiftBIC                *string                         `json:"swift_bic" db:"swift_bic"`
	Currency                string                          `json:"currency"`
	ExchangeRate            numeric.Decimal                 `json:"exchange_rate"`
	RoundTotal              bool                            `json:"round_total"`
	Rounding                numeric.Decimal                 `json:"rounding"`
	VatPriceMode            VatPriceMode                    `json:"vat_price_mode"`
	TransferredTaxLiability bool                            `json:"transferred_tax_liability"`
	ReverseChargeCode       *string                         `json:"reverse_charge_code,omitempty"`
	VATRCBreakdown          *db.JSON[[]country.VATCodeBase] `json:"-" db:"vat_rc_breakdown"`
	EUPurchase              EUPurchase                      `json:"eu_purchase,omitzero" db:"eu_purchase"`
	VATSpecialService       bool                            `json:"vat_special_service,omitempty"`
	VATCarLimit             bool                            `json:"vat_car_limit,omitempty"`
	VATCarUsedOn            *date.Date                      `json:"vat_car_used_on,omitempty"`
	VATCoefficient          *int                            `json:"vat_coefficient,omitempty"`
	VATDeductionPercent     *int                            `json:"vat_deduction_percent,omitempty"`
	VatPayer                bool                            `json:"vat_payer"`
	Supplier                *db.JSON[PartySnapshot]         `json:"supplier"`
	Lines                   db.JSON[[]DocumentLine]         `json:"lines"`
	LineSummaries           db.JSON[[]LineSummary]          `json:"line_summaries"`
	Subtotal                numeric.Decimal                 `json:"subtotal"`
	VatTotal                numeric.Decimal                 `json:"vat_total"`
	Total                   numeric.Decimal                 `json:"total"`
	PaidAmount              numeric.Decimal                 `json:"paid_amount"`
	VatRows                 db.JSON[[]VatRow]               `json:"vat_rows"`
	Remaining               numeric.Decimal                 `json:"remaining" db:",default"`
	SubtotalLocal           numeric.Decimal                 `json:"subtotal_local"`
	VatTotalLocal           numeric.Decimal                 `json:"vat_total_local"`
	TotalLocal              numeric.Decimal                 `json:"total_local"`
	RemainingLocal          numeric.Decimal                 `json:"remaining_local" db:",default"`
	CustomID                *string                         `json:"custom_id"`
	PrivateNote             *string                         `json:"private_note"`
	CreatedByID             *int64                          `json:"-"`
	LockedAt                *time.Time                      `json:"locked_at"`
	DeletedAt               *time.Time                      `json:"deleted_at"`
	CreatedAt               time.Time                       `json:"created_at"`
	UpdatedAt               time.Time                       `json:"updated_at"`

	Account     *Account `json:"-" model:"belongs_to"`
	Attachments []File   `json:"-" model:"has_many"`
	Tags        []Tag    `json:"-" model:"belongs_to_many,scope=InDocumentOrder"`
}

const ExpensePaymentForeignKey = "expense_id"

type ExpensePayment struct {
	model.Model

	ID               int64            `json:"id"`
	ExpenseID        int64            `json:"-"`
	PaidOn           date.Date        `json:"paid_on"`
	Amount           numeric.Decimal  `json:"amount"`
	LocalAmount      *numeric.Decimal `json:"local_amount,omitempty"`
	RateProvider     *string          `json:"rate_provider,omitempty"`
	RatePublishedOn  *date.Date       `json:"rate_published_on,omitempty"`
	UnitsPerEuro     *numeric.Decimal `json:"units_per_euro,omitempty"`
	PaymentReference *string          `json:"payment_reference"`
	BankAccountID    *int64           `json:"bank_account_id"`
	CreatedAt        time.Time        `json:"-"`
	UpdatedAt        time.Time        `json:"-"`
}

func (ExpensePayment) TableName() string { return "expense_payments" }

type ExpenseActions struct {
	Edit          bool `json:"edit"`
	Delete        bool `json:"delete"`
	Lock          bool `json:"lock"`
	Unlock        bool `json:"unlock"`
	RecordPayment bool `json:"record_payment"`
	Pay           bool `json:"pay"`
	Unpay         bool `json:"unpay"`
}

type ExpenseView struct {
	Expense
	DisplayStatus ExpenseDisplayStatus `json:"display_status"`
	SupplierName  string               `json:"supplier_name"`
	Actions       ExpenseActions       `json:"actions"`
	Tags          []TagRef             `json:"tags,omitzero"`
}

func (e Expense) DisplayStatus(today date.Date) ExpenseDisplayStatus {
	switch {
	case e.Status == ExpensePaid:
		return ExpenseDisplayPaid
	case e.DueOn != nil && e.DueOn.Before(today):
		return ExpenseDisplayOverdue
	}
	return ExpenseDisplayOpen
}

func (e Expense) Actions() ExpenseActions {
	live := e.DeletedAt == nil
	unlocked := live && e.LockedAt == nil
	issued := live && !e.Draft
	open := issued && e.Status == ExpenseOpen
	return ExpenseActions{
		Edit: unlocked, Delete: unlocked, Lock: unlocked && !e.Draft, Unlock: live && e.LockedAt != nil,
		RecordPayment: open, Pay: open, Unpay: issued && (e.Status == ExpensePaid || e.PaidAmount.Sign() > 0),
	}
}

func (e Expense) View(today date.Date) ExpenseView {
	name := ""
	if e.Supplier != nil {
		name = e.Supplier.V.Name
	}
	return ExpenseView{Expense: e, DisplayStatus: e.DisplayStatus(today), SupplierName: name, Actions: e.Actions()}
}

func ExpensesIn(f ExpenseFilter, today date.Date) func(*model.Builder[Expense]) *model.Builder[Expense] {
	return func(q *model.Builder[Expense]) *model.Builder[Expense] {
		q = q.Scope(Issued[Expense])
		switch f {
		case ExpenseFilterThisMonth:
			return InMonth(q, firstOfMonth(today))
		case ExpenseFilterLastMonth:
			return InMonth(q, firstOfMonth(today).AddMonths(-1))
		case ExpenseFilterUnlocked:
			return q.WhereNull("locked_at")
		case ExpenseFilterUnpaid:
			return q.WhereEq("status", ExpenseOpen)
		case ExpenseFilterOverdue:
			return q.Scope(OverdueExpenses(today))
		case ExpenseFilterPaid:
			return q.WhereEq("status", ExpensePaid)
		}
		return q
	}
}

func ExpensesWithStatus(s ExpenseDisplayStatus, today date.Date) func(*model.Builder[Expense]) *model.Builder[Expense] {
	return func(q *model.Builder[Expense]) *model.Builder[Expense] {
		switch s {
		case ExpenseDisplayOpen:
			return q.WhereEq("status", ExpenseOpen).WhereRaw("(due_on is null or due_on >= ?)", today)
		case ExpenseDisplayOverdue:
			return q.Scope(OverdueExpenses(today))
		case ExpenseDisplayPaid:
			return q.WhereEq("status", ExpensePaid)
		}
		return q
	}
}

func ExpensesMatching(term string) func(*model.Builder[Expense]) *model.Builder[Expense] {
	return func(q *model.Builder[Expense]) *model.Builder[Expense] {
		if term == "" {
			return q
		}
		p := Containing(term)
		return q.WhereRaw(`(number ilike ? or original_number ilike ? or payment_reference ilike ? or description ilike ? or private_note ilike ?
 or supplier->>'name' ilike ? or `+IdentityCodeLike("supplier->'identities'")+` or supplier->>'vat_no' ilike ? or lines::text ilike ?)`, p, p, p, p, p, p, p, p, p)
	}
}

func InMonth(q *model.Builder[Expense], first date.Date) *model.Builder[Expense] {
	return q.WhereGe("issued_on", first).WhereLt("issued_on", first.AddMonths(1))
}

func firstOfMonth(d date.Date) date.Date {
	return date.Date{Year: d.Year, Month: d.Month, Day: 1}
}
