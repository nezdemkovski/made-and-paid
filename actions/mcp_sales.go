package actions

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/apierr"
)

type MCPEstimateQuery struct {
	Filter models.EstimateFilter `json:"filter,omitempty" jsonschema:"One of all, active, ordered, invoiced, expired or rejected."`
	Page   int                   `json:"page,omitempty"`
}

type MCPEstimate struct {
	ID            int64                        `json:"id"`
	Number        string                       `json:"number"`
	DocumentType  models.EstimateDocumentType  `json:"document_type"`
	Status        models.EstimateStatus        `json:"status"`
	DisplayStatus models.EstimateDisplayStatus `json:"display_status"`
	IssuedOn      string                       `json:"issued_on"`
	ExpiresOn     string                       `json:"expires_on"`
	ClientName    string                       `json:"client_name"`
	Currency      string                       `json:"currency"`
	Total         string                       `json:"total"`
}

func MCPEstimates(ctx context.Context, accountID int64, input MCPEstimateQuery) (MCPPage[MCPEstimate], error) {
	if input.Filter != "" && !slices.Contains(models.EstimateFilters, input.Filter) {
		return MCPPage[MCPEstimate]{}, apierr.BadRequest("INVALID_ESTIMATE_FILTER", "Invalid estimate filter")
	}
	today := models.Today(ctx)
	rows, err := mcpRows[models.Estimate](ctx, mcpEstimateRows(accountID, input.Filter, today).OrderByDesc("issued_on").OrderByDesc("id"), input.Page)
	if err != nil {
		return MCPPage[MCPEstimate]{}, err
	}
	return mcpMapPage(rows, func(e models.Estimate) MCPEstimate { return mcpEstimate(e, today) }), nil
}

func MCPEstimateOf(ctx context.Context, accountID int64, input MCPIDQuery) (MCPEstimate, error) {
	today := models.Today(ctx)
	e, err := mcpEstimateRows(accountID, models.EstimateFilterAll, today).WhereEq("id", input.ID).First[models.Estimate](ctx)
	if err != nil {
		return MCPEstimate{}, notFound[models.Estimate](err)
	}
	return mcpEstimate(e, today), nil
}

func mcpEstimateRows(accountID int64, filter models.EstimateFilter, today date.Date) *db.Query {
	return model.Query[models.Estimate]().Scope(models.InAccount[models.Estimate](accountID)).Scope(models.EstimatesIn(filter, today)).
		Select("id", "number", "document_type", "status", "issued_on", "expires_on", "sent_at", "currency", "total", "client")
}

func mcpEstimate(e models.Estimate, today date.Date) MCPEstimate {
	return MCPEstimate{ID: e.ID, Number: ValueOr(e.Number, ""), DocumentType: e.DocumentType, Status: e.Status, DisplayStatus: e.DisplayStatus(today),
		IssuedOn: e.IssuedOn.String(), ExpiresOn: e.ExpiresOn.String(), ClientName: e.Client.V.Name, Currency: e.Currency, Total: e.Total.String()}
}

type MCPTemplateQuery struct {
	Recurring *bool `json:"recurring,omitempty" jsonschema:"True for recurring invoices, false for one-off templates, omit for both."`
	Page      int   `json:"page,omitempty"`
}

type MCPInvoiceTemplate struct {
	ID               int64                  `json:"id"`
	Name             string                 `json:"name"`
	DocumentType     models.DocumentType    `json:"document_type"`
	Currency         string                 `json:"currency"`
	Total            string                 `json:"total"`
	Recurring        bool                   `json:"recurring"`
	State            *models.GeneratorState `json:"state,omitempty"`
	StartOn          string                 `json:"start_on,omitempty"`
	NextOccurrenceOn string                 `json:"next_occurrence_on,omitempty"`
	EndOn            string                 `json:"end_on,omitempty"`
	PeriodUnit       models.RecurrenceUnit  `json:"period_unit,omitempty"`
	PeriodCount      int                    `json:"period_count,omitempty"`
	LastDayInMonth   bool                   `json:"last_day_in_month,omitempty"`
}

func MCPInvoiceTemplates(ctx context.Context, accountID int64, input MCPTemplateQuery) (MCPPage[MCPInvoiceTemplate], error) {
	q := mcpTemplateRows(accountID)
	if input.Recurring != nil {
		q = q.WhereEq("recurring", *input.Recurring)
	}
	rows, err := mcpRows[models.Generator](ctx, q.OrderBy("name").OrderBy("id"), input.Page)
	if err != nil {
		return MCPPage[MCPInvoiceTemplate]{}, err
	}
	return mcpMapPage(rows, mcpInvoiceTemplate), nil
}

