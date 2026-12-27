package actions

import (
	"context"
	"reflect"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/apierr"
)

type MCPInvoiceTemplateFields struct {
	MCPDocumentFields
	Name           string                `json:"name,omitempty"`
	DocumentType   models.DocumentType   `json:"document_type,omitempty" jsonschema:"invoice or proforma"`
	Due            *int                  `json:"due,omitempty"`
	BankAccountID  int64                 `json:"bank_account_id,omitempty"`
	PaymentMethod  models.PaymentMethod  `json:"payment_method,omitempty"`
	Recurring      *bool                 `json:"recurring,omitempty" jsonschema:"Enable automatic invoices explicitly with a start date and a customer."`
	StartOn        string                `json:"start_on,omitempty"`
	EndOn          string                `json:"end_on,omitempty"`
	PeriodUnit     models.RecurrenceUnit `json:"period_unit,omitempty" jsonschema:"day or month"`
	PeriodCount    *int                  `json:"period_count,omitempty"`
	LastDayInMonth *bool                 `json:"last_day_in_month,omitempty"`
	SendEmail      *bool                 `json:"send_email,omitempty" jsonschema:"Automatically send each recurring invoice to the customer."`
}

type MCPInvoiceTemplateInput struct {
	MCPInvoiceTemplateFields
	GeneratorID     int64 `json:"generator_id,omitempty" jsonschema:"Edit this template including its existing schedule."`
	FromGeneratorID int64 `json:"from_generator_id,omitempty" jsonschema:"Copy this template without its schedule or automatic email settings."`
}

type MCPInvoiceSchedule struct {
	GeneratorID      int64  `json:"generator_id"`
	Active           bool   `json:"active"`
	NextOccurrenceOn string `json:"next_occurrence_on,omitempty" jsonschema:"Optional YYYY-MM-DD when resuming."`
}

type MCPTemplatePreview struct {
	ChangesAutomation bool                  `json:"-"`
	Recipient         string                `json:"recipient,omitempty"`
	PeriodUnit        models.RecurrenceUnit `json:"period_unit,omitempty"`
	PeriodCount       int                   `json:"period_count,omitempty"`
	EndOn             string                `json:"end_on,omitempty"`
	LastDayInMonth    bool                  `json:"last_day_in_month"`
	Lines             []MCPLine             `json:"lines"`
	Name              string                `json:"name"`
	ContactID         *int64                `json:"contact_id,omitempty"`
	Currency          string                `json:"currency"`
	Total             string                `json:"total"`
	Recurring         bool                  `json:"recurring"`
	Active            bool                  `json:"active"`
	SendEmail         bool                  `json:"send_email"`
	NextOccurrenceOn  string                `json:"next_occurrence_on,omitempty"`
	Fiscalization     bool                  `json:"fiscalization"`
	TaxNumberDue      bool                  `json:"tax_number_due,omitempty"`
}

func (in MCPInvoiceTemplateFields) templateForm(ctx context.Context, source *models.Generator) (GeneratorForm, error) {
	invalid := mcpFormErrors{}
	f := GeneratorForm{
		Name: mcpTrim(in.Name), Lines: invalid.lines(in.Lines), ContactID: mcpSent(mcpOptional(in.ContactID)),
		DocumentType: mcpTrim(in.DocumentType), Due: in.Due, BankAccountID: mcpSent(mcpOptional(in.BankAccountID)),
		PaymentMethod: mcpTrim(in.PaymentMethod), Currency: mcpTrim(in.Currency), ExchangeRate: invalid.decimal("/exchange_rate", &in.ExchangeRate),
		Language: mcpTrim(in.Language), Note: mcpTextChange(in.Note), RoundTotal: in.RoundTotal, VatPriceMode: mcpTrim(in.VatPriceMode),
		Recurring: in.Recurring, StartOn: invalid.dateChange("/start_on", mcpOptional(in.StartOn)), EndOn: invalid.dateChange("/end_on", mcpOptional(in.EndOn)),
		PeriodUnit: mcpTrim(in.PeriodUnit), PeriodCount: in.PeriodCount, LastDayInMonth: in.LastDayInMonth, SendEmail: in.SendEmail,
	}
	if source == nil {
		return f, validateMCPForm(ctx, &f, invalid)
	}
	invalid.blank("/name", in.Name)
	invalid.blank("/document_type", in.DocumentType)
	invalid.blank("/payment_method", in.PaymentMethod)
	invalid.blank("/currency", in.Currency)
	invalid.blank("/language", in.Language)
	invalid.blank("/vat_price_mode", in.VatPriceMode)
	invalid.blank("/period_unit", in.PeriodUnit)
	if err := validateMCPForm(ctx, &f, invalid, f.rules(nil, nil)...); err != nil {
		return f, err
	}
	return f.over(*source)
}

