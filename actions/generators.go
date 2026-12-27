package actions

import (
	"cmp"
	"context"
	"fmt"

	"github.com/invopop/gobl/num"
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
	"app/support/money"
	"app/support/recurrence"
	"app/support/tax/reports"
)

var (
	ErrGeneratorNotFound = apierr.NotFound("TEMPLATE_NOT_FOUND", "Template not found")
	errStartInPast       = apierr.BadRequest("START_IN_PAST", "The start cannot be in the past").On("start_on")
	errEndBeforeStart    = apierr.BadRequest("END_BEFORE_START", "The end is before the start").On("end_on")
	errNotRecurring      = apierr.BadRequest("NOT_RECURRING", "The template is not recurring")
)

type GeneratorForm struct {
	Name                    string                           `json:"name"`
	Lines                   []models.DocumentLine            `json:"lines"`
	LineChanges             []LineChange                     `json:"line_changes,omitempty"`
	ContactID               validation.Sometimes[*int64]     `json:"contact_id,omitzero"`
	DocumentType            models.DocumentType              `json:"document_type,omitempty"`
	PaymentMethod           models.PaymentMethod             `json:"payment_method,omitempty"`
	CustomPaymentMethod     validation.Sometimes[*string]    `json:"custom_payment_method,omitzero"`
	HideBankAccount         *bool                            `json:"hide_bank_account,omitempty"`
	Due                     *int                             `json:"due,omitempty"`
	Currency                string                           `json:"currency,omitempty"`
	ExchangeRate            *numeric.Decimal                 `json:"exchange_rate,omitempty"`
	Language                models.Language                  `json:"language,omitempty"`
	BankAccountID           validation.Sometimes[*int64]     `json:"bank_account_id,omitzero"`
	IbanVisibility          models.IbanVisibility            `json:"iban_visibility,omitempty"`
	OrderNumber             validation.Sometimes[*string]    `json:"order_number,omitzero"`
	Theme                   models.Theme                     `json:"theme,omitempty"`
	ShowAlreadyPaidNote     *bool                            `json:"show_already_paid_note,omitempty"`
	Fiscalization           *bool                            `json:"fiscalization,omitempty"`
	Note                    validation.Sometimes[*string]    `json:"note,omitzero"`
	FooterNote              validation.Sometimes[*string]    `json:"footer_note,omitzero"`
	RoundTotal              *bool                            `json:"round_total,omitempty"`
	VatPriceMode            models.VatPriceMode              `json:"vat_price_mode,omitempty"`
	TransferredTaxLiability *bool                            `json:"transferred_tax_liability,omitempty"`
	ReverseChargeCode       validation.Sometimes[*string]    `json:"reverse_charge_code,omitzero"`
	Recurring               *bool                            `json:"recurring,omitempty"`
	StartOn                 validation.Sometimes[*date.Date] `json:"start_on,omitzero"`
	EndOn                   validation.Sometimes[*date.Date] `json:"end_on,omitzero"`
	PeriodUnit              models.RecurrenceUnit            `json:"period_unit,omitempty"`
	PeriodCount             *int                             `json:"period_count,omitempty"`
	LastDayInMonth          *bool                            `json:"last_day_in_month,omitempty"`
	SendEmail               *bool                            `json:"send_email,omitempty"`
	TaxDateAtEndOfLastMonth *bool                            `json:"tax_date_at_end_of_last_month,omitempty"`
}

func (f *GeneratorForm) Rules() validation.Rules {
	return validation.For(f, f.rules(rule.Required, nil)...)
}

func (f *GeneratorForm) ChangeRules() []validation.FieldRules {
	return f.rules(notNull{}, notNull{})
}

