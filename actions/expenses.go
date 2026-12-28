package actions

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"time"

	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/l10n"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/support/apierr"
	"app/support/documents"
	"app/support/money"
	"app/support/tax/countries/cz/vat"
	"app/support/tax/decimal"
	"app/support/tax/reports"
)

var (
	ErrExpenseNotFound   = apierr.NotFound("EXPENSE_NOT_FOUND", "Expense not found")
	errExpenseDeleted    = apierr.BadRequest("EXPENSE_DELETED", "The expense is in the trash")
	errExpenseLocked     = apierr.BadRequest("EXPENSE_LOCKED", "Unlock the expense first.")
	errExpenseNotTrashed = apierr.BadRequest("EXPENSE_NOT_DELETED", "The expense is not in the trash")
	errSupplierNotFound  = apierr.BadRequest("SUPPLIER_NOT_FOUND", "Supplier not found").On("contact_id")
	errExpenseRefused    = apierr.BadRequest("EXPENSE_STATE_UNCHANGED", "The expense does not allow this change.")
)

type ExpenseForm struct {
	EditVersion string `json:"edit_version,omitempty"`

	Lines                   []models.DocumentLine                  `json:"lines"`
	LineChanges             []LineChange                           `json:"line_changes,omitempty"`
	IssuedOn                date.Date                              `json:"issued_on"`
	ContactID               validation.Sometimes[*int64]           `json:"contact_id,omitzero"`
	Draft                   *bool                                  `json:"draft,omitempty"`
	Number                  *string                                `json:"number,omitempty"`
	NumberSeriesID          validation.Sometimes[*int64]           `json:"number_series_id,omitzero"`
	OriginalNumber          validation.Sometimes[*string]          `json:"original_number,omitzero"`
	PaymentReference        validation.Sometimes[*string]          `json:"payment_reference,omitzero"`
	Description             validation.Sometimes[*string]          `json:"description,omitzero"`
	DocumentType            models.ExpenseDocumentType             `json:"document_type,omitempty"`
	ReceivedOn              validation.Sometimes[*date.Date]       `json:"received_on,omitzero"`
	TaxableFulfillmentDue   validation.Sometimes[*date.Date]       `json:"taxable_fulfillment_due,omitzero"`
	DueOn                   validation.Sometimes[*date.Date]       `json:"due_on,omitzero"`
	PaymentMethod           models.PaymentMethod                   `json:"payment_method,omitempty"`
	CustomPaymentMethod     validation.Sometimes[*string]          `json:"custom_payment_method,omitzero"`
	RemindDueDate           *bool                                  `json:"remind_due_date,omitempty"`
	IncomeTaxCost           validation.Sometimes[*numeric.Decimal] `json:"income_tax_cost,omitzero"`
	TaxDeductible           *bool                                  `json:"tax_deductible,omitempty"`
	BankAccountNumber       validation.Sometimes[*string]          `json:"bank_account_number,omitzero"`
	IBAN                    validation.Sometimes[*string]          `json:"iban,omitzero"`
	SwiftBIC                validation.Sometimes[*string]          `json:"swift_bic,omitzero"`
	Currency                string                                 `json:"currency,omitempty"`
	ExchangeRate            validation.Sometimes[*numeric.Decimal] `json:"exchange_rate,omitzero"`
	RoundTotal              *bool                                  `json:"round_total,omitempty"`
	VatPriceMode            models.VatPriceMode                    `json:"vat_price_mode,omitempty"`
	TransferredTaxLiability *bool                                  `json:"transferred_tax_liability,omitempty"`
	ReverseChargeCode       validation.Sometimes[*string]          `json:"reverse_charge_code,omitzero"`
	EUPurchase              models.EUPurchase                      `json:"eu_purchase,omitzero"`
	VATSpecialService       *bool                                  `json:"vat_special_service,omitempty"`
	VATCarLimit             *bool                                  `json:"vat_car_limit,omitempty"`
	VATCarUsedOn            validation.Sometimes[*date.Date]       `json:"vat_car_used_on,omitzero"`
	VATCoefficient          validation.Sometimes[*int]             `json:"vat_coefficient,omitzero"`
	VATDeductionPercent     validation.Sometimes[*int]             `json:"vat_deduction_percent,omitzero"`
	CustomID                validation.Sometimes[*string]          `json:"custom_id,omitzero"`
	PrivateNote             validation.Sometimes[*string]          `json:"private_note,omitzero"`
	InboxFileID             *int64                                 `json:"inbox_file_id,omitempty"`
	AttachmentIDs           *[]int64                               `json:"attachment_ids,omitempty"`
	Tags                    *[]string                              `json:"tags,omitempty"`
}

