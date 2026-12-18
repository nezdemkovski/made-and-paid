package actions

import (
	"context"
	"slices"

	"go.laravel.com/date"

	"app/models"
)

type GeneratorPrefillQuery struct {
	From      int64 `json:"from,omitempty"`
	Recurring bool  `json:"recurring,omitempty"`
}

type GeneratorValues struct {
	InvoiceValues
	Name                    string                `json:"name"`
	Recurring               bool                  `json:"recurring"`
	StartOn                 date.Date             `json:"start_on"`
	PeriodUnit              models.RecurrenceUnit `json:"period_unit"`
	PeriodCount             int                   `json:"period_count"`
	LastDayInMonth          bool                  `json:"last_day_in_month"`
	EndOn                   *date.Date            `json:"end_on"`
	SendEmail               bool                  `json:"send_email"`
	TaxDateAtEndOfLastMonth bool                  `json:"tax_date_at_end_of_last_month"`
}

func GeneratorPrefillOf(ctx context.Context, accountID int64, q GeneratorPrefillQuery) (GeneratorValues, error) {
	p, err := InvoicePrefillOf(ctx, accountID, InvoicePrefillQuery{From: q.From})
	if err != nil {
		return GeneratorValues{}, err
	}
	v := GeneratorValues{
		InvoiceValues: p.InvoiceValues, Recurring: q.Recurring, StartOn: p.IssuedOn,
		PeriodUnit: models.RecurrenceMonth, PeriodCount: 1,
	}
	v.PaymentReference, v.ProformaID, v.Settlement, v.CorrectedInvoiceID, v.Tags = nil, nil, false, nil, []string{}
	if q.From != 0 && v.ContactID != nil {
		c, err := Find[models.Contact](ctx, accountID, *v.ContactID)
		if err != nil {
			return GeneratorValues{}, err
		}
		if !c.Archived && slices.Contains([]models.ContactType{models.ContactCustomer, models.ContactBoth}, c.Type) {
			v.Name = c.Name
		}
	}
	return v, nil
}

func GeneratorValuesOf(ctx context.Context, g models.Generator) GeneratorValues {
	start := models.Today(ctx)
	if g.StartOn != nil {
		start = *g.StartOn
	}
	v := generatorInvoiceValues(g)
	v.IssuedOn = start
	return GeneratorValues{
		InvoiceValues: v,
		Name:          g.Name, Recurring: g.Recurring, StartOn: start, PeriodUnit: g.PeriodUnit, PeriodCount: g.PeriodCount,
		LastDayInMonth: g.LastDayInMonth, EndOn: g.EndOn, SendEmail: g.SendEmail, TaxDateAtEndOfLastMonth: g.TaxDateAtEndOfLastMonth,
	}
}

func generatorInvoiceValues(g models.Generator) InvoiceValues {
	return InvoiceValues{
		ContactID: g.ContactID, DocumentType: g.DocumentType, Due: g.Due, PaymentMethod: g.PaymentMethod,
		CustomPaymentMethod: g.CustomPaymentMethod, HideBankAccount: g.HideBankAccount, Currency: g.Currency,
		ExchangeRate: g.ExchangeRate, Language: g.Language, BankAccountID: g.BankAccountID, IbanVisibility: g.IbanVisibility,
		OrderNumber: g.OrderNumber, Theme: g.Theme, ShowAlreadyPaidNote: g.ShowAlreadyPaidNote, Fiscalization: g.Fiscalization, Note: g.Note,
		FooterNote: g.FooterNote, RoundTotal: g.RoundTotal, VatPriceMode: g.VatPriceMode,
		TransferredTaxLiability: g.TransferredTaxLiability, ReverseChargeCode: g.ReverseChargeCode, Lines: g.Lines.V, ProformaFollowup: models.FollowupFinalInvoicePaid,
		TaxDocumentIDs: []int64{}, Tags: []string{}, Attachments: []models.FileRef{},
	}
}