func (f *GeneratorForm) rules(required, given validation.Rule) []validation.FieldRules {
	return []validation.FieldRules{
		rule.Field(&f.Name, required, generatorNameRule),
		rule.Field(&f.Lines, given, documentLineLimitRule),
		rule.Field(&f.LineChanges, documentLineLimitRule),
		rule.Field(&f.DocumentType, given, invoiceGeneratorTypeRule),
		rule.Field(&f.PaymentMethod, given, documentPaymentMethodRule),
		rule.Field(&f.HideBankAccount, given),
		rule.Field(&f.Due, given),
		rule.Field(&f.Due, invoiceDueRules...),
		rule.Field(&f.Currency, given, documentCurrencyRule),
		rule.Field(&f.Language, given, documentLanguageRule),
		rule.Field(&f.IbanVisibility, given, documentIBANVisibilityRule),
		rule.Field(&f.OrderNumber, documentOrderNumberRule),
		rule.Field(&f.Theme, given, documentThemeRule),
		rule.Field(&f.ShowAlreadyPaidNote, given),
		rule.Field(&f.Fiscalization, given),
		rule.Field(&f.RoundTotal, given),
		rule.Field(&f.VatPriceMode, given, documentVATPriceModeRule),
		rule.Field(&f.TransferredTaxLiability, given),
		rule.Field(&f.ReverseChargeCode, reverseChargeCode),
		rule.Field(&f.Recurring, given),
		rule.Field(&f.PeriodUnit, given, generatorPeriodUnitRule),
		rule.Field(&f.PeriodCount, given),
		rule.Field(&f.PeriodCount, invoiceGeneratorPeriodCountRules...),
		rule.Field(&f.LastDayInMonth, given),
		rule.Field(&f.SendEmail, given),
		rule.Field(&f.TaxDateAtEndOfLastMonth, given),
	}
}

type RecurringInvoiceSum struct {
	Count int             `json:"count"`
	Net   numeric.Decimal `json:"net"`
	Gross numeric.Decimal `json:"gross"`
}

type RecurringInvoiceMonth struct {
	Month string          `json:"month"`
	Net   numeric.Decimal `json:"net"`
}

type RecurringInvoiceStats struct {
	Next30Days RecurringInvoiceSum     `json:"next_30_days"`
	RestOfYear RecurringInvoiceSum     `json:"rest_of_year"`
	Year       RecurringInvoiceSum     `json:"year"`
	Active     int                     `json:"active"`
	Months     []RecurringInvoiceMonth `json:"months"`
}

func GeneratorViewOf(ctx context.Context, accountID, id int64) (models.GeneratorView, error) {
	g, err := Find[models.Generator](ctx, accountID, id)
	if err != nil {
		return models.GeneratorView{}, err
	}
	views, err := GeneratorViews(ctx, accountID, []models.Generator{g})
	if err != nil {
		return models.GeneratorView{}, err
	}
	return views[0], nil
}

func GeneratorsForList(accountID int64, recurring *bool, search string) *model.Builder[models.Generator] {
	query := model.Query[models.Generator]().Scope(models.InAccount[models.Generator](accountID))
	if recurring != nil {
		query = query.WhereEq("recurring", *recurring)
	}
	if search != "" {
		pattern := models.Containing(search)
		query = query.WhereGroup(func(q *model.Builder[models.Generator]) *model.Builder[models.Generator] {
			return q.WhereLike("name", pattern, false).OrWhereRaw("lines::text ilike ?", pattern).
				OrHasWhere("contact", func(contacts *model.Builder[models.Contact]) *model.Builder[models.Contact] {
					return contacts.WhereEq("account_id", accountID).WhereLike("name", pattern, false)
				})
		})
	}
	return query.OrderBy("name").OrderBy("id")
}

func GeneratorViews(ctx context.Context, accountID int64, list []models.Generator) ([]models.GeneratorView, error) {
	if err := model.LoadManyWhere(ctx, list, "contact", models.InAccount[models.Contact](accountID)); err != nil {
		return nil, err
	}
	views := make([]models.GeneratorView, 0, len(list))
	for _, g := range list {
		views = append(views, g.View())
	}
	return views, nil
}

func generatorWebhook(ctx context.Context, accountID, id int64, event models.WebhookEvent) error {
	return queueWebhook(ctx, accountID, event, nil, func() (any, error) { return Find[models.Generator](ctx, accountID, id) })
}

func StoreGenerator(ctx context.Context, accountID int64, f GeneratorForm) (int64, error) {
	values, err := generatorValues(ctx, accountID, f, nil)
	if err != nil {
		return 0, err
	}
	now := date.Now(ctx)
	values["account_id"], values["created_at"], values["updated_at"] = accountID, now, now
	var id int64
	err = changeAccountData(ctx, accountID, func(ctx context.Context) error {
		var err error
		id, err = db.Table("generators").InsertGetID(ctx, values)
		if err != nil {
			return fmt.Errorf("insert generator: %w", err)
		}
		event := models.WebhookGeneratorCreated
		if ValueOr(f.Recurring, false) {
			event = models.WebhookRecurringGeneratorCreated
		}
		return generatorWebhook(ctx, accountID, id, event)
	})
	return id, err
}

