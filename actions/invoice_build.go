package actions

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/l10n"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"

	"app/models"
	"app/support/apierr"
	"app/support/documents"
	"app/support/numbering"
	"app/support/tax/countries/cz/vat"
	"app/support/tax/countries/de"
	"app/support/tax/country"
	"app/support/tax/reports"
)

var (
	errClientRequired = apierr.BadRequest("CLIENT_REQUIRED", "Choose a client").On("contact_id")
	errClientNotFound = apierr.BadRequest("CLIENT_NOT_FOUND", "Client not found").On("contact_id")
)

type BuiltInvoice struct {
	documents.Totals
	Correction   *models.Invoice
	DocumentType models.DocumentType
	Draft        bool
	DueOn        date.Date
	Reverse      bool
	SupplyNote   country.SupplyNote
	Advances     []models.InvoiceAdvance
	EstimateID   *int64
	values       db.Values
}

func ObsoleteDraftExclusion(i models.Invoice, company models.Company) bool {
	return i.Draft && ValueOr(i.VATTurnoverClass, "") == reports.TurnoverExcluded &&
		company.VatPayer() && CapabilitiesFor(company.Country).TurnoverExclusion
}

func BuildInvoice(ctx context.Context, accountID int64, f InvoiceForm, existing *models.Invoice) (BuiltInvoice, error) {
	dc, err := documentContextOf(ctx, accountID)
	if err != nil {
		return BuiltInvoice{}, err
	}
	return buildInvoice(ctx, dc, accountID, f, existing)
}