func (f *ExpenseForm) Rules() validation.Rules {
	return validation.For(f, f.rules(rule.Required, nil)...)
}

func (f *ExpenseForm) ChangeRules() []validation.FieldRules {
	return f.rules(notNull{}, notNull{})
}

func (f *ExpenseForm) rules(required, given validation.Rule) []validation.FieldRules {
	return []validation.FieldRules{
		rule.Field(&f.IncomeTaxCost, expenseIncomeTaxCostRule),
		rule.Field(&f.CustomID, documentCustomIDRule),
		rule.Field(&f.ReverseChargeCode, reverseChargeCode),
		rule.Field(&f.VATDeductionPercent, expenseVATDeductionPercentRule),
		rule.Field(&f.Lines, given, documentLineLimitRule),
		rule.Field(&f.LineChanges, documentLineLimitRule),
		rule.Field(&f.IssuedOn, required),
		rule.Field(&f.ReceivedOn, required),
		rule.Field(&f.Draft, given),
		rule.Field(&f.Number, documentNumberRule),
		rule.Field(&f.OriginalNumber, expenseOriginalNumberRule),
		rule.Field(&f.IBAN, expenseIBANRule),
		rule.Field(&f.SwiftBIC, expenseBICRule),
		rule.Field(&f.PaymentReference, documentPaymentReferenceRules...),
		rule.Field(&f.DocumentType, given, expenseTypeRule),
		rule.Field(&f.PaymentMethod, given, documentPaymentMethodRule),
		rule.Field(&f.RemindDueDate, given),
		rule.Field(&f.TaxDeductible, given),
		rule.Field(&f.Currency, given, documentCurrencyRule),
		rule.Field(&f.RoundTotal, given),
		rule.Field(&f.VatPriceMode, given, documentVATPriceModeRule),
		rule.Field(&f.TransferredTaxLiability, given),
		rule.Field(&f.EUPurchase, given),
		rule.Field(&f.VATSpecialService, given),
		rule.Field(&f.VATCarLimit, given),
		rule.Field(&f.AttachmentIDs, given, documentAttachmentIDsRule),
		rule.Field(&f.Tags, given),
		rule.Field(&f.Tags, documentTagRules...),
	}
}

func expenseFormOf(e models.Expense) ExpenseForm {
	return ExpenseForm{
		Lines: e.Lines.V, IssuedOn: e.IssuedOn, ContactID: sent(e.ContactID),
		OriginalNumber: sent(e.OriginalNumber), PaymentReference: sent(e.PaymentReference), Description: sent(e.Description),
		DocumentType: e.DocumentType, ReceivedOn: sent(e.ReceivedOn), TaxableFulfillmentDue: sent(e.TaxableFulfillmentDue), DueOn: sent(e.DueOn),
		PaymentMethod: e.PaymentMethod, CustomPaymentMethod: sent(e.CustomPaymentMethod),
		RemindDueDate: &e.RemindDueDate, TaxDeductible: &e.TaxDeductible, IncomeTaxCost: sent(e.IncomeTaxCost),
		BankAccountNumber: sent(e.BankAccountNumber), IBAN: sent(e.IBAN), SwiftBIC: sent(e.SwiftBIC),
		Currency: e.Currency, ExchangeRate: sent(&e.ExchangeRate), RoundTotal: &e.RoundTotal, VatPriceMode: e.VatPriceMode,
		TransferredTaxLiability: &e.TransferredTaxLiability, ReverseChargeCode: sent(e.ReverseChargeCode), EUPurchase: e.EUPurchase,
		VATSpecialService: &e.VATSpecialService, VATCarLimit: &e.VATCarLimit, VATCarUsedOn: sent(e.VATCarUsedOn),
		VATCoefficient: sent(e.VATCoefficient), VATDeductionPercent: sent(e.VATDeductionPercent), PrivateNote: sent(e.PrivateNote),
	}
}

