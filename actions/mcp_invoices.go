package actions

import (
	"context"
	"slices"
	"strings"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/apierr"
)

type MCPInvoiceQuery struct {
	ContactID  int64  `json:"contact_id,omitempty"`
	IssuedFrom string `json:"issued_from,omitempty" jsonschema:"Inclusive first issue date (YYYY-MM-DD)"`
	IssuedTo   string `json:"issued_to,omitempty" jsonschema:"Inclusive last issue date (YYYY-MM-DD)"`
	Number     string `json:"number,omitempty" jsonschema:"Exact invoice number"`
	Status     string `json:"status,omitempty" jsonschema:"Filter by open, sent, paid, cancelled, uncollectible, unpaid or overdue. Unpaid includes open and sent. Overdue uses the company's business date."`
	DueFrom    string `json:"due_from,omitempty" jsonschema:"First due date inclusive (YYYY-MM-DD)"`
	DueTo      string `json:"due_to,omitempty" jsonschema:"Last due date inclusive (YYYY-MM-DD)"`
	Page       int    `json:"page,omitempty" jsonschema:"Page number starting at 1"`
}

type MCPInvoicePage struct {
	Invoices []MCPInvoiceDetail `json:"invoices"`
	Page     int                `json:"page"`
	HasMore  bool               `json:"has_more"`
}

type MCPInvoiceDetail struct {
	ID            int64                `json:"id"`
	DocumentType  models.DocumentType  `json:"document_type"`
	Number        string               `json:"number"`
	Status        models.InvoiceStatus `json:"status"`
	DisplayStatus models.DisplayStatus `json:"display_status"`
	IssuedOn      string               `json:"issued_on"`
	DueOn         string               `json:"due_on"`
	ClientName    string               `json:"client_name"`
	Currency      string               `json:"currency"`
	Total         string               `json:"total"`
	AdvancesTotal string               `json:"advances_total"`
	PaidAmount    string               `json:"paid_amount"`
	Remaining     string               `json:"remaining" jsonschema:"Document balance after advances and payments in the invoice currency. Check status before collection."`
}

func MCPInvoices(ctx context.Context, accountID int64, input MCPInvoiceQuery) (MCPInvoicePage, error) {
	page, err := mcpPage(input.Page)
	if err != nil {
		return MCPInvoicePage{}, err
	}
	today := models.Today(ctx)
	q := mcpInvoiceRows(accountID)
	if input.ContactID < 0 {
		return MCPInvoicePage{}, apierr.BadRequest("INVALID_CONTACT_ID", "Expected a positive customer ID").On("contact_id")
	}
	if input.ContactID > 0 {
		q = q.WhereEq("contact_id", input.ContactID)
	}
	if input.IssuedFrom != "" {
		from, err := date.Parse(input.IssuedFrom)
		if err != nil || from.Year == 0 {
			return MCPInvoicePage{}, apierr.BadRequest("INVALID_ISSUED_FROM", "Expected YYYY-MM-DD").On("issued_from")
		}
		q = q.WhereGe("issued_on", from)
	}
	if input.IssuedTo != "" {
		to, err := date.Parse(input.IssuedTo)
		if err != nil || to.Year == 0 || input.IssuedTo < input.IssuedFrom {
			return MCPInvoicePage{}, apierr.BadRequest("INVALID_ISSUED_TO", "Expected YYYY-MM-DD on or after issued_from").On("issued_to")
		}
		q = q.WhereLe("issued_on", to)
	}
	if input.Number != "" {
		if utf8.RuneCountInString(input.Number) > 50 || strings.ContainsRune(input.Number, 0) {
			return MCPInvoicePage{}, apierr.BadRequest("INVALID_INVOICE_NUMBER", "Invalid invoice number").On("number")
		}
		q = q.WhereEq("number", input.Number)
	}
	switch models.InvoiceFilter(input.Status) {
	case "":
	case models.InvoiceFilterUnpaid, models.InvoiceFilterOverdue:
		where, args := models.InvoiceFilter(input.Status).Condition(accountID, today)
		q = q.WhereRaw(where, args...)
	default:
		status := models.InvoiceStatus(input.Status)
		if !slices.Contains(models.InvoiceStatuses, status) {
			return MCPInvoicePage{}, apierr.BadRequest("INVALID_INVOICE_STATUS", "Invalid invoice status").On("status")
		}
		q = q.WhereEq("status", status)
	}
	if input.DueFrom != "" {
		from, err := date.Parse(input.DueFrom)
		if err != nil || from.Year == 0 {
			return MCPInvoicePage{}, apierr.BadRequest("INVALID_DUE_FROM", "Expected a due date in YYYY-MM-DD format").On("due_from")
		}
		q = q.WhereGe("due_on", from)
	}
	if input.DueTo != "" {
		to, err := date.Parse(input.DueTo)
		if err != nil || to.Year == 0 || input.DueTo < input.DueFrom {
			return MCPInvoicePage{}, apierr.BadRequest("INVALID_DUE_TO", "Expected a due date in YYYY-MM-DD format on or after the start date").On("due_to")
		}
		q = q.WhereLe("due_on", to)
	}
	rows, err := q.OrderByDesc("issued_on").OrderByDesc("id").SimplePaginate[models.Invoice](ctx, page)
	if err != nil {
		return MCPInvoicePage{}, err
	}
	invoices := make([]MCPInvoiceDetail, len(rows.Items()))
	for i, invoice := range rows.Items() {
		invoices[i] = mcpInvoiceDetail(invoice, today)
	}
	return MCPInvoicePage{Invoices: invoices, Page: page.Number, HasMore: rows.HasMorePages() && page.Number < mcpMaxPage}, nil
}