func UpdateGenerator(ctx context.Context, accountID, id int64, f GeneratorForm) error {
	return updateGenerator(ctx, accountID, id, func(models.Generator) (GeneratorForm, error) { return f, nil })
}

func ChangeGenerator(ctx context.Context, accountID, id int64, f GeneratorForm) error {
	return updateGenerator(ctx, accountID, id, f.over)
}

func (f GeneratorForm) over(g models.Generator) (GeneratorForm, error) {
	stored := generatorFormOf(g)
	if f.Currency != "" && f.Currency != g.Currency {
		stored.ExchangeRate = nil
	}
	lines, err := changedLines(stored.Lines, f.Lines, f.LineChanges)
	f.Lines, f.LineChanges = lines, nil
	return overStored(f, stored), err
}

func updateGenerator(ctx context.Context, accountID, id int64, formOf func(models.Generator) (GeneratorForm, error)) error {
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		existing, err := findForUpdate[models.Generator](ctx, accountID, id)
		if err != nil {
			return err
		}
		f, err := formOf(existing)
		if err != nil {
			return err
		}
		values, err := generatorValues(ctx, accountID, f, &existing)
		if err != nil {
			return err
		}
		_, err = model.Query[models.Generator]().WhereEq("id", id).Update(ctx, values)
		if err != nil {
			return err
		}
		event := models.WebhookGeneratorUpdated
		if ValueOr(f.Recurring, false) {
			event = models.WebhookRecurringGeneratorUpdated
		}
		return generatorWebhook(ctx, accountID, id, event)
	})
}

func deleteGenerator(ctx context.Context, g models.Generator) error {
	event := models.WebhookGeneratorRemoved
	if g.Recurring {
		event = models.WebhookRecurringGeneratorRemoved
	}
	if err := queueWebhook(ctx, g.AccountID, event, nil, func() (any, error) { return g, nil }); err != nil {
		return err
	}
	return model.Delete(ctx, &g)
}

func DeleteGenerator(ctx context.Context, accountID, id int64) error {
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		g, err := findForUpdate[models.Generator](ctx, accountID, id)
		if err != nil {
			return err
		}
		return deleteGenerator(ctx, g)
	})
}

func DeleteRecurringGenerators(ctx context.Context, accountID int64) error {
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		list, err := model.Query[models.Generator]().WhereEq("account_id", accountID).WhereEq("recurring", true).OrderBy("id").LockForUpdate().Get(ctx)
		if err != nil {
			return err
		}
		for _, g := range list {
			if err := deleteGenerator(ctx, g); err != nil {
				return err
			}
		}
		return nil
	})
}

func DuplicateGenerator(ctx context.Context, accountID, id int64) (int64, error) {
	src, err := Find[models.Generator](ctx, accountID, id)
	if err != nil {
		return 0, err
	}
	f := generatorFormOf(src)
	if today := models.Today(ctx); src.Recurring && (src.StartOn == nil || src.StartOn.Before(today)) {
		f.StartOn = sent(&today)
	}
	if start, end := f.StartOn.Value, f.EndOn.Value; start != nil && end != nil && end.Before(*start) {
		f.EndOn = sent[*date.Date](nil)
	}
	return StoreGenerator(ctx, accountID, f)
}