func buildInvoice(ctx context.Context, dc documentContext, accountID int64, f InvoiceForm, existing *models.Invoice) (BuiltInvoice, error) {
	company, defaults, local := dc.company, dc.settings, dc.local
	capabilities := CapabilitiesFor(company.Country)
	if capabilities.Fiscalization != FiscalizationEET && ValueOr(f.Fiscalization, false) {
		return BuiltInvoice{}, ErrCountryUnsupported.On("fiscalization")
	}
	if !capabilities.VATReportingFields && f.ReverseChargeCode != nil {
		return BuiltInvoice{}, ErrCountryUnsupported.On("reverse_charge_code")
	}
	look, err := AppearanceOf(ctx, accountID)
	if err != nil {
		return BuiltInvoice{}, err
	}
	docType := pick(f.DocumentType, existing, func(i models.Invoice) models.DocumentType { return i.DocumentType }, models.DocumentTypeInvoice)
	if existing != nil && !existing.Draft && company.Country == l10n.DE.String() &&
		existing.DocumentType == models.DocumentTypeCorrection && docType != existing.DocumentType {
		return BuiltInvoice{}, errInvoiceRefused.On("document_type")
	}
	var supplier models.PartySnapshot
	if existing != nil && !existing.Draft {
		supplier = existing.Supplier.V
		company.VatMode = supplier.VatMode
	} else {
		supplier, err = supplierOfCompany(ctx, company)
		if err != nil {
			return BuiltInvoice{}, err
		}
	}
	turnoverClass := f.VATTurnoverClass.Value
	if existing != nil && !f.VATTurnoverClass.Present && (docType == models.DocumentTypeInvoice || docType == models.DocumentTypeCorrection) {
		turnoverClass = existing.VATTurnoverClass
	}
	if turnoverClass != nil && *turnoverClass == reports.TurnoverExcluded && existing != nil && ObsoleteDraftExclusion(*existing, company) {
		turnoverClass = nil
	}
	if turnoverClass != nil && !capabilities.VATThreshold && !(capabilities.TurnoverExclusion && !company.VatPayer() && *turnoverClass == reports.TurnoverExcluded) {
		return BuiltInvoice{}, ErrCountryUnsupported.On("vat_turnover_class")
	}
	if turnoverClass != nil && docType != models.DocumentTypeInvoice && docType != models.DocumentTypeCorrection {
		return BuiltInvoice{}, errInvoiceRefused.On("vat_turnover_class")
	}
	draft := pickPtr(f.Draft, existing, func(i models.Invoice) bool { return i.Draft }, false)

	contactID := keptID(f.ContactID, existing, func(i models.Invoice) *int64 { return i.ContactID })
	client := models.PartySnapshot{}
	if existing != nil && !cleared(f.ContactID) {
		client = existing.Client.V
	}
	var contact *models.Contact
	if contactID != nil {
		c, err := Find[models.Contact](ctx, accountID, *contactID)
		if err != nil {
			return BuiltInvoice{}, errClientNotFound
		}
		contact = &c
		changed := existing == nil || existing.ContactID == nil || *existing.ContactID != *contactID
		if changed {
			client = ClientOf(c)
			defaults.Language = ValueOr(c.Language, defaults.Language)
		}

		f.Client.apply(&client)
	}
	if !draft && contactID == nil {
		return BuiltInvoice{}, errClientRequired
	}

	issuedOn := f.IssuedOn
	due := pickPtr(f.Due, existing, func(i models.Invoice) int { return i.Due }, defaults.Due)
	dueOn := issuedOn.AddDays(due)
	if f.DueOn != nil {
		dueOn = *f.DueOn
	}
	currency := pick(f.Currency, existing, func(i models.Invoice) string { return i.Currency }, defaults.Currency)
	roundTotal := pickPtr(f.RoundTotal, existing, func(i models.Invoice) bool { return i.RoundTotal }, defaults.RoundTotal)
	vatPriceMode := pick(f.VatPriceMode, existing, func(i models.Invoice) models.VatPriceMode { return i.VatPriceMode }, defaults.VatPriceMode)
	reverse := company.CanReverseCharge() && pickPtr(f.TransferredTaxLiability, existing, func(i models.Invoice) bool { return i.TransferredTaxLiability }, false)
	domesticRC, supplyCount := f.VATDomesticRC.Value, f.VATSupplyCount.Value
	if existing != nil {
		if !f.VATDomesticRC.Present {
			domesticRC = existing.VATDomesticRC
		}
		if !f.VATSupplyCount.Present {
			supplyCount = existing.VATSupplyCount
		}
	}
	if !capabilities.VATReportingFields {
		if domesticRC {
			return BuiltInvoice{}, ErrCountryUnsupported.On("vat_domestic_rc")
		}
		if supplyCount != nil {
			return BuiltInvoice{}, ErrCountryUnsupported.On("vat_supply_count")
		}
	}
	if domesticRC && (!reverse || !draft && !vat.ValidFilingID(strings.ToUpper(strings.TrimSpace(ValueOr(client.VatNo, ""))))) {
		return BuiltInvoice{}, errInvoiceRefused.On("vat_domestic_rc")
	}
	if domesticRC && supplyCount != nil {
		return BuiltInvoice{}, errInvoiceRefused.On("vat_supply_count")
	}
	if reverse && !draft && company.Country == l10n.CZ.String() && ValueOr(client.Country, "") == company.Country && strings.TrimSpace(ValueOr(client.VatNo, "")) == "" {
		return BuiltInvoice{}, apierr.BadRequest("CONTACT_VAT_ID_INVALID", "Domestic reverse charge requires the buyer's VAT ID.").On("contact_id")
	}
	taxable, present := f.TaxableFulfillmentDue.Get()
	if !present && existing != nil {
		taxable = existing.TaxableFulfillmentDue
	}
	rate := f.ExchangeRate
	if rate == nil && existing != nil && existing.Currency == currency &&
		((company.Country != l10n.CZ.String() && company.Country != l10n.DE.String()) || ValueOr(taxable, issuedOn) == ValueOr(existing.TaxableFulfillmentDue, existing.IssuedOn)) {
		rate = &existing.ExchangeRate
	}
	exchangeRate, err := documentRateOn(ctx, accountID, currency, local, rate, ValueOr(taxable, issuedOn))
	if err != nil {
		return BuiltInvoice{}, err
	}
	if existing != nil && existing.DocumentType == models.DocumentTypeInvoice && (existing.Currency != currency || existing.DocumentType != docType || ValueOr(existing.ContactID, 0) != ValueOr(contactID, 0)) {
		has, err := model.Query[models.Invoice]().WhereEq("account_id", accountID).WhereEq("corrected_invoice_id", existing.ID).WhereNull("deleted_at").Exists(ctx)
		if err != nil {
			return BuiltInvoice{}, err
		}
		if has {
			return BuiltInvoice{}, errHasCorrection
		}
	}
	s := settlement{contactID: contactID, currency: currency}
	var advances []models.InvoiceAdvance
	var except int64
	if existing != nil {
		if f.ProformaID != nil && (existing.ProformaID == nil || *f.ProformaID != *existing.ProformaID) {
			return BuiltInvoice{}, errInvoiceRefused.On("proforma_id")
		}
		if existing.ProformaID != nil && docType != existing.DocumentType {
			return BuiltInvoice{}, errInvoiceRefused.On("document_type")
		}
		if existing.Draft && !draft && f.TaxDocumentIDs == nil {
			if err := verifyUntaxedAdvance(ctx, *existing); err != nil {
				return BuiltInvoice{}, err
			}
		}
		except = existing.ID
		advances = existing.Advances.V
		if existing.ProformaID != nil || (len(advances) > 0 && f.TaxDocumentIDs == nil) {
			if err := s.check(*existing); err != nil {
				return BuiltInvoice{}, err
			}
		}
	}
	switch {
	case existing == nil && f.ProformaID != nil && docType == models.DocumentTypeInvoice:
		if advances, err = s.advancesFromProforma(ctx, accountID, *f.ProformaID); err != nil {
			return BuiltInvoice{}, err
		}
	case existing != nil && existing.Draft && !draft && f.TaxDocumentIDs == nil && len(existing.TaxDocumentIDs()) > 0:
		advances, err = s.advancesFromTaxDocuments(ctx, accountID, existing.TaxDocumentIDs(), except)
		if err != nil {
			return BuiltInvoice{}, err
		}
		for _, a := range existing.Advances.V {
			if existing.ProformaID != nil && a.InvoiceID == *existing.ProformaID {
				advances = append(advances, a)
			}
		}
	case f.TaxDocumentIDs != nil:
		if advances, err = s.advancesFromTaxDocuments(ctx, accountID, *f.TaxDocumentIDs, except); err != nil {
			return BuiltInvoice{}, err
		}
	}
	corr, err := correctionOf(ctx, accountID, company, docType, f, existing, draft)
	if err != nil {
		return BuiltInvoice{}, err
	}
	if original := corr.invoice; original != nil {
		if existing != nil && existing.ID == original.ID {
			return BuiltInvoice{}, errCorrectedNotFound
		}
		if original.Currency != currency {
			return BuiltInvoice{}, errInvoiceRefused.On("currency")
		}
		if ValueOr(original.ContactID, 0) != ValueOr(contactID, 0) {
			return BuiltInvoice{}, errInvoiceRefused.On("contact_id")
		}
	}
	lines := documents.CleanLines(f.Lines, supplier.VatPayer)
	source := models.Invoice{
		IssuedOn: issuedOn, TaxableFulfillmentDue: taxable, Currency: currency, ExchangeRate: exchangeRate, Supplier: db.NewJSON(supplier), Client: db.NewJSON(client),
		Lines: db.NewJSON(lines), VatPriceMode: vatPriceMode, TransferredTaxLiability: reverse,
		RoundTotal: roundTotal, DocumentType: docType, Note: corr.reason,
		VATDomesticRC: domesticRC, ReverseChargeCode: f.ReverseChargeCode,
	}
	calc := invoiceCalculation(source, corr.invoice)
	if (!draft || f.validateAsIssued) && capabilities.CrossBorderGoods {
		german := company.Country == l10n.DE.String()
		if german && reverse {
			day := cal.DateOf(ValueOr(taxable, issuedOn).In(time.UTC))
			buyer := ValueOr(client.Country, "")
			if de.ReverseChargeIDsRequired(day, buyer) && !de.EUIdentifiers(day, ValueOr(supplier.VatNo, ""), buyer, ValueOr(client.VatNo, "")) {
				return BuiltInvoice{}, errInvoiceRefused.On("transferred_tax_liability")
			}
		}
		candidate := calc.CrossBorderTreatment()
		for _, line := range lines {
			domesticExemption := capabilities.VATReportingFields && line.VatTreatment == models.VatExemptWithoutDeduction
			declaredExport := german && line.VatTreatment == models.VatExport
			if line.OutsideVAT || line.VatTreatment != "" && (!supplier.VatPayer || reverse || !line.VatRate.IsZero() || !domesticExemption && !declaredExport && line.VatTreatment != candidate) {
				return BuiltInvoice{}, errInvoiceRefused.On("lines")
			}
		}
	}
	notified, sent := f.VATAdjustmentNotifiedOn.Get()
	if !sent && existing != nil {
		notified = existing.VATAdjustmentNotifiedOn
	}
	if notified != nil {
		if !capabilities.VATReportingFields {
			return BuiltInvoice{}, ErrCountryUnsupported.On("vat_adjustment_notified_on")
		}
		if notified.Year < models.MinYear || notified.Year > models.MaxYear {
			return BuiltInvoice{}, errInvoiceRefused.On("vat_adjustment_notified_on")
		}
		goods := reverse && !domesticRC && vat.SupplyCode(ValueOr(f.ReverseChargeCode, "")) == vat.SupplyGoods ||
			!reverse && slices.ContainsFunc(lines, func(l models.DocumentLine) bool { return l.VatTreatment == models.VatIntraCommunity })
		if corr.invoice == nil || !goods || !vat.IntraCommunityGoodsBuyer(ValueOr(client.Country, ""), ValueOr(client.VatNo, ""), ValueOr(taxable, issuedOn).String()) {
			return BuiltInvoice{}, errInvoiceRefused.On("vat_adjustment_notified_on")
		}
	}
	calc.Validate = !draft || f.validateAsIssued
	calc.Advances = advances
	totals, err := documents.Calculate(ctx, calc)
	if err != nil {
		return BuiltInvoice{}, err
	}

	if !draft && company.Country == l10n.CZ.String() && len(advances) > 0 && ambiguousCzechSettlement(calc, totals) {
		return BuiltInvoice{}, errInvoiceRefused.On("tax_document_ids")
	}
	if slices.ContainsFunc(lines, func(l models.DocumentLine) bool { return l.VATRCCode != "" }) {
		if !capabilities.VATReportingFields || !reverse || currency != local || len(advances) > 0 || !domesticRC && ValueOr(client.Country, "") != company.Country || len(totals.LineSummaries) != len(lines) {
			return BuiltInvoice{}, errVATBreakdown.On("lines")
		}
		sum := totals.SubtotalLocal
		for i, l := range lines {
			if l.VATRCCode == "" && ValueOr(f.ReverseChargeCode, "") == "" {
				return BuiltInvoice{}, errVATBreakdown.On("reverse_charge_code")
			}
			sum = sum.Sub(totals.LineSummaries[i].Base)
		}
		if !sum.IsZero() {
			return BuiltInvoice{}, errVATBreakdown.On("lines")
		}
	}
	turnoverAmount := f.VATTurnoverAmount.Value
	included := turnoverClass != nil && *turnoverClass == reports.TurnoverIncluded
	if included && existing != nil && !f.VATTurnoverAmount.Present {
		turnoverAmount = existing.VATTurnoverAmount
	}
	if turnoverAmount != nil && !reports.ValidTurnoverPortion(turnoverClass, totals.SubtotalLocal, *turnoverAmount) {
		return BuiltInvoice{}, apierr.BadRequest("VAT_TURNOVER_AMOUNT_INVALID", "Enter the qualifying part of the net amount in CZK, with the same sign as the invoice.").On("vat_turnover_amount")
	}
	if existing != nil && docType == models.DocumentTypeTaxDocument && existing.ProformaID != nil &&
		(totals.Total.Cmp(existing.PaidAmount) != 0 || totals.Payable.Cmp(existing.PaidAmount) != 0) {
		return BuiltInvoice{}, errInvoiceRefused.On("lines")
	}

	bankAccountID := keptID(f.BankAccountID, existing, func(i models.Invoice) *int64 { return i.BankAccountID })
	bank, err := invoiceBankAccount(ctx, accountID, bankAccountID, currency)
	if err != nil {
		return BuiltInvoice{}, err
	}

	req := numberRequest{except: except, wanted: f.Number, seriesID: f.NumberSeriesID, issuedOn: issuedOn, draft: draft}
	if existing != nil && seriesTypeOf(existing.DocumentType) == seriesTypeOf(docType) {
		req.stored = assignedNumber{Number: existing.Number, Period: existing.NumberPeriod, SeriesID: existing.NumberSeriesID, Seq: existing.NumberSeq}
	}
	assigned, err := assignNumber(ctx, accountID, seriesTypeOf(docType), req)
	if err != nil {
		return BuiltInvoice{}, err
	}
	number := assigned.Number
	if existing != nil && company.Country == l10n.DE.String() &&
		(existing.IssuedOn != issuedOn || ValueOr(existing.Number, "") != ValueOr(number, "")) {
		has, err := model.Query[models.Invoice]().WhereEq("account_id", accountID).WhereEq("corrected_invoice_id", existing.ID).
			WhereEq("draft", false).Exists(ctx)
		if err != nil {
			return BuiltInvoice{}, err
		}
		if has {
			return BuiltInvoice{}, errHasCorrection
		}
	}

	paymentReference := kept(f.PaymentReference, existing, func(i models.Invoice) *string { return i.PaymentReference }, nil)
	if existing == nil && paymentReference == nil && corr.invoice != nil {
		paymentReference = corr.invoice.PaymentReference
	}
	if capabilities.AutomaticPaymentReference && paymentReference == nil && existing == nil && contact != nil && contact.PaymentReference != nil && strings.TrimSpace(*contact.PaymentReference) != "" {
		reference := strings.TrimSpace(*contact.PaymentReference)
		paymentReference = &reference
	}
	if capabilities.AutomaticPaymentReference && paymentReference == nil && number != nil {
		reference := numbering.PaymentReference(*number)
		paymentReference = &reference
	}

	var followup *models.ProformaFollowup
	if docType == models.DocumentTypeProforma {
		fu := models.FollowupFinalInvoicePaid
		switch {
		case f.ProformaFollowup != "":
			fu = f.ProformaFollowup
		case existing != nil && existing.ProformaFollowup != nil:
			fu = *existing.ProformaFollowup
		}
		followup = &fu
	}
	if advances == nil {
		advances = []models.InvoiceAdvance{}
	}
	var after any
	if totals.VatRowsAfterAdvances != nil {
		after = db.NewJSON(totals.VatRowsAfterAdvances)
	}
	fiscalization := pickPtr(f.Fiscalization, existing, func(i models.Invoice) bool { return i.Fiscalization }, false)
	if capabilities.Fiscalization == FiscalizationEET && f.Fiscalization == nil && existing == nil && len(advances) == 0 {
		enabled, err := invoiceFiscalizationDefault(ctx, accountID)
		if err != nil {
			return BuiltInvoice{}, err
		}
		fiscalization = ValueOr(enabled, false)
	}
	values := db.Values{
		"document_type":              docType,
		"draft":                      draft,
		"autosaved":                  draft && f.Autosave && (existing == nil || existing.Autosaved),
		"contact_id":                 contactID,
		"client":                     db.NewJSON(client),
		"supplier":                   db.NewJSON(supplier),
		"number":                     assigned.Number,
		"number_series_id":           assigned.SeriesID,
		"number_period":              assigned.Period,
		"number_seq":                 assigned.Seq,
		"payment_reference":          paymentReference,
		"issued_on":                  issuedOn,
		"taxable_fulfillment_due":    ValueOr(taxable, issuedOn),
		"due":                        due,
		"due_on":                     dueOn,
		"payment_method":             pick(f.PaymentMethod, existing, func(i models.Invoice) models.PaymentMethod { return i.PaymentMethod }, defaults.PaymentMethod),
		"custom_payment_method":      kept(f.CustomPaymentMethod, existing, func(i models.Invoice) *string { return i.CustomPaymentMethod }, defaults.CustomPaymentMethod),
		"hide_bank_account":          pickPtr(f.HideBankAccount, existing, func(i models.Invoice) bool { return i.HideBankAccount }, false),
		"currency":                   currency,
		"exchange_rate":              exchangeRate,
		"language":                   pick(f.Language, existing, func(i models.Invoice) models.Language { return i.Language }, defaults.Language),
		"bank_account_id":            nil,
		"bank_account_number":        nil,
		"iban":                       nil,
		"swift_bic":                  nil,
		"iban_visibility":            pick(f.IbanVisibility, existing, func(i models.Invoice) models.IbanVisibility { return i.IbanVisibility }, models.IbanAutomatically),
		"order_number":               kept(f.OrderNumber, existing, func(i models.Invoice) *string { return i.OrderNumber }, nil),
		"theme":                      pick(f.Theme, existing, func(i models.Invoice) models.Theme { return i.Theme }, look.Theme),
		"show_already_paid_note":     pickPtr(f.ShowAlreadyPaidNote, existing, func(i models.Invoice) bool { return i.ShowAlreadyPaidNote }, false),
		"fiscalization":              fiscalization,
		"note":                       kept(f.Note, existing, func(i models.Invoice) *string { return i.Note }, defaults.InvoiceNote),
		"footer_note":                kept(f.FooterNote, existing, func(i models.Invoice) *string { return i.FooterNote }, defaults.FooterNote),
		"round_total":                roundTotal,
		"vat_price_mode":             vatPriceMode,
		"transferred_tax_liability":  reverse,
		"reverse_charge_code":        f.ReverseChargeCode,
		"vat_turnover_class":         turnoverClass,
		"vat_turnover_amount":        turnoverAmount,
		"vat_adjustment_notified_on": notified,
		"vat_domestic_rc":            domesticRC, "vat_supply_count": supplyCount,
		"lines":                   storedLines(lines),
		"line_summaries":          db.NewJSON(totals.LineSummaries),
		"subtotal":                totals.Subtotal,
		"vat_total":               totals.VatTotal,
		"rounding":                totals.Rounding,
		"total":                   totals.Total,
		"subtotal_local":          totals.SubtotalLocal,
		"vat_total_local":         totals.VatTotalLocal,
		"total_local":             totals.TotalLocal,
		"vat_rows":                db.NewJSON(totals.VatRows),
		"vat_rows_after_advances": after,
		"advances":                db.NewJSON(advances),
		"advances_total":          totals.AdvancesTotal,
		"proforma_followup":       followup,
		"custom_id":               kept(f.CustomID, existing, func(i models.Invoice) *string { return i.CustomID }, nil),
		"private_note":            kept(f.PrivateNote, existing, func(i models.Invoice) *string { return i.PrivateNote }, nil),
		"proforma_id":             f.ProformaID,
		"corrected_invoice_id":    nil,
	}
	if existing == nil || existing.Currency != currency {
		values["paid_amount"] = zeroBalance(currency)
	}
	values["appearance"] = issuedLook(look, draft, existing)
	if !draft && (existing == nil || existing.Appearance == nil) {
		values["logo_file_id"], values["signature_file_id"] = look.LogoFileID, look.SignatureFileID
	}
	if existing != nil && existing.ProformaID != nil {
		values["proforma_id"] = existing.ProformaID
	}
	if corr.invoice != nil {
		values["corrected_invoice_id"] = corr.invoice.ID
	}
	estimateID, err := invoiceEstimate(ctx, accountID, f.EstimateID, existing)
	if err != nil {
		return BuiltInvoice{}, err
	}
	values["estimate_id"] = estimateID
	if values["generator_id"], err = invoiceGenerator(ctx, accountID, f.GeneratorID, existing); err != nil {
		return BuiltInvoice{}, err
	}
	if bank != nil {
		values["bank_account_id"], values["bank_account_number"], values["iban"], values["swift_bic"] = bank.ID, bank.Number, bank.IBAN, bank.SwiftBIC
	}
	note := documents.SupplyNoteOf(source)
	return BuiltInvoice{Totals: totals, Correction: corr.invoice, DocumentType: docType, Draft: draft, DueOn: dueOn, Reverse: reverse, SupplyNote: note, Advances: advances, EstimateID: estimateID, values: values}, nil
}