type BuiltExpense struct {
	documents.Totals
	TransferredTaxLiability bool
	VatPriceMode            models.VatPriceMode
	values                  db.Values
}

type ExpenseDetail struct {
	models.ExpenseView
	CreatedByName        *string          `json:"created_by_name"`
	Payments             []PaymentView    `json:"payments"`
	PaymentAccounts      []PaymentAccount `json:"payment_accounts"`
	PaymentBankAccountID *int64           `json:"payment_bank_account_id"`
	Attachments          []models.FileRef `json:"attachments"`
}

func buildExpenseFor(ctx context.Context, accountID int64, f ExpenseForm, existing *models.Expense) (BuiltExpense, error) {
	dc, err := documentContextOf(ctx, accountID)
	if err != nil {
		return BuiltExpense{}, err
	}
	return buildExpense(ctx, dc, accountID, f, existing)
}

func buildExpense(ctx context.Context, dc documentContext, accountID int64, f ExpenseForm, existing *models.Expense) (BuiltExpense, error) {
	company, defaults, local := dc.company, dc.settings, dc.local
	payer := company.VatPayer()
	contactID, taxPoint := f.ContactID.Value, ValueOr(f.TaxableFulfillmentDue.Value, f.IssuedOn)
	reverseCode, deduction, coefficient := f.ReverseChargeCode.Value, f.VATDeductionPercent.Value, f.VATCoefficient.Value
	specialService, carLimit, carUsedOn := ValueOr(f.VATSpecialService, false), ValueOr(f.VATCarLimit, false), f.VATCarUsedOn.Value
	if existing != nil && !existing.Draft {
		payer = existing.VatPayer
	}
	capabilities := CapabilitiesFor(company.Country)
	if !capabilities.VATReportingFields {
		if specialService {
			return BuiltExpense{}, ErrCountryUnsupported.On("vat_special_service")
		}
		if reverseCode != nil {
			return BuiltExpense{}, ErrCountryUnsupported.On("reverse_charge_code")
		}
		if deduction != nil && (!capabilities.VATDeduction || !payer) {
			return BuiltExpense{}, ErrCountryUnsupported.On("vat_deduction_percent")
		}
	}
	if c := coefficient; c != nil {
		if company.Country != l10n.CZ.String() {
			return BuiltExpense{}, ErrCountryUnsupported.On("vat_coefficient")
		}
		if !company.VatPayer() || *c < 0 || *c > 100 {
			return BuiltExpense{}, apierr.BadRequest("VAT_COEFFICIENT_INVALID", "Enter a VAT coefficient from 0 to 100 for a VAT payer.").On("vat_coefficient")
		}
		if *c >= 95 {
			coefficient = new(100)
		}
	}
	if carLimit && company.Country != l10n.CZ.String() {
		return BuiltExpense{}, ErrCountryUnsupported.On("vat_car_limit")
	}
	if f.IncomeTaxCost.Value != nil && !capabilities.IncomeTax {
		return BuiltExpense{}, ErrCountryUnsupported.On("income_tax_cost")
	}
	var supplier *models.PartySnapshot
	if existing != nil && !existing.Draft && existing.Supplier != nil && ValueOr(existing.ContactID, 0) == ValueOr(contactID, 0) {
		supplier = &existing.Supplier.V
	} else if contactID != nil {
		c, err := Find[models.Contact](ctx, accountID, *contactID)
		if err != nil {
			return BuiltExpense{}, errSupplierNotFound
		}
		s := ClientOf(c)
		supplier = &s
	}

	canReverse := canSelfAssessExpense(company) || existing != nil && !existing.Draft && existing.TransferredTaxLiability
	ttl := canReverse && f.TransferredTaxLiability != nil && *f.TransferredTaxLiability
	currency := cmp.Or(f.Currency, defaults.Currency)
	var stored *storedRate
	if existing != nil {
		stored = &storedRate{existing.Currency, ValueOr(existing.TaxableFulfillmentDue, existing.IssuedOn), existing.ExchangeRate}
	}
	exchangeRate, err := documentRateOn(ctx, accountID, currency, local, f.ExchangeRate.Value, taxPoint, stored)
	if err != nil {
		return BuiltExpense{}, err
	}
	mode := cmp.Or(f.VatPriceMode, defaults.VatPriceMode)
	if ttl {
		mode = models.VatPriceWithoutVat
	}
	for _, line := range f.Lines {
		if extra := line.AcquisitionCost; extra != nil {
			if line.InventoryItemID == nil || line.Quantity.Sign() <= 0 || extra.Sign() < 0 || !money.FitsCurrency(*extra, local) || !models.FitsInventoryPrice(*extra) {
				return BuiltExpense{}, apierr.BadRequest("INVALID_ACQUISITION_COST", "Enter a nonnegative amount in local currency for a stock receipt.").On("lines")
			}
			if _, err := findStockItem(ctx, accountID, *line.InventoryItemID); err != nil {
				return BuiltExpense{}, err
			}
		}
	}
	lines := documents.CleanLines(f.Lines, true)
	if f.EUPurchase != models.EUUnclassified {
		if !capabilities.EUPurchaseClassification {
			return BuiltExpense{}, ErrCountryUnsupported.On("eu_purchase")
		}
		day := cal.DateOf(taxPoint.In(time.UTC))
		foreignEU := supplier != nil && supplier.Country != nil && *supplier.Country != company.Country &&
			l10n.Union(l10n.EU).HasMemberOn(day, l10n.Code(*supplier.Country))
		if !ttl || !foreignEU || (f.EUPurchase != models.EUGoods && f.EUPurchase != models.EUService) {
			return BuiltExpense{}, apierr.BadRequest("EU_PURCHASE_INVALID", "Select a reverse-charge purchase from another EU country.").On("eu_purchase")
		}
	}
	if specialService && (!ttl || supplier == nil || !vat.SpecialServiceAllowed(ValueOr(supplier.Country, ""), ValueOr(reverseCode, ""), taxPoint.String())) {
		return BuiltExpense{}, apierr.BadRequest("VAT_SERVICE_INVALID", "Choose a foreign reverse-charge service.").On("vat_special_service")
	}
	if day := carUsedOn; day != nil && (!carLimit || day.Before(taxPoint) || !vat.CarLimitPeriod().Contains(day.String())) {
		return BuiltExpense{}, apierr.BadRequest("VAT_CAR_DATE_INVALID", "Choose the first day of use in 2024–2026 on or after the purchase tax point.").On("vat_car_used_on")
	}
	if carLimit {
		eligible := supplier != nil && vat.CarAcquisitionAllowed(ValueOr(supplier.Country, ""), ValueOr(supplier.VatNo, ""), ValueOr(reverseCode, ""), ttl)
		singleCar := len(lines) == 1 && lines[0].Quantity.Equal(numeric.FromInt(1)) && lines[0].UnitPrice.Sign() > 0 && lines[0].VatRate.Equal(numeric.FromInt(21))
		if !company.VatPayer() || !vat.CarLimitPeriod().Contains(taxPoint.String()) || !eligible || !singleCar {
			return BuiltExpense{}, apierr.BadRequest("VAT_CAR_LIMIT_INVALID", "Select one eligible passenger car at the standard VAT rate.").On("vat_car_limit")
		}
	}
	calc := expenseCalculation(company.Country, f.IssuedOn, currency, exchangeRate, supplier, lines, mode, ttl)
	calc.RoundTotal = ValueOr(f.RoundTotal, false)
	totals, err := documents.Calculate(ctx, calc)
	if err != nil {
		return BuiltExpense{}, err
	}

	breakdown, err := expenseVATBreakdown(ctx, calc, totals, ValueOr(reverseCode, ""), local)
	if err != nil {
		return BuiltExpense{}, err
	}
	if cost := f.IncomeTaxCost.Value; cost != nil {
		ceiling := reports.ExpenseCost{
			Total: decimal.FromNumeric(totals.TotalLocal), VAT: decimal.FromNumeric(totals.VatTotalLocal),
			ReverseCharge: ttl, Payer: company.VatPayer(),
			BusinessUse: ValueOr(deduction, 100), Coefficient: ValueOr(coefficient, 100),
		}.Ceiling().Numeric()
		if !cost.IsZero() && (carLimit || !ValueOr(f.TaxDeductible, true) || cost.Sign() != ceiling.Sign() || cost.Abs().Cmp(ceiling.Abs()) > 0) {
			return BuiltExpense{}, apierr.BadRequest("INCOME_TAX_COST_INVALID", "Enter the deductible business cost after recoverable VAT.").On("income_tax_cost")
		}
	}
	method := cmp.Or(f.PaymentMethod, models.PaymentMethodBank)
	custom := f.CustomPaymentMethod
	if method != models.PaymentMethodCustom {
		custom = sent[*string](nil)
	}
	var supplierJSON any
	if supplier != nil {
		supplierJSON = db.NewJSON(*supplier)
	}
	values := db.Values{
		"contact_id":                contactID,
		"supplier":                  supplierJSON,
		"original_number":           f.OriginalNumber,
		"payment_reference":         f.PaymentReference,
		"description":               f.Description,
		"issued_on":                 f.IssuedOn,
		"received_on":               ValueOr(f.ReceivedOn.Value, f.IssuedOn),
		"taxable_fulfillment_due":   taxPoint,
		"due_on":                    f.DueOn.Value,
		"payment_method":            method,
		"custom_payment_method":     custom,
		"document_type":             cmp.Or(f.DocumentType, models.ExpenseTypeInvoice),
		"remind_due_date":           f.RemindDueDate == nil || *f.RemindDueDate,
		"income_tax_cost":           f.IncomeTaxCost.Value,
		"tax_deductible":            f.TaxDeductible == nil || *f.TaxDeductible,
		"bank_account_number":       f.BankAccountNumber,
		"iban":                      f.IBAN,
		"swift_bic":                 f.SwiftBIC,
		"currency":                  currency,
		"exchange_rate":             exchangeRate,
		"round_total":               calc.RoundTotal,
		"rounding":                  totals.Rounding,
		"vat_price_mode":            mode,
		"transferred_tax_liability": ttl,
		"reverse_charge_code":       reverseCode,
		"vat_deduction_percent":     deduction,
		"vat_coefficient":           coefficient,
		"vat_car_limit":             carLimit,
		"vat_car_used_on":           carUsedOn,
		"eu_purchase":               f.EUPurchase,
		"vat_special_service":       specialService,
		"lines":                     storedLines(lines),
		"line_summaries":            db.NewJSON(totals.LineSummaries),
		"subtotal":                  totals.Subtotal,
		"vat_total":                 totals.VatTotal,
		"total":                     totals.Total,
		"subtotal_local":            totals.SubtotalLocal,
		"vat_total_local":           totals.VatTotalLocal,
		"total_local":               totals.TotalLocal,
		"vat_rows":                  db.NewJSON(totals.VatRows),
		"vat_rc_breakdown":          breakdown,
		"custom_id":                 f.CustomID,
		"private_note":              f.PrivateNote,
		"vat_payer":                 payer,
	}
	if existing == nil || existing.Currency != currency {
		values["paid_amount"] = zeroBalance(currency)
	}
	return BuiltExpense{Totals: totals, TransferredTaxLiability: ttl, VatPriceMode: mode, values: values}, nil
}

