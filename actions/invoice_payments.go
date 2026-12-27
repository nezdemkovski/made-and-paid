package actions

import (
	"context"
	"errors"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"
	laravelevent "go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/events"
	"app/models"
	"app/support/apierr"
	"app/support/documents"
	taxdocs "app/support/tax/documents"
)

var (
	errAdvanceRate     = apierr.BadRequest("ADVANCE_VAT_RATE_INVALID", "Choose a VAT rate on the proforma that covers this payment").On("advance_vat_rate")
	errSupplyDate      = apierr.BadRequest("PROFORMA_SUPPLY_DATE_INVALID", "A paid final invoice requires a completed supply by the payment date").On("supply_date")
	errDraftUnpaid     = apierr.BadRequest("DRAFT_CANNOT_BE_PAID", "A draft cannot be paid")
	errNegativePayment = apierr.BadRequest("PAYMENT_AMOUNT_INVALID", "The amount must be positive").On("amount")
	errPaymentNotFound = apierr.NotFound("PAYMENT_NOT_FOUND", "Payment not found")
	errPaymentTaxed    = apierr.BadRequest("TAX_DOCUMENT_ALREADY_EXISTS", "The payment already has a tax document")
	errTaxRatesMixed   = apierr.BadRequest("TAX_DOCUMENT_MIXED_RATES", "The proforma has VAT rates with positive and negative totals, so the payment cannot be split into a tax document automatically")
)

type InvoicePaymentForm struct {
	EetTransactionAt   string                                `json:"eet_transaction_at,omitempty"`
	UnspecifiedAdvance bool                                  `json:"unspecified_advance,omitempty"`
	AdvanceVatRate     *numeric.Decimal                      `json:"advance_vat_rate,omitempty"`
	SupplyDate         *date.Date                            `json:"supply_date,omitempty"`
	PaidOn             validation.Sometimes[date.Date]       `json:"paid_on"`
	Amount             validation.Sometimes[numeric.Decimal] `json:"amount"`
	LocalAmount        *numeric.Decimal                      `json:"local_amount,omitempty"`
	MarkAsPaid         *bool                                 `json:"mark_as_paid,omitempty"`
	PaymentReference   *string                               `json:"payment_reference,omitempty"`
	BankAccountID      *int64                                `json:"bank_account_id,omitempty"`
	AccountAmount      *numeric.Decimal                      `json:"account_amount,omitempty"`
	ProformaFollowup   models.ProformaFollowup               `json:"proforma_followup,omitempty"`
	SendThankYou       *bool                                 `json:"send_thank_you,omitempty"`
	SendFinalEmail     *bool                                 `json:"send_invoice_from_proforma_email,omitempty"`
	SendTaxDocEmail    *bool                                 `json:"send_tax_document_email,omitempty"`
	BankMovementID     *int64                                `json:"-"`
}

func (f *InvoicePaymentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PaidOn, rule.Required),
		rule.Field(&f.Amount, rule.Required),
		rule.Field(&f.PaymentReference, paymentReferenceLength),
		rule.Field(&f.ProformaFollowup, rule.In(models.ProformaFollowups...)),
	)
}

func RecordInvoicePayment(ctx context.Context, accountID, id int64, f InvoicePaymentForm) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		i, err := findForUpdate[models.Invoice](ctx, accountID, id)
		if err != nil {
			return err
		}
		return recordPayment(ctx, i, f)
	})
}

func paymentForUpdate(ctx context.Context, accountID, invoiceID, paymentID int64) (models.Invoice, models.InvoicePayment, error) {
	i, err := findForUpdate[models.Invoice](ctx, accountID, invoiceID)
	if err != nil {
		return i, models.InvoicePayment{}, err
	}
	if i.DeletedAt != nil {
		return i, models.InvoicePayment{}, errInvoiceDeleted
	}
	payment, err := model.Query[models.InvoicePayment]().WhereEq("invoice_id", i.ID).WhereEq("id", paymentID).LockForUpdate().First(ctx)
	return i, payment, notFound[models.InvoicePayment](err)
}

