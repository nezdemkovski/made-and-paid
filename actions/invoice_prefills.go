package actions

import (
	"context"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/urls"

	"app/models"
	"app/support/recurrence"
	"app/support/tax/reports"
)

type InvoicePrefillQuery struct {
	ContactID    int64 `json:"contact_id,omitempty"`
	Proforma     bool  `json:"proforma,omitempty"`
	From         int64 `json:"from,omitempty"`
	ProformaID   int64 `json:"proforma_id,omitempty"`
	Settlement   bool  `json:"settlement,omitempty"`
	CorrectionOf int64 `json:"correction_of,omitempty"`
	EstimateID   int64 `json:"estimate_id,omitempty"`
	GeneratorID  int64 `json:"generator_id,omitempty"`
}

type NewInvoiceKind string

const (
	NewInvoiceKindInvoice    NewInvoiceKind = "invoice"
	NewInvoiceKindProforma   NewInvoiceKind = "proforma"
	NewInvoiceKindSettlement NewInvoiceKind = "settlement"
)

func InvoiceKindLinksOf(ctx context.Context, q InvoicePrefillQuery) (map[NewInvoiceKind]string, error) {
	var kept []any
	for _, p := range []struct {
		name string
		id   int64
	}{{"contact_id", q.ContactID}, {"from", q.From}, {"estimate_id", q.EstimateID}, {"generator_id", q.GeneratorID}} {
		if p.id != 0 {
			kept = append(kept, p.name, p.id)
		}
	}
	links := map[NewInvoiceKind]string{}
	for kind, flag := range map[NewInvoiceKind]string{NewInvoiceKindInvoice: "", NewInvoiceKindProforma: "proforma", NewInvoiceKindSettlement: "settlement"} {
		params := slices.Clone(kept)
		if flag != "" {
			params = append(params, flag, true)
		}
		link, err := urls.Route(ctx, "invoices.create", params...)
		if err != nil {
			return nil, err
		}
		links[kind] = link
	}
	return links, nil
}

type InvoiceValues struct {
	ContactID               *int64                  `json:"contact_id"`
	DocumentType            models.DocumentType     `json:"document_type"`
	Number                  *string                 `json:"number"`
	NumberSeriesID          *int64                  `json:"number_series_id"`
	IssuedOn                date.Date               `json:"issued_on"`
	TaxableFulfillmentDue   *date.Date              `json:"taxable_fulfillment_due"`
	Due                     int                     `json:"due"`
	DueOn                   *date.Date              `json:"due_on"`
	PaymentMethod           models.PaymentMethod    `json:"payment_method"`
	CustomPaymentMethod     *string                 `json:"custom_payment_method"`
	HideBankAccount         bool                    `json:"hide_bank_account"`
	Currency                string                  `json:"currency"`
	ExchangeRate            numeric.Decimal         `json:"exchange_rate"`
	Language                models.Language         `json:"language"`
	BankAccountID           *int64                  `json:"bank_account_id"`
	IbanVisibility          models.IbanVisibility   `json:"iban_visibility"`
	OrderNumber             *string                 `json:"order_number"`
	PaymentReference        *string                 `json:"payment_reference"`
	Theme                   models.Theme            `json:"theme"`
	ShowAlreadyPaidNote     bool                    `json:"show_already_paid_note"`
	Fiscalization           bool                    `json:"fiscalization"`
	Note                    *string                 `json:"note"`
	FooterNote              *string                 `json:"footer_note"`
	RoundTotal              bool                    `json:"round_total"`
	VatPriceMode            models.VatPriceMode     `json:"vat_price_mode"`
	TransferredTaxLiability bool                    `json:"transferred_tax_liability"`
	VATDomesticRC           bool                    `json:"vat_domestic_rc,omitempty"`
	VATSupplyCount          *int                    `json:"vat_supply_count,omitempty"`
	VATAdjustmentNotifiedOn *date.Date              `json:"vat_adjustment_notified_on,omitempty"`
	VATTurnoverClass        *reports.TurnoverClass  `json:"vat_turnover_class,omitempty"`
	VATTurnoverAmount       *numeric.Decimal        `json:"vat_turnover_amount,omitempty"`
	ReverseChargeCode       *string                 `json:"reverse_charge_code,omitempty"`
	Lines                   []models.DocumentLine   `json:"lines"`
	ProformaFollowup        models.ProformaFollowup `json:"proforma_followup"`
	ProformaID              *int64                  `json:"proforma_id"`
	Settlement              bool                    `json:"settlement"`
	TaxDocumentIDs          []int64                 `json:"tax_document_ids"`
	CorrectedInvoiceID      *int64                  `json:"corrected_invoice_id"`
	EstimateID              *int64                  `json:"estimate_id"`
	GeneratorID             *int64                  `json:"generator_id"`
	Tags                    []string                `json:"tags"`
	Attachments             []models.FileRef        `json:"attachments"`
}