func expenseCalculation(country string, issuedOn date.Date, currency string, rate numeric.Decimal, supplier *models.PartySnapshot, lines []models.DocumentLine, mode models.VatPriceMode, selfAssessed bool) documents.Calculation {
	party := models.PartySnapshot{Country: &country}
	if supplier != nil {
		party = *supplier
	}
	return documents.Calculation{
		Regime: country, IssuedOn: issuedOn, Currency: currency, ExchangeRate: rate, Supplier: party,
		Lines: lines, ChargeVat: true, VatPriceMode: mode, SelfAssessed: selfAssessed,
	}
}

func StoreExpense(ctx context.Context, accountID int64, createdBy *int64, f ExpenseForm) (int64, error) {
	return storeExpense(ctx, accountID, createdBy, f, nil)
}

func storeExpense(ctx context.Context, accountID int64, createdBy *int64, f ExpenseForm, generatorID *int64) (int64, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		dc, err := documentContextOf(ctx, accountID)
		if err != nil {
			return 0, err
		}
		if generatorID != nil {
			f.VATDeductionPercent.Value = copiedDeduction(dc.company, f.VATDeductionPercent.Value)
		}
		b, err := buildExpense(ctx, dc, accountID, f, nil)
		if err != nil {
			return 0, err
		}
		draft := f.Draft != nil && *f.Draft
		assigned, err := assignExpenseNumber(ctx, accountID, numberRequest{
			wanted: f.Number, seriesID: f.NumberSeriesID, issuedOn: f.IssuedOn, draft: draft,
		}, !draft)
		if err != nil {
			return 0, err
		}
		maps.Copy(b.values, assigned.values())
		now := date.Now(ctx)
		b.values["account_id"], b.values["draft"], b.values["status"], b.values["created_by_id"] = accountID, draft, models.ExpenseOpen, createdBy
		b.values["created_at"], b.values["updated_at"] = now, now
		if generatorID != nil {
			b.values["generator_id"] = *generatorID
		}
		id, err := db.Table("expenses").InsertGetID(ctx, b.values)
		if err != nil {
			return 0, fmt.Errorf("insert expense: %w", err)
		}
		if err := syncExpenseStock(ctx, accountID, id); err != nil {
			return 0, err
		}
		if err := setAttachments(ctx, accountID, ExpenseFiles(id), f.AttachmentIDs); err != nil {
			return 0, err
		}
		if err := setTags(ctx, accountID, &models.Expense{ID: id}, f.Tags); err != nil {
			return 0, err
		}
		if !draft {
			if err := LogEvent(ctx, accountID, models.EventExpenseCreated, EventRefs{ExpenseID: &id, ContactID: f.ContactID.Value}); err != nil {
				return 0, err
			}
		}
		if f.InboxFileID == nil {
			return id, nil
		}
		return id, attachToExpense(ctx, accountID, *f.InboxFileID, id)
	})
}

