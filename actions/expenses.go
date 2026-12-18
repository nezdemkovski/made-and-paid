package actions

import (
	"cmp"
	"context"
	"fmt"
	"maps"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/support/apierr"
	"app/support/documents"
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

	Lines                   []models.DocumentLine            `json:"lines"`
	IssuedOn                date.Date                        `json:"issued_on"`
	ContactID               *int64                           `json:"contact_id,omitempty"`
	Draft                   *bool                            `json:"draft,omitempty"`
	Number                  *string                          `json:"number,omitempty"`
	NumberSeriesID          validation.Sometimes[*int64]     `json:"number_series_id,omitzero"`
	OriginalNumber          validation.Sometimes[*string]    `json:"original_number,omitzero"`
	PaymentReference        validation.Sometimes[*string]    `json:"payment_reference,omitzero"`
	Description             validation.Sometimes[*string]    `json:"description,omitzero"`
	DocumentType            models.ExpenseDocumentType       `json:"document_type,omitempty"`
	ReceivedOn              validation.Sometimes[*date.Date] `json:"received_on,omitzero"`
	TaxableFulfillmentDue   *date.Date                       `json:"taxable_fulfillment_due,omitempty"`
	DueOn                   *date.Date                       `json:"due_on,omitempty"`
	PaymentMethod           models.PaymentMethod             `json:"payment_method,omitempty"`
	CustomPaymentMethod     validation.Sometimes[*string]    `json:"custom_payment_method,omitzero"`
	RemindDueDate           *bool                            `json:"remind_due_date,omitempty"`
	TaxDeductible           *bool                            `json:"tax_deductible,omitempty"`
	BankAccountNumber       validation.Sometimes[*string]    `json:"bank_account_number,omitzero"`
	IBAN                    validation.Sometimes[*string]    `json:"iban,omitzero"`
	SwiftBIC                validation.Sometimes[*string]    `json:"swift_bic,omitzero"`
	Currency                string                           `json:"currency,omitempty"`
	ExchangeRate            *numeric.Decimal                 `json:"exchange_rate,omitempty"`
	RoundTotal              bool                             `json:"round_total"`
	VatPriceMode            models.VatPriceMode              `json:"vat_price_mode,omitempty"`
	TransferredTaxLiability *bool                            `json:"transferred_tax_liability,omitempty"`
	ReverseChargeCode       *string                          `json:"reverse_charge_code,omitempty"`
	VATDeductionPercent     *int                             `json:"vat_deduction_percent,omitempty"`
	CustomID                validation.Sometimes[*string]    `json:"custom_id,omitzero"`
	PrivateNote             validation.Sometimes[*string]    `json:"private_note,omitzero"`
	InboxFileID             *int64                           `json:"inbox_file_id,omitempty"`
	AttachmentIDs           *[]int64                         `json:"attachment_ids,omitempty"`
	Tags                    *[]string                        `json:"tags,omitempty"`
}

func (f *ExpenseForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CustomID, rule.Max(255)),

		rule.Field(&f.ReverseChargeCode, rule.Regex(`^[0-9][0-9A-Za-z]{0,2}$`)),
		rule.Field(&f.VATDeductionPercent, rule.Between(0, 100)),
		rule.Field(&f.Lines, rule.Max(500)),
		rule.Field(&f.IssuedOn, rule.Required),
		rule.Field(&f.ReceivedOn, rule.Required),
		rule.Field(&f.Number, rule.Max(50)),
		rule.Field(&f.OriginalNumber, rule.Max(100)),
		rule.Field(&f.IBAN, rule.Func(ValidIBAN)),
		rule.Field(&f.SwiftBIC, rule.Func(ValidBIC)),
		rule.Field(&f.PaymentReference, rule.Max(10), rule.Regex(`^\d*$`)),
		rule.Field(&f.DocumentType, rule.In(models.ExpenseDocumentTypes...)),
		rule.Field(&f.PaymentMethod, rule.In(models.PaymentMethods...)),
		rule.Field(&f.Currency, rule.Func(ValidCurrency)),
		rule.Field(&f.VatPriceMode, rule.In(models.VatPriceModes...)),
		rule.Field(&f.AttachmentIDs, rule.Max(MaxAttachments)),
		rule.Field(&f.Tags, rule.Max(MaxDocumentTags), rule.Each(rule.Max(TagNameMaxLength))),
	)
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

