package actions

import (
	"context"
	"encoding/json"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/mcpscope"
	"app/models"
	"app/support/apierr"
	"app/support/documents"
)

var (
	errMCPDraftRequired  = apierr.Conflict("DRAFT_REQUIRED", "Choose an existing draft")
	errMCPSourceConflict = apierr.BadRequest(string(MCPDocumentSourceConflict), "Choose one document source")
)

type MCPDocumentFields struct {
	ContactID    int64               `json:"contact_id,omitempty"`
	Currency     string              `json:"currency,omitempty"`
	ExchangeRate string              `json:"exchange_rate,omitempty" jsonschema:"Local currency per unit of document currency."`
	Language     models.Language     `json:"language,omitempty"`
	Note         *string             `json:"note,omitempty"`
	RoundTotal   *bool               `json:"round_total,omitempty"`
	VatPriceMode models.VatPriceMode `json:"vat_price_mode,omitempty"`
	Lines        []MCPLine           `json:"lines,omitzero" jsonschema:"Replaces all lines when supplied. Amounts and quantities are decimal strings."`
}

type MCPInvoiceFields struct {
	MCPDocumentFields
	IssuedOn              string               `json:"issued_on,omitempty"`
	TaxableFulfillmentDue string               `json:"taxable_fulfillment_due,omitempty"`
	Due                   *int                 `json:"due,omitempty" jsonschema:"Payment term in days."`
	DueOn                 string               `json:"due_on,omitempty"`
	PaymentMethod         models.PaymentMethod `json:"payment_method,omitempty"`
	BankAccountID         int64                `json:"bank_account_id,omitempty"`
	TaxDocumentIDs        []int64              `json:"tax_document_ids,omitzero" jsonschema:"Payment tax documents to deduct for a settlement."`
}

type MCPInvoiceDraft struct {
	MCPInvoiceFields
	InvoiceID       int64 `json:"invoice_id,omitempty" jsonschema:"Edit this draft instead of creating one."`
	FromInvoiceID   int64 `json:"from_invoice_id,omitempty" jsonschema:"Copy an invoice."`
	FromEstimateID  int64 `json:"from_estimate_id,omitempty"`
	FromGeneratorID int64 `json:"from_generator_id,omitempty"`
	ProformaID      int64 `json:"proforma_id,omitempty" jsonschema:"Settle this paid proforma."`
	CorrectionOf    int64 `json:"correction_of,omitempty" jsonschema:"Correct this invoice and supply the reason in note."`
	Proforma        bool  `json:"proforma,omitempty" jsonschema:"Create a new proforma."`
}

type MCPEstimateFields struct {
	MCPDocumentFields
	IssuedOn     string                      `json:"issued_on,omitempty"`
	ExpiresOn    string                      `json:"expires_on,omitempty"`
	DocumentType models.EstimateDocumentType `json:"document_type,omitempty" jsonschema:"estimate or quote"`
	DealID       int64                       `json:"deal_id,omitempty"`
}

type MCPEstimateDraft struct {
	MCPEstimateFields
	EstimateID     int64 `json:"estimate_id,omitempty" jsonschema:"Edit this draft instead of creating one."`
	FromEstimateID int64 `json:"from_estimate_id,omitempty" jsonschema:"Copy an estimate."`
}

type MCPDocumentPreview struct {
	DocumentType          string  `json:"document_type"`
	Number                *string `json:"number,omitempty"`
	ClientName            string  `json:"client_name"`
	IssuedOn              string  `json:"issued_on"`
	DueOn                 string  `json:"due_on,omitempty"`
	ExpiresOn             string  `json:"expires_on,omitempty"`
	Currency              string  `json:"currency"`
	ExchangeRate          string  `json:"exchange_rate"`
	Subtotal              string  `json:"subtotal"`
	VatTotal              string  `json:"vat_total"`
	Total                 string  `json:"total"`
	LocalCurrency         string  `json:"local_currency"`
	TotalLocal            string  `json:"total_local"`
	AdvancesTotal         string  `json:"advances_total,omitempty"`
	Payable               string  `json:"payable,omitempty"`
	Fiscalization         bool    `json:"fiscalization,omitempty"`
	EstimateID            *int64  `json:"estimate_id,omitempty"`
	TaxableFulfillmentDue string  `json:"taxable_fulfillment_due,omitempty"`
	TaxNumberDue          bool    `json:"tax_number_due,omitempty"`
	MCPDocumentLines
}