func UpdateExpense(ctx context.Context, accountID, id int64, f ExpenseForm) error {
	return updateExpense(ctx, accountID, id, func(models.Expense) (ExpenseForm, error) { return f, nil })
}

func ChangeExpense(ctx context.Context, accountID, id int64, f ExpenseForm) error {
	f.EditVersion = ""
	return updateExpense(ctx, accountID, id, f.over)
}

func (f ExpenseForm) over(e models.Expense) (ExpenseForm, error) {
	stored := expenseFormOf(e)
	if f.Currency != "" && f.Currency != e.Currency {
		stored.ExchangeRate = validation.Sometimes[*numeric.Decimal]{}
	}
	lines, err := changedLines(stored.Lines, f.Lines, f.LineChanges)
	f.Lines, f.LineChanges = lines, nil
	return overStored(f, stored), err
}

func updateExpense(ctx context.Context, accountID, id int64, formOf func(models.Expense) (ExpenseForm, error)) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		existing, err := db.Table("expenses").WhereEq("account_id", accountID).WhereEq("id", id).
			LockForNoKeyUpdate().First[models.Expense](ctx)
		if err != nil {
			return notFound[models.Expense](err)
		}
		if err := AssertExpenseUnlocked(existing); err != nil {
			return err
		}
		dc, err := documentContextOf(ctx, accountID)
		if err != nil {
			return err
		}
		f, err := formOf(ExpenseForEdit(existing, dc.company))
		if err != nil {
			return err
		}
		if err := checkEditVersion(f.EditVersion, existing.EditVersion); err != nil {
			return err
		}
		if f.Currency != "" && f.Currency != existing.Currency && existing.PaidAmount.Sign() != 0 {
			return errExpenseRefused.On("currency")
		}
		b, err := buildExpense(ctx, dc, accountID, f, &existing)
		if err != nil {
			return err
		}
		finalize := existing.Draft && f.Draft != nil && !*f.Draft
		renumber := f.Number != nil && *f.Number != "" && (existing.Number == nil || *f.Number != *existing.Number)
		if finalize || renumber || (existing.Draft && f.NumberSeriesID.Present) {
			assigned, err := assignExpenseNumber(ctx, accountID, numberRequest{
				stored: assignedNumber{Number: existing.Number, Period: existing.NumberPeriod, SeriesID: existing.NumberSeriesID, Seq: existing.NumberSeq},
				except: id, wanted: f.Number, seriesID: f.NumberSeriesID, issuedOn: f.IssuedOn, draft: existing.Draft && !finalize,
			}, finalize)
			if err != nil {
				return err
			}
			maps.Copy(b.values, assigned.values())
		}
		if finalize {
			b.values["draft"] = false
		}
		if existing.Status == models.ExpensePaid && b.Total.Cmp(existing.Total) != 0 && existing.PaidAmount.Cmp(b.Total) < 0 {
			b.values["status"], b.values["paid_on"] = models.ExpenseOpen, nil
		} else if b.Total.Cmp(existing.Total) != 0 && existing.PaidAmount.Sign() > 0 && existing.PaidAmount.Cmp(b.Total) >= 0 {
			paidOn, err := paymentCompletionDate(ctx, expensePaymentKind, id, b.Total)
			if err != nil {
				return err
			}
			b.values["status"], b.values["paid_on"] = models.ExpensePaid, paidOn
		}
		b.values["edit_version"] = nextEditVersion(false, "")
		if _, err = model.Query[models.Expense]().WhereEq("id", id).Update(ctx, b.values); err != nil {
			return err
		}
		if err := syncExpenseStock(ctx, accountID, id); err != nil {
			return err
		}
		if err := setAttachments(ctx, accountID, ExpenseFiles(id), f.AttachmentIDs); err != nil {
			return err
		}
		if err := setTags(ctx, accountID, &models.Expense{ID: id}, f.Tags); err != nil {
			return err
		}
		updated, err := Find[models.Expense](ctx, accountID, id)
		if err != nil {
			return err
		}
		if finalize {
			return expenseEvent(ctx, updated, models.EventExpenseCreated, nil)
		}
		return expenseEvent(ctx, updated, models.EventExpenseUpdated, nil)
	})
}