func (in MCPInvoiceTemplateInput) form(ctx context.Context, accountID int64, existing *models.Generator) (GeneratorForm, error) {
	if !mcpSingleSource(in.GeneratorID, in.FromGeneratorID) {
		return GeneratorForm{}, errMCPSourceConflict
	}
	source := existing
	if in.FromGeneratorID != 0 {
		g, err := findForUpdate[models.Generator](ctx, accountID, in.FromGeneratorID)
		if err != nil {
			return GeneratorForm{}, err
		}
		g.Recurring, g.SendEmail, g.LastDayInMonth, g.TaxDateAtEndOfLastMonth = false, false, false, false
		g.StartOn, g.EndOn, g.PeriodUnit, g.PeriodCount = nil, nil, models.RecurrenceMonth, 1
		source = &g
	}
	f, err := in.templateForm(ctx, source)
	if err != nil {
		return f, err
	}
	if ValueOr(f.Recurring, false) {
		if f.ContactID.Value == nil {
			return f, errClientRequired
		}
		if (existing == nil || !existing.Recurring) && in.StartOn == "" {
			return f, apierr.BadRequest("START_REQUIRED", "Supply the first invoice date")
		}
	} else {
		if in.StartOn != "" || in.EndOn != "" || in.PeriodUnit != "" || in.PeriodCount != nil || in.LastDayInMonth != nil || ValueOr(in.SendEmail, false) {
			return f, errNotRecurring
		}
		f.StartOn, f.EndOn, f.SendEmail = sent[*date.Date](nil), sent[*date.Date](nil), new(false)
	}
	return f, ValidateMCPInventoryLines(ctx, accountID, f.Lines)
}

func MCPSaveInvoiceTemplate(ctx context.Context, accountID int64, in MCPInvoiceTemplateInput) (int64, error) {
	if in.GeneratorID != 0 {
		return in.GeneratorID, updateGenerator(ctx, accountID, in.GeneratorID, func(g models.Generator) (GeneratorForm, error) { return in.form(ctx, accountID, &g) })
	}
	f, err := in.form(ctx, accountID, nil)
	if err != nil {
		return 0, err
	}
	return StoreGenerator(ctx, accountID, f)
}

func MCPPreviewInvoiceTemplate(ctx context.Context, accountID int64, in MCPInvoiceTemplateInput) (MCPTemplatePreview, error) {
	return MCPPreview(ctx, func(ctx context.Context) (MCPTemplatePreview, error) {
		var existing *models.Generator
		if in.GeneratorID != 0 {
			g, err := Find[models.Generator](ctx, accountID, in.GeneratorID)
			if err != nil {
				return MCPTemplatePreview{}, err
			}
			existing = &g
		}
		f, err := in.form(ctx, accountID, existing)
		if err != nil {
			return MCPTemplatePreview{}, err
		}
		v, err := generatorValues(ctx, accountID, f, existing)
		if err != nil {
			return MCPTemplatePreview{}, err
		}
		p := MCPTemplatePreview{Name: f.Name, ContactID: f.ContactID.Value, Currency: v["currency"].(string), Total: v["total"].(numeric.Decimal).String(), Recurring: ValueOr(f.Recurring, false), SendEmail: ValueOr(f.SendEmail, false), Fiscalization: v["fiscalization"].(bool)}
		p.PeriodUnit, p.PeriodCount = v["period_unit"].(models.RecurrenceUnit), v["period_count"].(int)
		p.EndOn, p.LastDayInMonth = dateText(f.EndOn.Value), v["last_day_in_month"].(bool)
		p.Lines = mcpDocumentLines(f.Lines, f.VatPriceMode).Lines
		p.ChangesAutomation = p.Recurring
		if existing != nil && existing.Recurring {
			before := generatorFormOf(*existing)
			before.Name = f.Name
			p.ChangesAutomation = p.Recurring && !reflect.DeepEqual(before, f)
		}
		p.Active = p.Recurring && (existing == nil || existing.Active)
		if p.TaxNumberDue, err = recurringTaxNumberDue(ctx, accountID, p.Active, v["document_type"].(models.DocumentType)); err != nil {
			return p, err
		}
		if next, ok := v["next_occurrence_on"].(date.Date); ok {
			p.NextOccurrenceOn = next.String()
		} else if p.Recurring && existing != nil && existing.NextOccurrenceOn != nil {
			p.NextOccurrenceOn = existing.NextOccurrenceOn.String()
		}
		return p, nil
	})
}