func issuedLook(look models.Appearance, draft bool, existing *models.Invoice) any {
	switch {
	case existing != nil && existing.Appearance != nil:
		return db.NewJSON(existing.Appearance.V)
	case draft:
		return nil
	}
	return db.NewJSON(look.Look())
}

func invoiceEstimate(ctx context.Context, accountID int64, id *int64, existing *models.Invoice) (*int64, error) {
	if existing != nil && existing.EstimateID != nil {
		return existing.EstimateID, nil
	}
	if id == nil {
		return nil, nil
	}
	if _, err := Find[models.Estimate](ctx, accountID, *id); err != nil {
		return nil, err
	}
	return id, nil
}

func invoiceCalculation(i models.Invoice, corrected *models.Invoice) documents.Calculation {
	client := i.Client.V
	calc := documents.Calculation{
		IssuedOn: i.IssuedOn, TaxPointDate: i.TaxableFulfillmentDue, Language: i.Language, Currency: i.Currency, ExchangeRate: i.ExchangeRate, Supplier: i.Supplier.V, Client: &client,
		Lines: i.Lines.V, ChargeVat: i.Supplier.V.VatPayer, VatPriceMode: i.VatPriceMode, ReverseCharge: i.TransferredTaxLiability,
		RoundTotal: i.RoundTotal, Type: i.DocumentType,
	}
	if corrected != nil {
		calc.Corrects = &documents.Corrected{Number: corrected.Number, IssuedOn: corrected.IssuedOn, Reason: i.Note}
	}
	return calc
}

