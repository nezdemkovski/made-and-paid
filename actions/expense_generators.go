package actions

import (
	"cmp"
	"context"
	"fmt"
	"strconv"

	"github.com/invopop/gobl/num"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/support/apierr"
	"app/support/money"
	"app/support/recurrence"
	"app/support/tax/reports"
)

var (
	ErrExpenseGeneratorNotFound = apierr.NotFound("EXPENSE_GENERATOR_NOT_FOUND", "Recurring expense not found")
)

type ExpenseGeneratorForm struct {
	Name                    string                                 `json:"name"`
	ContactID               *int64                                 `json:"contact_id"`
	StartOn                 date.Date                              `json:"start_on"`
	Lines                   []models.DocumentLine                  `json:"lines"`
	LineChanges             []LineChange                           `json:"line_changes,omitempty"`
	Draft                   *bool                                  `json:"draft,omitempty"`
	DocumentType            models.ExpenseDocumentType             `json:"document_type,omitempty"`
	OriginalNumber          validation.Sometimes[*string]          `json:"original_number,omitzero"`
	PaymentReference        validation.Sometimes[*string]          `json:"payment_reference,omitzero"`
	Description             validation.Sometimes[*string]          `json:"description,omitzero"`
	LastDayInMonth          *bool                                  `json:"last_day_in_month,omitempty"`
	PeriodCount             *int                                   `json:"period_count,omitempty"`
	PeriodUnit              models.RecurrenceUnit                  `json:"period_unit,omitempty"`
	EndOn                   validation.Sometimes[*date.Date]       `json:"end_on,omitzero"`
	Due                     *int                                   `json:"due,omitempty"`
	RemindDueDate           *bool                                  `json:"remind_due_date,omitempty"`
	TaxDeductible           *bool                                  `json:"tax_deductible,omitempty"`
	PaymentMethod           models.PaymentMethod                   `json:"payment_method,omitempty"`
	CustomPaymentMethod     validation.Sometimes[*string]          `json:"custom_payment_method,omitzero"`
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
	VATDeductionPercent     validation.Sometimes[*int]             `json:"vat_deduction_percent,omitzero"`
	Active                  *bool                                  `json:"active,omitempty"`
	Tags                    []string                               `json:"tags,omitempty"`
}

func (f *ExpenseGeneratorForm) Rules() validation.Rules {
	return validation.For(f, f.rules(rule.Required, nil)...)
}

func (f *ExpenseGeneratorForm) ChangeRules() []validation.FieldRules {
	return f.rules(notNull{}, notNull{})
}

func (f *ExpenseGeneratorForm) rules(required, given validation.Rule) []validation.FieldRules {
	return []validation.FieldRules{
		rule.Field(&f.Name, required, generatorNameRule),
		rule.Field(&f.ContactID, required),
		rule.Field(&f.StartOn, required),
		rule.Field(&f.Lines, given, documentLineLimitRule),
		rule.Field(&f.LineChanges, documentLineLimitRule),
		rule.Field(&f.Draft, given),
		rule.Field(&f.DocumentType, given, expenseTypeRule),
		rule.Field(&f.OriginalNumber, expenseOriginalNumberRule),
		rule.Field(&f.IBAN, expenseIBANRule),
		rule.Field(&f.SwiftBIC, expenseBICRule),
		rule.Field(&f.PaymentReference, documentPaymentReferenceRules...),
		rule.Field(&f.LastDayInMonth, given),
		rule.Field(&f.PeriodCount, given),
		rule.Field(&f.PeriodCount, expenseGeneratorPeriodCountRules...),
		rule.Field(&f.PeriodUnit, given, generatorPeriodUnitRule),
		rule.Field(&f.Due, given),
		rule.Field(&f.Due, expenseGeneratorDueRules...),
		rule.Field(&f.RemindDueDate, given),
		rule.Field(&f.TaxDeductible, given),
		rule.Field(&f.PaymentMethod, given, documentPaymentMethodRule),
		rule.Field(&f.Currency, given, documentCurrencyRule),
		rule.Field(&f.RoundTotal, given),
		rule.Field(&f.VatPriceMode, given, documentVATPriceModeRule),
		rule.Field(&f.TransferredTaxLiability, given),
		rule.Field(&f.ReverseChargeCode, reverseChargeCode),
		rule.Field(&f.EUPurchase, given),
		rule.Field(&f.VATDeductionPercent, expenseVATDeductionPercentRule),
		rule.Field(&f.Active, given),
		rule.Field(&f.Tags, given),
		rule.Field(&f.Tags, documentTagRules...),
	}
}