func generatorFormOf(src models.Generator) GeneratorForm {
	return GeneratorForm{
		Name: src.Name, Lines: src.Lines.V, ContactID: sent(src.ContactID), DocumentType: src.DocumentType,
		PaymentMethod: src.PaymentMethod, CustomPaymentMethod: sent(src.CustomPaymentMethod), HideBankAccount: &src.HideBankAccount,
		Due: &src.Due, Currency: src.Currency, ExchangeRate: &src.ExchangeRate, Language: src.Language,
		BankAccountID: sent(src.BankAccountID), IbanVisibility: src.IbanVisibility, OrderNumber: sent(src.OrderNumber), Theme: src.Theme,
		ShowAlreadyPaidNote: &src.ShowAlreadyPaidNote, Fiscalization: &src.Fiscalization, Note: sent(src.Note), FooterNote: sent(src.FooterNote), RoundTotal: &src.RoundTotal,
		VatPriceMode: src.VatPriceMode, TransferredTaxLiability: &src.TransferredTaxLiability, ReverseChargeCode: sent(src.ReverseChargeCode), Recurring: &src.Recurring,
		StartOn: sent(src.StartOn), EndOn: sent(src.EndOn), PeriodUnit: src.PeriodUnit, PeriodCount: &src.PeriodCount,
		LastDayInMonth: &src.LastDayInMonth, SendEmail: &src.SendEmail, TaxDateAtEndOfLastMonth: &src.TaxDateAtEndOfLastMonth,
	}
}

func IssueFromGenerator(ctx context.Context, accountID, id int64) (int64, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		g, err := findForUpdate[models.Generator](ctx, accountID, id)
		if err != nil {
			return 0, err
		}
		return issueFromGenerator(ctx, g, models.Today(ctx))
	})
}

func IssueDueInvoices(ctx context.Context, on *date.Date) (int, error) {
	due := db.Table("generators").WhereEq("recurring", true).WhereEq("active", true)
	return runDueGenerators(ctx, due, "generator", on, issueDueGenerator)
}

func RecurringInvoiceStatsOf(ctx context.Context, accountID int64) (RecurringInvoiceStats, error) {
	list, err := model.Query[models.Generator]().WhereEq("account_id", accountID).WhereEq("recurring", true).WhereEq("active", true).Get(ctx)
	if err != nil {
		return RecurringInvoiceStats{}, err
	}
	h := horizonsOf(models.Today(ctx))
	stats := RecurringInvoiceStats{Active: len(list), Months: []RecurringInvoiceMonth{}}
	var plans []reports.RecurringPlan
	for _, g := range list {
		if g.NextOccurrenceOn == nil {
			continue
		}
		dates := occurrencesUntil(*g.NextOccurrenceOn, h.year, g.EndOn, generatorSchedule(g).Next)
		plans = append(plans, reports.RecurringPlan{
			Net: []num.Amount{money.MustAmount(g.SubtotalLocal)}, Gross: []num.Amount{money.MustAmount(g.TotalLocal)}, Counts: h.count(dates),
		})
	}
	sums := reports.RecurringTotals(plans, reportCurrency(ctx).Def().Subunits)
	for _, s := range sums {
		sum := RecurringInvoiceSum{Count: s.Count, Net: money.FromAmount(s.Net), Gross: money.FromAmount(s.Gross)}
		switch s.Key {
		case horizonNext30Days:
			stats.Next30Days = sum
		case horizonRestOfYear:
			stats.RestOfYear = sum
		case horizonYear:
			stats.Year = sum
		default:
			stats.Months = append(stats.Months, RecurringInvoiceMonth{Month: s.Key, Net: sum.Net})
		}
	}
	return stats, nil
}

func generatorValues(ctx context.Context, accountID int64, f GeneratorForm, existing *models.Generator) (db.Values, error) {
	if id := f.BankAccountID.Value; id != nil {
		if _, err := findBankAccount(ctx, accountID, *id); err != nil {
			return nil, err
		}
	}
	dc, err := documentContextOf(ctx, accountID)
	if err != nil {
		return nil, err
	}
	defaults := dc.settings
	form := f.invoiceForm(existing)
	if existing != nil && form.ExchangeRate == nil && cmp.Or(form.Currency, defaults.Currency) == existing.Currency {
		form.ExchangeRate = &existing.ExchangeRate
	}
	b, err := buildGeneratorInvoice(ctx, dc, accountID, form, ValueOr(f.Recurring, false) && (existing == nil || existing.Active))
	if err != nil {
		return nil, err
	}
	values := db.Values{
		"name":                          f.Name,
		"contact_id":                    f.ContactID.Value,
		"custom_payment_method":         kept(f.CustomPaymentMethod, existing, func(g models.Generator) *string { return g.CustomPaymentMethod }, defaults.CustomPaymentMethod),
		"bank_account_id":               f.BankAccountID.Value,
		"order_number":                  kept(f.OrderNumber, existing, func(g models.Generator) *string { return g.OrderNumber }, nil),
		"note":                          kept(f.Note, existing, func(g models.Generator) *string { return g.Note }, nil),
		"footer_note":                   kept(f.FooterNote, existing, func(g models.Generator) *string { return g.FooterNote }, nil),
		"period_unit":                   cmp.Or(f.PeriodUnit, models.RecurrenceMonth),
		"period_count":                  ValueOr(f.PeriodCount, 1),
		"last_day_in_month":             ValueOr(f.LastDayInMonth, false),
		"send_email":                    ValueOr(f.SendEmail, false),
		"tax_date_at_end_of_last_month": ValueOr(f.TaxDateAtEndOfLastMonth, false),
	}
	for _, c := range []string{"document_type", "payment_method", "hide_bank_account", "due", "currency", "exchange_rate",
		"language", "iban_visibility", "theme", "show_already_paid_note", "fiscalization", "round_total", "vat_price_mode",
		"transferred_tax_liability", "reverse_charge_code", "lines", "line_summaries", "subtotal", "total", "subtotal_local", "total_local"} {
		values[c] = b.values[c]
	}
	return values, scheduleGenerator(ctx, f, existing, values)
}

