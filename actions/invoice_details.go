package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/documents"
	"app/support/money"
	"app/support/tax/country"
	"app/support/tax/decimal"
)

type InvoiceDetail struct {
	models.InvoiceView
	Payments []InvoicePaymentView    `json:"payments"`
	Related  []models.RelatedInvoice `json:"related"`
	Actions  models.InvoiceActions   `json:"actions"`

	Attachments []models.FileRef `json:"attachments"`
	Tags        []models.TagRef  `json:"tags"`

	ProformaPaymentFields map[models.ProformaFollowup]ProformaPaymentFields `json:"proforma_payment_fields,omitempty"`
	CorrectionSummary     *CorrectionSummary                                `json:"correction_summary"`
	EetPaymentAvailable   bool                                              `json:"eet_payment_available"`
	EetSale               *models.InvoiceEet                                `json:"eet_sale"`
	SupplyNote            country.SupplyNote                                `json:"supply_note"`
}

type InvoicePaymentView struct {
	UnspecifiedAdvance bool `json:"unspecified_advance,omitempty"`
	PaymentView
	TaxDocumentID       *int64 `json:"tax_document_id"`
	CanIssueTaxDocument bool   `json:"can_issue_tax_document" db:"-"`
	CanRemove           bool   `json:"can_remove" db:"-"`
}

type CorrectionFigures struct {
	Base  numeric.Decimal `json:"base" db:"base"`
	Vat   numeric.Decimal `json:"vat" db:"vat"`
	Total numeric.Decimal `json:"total" db:"total"`
}

type CorrectionSummary struct {
	OriginalNumber *string           `json:"original_number"`
	Original       CorrectionFigures `json:"original"`
	Correction     CorrectionFigures `json:"correction"`
	After          CorrectionFigures `json:"after"`
}

func InvoiceDetailOf(ctx context.Context, accountID, id int64) (InvoiceDetail, error) {
	i, err := Find[models.Invoice](ctx, accountID, id)
	if err != nil {
		return InvoiceDetail{}, err
	}
	return InvoiceDetailFrom(ctx, i)
}

func InvoiceDetailFrom(ctx context.Context, i models.Invoice) (InvoiceDetail, error) {
	today := models.Today(ctx)
	related, err := relatedInvoices(ctx, i, today)
	if err != nil {
		return InvoiceDetail{}, err
	}
	payments, err := paymentsOf(invoicePaymentKind, i.ID).Select("invoice_payments.tax_document_id", "invoice_payments.unspecified_advance").Get[InvoicePaymentView](ctx)
	if err != nil {
		return InvoiceDetail{}, err
	}
	actions := i.Actions(today, related)
	var fields map[models.ProformaFollowup]ProformaPaymentFields
	if i.DeletedAt == nil && models.Can(ctx, models.ChangeSection(models.SectionInvoices)) {
		var company models.Company
		if i.DocumentType == models.DocumentTypeProforma && (actions.RecordPayment || len(payments) > 0) {
			company, err = CompanyOf(ctx, i.AccountID)
			if err != nil {
				return InvoiceDetail{}, err
			}
			if actions.RecordPayment {
				fields = proformaPaymentFields(i, company)
			}
		}
		paymentActions(i, related, payments, company.VatPayer())
	}
	summary, err := correctionSummaryOf(ctx, i)
	if err != nil {
		return InvoiceDetail{}, err
	}
	attachments, err := AttachmentsOf(ctx, InvoiceFiles(i.ID))
	if err != nil {
		return InvoiceDetail{}, err
	}
	tags, err := InvoiceTagsOf(ctx, i.ID)
	if err != nil {
		return InvoiceDetail{}, err
	}
	view, err := InvoiceViewOf(ctx, i)
	if err != nil {
		return InvoiceDetail{}, err
	}
	sale, err := InvoiceEetOf(ctx, i.ID)
	if err != nil {
		return InvoiceDetail{}, err
	}
	var canReport bool
	if sale == nil && i.Unpaid() && (i.DocumentType == models.DocumentTypeProforma || i.DocumentType == models.DocumentTypeInvoice && i.Payable.Cmp(i.Remaining) == 0) {
		canReport, err = HasEetSettings(ctx, i.AccountID)
		if err != nil {
			return InvoiceDetail{}, err
		}
	}
	return InvoiceDetail{
		ProformaPaymentFields: fields,
		EetPaymentAvailable:   canReport,
		EetSale:               sale,
		InvoiceView:           view, Payments: payments, Related: related, Actions: actions,
		CorrectionSummary: summary, Attachments: attachments, Tags: tags[i.ID], SupplyNote: documents.SupplyNoteOf(i),
	}, nil
}

func paymentActions(i models.Invoice, related []models.RelatedInvoice, payments []InvoicePaymentView, vatPayer bool) {
	if i.DocumentType == models.DocumentTypeProforma {
		for _, doc := range related {
			if doc.DocumentType == models.DocumentTypeInvoice {
				return
			}
		}
	}
	issue := taxableProforma(i) && vatPayer
	for j := range payments {
		p := &payments[j]
		p.CanRemove = p.TaxDocumentID == nil
		p.CanIssueTaxDocument = issue && !p.UnspecifiedAdvance && p.TaxDocumentID == nil && p.Amount.Sign() > 0 && splitsIntoTaxDocument(i, p.Amount)
	}
}