type RecurringExpenseSum struct {
	Count int             `json:"count"`
	Net   numeric.Decimal `json:"net"`
}

type RecurringExpenseStats struct {
	Next30Days RecurringExpenseSum `json:"next_30_days"`
	RestOfYear RecurringExpenseSum `json:"rest_of_year"`
	Year       RecurringExpenseSum `json:"year"`
	Active     int                 `json:"active"`
}

func expenseGeneratorFormOf(g models.ExpenseGenerator) ExpenseGeneratorForm {
	return ExpenseGeneratorForm{
		Name: g.Name, ContactID: new(ValueOr(g.ContactID, 0)), StartOn: g.StartOn, Lines: g.Lines.V, Draft: &g.Draft, DocumentType: g.DocumentType,
		OriginalNumber: sent(g.OriginalNumber), PaymentReference: sent(g.PaymentReference), Description: sent(g.Description),
		LastDayInMonth: &g.LastDayInMonth, PeriodCount: &g.PeriodCount, PeriodUnit: g.PeriodUnit, EndOn: sent(g.EndOn), Due: &g.Due,
		RemindDueDate: &g.RemindDueDate, TaxDeductible: &g.TaxDeductible, PaymentMethod: g.PaymentMethod,
		CustomPaymentMethod: sent(g.CustomPaymentMethod), BankAccountNumber: sent(g.BankAccountNumber), IBAN: sent(g.IBAN),
		SwiftBIC: sent(g.SwiftBIC), Currency: g.Currency, ExchangeRate: sent(&g.ExchangeRate), RoundTotal: &g.RoundTotal, VatPriceMode: g.VatPriceMode,
		TransferredTaxLiability: &g.TransferredTaxLiability, ReverseChargeCode: sent(g.ReverseChargeCode), VATDeductionPercent: sent(g.VATDeductionPercent), EUPurchase: g.EUPurchase,
		Active: &g.Active, Tags: g.Tags.V,
	}
}

func ExpenseGeneratorViewOf(ctx context.Context, accountID, id int64) (models.ExpenseGeneratorView, error) {
	g, err := Find[models.ExpenseGenerator](ctx, accountID, id)
	if err != nil {
		return models.ExpenseGeneratorView{}, err
	}
	views, err := ExpenseGeneratorViews(ctx, accountID, []models.ExpenseGenerator{g})
	if err != nil {
		return models.ExpenseGeneratorView{}, err
	}
	return views[0], nil
}

func ExpenseGeneratorsForList(accountID int64) *model.Builder[models.ExpenseGenerator] {
	return model.Query[models.ExpenseGenerator]().Scope(models.InAccount[models.ExpenseGenerator](accountID)).OrderByDesc("active").OrderByDesc("id")
}

func ExpenseGeneratorViews(ctx context.Context, accountID int64, list []models.ExpenseGenerator) ([]models.ExpenseGeneratorView, error) {
	if err := model.LoadManyWhere(ctx, list, "contact", models.InAccount[models.Contact](accountID)); err != nil {
		return nil, err
	}
	views := make([]models.ExpenseGeneratorView, 0, len(list))
	for _, g := range list {
		views = append(views, g.View())
	}
	return views, nil
}

func StoreExpenseGenerator(ctx context.Context, accountID int64, f ExpenseGeneratorForm) (int64, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		today := models.Today(ctx)
		if f.StartOn.Before(today) {
			return 0, errStartInPast
		}
		dc, err := documentContextOf(ctx, accountID)
		if err != nil {
			return 0, err
		}
		values, err := expenseGeneratorValues(ctx, dc, accountID, f)
		if err != nil {
			return 0, err
		}
		scheduleExpenseGenerator(f, 0, values)
		now := date.Now(ctx)
		values["account_id"], values["created_at"], values["updated_at"] = accountID, now, now
		id, err := db.Table("expense_generators").InsertGetID(ctx, values)
		if err != nil {
			return 0, fmt.Errorf("insert expense generator: %w", err)
		}
		return id, issueScheduledExpenses(ctx, accountID, id, today)
	})
}

