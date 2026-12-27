package actions

import (
	"cmp"
	"context"

	"github.com/invopop/gobl/cal"
	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/money"
)

type ExpensePrefillQuery struct {
	DuplicateOf int64 `json:"duplicate_of,omitempty"`
	ContactID   int64 `json:"contact_id,omitempty"`
	InboxFileID int64 `json:"inbox_file_id,omitempty"`
	FileID      int64 `json:"file_id,omitempty"`
}

type ExpenseValues struct {
	ContactID               *int64                     `json:"contact_id"`
	Number                  *string                    `json:"number"`
	NumberSeriesID          *int64                     `json:"number_series_id"`
	DocumentType            models.ExpenseDocumentType `json:"document_type"`
	OriginalNumber          *string                    `json:"original_number"`
	PaymentReference        *string                    `json:"payment_reference"`
	Description             *string                    `json:"description"`
	IssuedOn                date.Date                  `json:"issued_on"`
	ReceivedOn              *date.Date                 `json:"received_on"`
	TaxableFulfillmentDue   *date.Date                 `json:"taxable_fulfillment_due"`
	DueOn                   *date.Date                 `json:"due_on"`
	PaymentMethod           models.PaymentMethod       `json:"payment_method"`
	CustomPaymentMethod     *string                    `json:"custom_payment_method"`
	RemindDueDate           bool                       `json:"remind_due_date"`
	IncomeTaxCost           *numeric.Decimal           `json:"income_tax_cost,omitempty"`
	TaxDeductible           bool                       `json:"tax_deductible"`
	BankAccountNumber       *string                    `json:"bank_account_number"`
	IBAN                    *string                    `json:"iban"`
	SwiftBIC                *string                    `json:"swift_bic"`
	Currency                string                     `json:"currency"`
	ExchangeRate            numeric.Decimal            `json:"exchange_rate"`
	RoundTotal              bool                       `json:"round_total"`
	VatPriceMode            models.VatPriceMode        `json:"vat_price_mode"`
	TransferredTaxLiability bool                       `json:"transferred_tax_liability"`
	ReverseChargeCode       *string                    `json:"reverse_charge_code,omitempty"`
	EUPurchase              models.EUPurchase          `json:"eu_purchase,omitzero"`
	VATSpecialService       bool                       `json:"vat_special_service,omitempty"`
	VATCarLimit             bool                       `json:"vat_car_limit,omitempty"`
	VATCarUsedOn            *date.Date                 `json:"vat_car_used_on,omitempty"`
	VATCoefficient          *int                       `json:"vat_coefficient,omitempty"`
	VATDeductionPercent     *int                       `json:"vat_deduction_percent,omitempty"`
	PrivateNote             *string                    `json:"private_note"`
	Lines                   []models.DocumentLine      `json:"lines"`
	Tags                    []string                   `json:"tags"`
	Attachments             []models.FileRef           `json:"attachments"`
	InboxFileID             *int64                     `json:"inbox_file_id"`
}

type IsdocTotals struct {
	Currency string           `json:"currency"`
	Total    *numeric.Decimal `json:"total"`
	VatTotal *numeric.Decimal `json:"vat_total"`
}

type ExpensePrefill struct {
	SuggestedSupplier *ContactForm `json:"suggested_supplier"`
	ExpenseValues
	DuplicateNumber *string           `json:"duplicate_number"`
	InboxFile       *models.InboxFile `json:"inbox_file"`
	Isdoc           *IsdocTotals      `json:"isdoc"`
}

func copiedDeduction(company models.Company, percent *int) *int {
	if percent != nil && !company.VatPayer() && !CapabilitiesFor(company.Country).VATReportingFields {
		return nil
	}
	return percent
}

func ExpenseForEdit(e models.Expense, company models.Company) models.Expense {
	if e.Draft {
		e.VATDeductionPercent = copiedDeduction(company, e.VATDeductionPercent)
		if !company.VatPayer() {
			e.VATCoefficient = nil
		}
	}
	return e
}