func InvoiceCorrectionSummary(ctx context.Context, original *models.Invoice, own CorrectionFigures, ownID int64) (*CorrectionSummary, error) {
	if original == nil {
		return nil, nil
	}
	q := db.Table("invoices").WhereEq("account_id", original.AccountID).WhereEq("corrected_invoice_id", original.ID).
		WhereEq("draft", false).WhereNull("deleted_at").WhereNe("status", models.InvoiceCancelled)
	if ownID != 0 {
		q = q.WhereLt("id", ownID)
	}
	previous, err := q.SelectRaw("coalesce(sum(subtotal),0) as base, coalesce(sum(vat_total),0) as vat, coalesce(sum(total),0) as total").First[CorrectionFigures](ctx)
	if err != nil {
		return nil, err
	}
	sum := func(initial, prior, current numeric.Decimal) numeric.Decimal {
		return money.FromAmount(decimal.Sum(money.MustAmount(initial), money.MustAmount(prior), money.MustAmount(current)))
	}
	after := CorrectionFigures{
		Base:  sum(original.Subtotal, previous.Base, own.Base),
		Vat:   sum(original.VatTotal, previous.Vat, own.Vat),
		Total: sum(original.Total, previous.Total, own.Total),
	}
	return &CorrectionSummary{
		OriginalNumber: original.Number,
		Original:       CorrectionFigures{Base: original.Subtotal, Vat: original.VatTotal, Total: original.Total},
		Correction:     own, After: after,
	}, nil
}

func correctionSummaryOf(ctx context.Context, i models.Invoice) (*CorrectionSummary, error) {
	if i.DocumentType != models.DocumentTypeCorrection || i.CorrectedInvoiceID == nil {
		return nil, nil
	}
	original, err := Find[models.Invoice](ctx, i.AccountID, *i.CorrectedInvoiceID)
	if err != nil {
		return nil, nil
	}
	return InvoiceCorrectionSummary(ctx, &original, CorrectionFigures{Base: i.Subtotal, Vat: i.VatTotal, Total: i.Total}, i.ID)
}

func InvoiceFollowupsOf(ctx context.Context, accountID int64, invoices []models.Invoice) (map[int64][]models.RelatedInvoice, error) {
	out := map[int64][]models.RelatedInvoice{}
	if len(invoices) == 0 {
		return out, nil
	}
	ids := idsOf(invoices, func(i models.Invoice) int64 { return i.ID })
	rows, err := model.Query[models.Invoice]().WhereEq("account_id", accountID).WhereNull("deleted_at").
		WhereGroup(func(g *model.Builder[models.Invoice]) *model.Builder[models.Invoice] {
			return g.WhereIn("corrected_invoice_id", ids).OrWhereGroup(func(g *model.Builder[models.Invoice]) *model.Builder[models.Invoice] {
				return g.WhereIn("proforma_id", ids)
			})
		}).OrderBy("issued_on").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	today := models.Today(ctx)
	for _, r := range rows {
		for _, origin := range []*int64{r.CorrectedInvoiceID, r.ProformaID} {
			if origin != nil {
				out[*origin] = append(out[*origin], r.Related(today))
			}
		}
	}
	return out, nil
}

func relatedInvoices(ctx context.Context, i models.Invoice, today date.Date) ([]models.RelatedInvoice, error) {
	root := i.ProformaID
	if i.DocumentType == models.DocumentTypeProforma {
		root = &i.ID
	}
	ids := idsOf(i.Advances.V, func(a models.InvoiceAdvance) int64 { return a.InvoiceID })
	correctable := i.DocumentType == models.DocumentTypeInvoice
	if root == nil && i.SettledByID == nil && len(ids) == 0 && !correctable && i.CorrectedInvoiceID == nil {
		return []models.RelatedInvoice{}, nil
	}

	rows, err := model.Query[models.Invoice]().WhereEq("account_id", i.AccountID).WhereNull("deleted_at").WhereNe("id", i.ID).
		WhereGroup(func(g *model.Builder[models.Invoice]) *model.Builder[models.Invoice] {
			g = g.WhereRaw("false")
			if root != nil {
				g = g.OrWhereRaw("(id = ? or proforma_id = ?)", *root, *root)
			}
			if i.SettledByID != nil {
				g = g.OrWhereEq("id", *i.SettledByID)
			}
			if len(ids) > 0 {
				g = g.OrWhereRaw("id = any(?)", ids)
			}
			if correctable {
				g = g.OrWhereRaw("(settled_by_id = ? or corrected_invoice_id = ?)", i.ID, i.ID)
			}
			if i.CorrectedInvoiceID != nil {
				g = g.OrWhereEq("id", *i.CorrectedInvoiceID)
			}
			return g
		}).OrderBy("issued_on").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]models.RelatedInvoice, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.Related(today))
	}
	return out, nil
}