func UpdateExpenseGenerator(ctx context.Context, accountID, id int64, f ExpenseGeneratorForm) error {
	return updateExpenseGenerator(ctx, accountID, id, func(models.ExpenseGenerator) (ExpenseGeneratorForm, error) { return f, nil })
}

func ChangeExpenseGenerator(ctx context.Context, accountID, id int64, f ExpenseGeneratorForm) error {
	return updateExpenseGenerator(ctx, accountID, id, f.over)
}

func (f ExpenseGeneratorForm) over(g models.ExpenseGenerator) (ExpenseGeneratorForm, error) {
	stored := expenseGeneratorFormOf(g)
	if f.Currency != "" && f.Currency != g.Currency {
		stored.ExchangeRate = validation.Sometimes[*numeric.Decimal]{}
	}
	lines, err := changedLines(stored.Lines, f.Lines, f.LineChanges)
	f.Lines, f.LineChanges = lines, nil
	return overStored(f, stored), err
}

func updateExpenseGenerator(ctx context.Context, accountID, id int64, formOf func(models.ExpenseGenerator) (ExpenseGeneratorForm, error)) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		existing, err := findForUpdate[models.ExpenseGenerator](ctx, accountID, id)
		if err != nil {
			return err
		}
		dc, err := documentContextOf(ctx, accountID)
		if err != nil {
			return err
		}
		existing.VATDeductionPercent = copiedDeduction(dc.company, existing.VATDeductionPercent)
		f, err := formOf(existing)
		if err != nil {
			return err
		}
		values, err := expenseGeneratorValues(ctx, dc, accountID, f)
		if err != nil {
			return err
		}
		today := models.Today(ctx)
		rescheduled := existing.StartOn != f.StartOn || expenseSchedule(existing) != f.schedule()
		if rescheduled && f.StartOn.Before(today) {
			return errStartInPast
		}
		occurrences := existing.Occurrences
		if rescheduled {
			occurrences = expenseStartIndex(existing, f.schedule(), f.StartOn)
		}
		scheduleExpenseGenerator(f, occurrences, values)
		resumed := !existing.Active && values["active"] == true
		if next, ok := values["next_occurrence_on"].(*date.Date); resumed && ok && next != nil && next.Before(today) {
			return errResumeStartInPast
		}
		if _, err := model.Query[models.ExpenseGenerator]().WhereEq("id", id).Update(ctx, values); err != nil {
			return err
		}
		return issueScheduledExpenses(ctx, accountID, id, today)
	})
}

func issueScheduledExpenses(ctx context.Context, accountID, id int64, today date.Date) error {
	created, err := createDueExpenses(ctx, id, today)
	if err != nil || created > 0 {
		return err
	}
	return announceChange(ctx, accountID)
}

func DeleteExpenseGenerator(ctx context.Context, accountID, id int64) error {
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		if _, err := Find[models.ExpenseGenerator](ctx, accountID, id); err != nil {
			return err
		}
		_, err := model.Query[models.ExpenseGenerator]().WhereEq("id", id).Delete(ctx)
		return err
	})
}

func DeleteExpenseGenerators(ctx context.Context, accountID int64) error {
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		_, err := model.Query[models.ExpenseGenerator]().WhereEq("account_id", accountID).Delete(ctx)
		return err
	})
}

func CreateDueExpenses(ctx context.Context, on *date.Date) (int, error) {
	due := db.Table("expense_generators").WhereEq("active", true)
	return runDueGenerators(ctx, due, "expense generator", on, createDueExpenses)
}