func TrashExpense(ctx context.Context, accountID, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		e, err := findForUpdate[models.Expense](ctx, accountID, id)
		if err != nil {
			return err
		}
		if err := assertExpenseAllows(e, func(a models.ExpenseActions) bool { return a.Delete }); err != nil {
			return err
		}
		if err := moveToTrash[models.Expense](ctx, e.ID); err != nil {
			return err
		}
		if err := syncExpenseStock(ctx, accountID, e.ID); err != nil {
			return err
		}
		return expenseEvent(ctx, e, models.EventExpenseDeleted, nil)
	})
}

func RestoreExpense(ctx context.Context, accountID, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		e, err := findTrashedExpense(ctx, accountID, id)
		if err != nil {
			return err
		}
		if err := restoreFromTrash[models.Expense](ctx, e.ID); err != nil {
			return err
		}
		if err := syncExpenseStock(ctx, accountID, e.ID); err != nil {
			return err
		}
		return expenseEvent(ctx, e, models.EventExpenseRestored, nil)
	})
}

func DeleteExpense(ctx context.Context, accountID, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		e, err := findTrashedExpense(ctx, accountID, id)
		if err != nil {
			return err
		}
		return purge[models.Expense](ctx, e.ID, ExpenseFiles(e.ID))
	})
}