func (in MCPInvoiceSchedule) form(ctx context.Context) (ResumeForm, error) {
	if !in.Active && in.NextOccurrenceOn != "" {
		return ResumeForm{}, apierr.BadRequest("INVALID_PAUSE_DATE", "Only specify a date when resuming")
	}
	return mcpResumeForm(ctx, in.NextOccurrenceOn)
}

func MCPSetRecurringInvoiceSchedule(ctx context.Context, accountID int64, in MCPInvoiceSchedule) (int64, error) {
	f, err := in.form(ctx)
	if err != nil {
		return 0, err
	}
	if !in.Active {
		return in.GeneratorID, PauseGenerator(ctx, accountID, in.GeneratorID)
	}
	return in.GeneratorID, ResumeGenerator(ctx, accountID, in.GeneratorID, f)
}

func MCPPreviewInvoiceSchedule(ctx context.Context, accountID int64, in MCPInvoiceSchedule) (MCPTemplatePreview, error) {
	g, err := Find[models.Generator](ctx, accountID, in.GeneratorID)
	if err != nil {
		return MCPTemplatePreview{}, err
	}
	f, err := in.form(ctx)
	if err != nil {
		return MCPTemplatePreview{}, err
	}
	if !g.Recurring {
		return MCPTemplatePreview{}, errNotRecurring
	}
	if g.Finished() {
		return MCPTemplatePreview{}, errInvoiceScheduleFinished
	}
	if !in.Active && !g.Active {
		return MCPTemplatePreview{}, errInvoiceSchedulePaused
	}
	if in.Active && g.Active {
		return MCPTemplatePreview{}, errInvoiceScheduleActive
	}
	p := MCPTemplatePreview{Name: g.Name, ContactID: g.ContactID, Currency: g.Currency, Total: g.Total.String(), Recurring: true, Active: in.Active, SendEmail: g.SendEmail, Fiscalization: g.Fiscalization}
	p.PeriodUnit, p.PeriodCount, p.EndOn, p.LastDayInMonth = g.PeriodUnit, g.PeriodCount, dateText(g.EndOn), g.LastDayInMonth
	p.Lines = mcpDocumentLines(g.Lines.V, g.VatPriceMode).Lines
	if in.Active {
		today := models.Today(ctx)
		next := generatorResumeOn(g, today)
		if f.NextOccurrenceOn != nil {
			next = *f.NextOccurrenceOn
		}
		if next.Before(today) {
			return p, errResumeInPast
		}
		if g.EndOn != nil && next.After(*g.EndOn) {
			return p, errResumeAfterEnd
		}
		p.NextOccurrenceOn = next.String()
	}
	p.TaxNumberDue, err = recurringTaxNumberDue(ctx, accountID, in.Active, g.DocumentType)
	return p, err
}

func recurringTaxNumberDue(ctx context.Context, accountID int64, active bool, kind models.DocumentType) (bool, error) {
	if !active || kind == models.DocumentTypeProforma {
		return false, nil
	}
	company, err := CompanyOf(ctx, accountID)
	return err == nil && companyTaxNumberDue(company), err
}