type MCPDocumentLines struct {
	TransferredTaxLiability bool                `json:"transferred_tax_liability"`
	ReverseChargeCode       *string             `json:"reverse_charge_code,omitempty"`
	VatPriceMode            models.VatPriceMode `json:"vat_price_mode"`
	Lines                   []MCPLine           `json:"lines"`
}

func mcpDocumentPreview(ctx context.Context, values db.Values, totals documents.Totals) MCPDocumentPreview {
	lines := values["lines"].(db.JSON[[]models.DocumentLine]).V
	out := MCPDocumentPreview{
		ClientName: values["client"].(db.JSON[models.PartySnapshot]).V.Name, IssuedOn: values["issued_on"].(date.Date).String(), ExchangeRate: values["exchange_rate"].(numeric.Decimal).String(),
		Number: values["number"].(*string), Currency: values["currency"].(string),
		Subtotal: totals.Subtotal.String(), VatTotal: totals.VatTotal.String(), Total: totals.Total.String(),
		LocalCurrency: CountryCurrency(currentCountry(ctx)), TotalLocal: totals.TotalLocal.String(),
		MCPDocumentLines: mcpDocumentLines(lines, values["vat_price_mode"].(models.VatPriceMode)),
	}
	return out
}

func mcpDocumentLines(lines []models.DocumentLine, mode models.VatPriceMode) MCPDocumentLines {
	out := MCPDocumentLines{VatPriceMode: mode, Lines: make([]MCPLine, len(lines))}
	for i, l := range lines {
		out.Lines[i] = MCPLine{Name: l.Name, Quantity: l.Quantity.String(), UnitPrice: l.UnitPrice.String(), VatRate: l.VatRate.String(), UnitName: l.UnitName, InventoryItemID: l.InventoryItemID}
	}
	return out
}

func mcpSingleSource(ids ...int64) bool {
	var matched bool
	for _, id := range ids {
		if id == 0 {
			continue
		}
		if id < 0 || matched {
			return false
		}
		matched = true
	}
	return true
}

func mcpPrefillForm[T any](ctx context.Context, prefill, fields any) (T, error) {
	var zero T
	defaults, err := json.Marshal(prefill)
	if err != nil {
		return zero, err
	}
	var payload map[string]json.RawMessage
	if err = json.Unmarshal(defaults, &payload); err != nil {
		return zero, err
	}
	body, err := json.Marshal(fields)
	if err != nil {
		return zero, err
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return zero, apierr.BadRequest("INVALID_DOCUMENT_FIELDS", "Check the document values")
	}
	return MCPForm[T](ctx, payload)
}

func (in MCPInvoiceDraft) form(ctx context.Context, accountID int64, existing *models.Invoice) (InvoiceForm, error) {
	if !mcpSingleSource(in.InvoiceID, in.FromInvoiceID, in.FromGeneratorID, in.FromEstimateID, in.CorrectionOf, in.ProformaID) ||
		in.Proforma && (in.InvoiceID != 0 || in.CorrectionOf != 0 || in.ProformaID != 0 || len(in.TaxDocumentIDs) > 0) ||
		len(in.TaxDocumentIDs) > 0 && (in.CorrectionOf != 0 || in.ProformaID != 0) {
		return InvoiceForm{}, errMCPSourceConflict
	}
	if existing != nil {
		if !existing.Draft || existing.DeletedAt != nil {
			return InvoiceForm{}, errMCPDraftRequired
		}
		c, err := MCPForm[InvoiceChanges](ctx, in.MCPInvoiceFields)
		if err != nil {
			return InvoiceForm{}, err
		}
		c.Draft = sent(new(true))
		f, err := c.over(*existing)
		if err != nil {
			return f, err
		}
		return f, ValidateMCPInventoryLines(ctx, accountID, f.Lines)
	}
	p, err := InvoicePrefillOf(ctx, accountID, InvoicePrefillQuery{ContactID: in.ContactID, From: in.FromInvoiceID, EstimateID: in.FromEstimateID, GeneratorID: in.FromGeneratorID, Proforma: in.Proforma, ProformaID: in.ProformaID, CorrectionOf: in.CorrectionOf})
	if err != nil {
		return InvoiceForm{}, err
	}
	if p.DocumentType == models.DocumentTypeTaxDocument || p.DocumentType == models.DocumentTypeCorrection && in.CorrectionOf == 0 {
		return InvoiceForm{}, errMCPSourceConflict
	}
	if in.IssuedOn != "" && in.TaxableFulfillmentDue == "" {
		in.TaxableFulfillmentDue = in.IssuedOn
	}
	if in.FromEstimateID != 0 && in.ContactID != 0 && ValueOr(p.ContactID, 0) != in.ContactID {
		return InvoiceForm{}, errMCPSourceConflict
	}
	f, err := mcpPrefillForm[InvoiceForm](ctx, p.InvoiceValues, in.MCPInvoiceFields)
	if err != nil {
		return f, err
	}
	if f.Currency != p.Currency && in.ExchangeRate == "" {
		f.ExchangeRate = nil
	}
	f.Draft = new(true)
	return f, ValidateMCPInventoryLines(ctx, accountID, f.Lines)
}