func ExpensePrefillOf(ctx context.Context, accountID int64, q ExpensePrefillQuery) (ExpensePrefill, error) {
	if q.DuplicateOf != 0 {
		src, err := Find[models.Expense](ctx, accountID, q.DuplicateOf)
		if err != nil {
			return ExpensePrefill{}, err
		}
		v := expenseValuesOf(src)
		v.EUPurchase = models.EUUnclassified
		if v.VATDeductionPercent != nil || v.VATCoefficient != nil {
			company, err := CompanyOf(ctx, accountID)
			if err != nil {
				return ExpensePrefill{}, err
			}
			v.VATDeductionPercent = copiedDeduction(company, v.VATDeductionPercent)
			if !company.VatPayer() {
				v.VATCoefficient = nil
			}
		}
		v.VATSpecialService = false
		v.VATCarUsedOn = nil
		v.VATCarLimit = false
		v.Number, v.PrivateNote, v.Attachments = nil, nil, []models.FileRef{}
		if v.Tags, err = expenseTagNames(ctx, src.ID); err != nil {
			return ExpensePrefill{}, err
		}
		return prefilled(ctx, accountID, q, ExpensePrefill{ExpenseValues: v, DuplicateNumber: src.Number})
	}

	dc, err := formContextOf(ctx, accountID)
	if err != nil {
		return ExpensePrefill{}, err
	}
	defaults := dc.settings
	rate, err := initialDocumentRate(ctx, accountID, dc.local, defaults.Currency)
	if err != nil {
		return ExpensePrefill{}, err
	}
	today := models.Today(ctx)
	due := today.AddDays(defaults.Due)
	p := ExpensePrefill{ExpenseValues: ExpenseValues{
		DocumentType: models.ExpenseTypeInvoice, IssuedOn: today, ReceivedOn: &today, TaxableFulfillmentDue: &today, DueOn: &due,
		PaymentMethod: models.PaymentMethodBank, RemindDueDate: true, TaxDeductible: true, Currency: defaults.Currency,
		ExchangeRate: rate, VatPriceMode: defaults.VatPriceMode,
		Lines:       []models.DocumentLine{{Quantity: numeric.FromInt(1), VatRate: defaults.DefaultVatRate.Percent()}},
		Tags:        []string{},
		Attachments: []models.FileRef{},
	}}
	if q.ContactID != 0 {
		p.ContactID = &q.ContactID
	}
	return prefilled(ctx, accountID, q, p)
}

