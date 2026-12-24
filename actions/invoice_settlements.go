package actions

import (
	"cmp"
	"context"
	"slices"

	"github.com/invopop/gobl/num"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/apierr"
	"app/support/documents"
	"app/support/money"
	taxdocs "app/support/tax/documents"
)

var (
	errProformaNotFound    = apierr.BadRequest("PROFORMA_NOT_FOUND", "Proforma not found").On("proforma_id")
	errSettlementContact   = apierr.BadRequest("SETTLEMENT_CONTACT", "The invoice and its advances must have the same client").On("contact_id")
	errSettlementCurrency  = apierr.BadRequest("SETTLEMENT_CURRENCY", "The settlement invoice and the tax document must have the same currency").On("currency")
	errTaxDocumentNotFound = apierr.BadRequest("TAX_DOCUMENT_NOT_FOUND", "Tax document not found").On("tax_document_ids")
	errCorrectionPayer     = apierr.BadRequest("CORRECTION_VAT_PAYER_ONLY", "Only a VAT payer issues corrective tax documents")
	errCorrectedNotFound   = apierr.BadRequest("CORRECTION_INVOICE_NOT_FOUND", "Corrected invoice not found").On("corrected_invoice_id")
	errCorrectionReason    = apierr.BadRequest("CORRECTION_REASON_REQUIRED", "The reason for the correction is required").On("note")
)

func activeTaxDocuments(accountID int64) *model.Builder[models.Invoice] {
	return model.Query[models.Invoice]().WhereEq("account_id", accountID).
		WhereEq("document_type", models.DocumentTypeTaxDocument).Scope(models.Issued[models.Invoice]).WhereNe("status", models.InvoiceCancelled)
}

func UnsettledTaxDocuments(ctx context.Context, accountID, contactID int64) ([]models.Invoice, error) {
	return activeTaxDocuments(accountID).WhereEq("contact_id", contactID).WhereNull("settled_by_id").
		OrderBy("issued_on").OrderBy("id").Get(ctx)
}

type settlement struct {
	contactID *int64
	currency  string
}

func (s settlement) check(source models.Invoice) error {
	if s.contactID == nil || source.ContactID == nil || *s.contactID != *source.ContactID {
		return errSettlementContact
	}
	if s.currency != source.Currency {
		return errSettlementCurrency
	}
	return nil
}

func (s settlement) advancesFromProforma(ctx context.Context, accountID, proformaID int64) ([]models.InvoiceAdvance, error) {
	p, err := db.SelectOne[models.Invoice](ctx, "select * from invoices where account_id = ? and id = ? for no key update", accountID, proformaID)
	if err != nil && !db.IsNotFound(err) {
		return nil, err
	}
	if err != nil || p.Draft || p.DeletedAt != nil || p.DocumentType != models.DocumentTypeProforma {
		return nil, errProformaNotFound
	}
	if err := s.check(p); err != nil {
		return nil, err
	}
	docs, err := model.Query[models.Invoice]().WhereEq("account_id", accountID).WhereEq("proforma_id", proformaID).
		WhereEq("document_type", models.DocumentTypeTaxDocument).Scope(models.Issued[models.Invoice]).
		OrderByRaw("coalesce(taxable_fulfillment_due, paid_on, issued_on)").OrderBy("id").LockForUpdate().Get(ctx)
	if err != nil {
		return nil, err
	}

	advances := make([]models.InvoiceAdvance, 0, len(docs)+1)
	deducted := make([]num.Amount, 0, len(docs))
	for _, d := range docs {
		if err := s.check(d); err != nil {
			return nil, err
		}
		if d.Status == models.InvoiceCancelled {
			return nil, apierr.BadRequest("ADVANCE_TAX_DOCUMENT_CANCELLED", "Restore the cancelled advance tax document before settling this proforma.").On("proforma_id")
		}
		deducted = append(deducted, money.MustAmount(d.Total))
		if d.SettledByID == nil {
			advances = append(advances, taxDocumentAdvance(d))
		}
	}
	finals, err := model.Query[models.Invoice]().Scope(models.Issued[models.Invoice]).WhereEq("account_id", accountID).
		WhereEq("proforma_id", proformaID).WhereEq("document_type", models.DocumentTypeInvoice).Select("advances").Get[models.Invoice](ctx)
	if err != nil {
		return nil, err
	}
	for _, final := range finals {
		for _, advance := range final.Advances.V {
			if advance.InvoiceID == p.ID {
				deducted = append(deducted, money.MustAmount(advance.Total))
			}
		}
	}
	untaxed := taxdocs.UntaxedAdvance(money.MustAmount(p.PaidAmount), deducted)
	if untaxed.IsPositive() {
		advances = append(advances, models.InvoiceAdvance{
			InvoiceID: p.ID, Number: p.Number, IssuedOn: p.IssuedOn, PaymentReference: p.PaymentReference,
			Total: money.FromAmount(untaxed), VatRows: []models.AdvanceVatRow{},
		})
	}
	return advances, nil
}

func (s settlement) advancesFromTaxDocuments(ctx context.Context, accountID int64, ids []int64, except int64) ([]models.InvoiceAdvance, error) {
	if len(ids) == 0 {
		return []models.InvoiceAdvance{}, nil
	}
	docs, err := activeTaxDocuments(accountID).WhereIn("id", ids).
		OrderByRaw("coalesce(taxable_fulfillment_due, paid_on, issued_on)").OrderBy("id").LockForUpdate().Get(ctx)
	if err != nil {
		return nil, err
	}
	if len(docs) != len(ids) {
		return nil, errTaxDocumentNotFound
	}

	advances := make([]models.InvoiceAdvance, 0, len(docs))
	for _, d := range docs {
		if err := s.check(d); err != nil {
			return nil, err
		}
		if d.SettledByID != nil && *d.SettledByID != except {
			return nil, errSettled.On("tax_document_ids")
		}
		advances = append(advances, taxDocumentAdvance(d))
	}
	return advances, nil
}