func (in MCPEstimateDraft) form(ctx context.Context, accountID int64, existing *models.Estimate) (EstimateForm, error) {
	if !mcpSingleSource(in.EstimateID, in.FromEstimateID) || in.DealID != 0 && (!mcpscope.Has(ctx, mcpscope.DealsRead) || !models.Can(ctx, models.ViewSection(models.SectionContacts))) {
		return EstimateForm{}, errMCPSourceConflict
	}
	if existing != nil {
		if !existing.Draft || existing.DeletedAt != nil {
			return EstimateForm{}, errMCPDraftRequired
		}
		c, err := MCPForm[EstimateChanges](ctx, in.MCPEstimateFields)
		if err != nil {
			return EstimateForm{}, err
		}
		c.Draft = sent(new(true))
		f, err := c.over(*existing)
		if err != nil {
			return f, err
		}
		return f, ValidateMCPInventoryLines(ctx, accountID, f.Lines)
	}
	p, err := EstimatePrefillOf(ctx, accountID, EstimatePrefillQuery{From: in.FromEstimateID, ContactID: in.ContactID, DealID: in.DealID})
	if err != nil {
		return EstimateForm{}, err
	}
	f, err := mcpPrefillForm[EstimateForm](ctx, p, in.MCPEstimateFields)
	if err != nil {
		return f, err
	}
	if f.Currency != p.Currency && in.ExchangeRate == "" {
		f.ExchangeRate = nil
	}
	f.Draft = new(true)
	return f, ValidateMCPInventoryLines(ctx, accountID, f.Lines)
}

func SaveMCPInvoiceDraft(ctx context.Context, accountID int64, in MCPInvoiceDraft) (int64, error) {
	if in.InvoiceID != 0 {
		return in.InvoiceID, updateInvoice(ctx, accountID, in.InvoiceID, func(i models.Invoice) (InvoiceForm, error) { return in.form(ctx, accountID, &i) })
	}
	f, err := in.form(ctx, accountID, nil)
	if err != nil {
		return 0, err
	}
	return StoreInvoice(ctx, accountID, f)
}

func SaveMCPEstimateDraft(ctx context.Context, accountID int64, in MCPEstimateDraft) (int64, error) {
	if in.EstimateID != 0 {
		return in.EstimateID, updateEstimate(ctx, accountID, in.EstimateID, func(e models.Estimate) (EstimateForm, error) { return in.form(ctx, accountID, &e) })
	}
	f, err := in.form(ctx, accountID, nil)
	if err != nil {
		return 0, err
	}
	return StoreEstimate(ctx, accountID, f)
}

type MCPIssueInvoice struct {
	InvoiceID int64 `json:"invoice_id"`
}

type MCPIssueEstimate struct {
	EstimateID int64 `json:"estimate_id"`
}

func MCPPreviewInvoice(ctx context.Context, accountID int64, in MCPInvoiceDraft) (MCPDocumentPreview, error) {
	return in.preview(ctx, accountID, false)
}

func MCPPreviewIssueInvoice(ctx context.Context, accountID int64, in MCPIssueInvoice) (MCPDocumentPreview, error) {
	if in.InvoiceID <= 0 {
		return MCPDocumentPreview{}, errMCPDraftRequired
	}
	return (MCPInvoiceDraft{InvoiceID: in.InvoiceID}).preview(ctx, accountID, true)
}