func prefilled(ctx context.Context, accountID int64, q ExpensePrefillQuery, p ExpensePrefill) (ExpensePrefill, error) {
	var inbox InboxPrefill
	var err error
	switch {
	case q.InboxFileID != 0:
		inbox, err = PrefillFromInbox(ctx, accountID, q.InboxFileID)
		if err != nil {
			return ExpensePrefill{}, err
		}
		file := inbox.File.Inbox(StructuredSuffix(ctx, accountID))
		p.InboxFile, p.InboxFileID = &file, &file.ID
	case q.FileID != 0:
		inbox, err = PrefillFromUpload(ctx, accountID, q.FileID)
		if err != nil {
			return ExpensePrefill{}, err
		}
	default:
		return p, nil
	}
	doc := inbox.Invoice
	if doc == nil {
		return p, nil
	}
	p.Isdoc = &IsdocTotals{Currency: doc.Currency}
	if doc.Total != nil {
		p.Isdoc.Total = new(money.FromAmount(*doc.Total))
	}
	if doc.VatTotal != nil {
		p.Isdoc.VatTotal = new(money.FromAmount(*doc.VatTotal))
	}
	p.DocumentType, p.VatPriceMode = models.ExpenseTypeInvoice, models.VatPriceWithoutVat
	if inbox.ContactID != nil {
		p.ContactID = inbox.ContactID
	} else if supplier := doc.Supplier; supplier != nil && supplier.Name != "" {
		country := ValueOr(supplier.Country, currentCountry(ctx))
		p.SuggestedSupplier = &ContactForm{
			Type: models.ContactSupplier, Name: supplier.Name, Identities: receivedIdentities(country, supplier.RegistrationNo), VatNo: supplier.VatNo,
			Street: supplier.Street, City: supplier.City, Zip: supplier.Zip, Country: country,
		}
	}
	p.OriginalNumber, p.PaymentReference = cmp.Or(doc.Number, p.OriginalNumber), cmp.Or(doc.PaymentReference, p.PaymentReference)
	if issuedOn := receivedDate(doc.IssuedOn); issuedOn != nil {
		p.IssuedOn, p.TaxableFulfillmentDue = *issuedOn, issuedOn
	}
	p.TaxableFulfillmentDue, p.DueOn = cmp.Or(receivedDate(doc.TaxableFulfillmentDue), p.TaxableFulfillmentDue), cmp.Or(receivedDate(doc.DueOn), p.DueOn)
	p.Currency, p.ExchangeRate = doc.Currency, money.FromAmount(doc.ExchangeRate)
	p.BankAccountNumber, p.IBAN, p.SwiftBIC = cmp.Or(doc.BankAccountNumber, p.BankAccountNumber), cmp.Or(doc.IBAN, p.IBAN), cmp.Or(doc.SwiftBIC, p.SwiftBIC)
	if len(doc.Lines) > 0 {
		p.Lines = make([]models.DocumentLine, 0, len(doc.Lines))
		for _, line := range doc.Lines {
			p.Lines = append(p.Lines, models.DocumentLine{
				OutsideVAT: line.OutsideVAT, Name: line.Name, UnitName: line.UnitName, Quantity: money.FromAmount(line.Quantity),
				UnitPrice: money.FromAmount(line.UnitPrice), VatRate: money.FromAmount(line.VatRate),
			})
		}
	}
	return p, nil
}

func receivedDate(d *cal.Date) *date.Date {
	if d == nil {
		return nil
	}
	day := date.Of(d.Time())
	return &day
}

func expenseTagNames(ctx context.Context, id int64) ([]string, error) {
	tags, err := ExpenseTagsOf(ctx, id)
	return tagNames(tags[id]), err
}

func ExpenseValuesOf(d ExpenseDetail) ExpenseValues {
	v := expenseValuesOf(d.Expense)
	v.Attachments, v.Tags = d.Attachments, tagNames(d.Tags)
	return v
}

func expenseValuesOf(e models.Expense) ExpenseValues {
	return ExpenseValues{
		ContactID: e.ContactID, Number: e.Number, NumberSeriesID: e.NumberSeriesID, DocumentType: e.DocumentType,
		OriginalNumber: e.OriginalNumber, PaymentReference: e.PaymentReference, Description: e.Description,
		IssuedOn: e.IssuedOn, ReceivedOn: e.ReceivedOn, TaxableFulfillmentDue: e.TaxableFulfillmentDue, DueOn: e.DueOn,
		PaymentMethod: e.PaymentMethod, CustomPaymentMethod: e.CustomPaymentMethod, RemindDueDate: e.RemindDueDate,
		TaxDeductible: e.TaxDeductible, IncomeTaxCost: e.IncomeTaxCost, BankAccountNumber: e.BankAccountNumber, IBAN: e.IBAN, SwiftBIC: e.SwiftBIC,
		Currency: e.Currency, ExchangeRate: e.ExchangeRate, RoundTotal: e.RoundTotal, VatPriceMode: e.VatPriceMode,
		TransferredTaxLiability: e.TransferredTaxLiability, ReverseChargeCode: e.ReverseChargeCode, VATDeductionPercent: e.VATDeductionPercent, VATCarLimit: e.VATCarLimit, VATCarUsedOn: e.VATCarUsedOn, VATCoefficient: e.VATCoefficient, EUPurchase: e.EUPurchase, VATSpecialService: e.VATSpecialService, PrivateNote: e.PrivateNote, Lines: e.Lines.V, Tags: []string{},
	}
}