func BuildExpense(ctx context.Context, accountID int64, f ExpenseForm) (BuiltExpense, error) {
	dc, err := documentContextOf(ctx, accountID)
	if err != nil {
		return BuiltExpense{}, err
	}
	return buildExpense(ctx, dc, accountID, f, nil)
}

func buildExpense(ctx context.Context, dc documentContext, accountID int64, f ExpenseForm, existing *models.Expense) (BuiltExpense, error) {
	company, defaults, local := dc.company, dc.settings, dc.local
	if !CapabilitiesFor(company.Country).VATReportingFields {
		if f.ReverseChargeCode != nil {
			return BuiltExpense{}, ErrCountryUnsupported.On("reverse_charge_code")
		}
		if f.VATDeductionPercent != nil {
			return BuiltExpense{}, ErrCountryUnsupported.On("vat_deduction_percent")
		}
	}
	var supplier *models.PartySnapshot
	if existing != nil && !existing.Draft && existing.Supplier != nil && ValueOr(existing.ContactID, 0) == ValueOr(f.ContactID, 0) {
		supplier = &existing.Supplier.V
	} else if f.ContactID != nil {
		c, err := Find[models.Contact](ctx, accountID, *f.ContactID)
		if err != nil {
			return BuiltExpense{}, errSupplierNotFound
		}
		s := ClientOf(c)
		supplier = &s
	}

	canReverse := company.CanReverseCharge() || existing != nil && !existing.Draft && existing.TransferredTaxLiability
	ttl := canReverse && f.TransferredTaxLiability != nil && *f.TransferredTaxLiability
	currency := cmp.Or(f.Currency, defaults.Currency)
	exchangeRate, err := documentRate(ctx, accountID, currency, local, f.ExchangeRate)
	if err != nil {
		return BuiltExpense{}, err
	}
	mode := cmp.Or(f.VatPriceMode, defaults.VatPriceMode)
	if ttl {
		mode = models.VatPriceWithoutVat
	}
	lines := documents.CleanLines(f.Lines, true)
	calc := expenseCalculation(company.Country, f.IssuedOn, currency, exchangeRate, supplier, lines, mode, ttl)
	calc.RoundTotal = f.RoundTotal
	totals, err := documents.Calculate(calc)
	if err != nil {
		return BuiltExpense{}, err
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
		"contact_id":                f.ContactID,
		"supplier":                  supplierJSON,
		"original_number":           f.OriginalNumber,
		"payment_reference":         f.PaymentReference,
		"description":               f.Description,
		"issued_on":                 f.IssuedOn,
		"received_on":               ValueOr(f.ReceivedOn.Value, f.IssuedOn),
		"taxable_fulfillment_due":   ValueOr(f.TaxableFulfillmentDue, f.IssuedOn),
		"due_on":                    f.DueOn,
		"payment_method":            method,
		"custom_payment_method":     custom,
		"document_type":             cmp.Or(f.DocumentType, models.ExpenseTypeInvoice),
		"remind_due_date":           f.RemindDueDate == nil || *f.RemindDueDate,
		"tax_deductible":            f.TaxDeductible == nil || *f.TaxDeductible,
		"bank_account_number":       f.BankAccountNumber,
		"iban":                      f.IBAN,
		"swift_bic":                 f.SwiftBIC,
		"currency":                  currency,
		"exchange_rate":             exchangeRate,
		"round_total":               f.RoundTotal,
		"rounding":                  totals.Rounding,
		"vat_price_mode":            mode,
		"transferred_tax_liability": ttl,
		"reverse_charge_code":       f.ReverseChargeCode,
		"vat_deduction_percent":     f.VATDeductionPercent,
		"lines":                     storedLines(lines),
		"line_summaries":            db.NewJSON(totals.LineSummaries),
		"subtotal":                  totals.Subtotal,
		"vat_total":                 totals.VatTotal,
		"total":                     totals.Total,
		"subtotal_local":            totals.SubtotalLocal,
		"vat_total_local":           totals.VatTotalLocal,
		"total_local":               totals.TotalLocal,
		"vat_rows":                  db.NewJSON(totals.VatRows),
		"custom_id":                 f.CustomID,
		"private_note":              f.PrivateNote,
		"vat_payer":                 company.VatPayer(),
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

func storeExpense(ctx context.Context, accountID int64, createdBy *int64, f ExpenseForm, set db.Values) (int64, error) {
	var id int64
	err := db.Transaction(ctx, func(ctx context.Context) error {
		b, err := BuildExpense(ctx, accountID, f)
		if err != nil {
			return err
		}
		draft := f.Draft != nil && *f.Draft
		assigned, err := assignExpenseNumber(ctx, accountID, numberRequest{
			wanted: f.Number, seriesID: f.NumberSeriesID, issuedOn: f.IssuedOn, draft: draft,
		}, !draft)
		if err != nil {
			return err
		}
		maps.Copy(b.values, assigned.values())
		now := date.Now(ctx)
		b.values["account_id"], b.values["draft"], b.values["status"], b.values["created_by_id"] = accountID, draft, models.ExpenseOpen, createdBy
		b.values["created_at"], b.values["updated_at"] = now, now
		for k, v := range set {
			b.values[k] = v
		}
		if id, err = db.Table("expenses").InsertGetID(ctx, b.values); err != nil {
			return fmt.Errorf("insert expense: %w", err)
		}
		if err := syncExpenseStock(ctx, accountID, id); err != nil {
			return err
		}
		if err := setAttachments(ctx, accountID, ExpenseFiles(id), f.AttachmentIDs); err != nil {
			return err
		}
		if err := setTags(ctx, accountID, expenseTags, id, f.Tags); err != nil {
			return err
		}
		if !draft {
			if err := LogEvent(ctx, accountID, models.EventExpenseCreated, EventRefs{ExpenseID: &id, ContactID: f.ContactID}); err != nil {
				return err
			}
		}
		if f.InboxFileID == nil {
			return nil
		}
		return attachToExpense(ctx, accountID, *f.InboxFileID, id)
	})
	return id, err
}

func UpdateExpense(ctx context.Context, accountID, id int64, f ExpenseForm) error {
	return updateExpense(ctx, accountID, id, func(models.Expense) (ExpenseForm, error) { return f, nil })
}

func updateExpense(ctx context.Context, accountID, id int64, formOf func(models.Expense) (ExpenseForm, error)) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		existing, err := db.SelectOne[models.Expense](ctx, "select * from expenses where account_id = ? and id = ? for no key update", accountID, id)
		if err != nil {
			return notFound[models.Expense](err)
		}
		if err := AssertExpenseUnlocked(existing); err != nil {
			return err
		}
		f, err := formOf(existing)
		if err != nil {
			return err
		}
		if err := checkEditVersion(f.EditVersion, existing.EditVersion); err != nil {
			return err
		}
		if f.Currency != "" && f.Currency != existing.Currency && existing.PaidAmount.Sign() != 0 {
			return errExpenseRefused.On("currency")
		}
		dc, err := documentContextOf(ctx, accountID)
		if err != nil {
			return err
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
		if !existing.Draft {
			b.values["vat_payer"] = existing.VatPayer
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
		if err := setTags(ctx, accountID, expenseTags, id, f.Tags); err != nil {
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
	tags, err := ExpenseTagsOf(ctx, e.ID)
	if err != nil {
		return ExpenseDetail{}, err
	}
	view := e.View(models.Today(ctx))
	view.Tags = tags[e.ID]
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