type InvoicePrefill struct {
	InvoiceValues
	ProformaNumber  *string `json:"proforma_number"`
	CorrectedNumber *string `json:"corrected_number"`
}

func InvoicePrefillOf(ctx context.Context, accountID int64, q InvoicePrefillQuery) (InvoicePrefill, error) {
	dc, err := formContextOf(ctx, accountID)
	if err != nil {
		return InvoicePrefill{}, err
	}
	defaults := dc.settings
	look, err := AppearanceOf(ctx, accountID)
	if err != nil {
		return InvoicePrefill{}, err
	}

	rate, err := initialDocumentRate(ctx, accountID, dc.local, defaults.Currency)
	if err != nil {
		return InvoicePrefill{}, err
	}
	today := models.Today(ctx)
	line := models.DocumentLine{Quantity: numeric.FromInt(1)}
	if defaults.UnitName != nil {
		line.UnitName = *defaults.UnitName
	}
	if dc.company.VatPayer() {
		line.VatRate = defaults.DefaultVatRate.Percent()
	}
	p := InvoicePrefill{InvoiceValues: InvoiceValues{
		DocumentType: models.DocumentTypeInvoice, IssuedOn: today, TaxableFulfillmentDue: &today, Due: defaults.Due,
		PaymentMethod: defaults.PaymentMethod, CustomPaymentMethod: defaults.CustomPaymentMethod,
		Currency: defaults.Currency, ExchangeRate: rate, Language: defaults.Language,
		IbanVisibility: models.IbanAutomatically, Theme: look.Theme, Note: defaults.InvoiceNote, FooterNote: defaults.FooterNote,
		RoundTotal: defaults.RoundTotal, VatPriceMode: defaults.VatPriceMode, Lines: []models.DocumentLine{line},
		ProformaFollowup: models.FollowupFinalInvoicePaid, TaxDocumentIDs: []int64{}, Tags: []string{},
		Attachments: []models.FileRef{},
	}}

	sourceID := q.From
	if sourceID == 0 {
		sourceID = q.ProformaID
	}
	if sourceID == 0 {
		sourceID = q.CorrectionOf
	}
	var src models.Invoice
	if sourceID != 0 {
		src, err = Find[models.Invoice](ctx, accountID, sourceID)
		if err != nil {
			return InvoicePrefill{}, err
		}
		tags, err := model.Related[models.Tag](&src, "tags").Pluck[string](ctx, "tags.name")
		if err != nil {
			return InvoicePrefill{}, err
		}
		lines := p.Lines
		p.InvoiceValues = invoiceValuesOf(src)
		p.VATTurnoverClass, p.VATTurnoverAmount = nil, nil
		p.VATSupplyCount, p.VATDomesticRC, p.VATAdjustmentNotifiedOn = nil, false, nil
		p.Number, p.PaymentReference, p.IssuedOn, p.TaxableFulfillmentDue = nil, nil, today, &today
		p.ProformaFollowup, p.ProformaID, p.CorrectedInvoiceID = models.FollowupFinalInvoicePaid, nil, nil
		p.EstimateID, p.GeneratorID, p.Tags = nil, nil, tags
		if len(p.Lines) == 0 {
			p.Lines = lines
		}
	}
	if q.GeneratorID != 0 {
		g, err := Find[models.Generator](ctx, accountID, q.GeneratorID)
		if err != nil {
			return InvoicePrefill{}, err
		}
		lines := p.Lines
		p.InvoiceValues = generatorInvoiceValues(g)
		p.GeneratorID, p.IssuedOn, p.TaxableFulfillmentDue, p.Lines = &g.ID, today, &today, lines
		if len(g.Lines.V) > 0 {
			p.Lines = recurrence.FillLineVariables(g.Lines.V, today)
		}
	}
	if q.GeneratorID == 0 && CapabilitiesFor(dc.company.Country).Fiscalization == FiscalizationEET {
		fiscalization, err := formFiscalizationDefault(ctx, accountID)
		if err != nil {
			return InvoicePrefill{}, err
		}
		p.Fiscalization = ValueOr(fiscalization, false)
	}
	if q.ContactID != 0 {
		p.ContactID = &q.ContactID
		if sourceID == 0 && q.GeneratorID == 0 && q.EstimateID == 0 {
			p.Language, err = contactDocumentLanguage(ctx, accountID, q.ContactID, defaults.Language)
			if err != nil {
				return InvoicePrefill{}, err
			}
		}
	}
	if q.EstimateID != 0 {
		e, err := Find[models.Estimate](ctx, accountID, q.EstimateID)
		if err != nil {
			return InvoicePrefill{}, err
		}
		p.EstimateID, p.ContactID, p.Currency, p.ExchangeRate, p.Language = &e.ID, e.ContactID, e.Currency, e.ExchangeRate, e.Language
		p.OrderNumber, p.Note, p.FooterNote, p.RoundTotal, p.VatPriceMode = e.OrderNumber, e.Note, e.FooterNote, e.RoundTotal, e.VatPriceMode
		p.Lines = e.Lines.V
	}
	if q.Proforma {
		p.DocumentType = models.DocumentTypeProforma
	}
	if q.ProformaID != 0 {
		p.Fiscalization = false
		p.DocumentType, p.ProformaID, p.ProformaNumber, p.PaymentReference, p.NumberSeriesID = models.DocumentTypeInvoice, &src.ID, src.Number, src.PaymentReference, nil
	}
	if q.Settlement {
		p.Fiscalization = false
		p.Settlement, p.DocumentType = true, models.DocumentTypeInvoice
	}
	if q.CorrectionOf != 0 {
		p.DocumentType, p.CorrectedInvoiceID, p.CorrectedNumber, p.PaymentReference, p.NumberSeriesID = models.DocumentTypeCorrection, &src.ID, src.Number, src.PaymentReference, nil
		p.Note, p.Lines = nil, make([]models.DocumentLine, 0, len(src.Lines.V))
		for _, l := range src.Lines.V {
			l.Quantity = l.Quantity.Neg()
			p.Lines = append(p.Lines, l)
		}
	}
	return p, nil
}