type MCPTemplateDetail struct {
	MCPInvoiceTemplate
	MCPDocumentLines
}

func MCPInvoiceTemplateOf(ctx context.Context, accountID int64, input MCPIDQuery) (MCPTemplateDetail, error) {
	g, err := mcpTemplateRows(accountID).Select("lines", "vat_price_mode", "transferred_tax_liability", "reverse_charge_code").WhereEq("id", input.ID).First[models.Generator](ctx)
	if err != nil {
		return MCPTemplateDetail{}, notFound[models.Generator](err)
	}
	lines := mcpDocumentLines(g.Lines.V, g.VatPriceMode)
	lines.TransferredTaxLiability, lines.ReverseChargeCode = g.TransferredTaxLiability, g.ReverseChargeCode
	return MCPTemplateDetail{mcpInvoiceTemplate(g), lines}, nil
}

func mcpTemplateRows(accountID int64) *db.Query {
	return db.Table("generators").WhereEq("account_id", accountID).
		Select("id", "name", "document_type", "currency", "total", "recurring", "active", "start_on", "next_occurrence_on", "end_on", "period_unit", "period_count", "last_day_in_month")
}

func mcpInvoiceTemplate(g models.Generator) MCPInvoiceTemplate {
	out := MCPInvoiceTemplate{ID: g.ID, Name: g.Name, DocumentType: g.DocumentType, Currency: g.Currency, Total: g.Total.String(), Recurring: g.Recurring}
	if g.Recurring {
		out.State = g.State()
		out.StartOn, out.NextOccurrenceOn, out.EndOn = dateText(g.StartOn), dateText(g.NextOccurrenceOn), dateText(g.EndOn)
		out.PeriodUnit, out.PeriodCount, out.LastDayInMonth = g.PeriodUnit, g.PeriodCount, g.LastDayInMonth
	}
	return out
}

type MCPDocumentDraft struct {
	ID         int64                   `json:"id"`
	Kind       models.NumberSeriesType `json:"kind"`
	ClientName string                  `json:"client_name"`
	Autosaved  bool                    `json:"autosaved"`
	SavedAt    time.Time               `json:"saved_at"`
}

func MCPDocumentDrafts(ctx context.Context, accountID int64, input MCPPageQuery) (MCPPage[MCPDocumentDraft], error) {
	invoices := openDrafts[models.Invoice](accountID).Select("id", "autosaved").SelectRaw("?::text as kind, coalesce(client->>'name','') as client_name, updated_at as saved_at", models.SeriesInvoice)
	estimates := openDrafts[models.Estimate](accountID).Select("id", "autosaved").SelectRaw("?::text as kind, coalesce(client->>'name','') as client_name, updated_at as saved_at", models.SeriesEstimate)
	q := db.TableSub(invoices.UnionAll(estimates), "drafts").OrderByDesc("saved_at").OrderBy("kind").OrderByDesc("id")
	return mcpRows[MCPDocumentDraft](ctx, q, input.Page)
}

type MCPScheduledEmail struct {
	OZGRe            bool             `json:"ozg_re,omitempty"`
	OZGReUnconfirmed bool             `json:"ozg_re_unconfirmed,omitempty"`
	ID               int64            `json:"id"`
	Kind             models.EmailKind `json:"kind"`
	InvoiceID        *int64           `json:"invoice_id,omitempty"`
	EstimateID       *int64           `json:"estimate_id,omitempty"`
	ScheduledFor     *time.Time       `json:"scheduled_for,omitempty"`
	Automatic        bool             `json:"automatic"`
}

func MCPScheduledEmails(ctx context.Context, accountID int64, input MCPPageQuery) (MCPPage[MCPScheduledEmail], error) {
	q := db.Table("email_messages").WhereEq("account_id", accountID).WhereEq("status", models.EmailScheduled).
		Select("id", "kind", "invoice_id", "estimate_id", "scheduled_for", "automatic", "ozg_re").
		SelectRaw(ozgReUnconfirmed + " as ozg_re_unconfirmed").OrderBy("scheduled_for").OrderBy("id")
	page, err := mcpRows[MCPScheduledEmail](ctx, q, input.Page)
	for idx := range page.Items {
		if page.Items[idx].OZGReUnconfirmed {
			page.Items[idx].ScheduledFor = nil
		}
	}
	return page, err
}