func RecurringExpenseStatsOf(ctx context.Context, accountID int64) (RecurringExpenseStats, error) {
	list, err := model.Query[models.ExpenseGenerator]().WhereEq("account_id", accountID).WhereEq("active", true).Get(ctx)
	if err != nil {
		return RecurringExpenseStats{}, err
	}
	h := horizonsOf(models.Today(ctx))
	stats := RecurringExpenseStats{Active: len(list)}
	var plans []reports.RecurringPlan
	for _, g := range list {
		if g.NextOccurrenceOn == nil {
			continue
		}
		n, s := g.Occurrences, expenseSchedule(g)
		dates := occurrencesUntil(*g.NextOccurrenceOn, h.year, g.EndOn, func(date.Date) date.Date {
			n++
			return s.Occurrence(g.StartOn, n)
		})
		bases := make([]num.Amount, 0, len(g.VatRows.V))
		for _, r := range g.VatRows.V {
			bases = append(bases, money.MustAmount(r.BaseLocal))
		}
		plans = append(plans, reports.RecurringPlan{Net: bases, Gross: bases, Counts: h.count(dates)})
	}
	sums := reports.RecurringTotals(plans, reportCurrency(ctx).Def().Subunits)
	for _, s := range sums {
		sum := RecurringExpenseSum{Count: s.Count, Net: money.FromAmount(s.Net)}
		switch s.Key {
		case horizonNext30Days:
			stats.Next30Days = sum
		case horizonRestOfYear:
			stats.RestOfYear = sum
		case horizonYear:
			stats.Year = sum
		}
	}
	return stats, nil
}

func expenseGeneratorValues(ctx context.Context, dc documentContext, accountID int64, f ExpenseGeneratorForm) (db.Values, error) {
	if end := f.EndOn.Value; end != nil && end.Before(f.StartOn) {
		return nil, errEndBeforeStart
	}
	defaults := dc.settings
	b, err := buildExpense(ctx, dc, accountID, ExpenseForm{
		Lines: f.Lines, IssuedOn: f.StartOn, ContactID: sent(f.ContactID), DocumentType: f.DocumentType,
		PaymentMethod: f.PaymentMethod, CustomPaymentMethod: f.CustomPaymentMethod, Currency: f.Currency,
		ExchangeRate: f.ExchangeRate, RoundTotal: f.RoundTotal, VatPriceMode: f.VatPriceMode, TransferredTaxLiability: f.TransferredTaxLiability,
		ReverseChargeCode: f.ReverseChargeCode, VATDeductionPercent: f.VATDeductionPercent, EUPurchase: f.EUPurchase,
	}, nil)
	if err != nil {
		return nil, err
	}
	values := db.Values{
		"name":                f.Name,
		"contact_id":          f.ContactID,
		"draft":               ValueOr(f.Draft, true),
		"original_number":     f.OriginalNumber,
		"payment_reference":   f.PaymentReference,
		"description":         f.Description,
		"start_on":            f.StartOn,
		"last_day_in_month":   f.schedule().LastDayInMonth,
		"period_count":        f.schedule().Count,
		"period_unit":         f.schedule().Unit,
		"end_on":              f.EndOn.Value,
		"due":                 ValueOr(f.Due, defaults.Due),
		"remind_due_date":     ValueOr(f.RemindDueDate, true),
		"tax_deductible":      ValueOr(f.TaxDeductible, true),
		"bank_account_number": f.BankAccountNumber,
		"iban":                f.IBAN,
		"swift_bic":           f.SwiftBIC,
		"tags":                db.NewJSON(CleanTagNames(f.Tags)),
	}
	for _, c := range []string{"document_type", "payment_method", "custom_payment_method", "currency", "exchange_rate",
		"round_total", "rounding", "vat_price_mode", "transferred_tax_liability", "reverse_charge_code", "vat_deduction_percent", "eu_purchase",
		"lines", "line_summaries", "vat_rows", "subtotal", "total"} {
		values[c] = b.values[c]
	}
	return values, nil
}

func (f ExpenseGeneratorForm) schedule() recurrence.Schedule {
	return recurrence.Schedule{
		Unit: cmp.Or(f.PeriodUnit, models.RecurrenceMonth), Count: ValueOr(f.PeriodCount, 1),
		LastDayInMonth: ValueOr(f.LastDayInMonth, false),
	}
}

func expenseStartIndex(g models.ExpenseGenerator, schedule recurrence.Schedule, start date.Date) int {
	if g.Occurrences > 0 && expenseSchedule(g).Occurrence(g.StartOn, g.Occurrences-1) == recurrence.First(start, schedule.LastDayInMonth) {
		return 1
	}
	return 0
}

func scheduleExpenseGenerator(f ExpenseGeneratorForm, occurrences int, values db.Values) {
	next := nextExpenseOccurrence(f.schedule(), f.StartOn, f.EndOn.Value, occurrences)
	values["occurrences"], values["next_occurrence_on"] = occurrences, next
	values["active"] = ValueOr(f.Active, true) && next != nil
}