func LockExpense(ctx context.Context, accountID, id int64) error {
	return changeExpense(ctx, accountID, id, models.EventExpenseLocked, func(a models.ExpenseActions) bool { return a.Lock }, func(ctx context.Context, _ models.Expense) (db.Values, error) {
		return db.Values{"locked_at": date.Now(ctx)}, nil
	})
}

func UnlockExpense(ctx context.Context, accountID, id int64) error {
	return changeExpense(ctx, accountID, id, models.EventExpenseUnlocked, func(a models.ExpenseActions) bool { return a.Unlock }, func(context.Context, models.Expense) (db.Values, error) {
		return db.Values{"locked_at": nil}, nil
	})
}

func ExpenseDetailOf(ctx context.Context, accountID, id int64) (ExpenseDetail, error) {
	e, err := Find[models.Expense](ctx, accountID, id)
	if err != nil {
		return ExpenseDetail{}, err
	}
	return ExpenseDetailFrom(ctx, e)
}

func ExpenseDetailFrom(ctx context.Context, e models.Expense) (ExpenseDetail, error) {
	payments, err := paymentsOf(expensePaymentKind, e.ID).Get[PaymentView](ctx)
	if err != nil {
		return ExpenseDetail{}, err
	}
	own, err := expenseOwnBankAccount(ctx, e.AccountID)
	if err != nil {
		return ExpenseDetail{}, err
	}
	local, err := LocalCurrency(ctx, e.AccountID)
	if err != nil {
		return ExpenseDetail{}, err
	}
	accounts, err := paymentAccounts(ctx, e.AccountID, e.Currency, own, local)
	if err != nil {
		return ExpenseDetail{}, err
	}
	creator, err := expenseCreatorName(ctx, e)
	if err != nil {
		return ExpenseDetail{}, err
	}
	attachments, err := AttachmentsOf(ctx, ExpenseFiles(e.ID))
	if err != nil {
		return ExpenseDetail{}, err
	}
	if err := model.Load(ctx, &e, "tags"); err != nil {
		return ExpenseDetail{}, err
	}
	view := e.View(models.Today(ctx))
	view.Tags = tagRefs(e.Tags)
	d := ExpenseDetail{
		ExpenseView: view, CreatedByName: creator, Payments: payments,
		PaymentAccounts: accounts, Attachments: attachments,
	}
	for _, a := range accounts {
		if !a.Foreign {
			d.PaymentBankAccountID = &a.ID
			break
		}
		if d.PaymentBankAccountID == nil && a.Currency == local {
			d.PaymentBankAccountID = &a.ID
		}
	}
	return d, nil
}