func IssuePaymentTaxDocument(ctx context.Context, accountID, invoiceID, paymentID int64) (int64, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		i, payment, err := paymentForUpdate(ctx, accountID, invoiceID, paymentID)
		if err != nil {
			return 0, err
		}
		if payment.TaxDocumentID != nil {
			return 0, errPaymentTaxed
		}
		if !taxableProforma(i) || payment.UnspecifiedAdvance || payment.Amount.Sign() <= 0 {
			return 0, errInvoiceRefused
		}
		if err := assertNoFinalInvoice(ctx, i.ID); err != nil {
			return 0, err
		}
		company, err := CompanyOf(ctx, accountID)
		if err != nil {
			return 0, err
		}
		if !company.VatPayer() {
			return 0, errInvoiceRefused
		}
		id, err := issueTaxDocument(ctx, company, i, payment, nil, "")
		if errors.Is(err, taxdocs.ErrMixedRateSigns) {
			return 0, errTaxRatesMixed
		}
		return id, err
	})
}

func splitsIntoTaxDocument(i models.Invoice, amount numeric.Decimal) bool {
	_, err := documents.SplitPayment(i.Currency, amount, i.VatRows.V)
	return !errors.Is(err, taxdocs.ErrMixedRateSigns)
}

type ProformaPaymentFields struct {
	SupplyDate         bool `json:"supply_date,omitempty"`
	AdvanceVATRate     bool `json:"advance_vat_rate,omitempty"`
	UnspecifiedAdvance bool `json:"unspecified_advance,omitempty"`
}

func proformaPaymentFields(i models.Invoice, company models.Company) map[models.ProformaFollowup]ProformaPaymentFields {
	if i.DocumentType != models.DocumentTypeProforma {
		return nil
	}
	rules := documents.Registry().Profile(company.Country).Invoice
	return map[models.ProformaFollowup]ProformaPaymentFields{
		models.FollowupFinalInvoicePaid: {SupplyDate: true},
		models.FollowupTaxDocument:      {AdvanceVATRate: company.VatPayer()},
		models.FollowupNone:             {UnspecifiedAdvance: rules.UnspecifiedAdvance && company.VatPayer() && taxableProforma(i)},
	}
}

func taxableProforma(i models.Invoice) bool {
	return i.DocumentType == models.DocumentTypeProforma && i.Supplier.V.VatPayer && !i.Draft && i.DeletedAt == nil && i.Status != models.InvoiceCancelled
}

func assertNoFinalInvoice(ctx context.Context, proformaID int64) error {
	has, err := model.Query[models.Invoice]().WhereEq("proforma_id", proformaID).WhereEq("document_type", models.DocumentTypeInvoice).WhereNull("deleted_at").Exists(ctx)
	return errIf(err, has, errHasDocuments)
}

func RemoveInvoicePayment(ctx context.Context, accountID, id, paymentID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		i, payment, err := paymentForUpdate(ctx, accountID, id, paymentID)
		if err != nil {
			return err
		}
		if payment.TaxDocumentID != nil {
			return errHasDocuments
		}
		if i.DocumentType == models.DocumentTypeProforma {
			if err := assertNoFinalInvoice(ctx, i.ID); err != nil {
				return err
			}
		}
		removed, err := removePayment(ctx, invoicePaymentKind, id, paymentID)
		if err != nil {
			return err
		}
		if i.Status == models.InvoicePaid {
			values := db.Values{}
			if removed.Paid.IsZero() || !i.CoveredBy(removed.Paid) {
				values["status"], values["paid_on"] = i.ReopenedStatus(), nil
			} else {
				completed, err := paymentCompletionDate(ctx, invoicePaymentKind, id, i.Payable)
				if err != nil {
					return err
				}
				values["paid_on"] = completed
			}
			if _, err = model.Query[models.Invoice]().WhereEq("id", id).Update(ctx, values); err != nil {
				return err
			}
		}
		return LogEvent(ctx, accountID, models.EventInvoicePaymentRemoved, EventRefs{InvoiceID: &id, ContactID: i.ContactID, RemovedPayments: []PaymentSnapshot{removed.PaymentSnapshot}})
	})
}

func PayInvoice(ctx context.Context, accountID, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		i, err := findForUpdate[models.Invoice](ctx, accountID, id)
		if err != nil {
			return err
		}
		if i.DeletedAt != nil {
			return errInvoiceDeleted
		}
		today := models.Today(ctx)
		related, err := relatedInvoices(ctx, i, today)
		if err != nil {
			return err
		}
		if err := invoiceAllows(i, today, related, func(a models.InvoiceActions) bool { return a.Pay }); err != nil {
			return err
		}
		return recordPaymentAmong(ctx, i, related, InvoicePaymentForm{PaidOn: sent(today), Amount: sent(i.Remaining), MarkAsPaid: new(true)})
	})
}