func createDueExpenses(ctx context.Context, id int64, today date.Date) (int, error) {
	created := 0
	err := db.Transaction(ctx, func(ctx context.Context) error {
		g, err := model.Query[models.ExpenseGenerator]().
			WhereEq("id", id).WhereEq("active", true).WhereLe("next_occurrence_on", today).
			LockForUpdate().First(ctx)
		if db.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		occurrences, next := g.Occurrences, g.NextOccurrenceOn
		for next != nil && !next.After(today) {
			if _, err := createFromExpenseGenerator(ctx, g, *next); err != nil {
				return err
			}
			created++
			occurrences++
			next = nextExpenseOccurrence(expenseSchedule(g), g.StartOn, g.EndOn, occurrences)
		}
		_, err = model.Query[models.ExpenseGenerator]().WhereEq("id", id).Update(ctx, db.Values{
			"occurrences": occurrences, "next_occurrence_on": next, "active": next != nil,
		})
		return err
	})
	if err != nil {
		return 0, err
	}
	return created, nil
}

func createFromExpenseGenerator(ctx context.Context, g models.ExpenseGenerator, on date.Date) (int64, error) {
	dueOn := on.AddDays(g.Due)
	tags := g.Tags.V
	rate := &g.ExchangeRate
	if !issuedOnCreationDay(ctx, g.CreatedAt, on) {
		var err error
		rate, err = recurringExchangeRate(ctx, g.AccountID, g.Currency, on, rate)
		if err != nil {
			return 0, err
		}
	}
	id, err := storeExpense(ctx, g.AccountID, nil, ExpenseForm{
		Lines: recurrence.FillLineVariables(g.Lines.V, on), IssuedOn: on, ContactID: sent(g.ContactID), Draft: &g.Draft,
		OriginalNumber: sent(recurrence.FillOptional(g.OriginalNumber, on)), PaymentReference: sent(g.PaymentReference),
		Description: sent(recurrence.FillOptional(g.Description, on)), DocumentType: g.DocumentType, ReceivedOn: sent(&on),
		TaxableFulfillmentDue: sent(&on), DueOn: sent(&dueOn), PaymentMethod: g.PaymentMethod, CustomPaymentMethod: sent(g.CustomPaymentMethod),
		RemindDueDate: &g.RemindDueDate, TaxDeductible: &g.TaxDeductible, BankAccountNumber: sent(g.BankAccountNumber),
		IBAN: sent(g.IBAN), SwiftBIC: sent(g.SwiftBIC), Currency: g.Currency, ExchangeRate: sent(rate), RoundTotal: &g.RoundTotal, VatPriceMode: g.VatPriceMode,
		TransferredTaxLiability: &g.TransferredTaxLiability, ReverseChargeCode: sent(g.ReverseChargeCode), VATDeductionPercent: sent(g.VATDeductionPercent), EUPurchase: g.EUPurchase,
		Tags: &tags,
	}, &g.ID)
	if err != nil {
		return 0, err
	}
	if err := LogEvent(ctx, g.AccountID, models.EventExpenseCreatedRecurring, EventRefs{ExpenseID: &id, ContactID: g.ContactID, Detail: &g.Name}); err != nil {
		return 0, err
	}
	result := string(models.RecurringExpenseCreated)
	if g.Draft {
		result = string(models.RecurringExpenseDraft)
	}
	key := "generator:" + strconv.FormatInt(g.ID, 10) + ":" + on.String()
	return id, raiseTodo(ctx, g.AccountID, models.TodoRecurringExpense, key, todoRefs{detail: &result, expenseID: &id, expenseGeneratorID: &g.ID})
}

func nextExpenseOccurrence(s recurrence.Schedule, start date.Date, end *date.Date, occurrences int) *date.Date {
	next := s.Occurrence(start, occurrences)
	if end != nil && next.After(*end) {
		return nil
	}
	return &next
}

func expenseSchedule(g models.ExpenseGenerator) recurrence.Schedule {
	return recurrence.Schedule{Unit: g.PeriodUnit, Count: g.PeriodCount, LastDayInMonth: g.LastDayInMonth}
}