type MCPInvoiceWithPayments struct {
	MCPInvoiceDetail
	MCPDocumentLines
	Payments MCPPage[MCPReceivedPayment] `json:"payments"`
}

type MCPReceivedPayment struct {
	UnspecifiedAdvance bool   `json:"unspecified_advance,omitempty"`
	ID                 int64  `json:"id"`
	PaidOn             string `json:"paid_on"`
	Amount             string `json:"amount"`
	TaxDocumentID      *int64 `json:"tax_document_id,omitempty"`
}

func MCPInvoice(ctx context.Context, accountID int64, input MCPDocumentDetailQuery) (MCPInvoiceWithPayments, error) {
	invoice, err := mcpInvoiceRows(accountID).Select("lines", "vat_price_mode", "transferred_tax_liability", "reverse_charge_code").WhereEq("id", input.ID).First[models.Invoice](ctx)
	if err != nil {
		return MCPInvoiceWithPayments{}, notFound[models.Invoice](err)
	}
	payments, err := mcpRows[models.InvoicePayment](ctx, db.Table("invoice_payments").WhereEq("invoice_id", invoice.ID).
		Select("id", "paid_on", "amount", "unspecified_advance", "tax_document_id").OrderByDesc("paid_on").OrderByDesc("id"), input.Page)
	if err != nil {
		return MCPInvoiceWithPayments{}, err
	}
	lines := mcpDocumentLines(invoice.Lines.V, invoice.VatPriceMode)
	lines.TransferredTaxLiability, lines.ReverseChargeCode = invoice.TransferredTaxLiability, invoice.ReverseChargeCode
	return MCPInvoiceWithPayments{MCPDocumentLines: lines, MCPInvoiceDetail: mcpInvoiceDetail(invoice, models.Today(ctx)), Payments: mcpMapPage(payments, func(p models.InvoicePayment) MCPReceivedPayment {
		return MCPReceivedPayment{UnspecifiedAdvance: p.UnspecifiedAdvance, ID: p.ID, PaidOn: p.PaidOn.String(), Amount: p.Amount.String(), TaxDocumentID: p.TaxDocumentID}
	})}, nil
}

func mcpInvoiceRows(accountID int64) *db.Query {
	return model.Query[models.Invoice]().Scope(models.InAccount[models.Invoice](accountID)).
		WhereNull("deleted_at").WhereEq("draft", false).
		Select("id", "document_type", "number", "status", "issued_on", "due_on", "client", "currency", "total", "advances_total", "paid_amount", "remaining")
}

func mcpInvoiceDetail(invoice models.Invoice, today date.Date) MCPInvoiceDetail {
	return MCPInvoiceDetail{
		ID: invoice.ID, DocumentType: invoice.DocumentType, Number: ValueOr(invoice.Number, ""),
		Status: invoice.Status, DisplayStatus: invoice.DisplayStatus(today),
		IssuedOn: invoice.IssuedOn.String(), DueOn: invoice.DueOn.String(),
		ClientName: invoice.Client.V.Name, Currency: invoice.Currency, Total: invoice.Total.String(),
		AdvancesTotal: invoice.AdvancesTotal.String(), PaidAmount: invoice.PaidAmount.String(), Remaining: invoice.Remaining.String(),
	}
}