func buildGeneratorInvoice(ctx context.Context, dc documentContext, accountID int64, form InvoiceForm, asIssued bool) (BuiltInvoice, error) {
	draft := true
	form.Draft, form.IssuedOn, form.validateAsIssued = &draft, models.Today(ctx), asIssued
	return buildInvoice(ctx, dc, accountID, form, nil)
}

func (f GeneratorForm) invoiceForm(existing *models.Generator) InvoiceForm {
	return InvoiceForm{
		Lines: f.Lines, ContactID: f.ContactID, DocumentType: f.DocumentType, PaymentMethod: f.PaymentMethod,
		CustomPaymentMethod: f.CustomPaymentMethod, HideBankAccount: f.HideBankAccount, Due: f.Due, Currency: f.Currency,
		ExchangeRate: f.ExchangeRate, Language: f.Language, BankAccountID: f.BankAccountID, IbanVisibility: f.IbanVisibility,
		OrderNumber: f.OrderNumber, Theme: f.Theme, ShowAlreadyPaidNote: f.ShowAlreadyPaidNote, Fiscalization: f.Fiscalization, Note: f.Note,
		FooterNote: f.FooterNote, RoundTotal: f.RoundTotal, VatPriceMode: f.VatPriceMode, TransferredTaxLiability: f.TransferredTaxLiability,
		ReverseChargeCode: sent(kept(f.ReverseChargeCode, existing, func(g models.Generator) *string { return g.ReverseChargeCode }, nil)),
	}
}

func scheduleGenerator(ctx context.Context, f GeneratorForm, existing *models.Generator, values db.Values) error {
	recurring, startOn, endOn := ValueOr(f.Recurring, false), f.StartOn.Value, f.EndOn.Value
	values["recurring"], values["start_on"], values["end_on"] = recurring, startOn, endOn
	if !recurring {
		if existing != nil && (startOn == nil || existing.StartOn == nil || *existing.StartOn != *startOn) {
			values["next_occurrence_on"] = nil
		}
		return nil
	}

	today := models.Today(ctx)
	var previous *date.Date
	if existing != nil {
		previous = existing.StartOn
	}
	start := today
	switch {
	case startOn != nil:
		start = *startOn
	case previous != nil:
		start = *previous
	}
	restart := existing == nil || existing.NextOccurrenceOn == nil || previous == nil || *previous != start
	if restart && start.Before(today) {
		return errStartInPast
	}
	if endOn != nil && endOn.Before(start) {
		return errEndBeforeStart
	}
	lastDay := ValueOr(f.LastDayInMonth, false)
	values["start_on"] = start
	switch {
	case restart:
		values["next_occurrence_on"] = recurrence.First(start, lastDay)
	case !existing.Recurring || existing.LastDayInMonth != lastDay:
		next := *existing.NextOccurrenceOn
		if existing.LastDayInMonth != lastDay {
			next = recurrence.EndOfMonth(next)
			if !lastDay {
				next.Day = min(start.Day, next.Day)
			}
		}
		if !existing.Recurring {
			resumed := *existing
			resumed.NextOccurrenceOn = &next
			resumed.LastDayInMonth = lastDay
			next = generatorResumeOn(resumed, today)
		}
		values["next_occurrence_on"] = next
	}
	return nil
}