func expenseCreatorName(ctx context.Context, e models.Expense) (*string, error) {
	query := db.Table("users")
	if e.CreatedByID != nil {
		query = query.WhereEq("users.id", *e.CreatedByID)
	} else {
		query = query.Join("memberships", "memberships.user_id", "=", "users.id").
			WhereEq("memberships.account_id", e.AccountID).WhereEq("memberships.role", models.RoleOwner).OrderBy("memberships.id")
	}
	names, err := query.Limit(1).Pluck[string](ctx, "name")
	if err != nil || len(names) == 0 {
		return nil, err
	}
	return &names[0], nil
}

func changeExpense(ctx context.Context, accountID, id int64, event models.EventName, allowed func(models.ExpenseActions) bool, change func(context.Context, models.Expense) (db.Values, error)) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		e, err := findForUpdate[models.Expense](ctx, accountID, id)
		if err != nil {
			return err
		}
		if err := assertExpenseAllows(e, allowed); err != nil {
			return err
		}
		values, err := change(ctx, e)
		if err != nil || values == nil {
			return err
		}
		if _, err = model.Query[models.Expense]().WhereEq("id", id).Update(ctx, values); err != nil {
			return err
		}
		return expenseEvent(ctx, e, event, nil)
	})
}

func assertExpenseAllows(e models.Expense, allowed func(models.ExpenseActions) bool) error {
	if e.DeletedAt != nil {
		return errExpenseDeleted
	}
	if allowed(e.Actions()) {
		return nil
	}
	unlocked := e
	unlocked.LockedAt = nil
	if e.LockedAt != nil && allowed(unlocked.Actions()) {
		return errExpenseLocked
	}
	return errExpenseRefused
}

func AssertExpenseUnlocked(e models.Expense) error {
	if e.DeletedAt != nil {
		return errExpenseDeleted
	}
	if e.LockedAt != nil {
		return errExpenseLocked
	}
	return nil
}

func findTrashedExpense(ctx context.Context, accountID, id int64) (models.Expense, error) {
	e, err := findForUpdate[models.Expense](ctx, accountID, id)
	if err != nil {
		return models.Expense{}, err
	}
	if e.DeletedAt == nil {
		return models.Expense{}, errExpenseNotTrashed
	}
	return e, nil
}