func taxDocumentAdvance(d models.Invoice) models.InvoiceAdvance {
	rows := make([]models.AdvanceVatRow, 0, len(d.VatRows.V))
	for _, r := range d.VatRows.V {
		rows = append(rows, models.AdvanceVatRow{Rate: r.Rate, Base: r.Base, Vat: r.Vat, BaseLocal: r.BaseLocal, VatLocal: r.VatLocal})
	}
	return models.InvoiceAdvance{ReceiptDate: cmp.Or(d.TaxableFulfillmentDue, d.PaidOn), InvoiceID: d.ID, Number: d.Number, IssuedOn: d.IssuedOn, PaymentReference: d.PaymentReference, Total: d.Total, ExchangeRate: d.ExchangeRate, VatRows: rows}
}

func verifyUntaxedAdvance(ctx context.Context, i models.Invoice) error {
	if i.ProformaID == nil {
		return nil
	}
	for _, advance := range i.Advances.V {
		if advance.InvoiceID != *i.ProformaID {
			continue
		}
		s := settlement{contactID: i.ContactID, currency: i.Currency}
		available, err := s.advancesFromProforma(ctx, i.AccountID, *i.ProformaID)
		if err != nil {
			return err
		}
		for _, a := range available {
			if a.InvoiceID == advance.InvoiceID && a.Total.Cmp(advance.Total) >= 0 {
				return nil
			}
		}
		return errHasDocuments
	}
	return nil
}

func settleTaxDocuments(ctx context.Context, id int64) error {
	i, err := model.Query[models.Invoice]().WhereEq("id", id).First(ctx)
	if err != nil || i.Draft {
		return err
	}
	if _, err := model.Query[models.Invoice]().WhereEq("settled_by_id", id).Update(ctx, db.Values{"settled_by_id": nil}); err != nil {
		return err
	}
	ids := i.TaxDocumentIDs()
	if len(ids) == 0 {
		return nil
	}
	claimed, err := activeTaxDocuments(i.AccountID).WhereIn("id", ids).
		WhereEq("contact_id", i.ContactID).WhereEq("currency", i.Currency).
		WhereNull("settled_by_id").
		Update(ctx, db.Values{"settled_by_id": id})
	return errIf(err, claimed != int64(len(ids)), errSettled.On("tax_document_ids"))
}

type correction struct {
	invoice *models.Invoice
	reason  *string
}

func correctionOriginal(ctx context.Context, accountID int64, id *int64) (models.Invoice, error) {
	if id == nil {
		return models.Invoice{}, errCorrectedNotFound
	}
	original, err := model.Query[models.Invoice]().WhereEq("account_id", accountID).WhereEq("document_type", models.DocumentTypeInvoice).Scope(models.Issued[models.Invoice]).LockForUpdate().Find(ctx, *id)
	if db.IsNotFound(err) {
		return models.Invoice{}, errCorrectedNotFound
	}
	return original, err
}

func correctionOf(ctx context.Context, accountID int64, company models.Company, docType models.DocumentType, f InvoiceForm, existing *models.Invoice, draft bool) (correction, error) {
	if docType != models.DocumentTypeCorrection {
		return correction{}, nil
	}
	if !company.VatPayer() {
		return correction{}, errCorrectionPayer
	}
	id := f.CorrectedInvoiceID
	if existing != nil && existing.CorrectedInvoiceID != nil {
		id = existing.CorrectedInvoiceID
	}
	original, err := correctionOriginal(ctx, accountID, id)
	if err != nil {
		return correction{}, err
	}
	reason := kept(f.Note, existing, func(i models.Invoice) *string { return i.Note }, nil)
	if !draft && (reason == nil || *reason == "") {
		return correction{}, errCorrectionReason
	}
	return correction{invoice: &original, reason: reason}, nil
}

func ambiguousCzechSettlement(calc documents.Calculation, totals documents.Totals) bool {
	on := ValueOr(calc.TaxPointDate, calc.IssuedOn)
	if on.Year >= 2024 && slices.ContainsFunc(calc.Lines, func(l models.DocumentLine) bool { return l.VatRate.Equal(numeric.FromInt(12)) }) {
		historical := func(rate numeric.Decimal) bool {
			return rate.Equal(numeric.FromInt(10)) || rate.Equal(numeric.FromInt(15))
		}
		oldAdvance := slices.ContainsFunc(calc.Advances, func(a models.InvoiceAdvance) bool {
			return slices.ContainsFunc(a.VatRows, func(r models.AdvanceVatRow) bool { return historical(r.Rate) })
		})
		if oldAdvance && (len(calc.Lines) != 1 || !slices.ContainsFunc(totals.VatRows, func(r models.VatRow) bool { return historical(r.Rate) })) {
			return true
		}
	}
	for _, balance := range totals.VatRowsAfterAdvances {
		if balance.Base.Sign() >= 0 {
			continue
		}
		rates := map[string]numeric.Decimal{}
		for _, a := range calc.Advances {
			for _, row := range a.VatRows {
				if !row.Rate.Equal(balance.Rate) {
					continue
				}
				day := ValueOr(a.ReceiptDate, a.IssuedOn).String()
				if quote, ok := rates[day]; ok && !quote.Equal(a.ExchangeRate) {
					return true
				}
				rates[day] = a.ExchangeRate
			}
		}
	}
	return false
}