func invoiceBankAccount(ctx context.Context, accountID int64, id *int64, currency string) (*models.BankAccount, error) {
	if id == nil {
		return PickBankAccount(ctx, accountID, currency)
	}
	bank, err := findBankAccount(ctx, accountID, *id)
	if err != nil {
		return nil, err
	}
	return &bank, nil
}

func pick[T comparable, E any](form T, existing *E, old func(E) T, fallback T) T {
	var zero T
	switch {
	case form != zero:
		return form
	case existing != nil:
		return old(*existing)
	}
	return fallback
}

func pickPtr[T, E any](form *T, existing *E, old func(E) T, fallback T) T {
	switch {
	case form != nil:
		return *form
	case existing != nil:
		return old(*existing)
	}
	return fallback
}

func sent[T any](v T) validation.Sometimes[T] {
	return validation.Sometimes[T]{Value: v, Present: true}
}

func kept[E any](form validation.Sometimes[*string], existing *E, old func(E) *string, fallback *string) *string {
	switch v, ok := form.Get(); {
	case ok:
		return nonBlank(v)
	case existing != nil:
		return old(*existing)
	}
	return fallback
}

func keptID[E any](form validation.Sometimes[*int64], existing *E, old func(E) *int64) *int64 {
	switch v, ok := form.Get(); {
	case ok:
		return v
	case existing != nil:
		return old(*existing)
	}
	return nil
}

func cleared[T any](form validation.Sometimes[*T]) bool {
	v, ok := form.Get()
	return ok && v == nil
}

func nonBlank(s *string) *string {
	if s == nil || *s == "" {
		return nil
	}
	return s
}