func InvoiceValuesOf(d InvoiceDetail) InvoiceValues {
	v := invoiceValuesOf(d.Invoice)
	if d.DueIsCustom {
		v.DueOn = &d.Invoice.DueOn
	}
	v.Attachments, v.Tags = d.Attachments, tagNames(d.Tags)
	return v
}

func invoiceValuesOf(i models.Invoice) InvoiceValues {
	v := InvoiceValues{
		ContactID: i.ContactID, DocumentType: i.DocumentType, Number: i.Number, NumberSeriesID: i.NumberSeriesID,
		IssuedOn: i.IssuedOn, TaxableFulfillmentDue: i.TaxableFulfillmentDue, Due: i.Due, PaymentMethod: i.PaymentMethod,
		CustomPaymentMethod: i.CustomPaymentMethod, HideBankAccount: i.HideBankAccount, Currency: i.Currency,
		ExchangeRate: i.ExchangeRate, Language: i.Language, BankAccountID: i.BankAccountID, IbanVisibility: i.IbanVisibility,
		OrderNumber: i.OrderNumber, PaymentReference: i.PaymentReference, Theme: i.Theme, ShowAlreadyPaidNote: i.ShowAlreadyPaidNote, Fiscalization: i.Fiscalization,
		Note: i.Note, FooterNote: i.FooterNote, RoundTotal: i.RoundTotal, VatPriceMode: i.VatPriceMode,
		TransferredTaxLiability: i.TransferredTaxLiability, VATTurnoverClass: i.VATTurnoverClass, VATTurnoverAmount: i.VATTurnoverAmount, VATSupplyCount: i.VATSupplyCount, VATAdjustmentNotifiedOn: i.VATAdjustmentNotifiedOn, VATDomesticRC: i.VATDomesticRC, ReverseChargeCode: i.ReverseChargeCode, Lines: i.Lines.V, ProformaFollowup: models.FollowupFinalInvoicePaid,
		ProformaID: i.ProformaID, TaxDocumentIDs: []int64{}, CorrectedInvoiceID: i.CorrectedInvoiceID,
		EstimateID: i.EstimateID, GeneratorID: i.GeneratorID, Tags: []string{}, Attachments: []models.FileRef{},
	}
	if i.ProformaFollowup != nil {
		v.ProformaFollowup = *i.ProformaFollowup
	}
	return v
}