func UnpayInvoice(ctx context.Context, accountID, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		i, err := findForUpdate[models.Invoice](ctx, accountID, id)
		if err != nil {
			return err
		}
		if i.DeletedAt != nil {
			return errInvoiceDeleted
		}
		if err := assertInvoiceAllows(ctx, i, func(a models.InvoiceActions) bool { return a.Unpay }); err != nil {
			return err
		}
		return clearPayments(ctx, invoicePaymentKind, accountID, id, models.EventInvoicePaymentRemoved, EventRefs{InvoiceID: &id, ContactID: i.ContactID}, db.Values{"status": i.ReopenedStatus()})
	})
}

func recordPayment(ctx context.Context, i models.Invoice, f InvoicePaymentForm) error {
	related, err := relatedInvoices(ctx, i, models.Today(ctx))
	if err != nil {
		return err
	}
	return recordPaymentAmong(ctx, i, related, f)
}

func recordPaymentAmong(ctx context.Context, i models.Invoice, related []models.RelatedInvoice, f InvoicePaymentForm) error {
	accountID, id := i.AccountID, i.ID
	if i.DeletedAt != nil {
		return errInvoiceDeleted
	}
	if i.Draft {
		return errDraftUnpaid
	}
	if err := invoiceAllows(i, models.Today(ctx), related, func(a models.InvoiceActions) bool { return a.RecordPayment }); err != nil {
		return err
	}
	followup := ValueOr(i.ProformaFollowup, f.ProformaFollowup)
	if f.ProformaFollowup != "" {
		followup = f.ProformaFollowup
	}
	if f.EetTransactionAt != "" {
		configured, err := HasEetSettings(ctx, accountID)
		if err != nil {
			return err
		}
		if !configured {
			return apierr.BadRequest("EET_NOT_CONFIGURED", "Set up EET before reporting a payment.").On("eet_transaction_at")
		}
	}
	var company models.Company
	if i.DocumentType == models.DocumentTypeProforma {
		var err error
		company, err = CompanyOf(ctx, accountID)
		if err != nil {
			return err
		}
	}
	fields := proformaPaymentFields(i, company)[followup]
	if f.UnspecifiedAdvance && !fields.UnspecifiedAdvance {
		return apierr.BadRequest("UNSPECIFIED_ADVANCE_INVALID", "An unspecified advance requires a Czech VAT proforma without a follow-up document.").On("unspecified_advance")
	}
	if f.AdvanceVatRate != nil && !fields.AdvanceVATRate {
		return errAdvanceRate
	}
	if f.SupplyDate != nil && (!fields.SupplyDate || f.SupplyDate.IsZero() || f.SupplyDate.After(models.Today(ctx))) {
		return errSupplyDate
	}
	if i.DocumentType == models.DocumentTypeProforma && f.ProformaFollowup != "" {
		if _, err := model.Query[models.Invoice]().WhereEq("id", id).Update(ctx, db.Values{"proforma_followup": f.ProformaFollowup}); err != nil {
			return err
		}
	}
	paidOn := orStored(f.PaidOn, models.Today(ctx))
	value := orStored(f.Amount, i.Remaining)
	if value.Sign() != i.Payable.Sign() || value.Sign() != i.Remaining.Sign() {
		return apierr.BadRequest("PAYMENT_AMOUNT_INVALID", "The payment must follow the direction of the outstanding balance").On("amount")
	}

	reference := i.PaymentReference
	if f.PaymentReference != nil {
		reference = f.PaymentReference
	}
	bank := f.BankAccountID
	if bank == nil {
		bank = i.BankAccountID
	}
	amounts, err := paymentAmountsOf(ctx, accountID, paymentInput{
		Currency: i.Currency, Rate: i.ExchangeRate, PaidOn: paidOn, Amount: value, Own: i.BankAccountID, Bank: bank, AccountAmount: f.AccountAmount, LocalAmount: f.LocalAmount,
	})
	if err != nil {
		return err
	}
	payment, err := bookPayment(ctx, invoicePaymentKind, accountID, id, i.ContactID, f.BankMovementID, db.Values{
		"unspecified_advance": f.UnspecifiedAdvance,
		"paid_on":             paidOn, "amount": amounts.Document, "payment_reference": reference, "bank_account_id": bank, "account_amount": amounts.Bank, "local_amount": amounts.Local,
		"rate_provider": amounts.RateProvider, "rate_published_on": amounts.RatePublishedOn, "units_per_euro": amounts.UnitsPerEuro,
	})
	if err != nil {
		return err
	}
	paymentID, paid := payment.ID, payment.Paid

	full := i.CoveredBy(paid)
	if f.MarkAsPaid != nil {
		full = *f.MarkAsPaid
	}
	if full {
		completed, err := paymentCompletionDate(ctx, invoicePaymentKind, id, i.Payable)
		if err != nil {
			return err
		}
		if _, err := model.Query[models.Invoice]().WhereEq("id", id).Update(ctx, db.Values{"status": models.InvoicePaid, "paid_on": completed}); err != nil {
			return err
		}
	}
	event, amount := models.EventInvoicePaymentAdded, value.String()
	if full {
		event = models.EventInvoicePaid
	}
	if err := LogEvent(ctx, accountID, event, EventRefs{InvoiceID: &id, ContactID: i.ContactID, Detail: &amount, Payment: &payment.PaymentSnapshot}); err != nil {
		return err
	}
	paidEvent := events.InvoicePaid{
		PaymentID: paymentID,
		AccountID: accountID, InvoiceID: id, Paid: full, ThankYou: f.SendThankYou, InvoiceFromProforma: f.SendFinalEmail,
		TaxDocument: f.SendTaxDocEmail,
	}
	if i.DocumentType == models.DocumentTypeProforma {
		received := models.InvoicePayment{ID: paymentID, InvoiceID: id, PaidOn: paidOn, Amount: value, PaymentReference: reference}
		if paidEvent.FinalInvoiceID, paidEvent.TaxDocumentID, err = proformaFollowups(ctx, company, received, f); err != nil {
			return err
		}
		if full && paidEvent.FinalInvoiceID == nil {
			key := "proforma-paid:" + strconv.FormatInt(id, 10) + ":" + strconv.FormatInt(paymentID, 10)
			if err := raiseTodo(ctx, accountID, models.TodoProformaPaid, key, todoRefs{invoiceID: &id}); err != nil {
				return err
			}
		}
	}
	if f.EetTransactionAt != "" && paidEvent.TaxDocumentID == nil {
		if i.DocumentType != models.DocumentTypeInvoice || value.Cmp(i.Payable) != 0 || i.Remaining.Cmp(i.Payable) != 0 {
			return apierr.BadRequest("EET_PAYMENT_SCOPE", "Report a single full balance or an advance with its own tax document.").On("eet_transaction_at")
		}
		if _, err := model.Query[models.Invoice]().WhereEq("account_id", accountID).WhereEq("id", id).Update(ctx, db.Values{"fiscalization": true}); err != nil {
			return err
		}
		if err := recordEetSale(ctx, accountID, id, f.EetTransactionAt); err != nil {
			return err
		}
	}
	return laravelevent.Dispatch(ctx, paidEvent)
}

