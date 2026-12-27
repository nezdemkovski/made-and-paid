package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

type ExpenseGeneratorPrefillQuery struct {
	FromExpense int64 `json:"from_expense,omitempty"`
	DuplicateOf int64 `json:"duplicate_of,omitempty"`
}

type ExpenseGeneratorValues struct {
	Name                    string                     `json:"name"`
	ContactID               *int64                     `json:"contact_id"`
	StartOn                 date.Date                  `json:"start_on"`
	Draft                   bool                       `json:"draft"`
	DocumentType            models.ExpenseDocumentType `json:"document_type"`
	OriginalNumber          *string                    `json:"original_number"`
	PaymentReference        *string                    `json:"payment_reference"`
	Description             *string                    `json:"description"`
	LastDayInMonth          bool                       `json:"last_day_in_month"`
	PeriodCount             int                        `json:"period_count"`
	PeriodUnit              models.RecurrenceUnit      `json:"period_unit"`
	EndOn                   *date.Date                 `json:"end_on"`
	Due                     int                        `json:"due"`
	RemindDueDate           bool                       `json:"remind_due_date"`
	TaxDeductible           bool                       `json:"tax_deductible"`
	PaymentMethod           models.PaymentMethod       `json:"payment_method"`
	CustomPaymentMethod     *string                    `json:"custom_payment_method"`
	BankAccountNumber       *string                    `json:"bank_account_number"`
	IBAN                    *string                    `json:"iban"`
	SwiftBIC                *string                    `json:"swift_bic"`
	Currency                string                     `json:"currency"`
	ExchangeRate            numeric.Decimal            `json:"exchange_rate"`
	RoundTotal              bool                       `json:"round_total"`
	VatPriceMode            models.VatPriceMode        `json:"vat_price_mode"`
	TransferredTaxLiability bool                       `json:"transferred_tax_liability"`
	ReverseChargeCode       *string                    `json:"reverse_charge_code"`
	EUPurchase              models.EUPurchase          `json:"eu_purchase,omitzero"`
	VATDeductionPercent     *int                       `json:"vat_deduction_percent"`
	Lines                   []models.DocumentLine      `json:"lines"`
	Active                  bool                       `json:"active"`
	Tags                    []string                   `json:"tags"`
}

func ExpenseGeneratorPrefillOf(ctx context.Context, accountID int64, q ExpenseGeneratorPrefillQuery) (ExpenseGeneratorValues, error) {
	today := models.Today(ctx)
	dc, err := documentContextOf(ctx, accountID)
	if err != nil {
		return ExpenseGeneratorValues{}, err
	}
	if q.DuplicateOf != 0 {
		g, err := Find[models.ExpenseGenerator](ctx, accountID, q.DuplicateOf)
		if err != nil {
			return ExpenseGeneratorValues{}, err
		}
		v := ExpenseGeneratorValuesOf(g, dc.company)
		if v.StartOn.Before(today) {
			v.StartOn = today
		}
		if v.EndOn != nil && v.EndOn.Before(v.StartOn) {
			v.EndOn = nil
		}
		v.Active = true
		return v, nil
	}
	defaults := dc.settings
	rate, err := initialDocumentRate(ctx, accountID, dc.local, defaults.Currency)
	if err != nil {
		return ExpenseGeneratorValues{}, err
	}
	p := ExpenseGeneratorValues{
		StartOn: today, Draft: true, DocumentType: models.ExpenseTypeInvoice, PeriodCount: 1, PeriodUnit: models.RecurrenceMonth,
		Due: defaults.Due, RemindDueDate: true, TaxDeductible: true, PaymentMethod: models.PaymentMethodBank,
		Currency: defaults.Currency, ExchangeRate: rate, VatPriceMode: defaults.VatPriceMode, Active: true, Tags: []string{},
		Lines: []models.DocumentLine{{Quantity: numeric.FromInt(1), VatRate: defaults.DefaultVatRate.Percent()}},
	}
	if q.FromExpense == 0 {
		return p, nil
	}
	e, err := Find[models.Expense](ctx, accountID, q.FromExpense)
	if err != nil {
		return ExpenseGeneratorValues{}, err
	}
	p.Name = expenseGeneratorNameFrom(e)
	p.ContactID, p.DocumentType, p.OriginalNumber, p.PaymentReference, p.Description = e.ContactID, e.DocumentType, e.OriginalNumber, e.PaymentReference, e.Description
	if e.DueOn != nil {
		p.Due = max(0, e.IssuedOn.DaysUntil(*e.DueOn))
	}
	p.RemindDueDate, p.TaxDeductible, p.PaymentMethod, p.CustomPaymentMethod = e.RemindDueDate, e.TaxDeductible, e.PaymentMethod, e.CustomPaymentMethod
	p.BankAccountNumber, p.IBAN, p.SwiftBIC, p.Currency, p.ExchangeRate = e.BankAccountNumber, e.IBAN, e.SwiftBIC, e.Currency, e.ExchangeRate
	p.RoundTotal = e.RoundTotal
	p.VatPriceMode, p.TransferredTaxLiability, p.Lines = e.VatPriceMode, e.TransferredTaxLiability, e.Lines.V
	p.EUPurchase = e.EUPurchase
	p.ReverseChargeCode, p.VATDeductionPercent = e.ReverseChargeCode, copiedDeduction(dc.company, e.VATDeductionPercent)
	p.Tags, err = model.Related[models.Tag](&e, "tags").Pluck[string](ctx, "tags.name")
	return p, err
}

func ExpenseGeneratorValuesOf(g models.ExpenseGenerator, company models.Company) ExpenseGeneratorValues {
	v := ExpenseGeneratorValues{
		Name: g.Name, ContactID: g.ContactID, StartOn: g.StartOn, Draft: g.Draft, DocumentType: g.DocumentType,
		OriginalNumber: g.OriginalNumber, PaymentReference: g.PaymentReference, Description: g.Description,
		LastDayInMonth: g.LastDayInMonth, PeriodCount: g.PeriodCount, PeriodUnit: g.PeriodUnit, EndOn: g.EndOn, Due: g.Due,
		RemindDueDate: g.RemindDueDate, TaxDeductible: g.TaxDeductible, PaymentMethod: g.PaymentMethod,
		CustomPaymentMethod: g.CustomPaymentMethod, BankAccountNumber: g.BankAccountNumber, IBAN: g.IBAN, SwiftBIC: g.SwiftBIC,
		Currency: g.Currency, ExchangeRate: g.ExchangeRate, RoundTotal: g.RoundTotal, VatPriceMode: g.VatPriceMode,
		TransferredTaxLiability: g.TransferredTaxLiability, Lines: g.Lines.V, Active: g.Active, Tags: g.Tags.V,
		ReverseChargeCode: g.ReverseChargeCode, VATDeductionPercent: copiedDeduction(company, g.VATDeductionPercent), EUPurchase: g.EUPurchase,
	}
	if v.Tags == nil {
		v.Tags = []string{}
	}
	return v
}

func expenseGeneratorNameFrom(e models.Expense) string {
	switch {
	case e.Description != nil && *e.Description != "":
		return *e.Description
	case e.Supplier != nil && e.Supplier.V.Name != "":
		return e.Supplier.V.Name
	case e.Number != nil:
		return *e.Number
	}
	return ""
}