func issueDueGenerator(ctx context.Context, id int64, today date.Date) (int, error) {
	issued := 0
	err := db.Transaction(ctx, func(ctx context.Context) error {
		g, err := model.Query[models.Generator]().
			WhereEq("id", id).WhereEq("recurring", true).WhereEq("active", true).WhereLe("next_occurrence_on", today).
			LockForUpdate().First(ctx)
		if db.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		next := *g.NextOccurrenceOn
		for !next.After(today) && (g.EndOn == nil || !next.After(*g.EndOn)) {
			if _, err := issueFromGenerator(ctx, g, next); err != nil {
				return err
			}
			issued++
			next = generatorSchedule(g).Next(next)
		}
		finished := g.EndOn != nil && next.After(*g.EndOn)
		_, err = model.Query[models.Generator]().WhereEq("id", id).
			Update(ctx, db.Values{"next_occurrence_on": next, "active": !finished})
		return err
	})
	if err != nil {
		return 0, err
	}
	return issued, nil
}

func recurringExchangeRate(ctx context.Context, accountID int64, currency string, on date.Date, saved *numeric.Decimal) (*numeric.Decimal, error) {
	quote, err := ExchangeRateFor(ctx, accountID, currency, &on)
	if err != nil {
		return nil, err
	}
	if quote.Rate == nil && !CurrentCapabilities(ctx).HasDocumentRates() {
		return saved, nil
	}
	return quote.Rate, nil
}

func issueFromGenerator(ctx context.Context, g models.Generator, on date.Date) (int64, error) {
	taxable := on
	if g.TaxDateAtEndOfLastMonth {
		taxable = recurrence.EndOfPreviousMonth(on)
	}
	draft := false
	dueOn := on.AddDays(g.Due)
	created := createdEvent{name: models.EventInvoiceCreatedFromTemplate, detail: recurrence.FillOptional(&g.Name, on)}
	form := generatorFormOf(g).invoiceForm(&g)
	if g.Recurring && !issuedOnCreationDay(ctx, g.CreatedAt, on) {
		rate, err := recurringExchangeRate(ctx, g.AccountID, g.Currency, taxable, form.ExchangeRate)
		if err != nil {
			return 0, err
		}
		form.ExchangeRate = rate
	}
	form.Lines, form.IssuedOn, form.Draft = recurrence.FillLineVariables(g.Lines.V, on), on, &draft
	form.TaxableFulfillmentDue, form.DueOn, form.GeneratorID = sent(&taxable), sent(&dueOn), &g.ID
	form.Note = sent(recurrence.FillOptional(g.Note, on))
	id, err := storeInvoice(ctx, g.AccountID, form, created)
	if err != nil || !g.Recurring {
		return id, err
	}
	err = queueWebhook(ctx, g.AccountID, models.WebhookRecurringGeneratorInvoiceCreated, nil, func() (any, error) {
		invoice, err := webhookBody(ctx, g.AccountID, EventRefs{InvoiceID: &id})
		if err != nil {
			return nil, err
		}
		return struct {
			models.Generator
			Invoice map[string]any `json:"invoice"`
		}{g, invoice}, nil
	})
	if err != nil || !g.SendEmail {
		return id, err
	}
	return id, laravelevent.Dispatch(ctx, events.RecurringInvoiceIssued{AccountID: g.AccountID, InvoiceID: id})
}

func generatorSchedule(g models.Generator) recurrence.Schedule {
	s := recurrence.Schedule{Unit: g.PeriodUnit, Count: g.PeriodCount, LastDayInMonth: g.LastDayInMonth}
	if g.StartOn != nil {
		s.Day = g.StartOn.Day
	}
	return s
}

func invoiceGenerator(ctx context.Context, accountID int64, id *int64, existing *models.Invoice) (*int64, error) {
	if existing != nil && existing.GeneratorID != nil {
		return existing.GeneratorID, nil
	}
	if id == nil {
		return nil, nil
	}
	if _, err := Find[models.Generator](ctx, accountID, *id); err != nil {
		return nil, err
	}
	return id, nil
}