func proformaDocumentRate(issuer string, saved numeric.Decimal, quote *numeric.Decimal) *numeric.Decimal {
	if quote == nil && !CapabilitiesFor(issuer).HasDocumentRates() {
		return &saved
	}
	return quote
}

func issueTaxDocument(ctx context.Context, company models.Company, p models.Invoice, payment models.InvoicePayment, selected *numeric.Decimal, transactionAt string) (int64, error) {
	issuedOn := payment.PaidOn
	if documents.Registry().Profile(company.Country).Invoice.IssueAdvancesToday {
		issuedOn = models.Today(ctx)
	}
	if len(p.VatRows.V) > 1 || selected != nil {
		previous, err := activeTaxDocuments(p.AccountID).WhereEq("proforma_id", p.ID).Select("vat_rows").Get[models.Invoice](ctx)
		if err != nil {
			return 0, err
		}
		rows, ok := documents.RemainingAdvanceBands(p.VatRows.V, previous, selected, payment.Amount)
		if !ok {
			return 0, errAdvanceRate
		}
		p.VatRows.V = rows
	}
	f, err := taxDocumentForm(ctx, p, payment.Amount, payment.PaidOn, payment.PaymentReference)
	if err != nil {
		return 0, err
	}
	rate, err := documentQuote(ctx, p.AccountID, CountryCurrency(company.Country), p.Currency, &payment.PaidOn)
	if errors.Is(err, errExchangeRateUnavailable) {
		rate, err = ExchangeRateLookup{}, nil
	}
	if err != nil {
		return 0, err
	}
	f.ExchangeRate = proformaDocumentRate(company.Country, p.ExchangeRate, rate.Rate)
	if f.ExchangeRate == nil {
		return 0, apierr.BadRequest("TAX_DOCUMENT_EXCHANGE_RATE_REQUIRED", "No exchange rate for the payment date. Set a fixed rate or try again later.")
	}
	f.EetTransactionAt = transactionAt
	f.Fiscalization = new(transactionAt != "")
	f.IssuedOn = issuedOn
	f.DueOn = &issuedOn
	id, err := insertInvoice(ctx, p.AccountID, f, db.Values{"status": models.InvoicePaid, "paid_on": payment.PaidOn, "paid_amount": payment.Amount}, invoiceCreated)
	if err != nil {
		return 0, err
	}
	_, err = model.Query[models.InvoicePayment]().WhereEq("invoice_id", p.ID).WhereEq("id", payment.ID).Update(ctx, db.Values{"tax_document_id": id})
	return id, err
}