func (in MCPInvoiceDraft) preview(ctx context.Context, accountID int64, issue bool) (MCPDocumentPreview, error) {
	return MCPPreview(ctx, func(ctx context.Context) (MCPDocumentPreview, error) {
		var existing *models.Invoice
		if in.InvoiceID != 0 {
			d, err := Find[models.Invoice](ctx, accountID, in.InvoiceID)
			if err != nil {
				return MCPDocumentPreview{}, err
			}
			existing = &d
		}
		f, err := in.form(ctx, accountID, existing)
		if err != nil {
			return MCPDocumentPreview{}, err
		}
		f.Draft = new(!issue)
		b, err := BuildInvoice(ctx, accountID, f, existing)
		if err != nil {
			return MCPDocumentPreview{}, err
		}
		out := mcpDocumentPreview(ctx, b.values, b.Totals)
		out.DocumentType = string(b.DocumentType)
		out.TransferredTaxLiability = b.values["transferred_tax_liability"].(bool)
		out.ReverseChargeCode = b.values["reverse_charge_code"].(*string)
		out.DueOn = b.DueOn.String()
		out.TaxableFulfillmentDue = b.values["taxable_fulfillment_due"].(date.Date).String()
		out.AdvancesTotal = b.AdvancesTotal.String()
		out.Payable = b.Payable.String()
		out.Fiscalization = b.values["fiscalization"].(bool)
		out.EstimateID = b.EstimateID
		out.TaxNumberDue = issue && b.DocumentType != models.DocumentTypeProforma && supplierTaxNumberDue(b.values["supplier"].(db.JSON[models.PartySnapshot]).V)
		return out, nil
	})
}

func MCPIssueInvoiceDraft(ctx context.Context, accountID int64, in MCPIssueInvoice) (int64, error) {
	return in.InvoiceID, updateInvoice(ctx, accountID, in.InvoiceID, func(d models.Invoice) (InvoiceForm, error) {
		if !d.Draft {
			return InvoiceForm{}, errMCPDraftRequired
		}
		return (InvoiceChanges{Draft: sent(new(false))}).over(d)
	})
}

func MCPPreviewEstimate(ctx context.Context, accountID int64, in MCPEstimateDraft) (MCPDocumentPreview, error) {
	return in.preview(ctx, accountID, false)
}

func MCPPreviewIssueEstimate(ctx context.Context, accountID int64, in MCPIssueEstimate) (MCPDocumentPreview, error) {
	if in.EstimateID <= 0 {
		return MCPDocumentPreview{}, errMCPDraftRequired
	}
	return (MCPEstimateDraft{EstimateID: in.EstimateID}).preview(ctx, accountID, true)
}

func (in MCPEstimateDraft) preview(ctx context.Context, accountID int64, issue bool) (MCPDocumentPreview, error) {
	return MCPPreview(ctx, func(ctx context.Context) (MCPDocumentPreview, error) {
		var existing *models.Estimate
		if in.EstimateID != 0 {
			d, err := Find[models.Estimate](ctx, accountID, in.EstimateID)
			if err != nil {
				return MCPDocumentPreview{}, err
			}
			existing = &d
		}
		f, err := in.form(ctx, accountID, existing)
		if err != nil {
			return MCPDocumentPreview{}, err
		}
		f.Draft = new(!issue)
		b, err := BuildEstimate(ctx, accountID, f, existing)
		if err != nil {
			return MCPDocumentPreview{}, err
		}
		out := mcpDocumentPreview(ctx, b.values, b.Totals)
		out.DocumentType = string(b.values["document_type"].(models.EstimateDocumentType))
		out.ExpiresOn = b.ExpiresOn.String()
		return out, nil
	})
}

func MCPIssueEstimateDraft(ctx context.Context, accountID int64, in MCPIssueEstimate) (int64, error) {
	return in.EstimateID, updateEstimate(ctx, accountID, in.EstimateID, func(d models.Estimate) (EstimateForm, error) {
		if !d.Draft {
			return EstimateForm{}, errMCPDraftRequired
		}
		return (EstimateChanges{Draft: sent(new(false))}).over(d)
	})
}