func proformaFollowups(ctx context.Context, company models.Company, payment models.InvoicePayment, options InvoicePaymentForm) (finalID, taxDocumentID *int64, err error) {
	accountID := company.AccountID
	p, err := Find[models.Invoice](ctx, accountID, payment.InvoiceID)
	if err != nil || p.DocumentType != models.DocumentTypeProforma || p.ProformaFollowup == nil {
		return nil, nil, err
	}
	if options.SupplyDate != nil && (p.Status != models.InvoicePaid || p.PaidOn == nil || options.SupplyDate.After(*p.PaidOn)) {
		return nil, nil, errSupplyDate
	}
	if *p.ProformaFollowup == models.FollowupTaxDocument && company.VatPayer() {
		id, err := issueTaxDocument(ctx, company, p, payment, options.AdvanceVatRate, options.EetTransactionAt)
		if err != nil && !errors.Is(err, taxdocs.ErrMixedRateSigns) {
			return nil, nil, err
		}
		if err == nil {
			taxDocumentID = &id
		}
	}
	if p.Status == models.InvoicePaid && p.PaidOn != nil && *p.ProformaFollowup == models.FollowupFinalInvoicePaid {
		final := finalInvoiceForm(p, *p.PaidOn)
		if options.SupplyDate != nil || company.VatPayer() && documents.Registry().Profile(company.Country).Invoice.IssueAdvancesToday {
			supply := options.SupplyDate
			if supply == nil {
				supply = p.PaidOn
			}
			final = finalInvoiceForm(p, models.Today(ctx))
			final.TaxableFulfillmentDue = sent(supply)
			quote, err := documentQuote(ctx, accountID, CountryCurrency(company.Country), p.Currency, supply)
			if err != nil {
				return nil, nil, err
			}
			final.ExchangeRate = proformaDocumentRate(company.Country, p.ExchangeRate, quote.Rate)
		}
		id, err := insertInvoice(ctx, accountID, final, db.Values{"status": models.InvoicePaid, "paid_on": *p.PaidOn}, invoiceCreated)
		if err != nil {
			return nil, nil, err
		}
		finalID = &id
	}
	return finalID, taxDocumentID, nil
}

func fromProforma(p models.Invoice) InvoiceForm {
	f := invoiceFormOf(p)
	f.DocumentType, f.Due, f.ShowAlreadyPaidNote = "", nil, nil
	f.PaymentReference, f.ProformaID = sent(p.PaymentReference), &p.ID
	return f
}

func onTheDay(f InvoiceForm, day date.Date) InvoiceForm {
	zero := 0
	f.IssuedOn, f.TaxableFulfillmentDue, f.Due, f.DueOn = day, sent(&day), &zero, &day
	return f
}

func finalInvoiceForm(p models.Invoice, paidOn date.Date) InvoiceForm {
	f := onTheDay(fromProforma(p), paidOn)
	f.DocumentType = models.DocumentTypeInvoice
	return f
}

func taxDocumentForm(ctx context.Context, p models.Invoice, amount numeric.Decimal, paidOn date.Date, paymentReference *string) (InvoiceForm, error) {
	parts, err := documents.SplitPayment(p.Currency, amount, p.VatRows.V)
	if err != nil {
		return InvoiceForm{}, err
	}
	name := documents.TaxDocumentLine(ctx, p, paidOn, paymentReference)
	lines := make([]models.DocumentLine, 0, len(parts))
	for _, part := range parts {
		lines = append(lines, models.DocumentLine{Name: name, Quantity: numeric.FromInt(1), UnitPrice: part.Amount, VatRate: part.Rate})
	}
	f := onTheDay(fromProforma(p), paidOn)
	no := false
	f.DocumentType, f.Lines, f.VatPriceMode, f.RoundTotal, f.Note = models.DocumentTypeTaxDocument, lines, models.VatPriceFromTotalWithVat, &no, sent[*string](nil)
	return f, nil
}
