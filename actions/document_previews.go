package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/tax/country"
)

type InvoicePreview struct {
	Subtotal                numeric.Decimal         `json:"subtotal"`
	VatTotal                numeric.Decimal         `json:"vat_total"`
	Rounding                numeric.Decimal         `json:"rounding"`
	Total                   numeric.Decimal         `json:"total"`
	VatRows                 []models.VatRow         `json:"vat_rows"`
	LineAmounts             []numeric.Decimal       `json:"line_amounts"`
	TransferredTaxLiability bool                    `json:"transferred_tax_liability"`
	SupplyNote              country.SupplyNote      `json:"supply_note"`
	DueOn                   date.Date               `json:"due_on"`
	Advances                []models.InvoiceAdvance `json:"advances"`
	AdvancesTotal           numeric.Decimal         `json:"advances_total"`
	Payable                 numeric.Decimal         `json:"payable"`
	CorrectionSummary       *CorrectionSummary      `json:"correction_summary"`
}

type EstimatePreview struct {
	Subtotal    numeric.Decimal   `json:"subtotal"`
	VatTotal    numeric.Decimal   `json:"vat_total"`
	Rounding    numeric.Decimal   `json:"rounding"`
	Total       numeric.Decimal   `json:"total"`
	VatRows     []models.VatRow   `json:"vat_rows"`
	LineAmounts []numeric.Decimal `json:"line_amounts"`
	ExpiresOn   date.Date         `json:"expires_on"`
}

type ExpensePreview struct {
	Rounding                numeric.Decimal     `json:"rounding"`
	IsdocMismatch           bool                `json:"isdoc_mismatch"`
	Subtotal                numeric.Decimal     `json:"subtotal"`
	VatTotal                numeric.Decimal     `json:"vat_total"`
	Total                   numeric.Decimal     `json:"total"`
	VatRows                 []models.VatRow     `json:"vat_rows"`
	LineAmounts             []numeric.Decimal   `json:"line_amounts"`
	TransferredTaxLiability bool                `json:"transferred_tax_liability"`
	VatPriceMode            models.VatPriceMode `json:"vat_price_mode"`
}

func InvoicePreviewOf(ctx context.Context, accountID int64, f InvoiceForm, existing *models.Invoice) (*InvoicePreview, error) {
	draft := true
	f.Draft, f.Number = &draft, nil
	b, err := BuildInvoice(ctx, accountID, f, existing)
	if err != nil {
		return nil, err
	}
	p := InvoicePreview{
		Subtotal: b.Subtotal, VatTotal: b.VatTotal, Rounding: b.Rounding, Total: b.Total, VatRows: b.VatRows,
		LineAmounts: lineAmounts(b.LineSummaries), TransferredTaxLiability: b.Reverse, SupplyNote: b.SupplyNote, DueOn: b.DueOn, Advances: b.Advances,
		AdvancesTotal: b.AdvancesTotal, Payable: b.Payable,
	}
	var ownID int64
	if existing != nil {
		ownID = existing.ID
	}
	own := CorrectionFigures{Base: b.Subtotal, Vat: b.VatTotal, Total: b.Total}
	if p.CorrectionSummary, err = InvoiceCorrectionSummary(ctx, b.Correction, own, ownID); err != nil {
		return nil, err
	}
	return &p, nil
}

func EstimatePreviewOf(ctx context.Context, accountID int64, f EstimateForm, existing *models.Estimate) (*EstimatePreview, error) {
	draft := true
	f.Draft, f.Number = &draft, nil
	b, err := BuildEstimate(ctx, accountID, f, existing)
	if err != nil {
		return nil, err
	}
	return &EstimatePreview{
		Subtotal: b.Subtotal, VatTotal: b.VatTotal, Rounding: b.Rounding, Total: b.Total, VatRows: b.VatRows,
		LineAmounts: lineAmounts(b.LineSummaries), ExpiresOn: b.ExpiresOn,
	}, nil
}

func ExpensePreviewOf(ctx context.Context, accountID int64, f ExpenseForm, existing *models.Expense) (*ExpensePreview, error) {
	b, err := buildExpenseFor(ctx, accountID, f, existing)
	if err != nil {
		return nil, err
	}
	return &ExpensePreview{
		Rounding: b.Rounding,
		Subtotal: b.Subtotal, VatTotal: b.VatTotal, Total: b.Total, VatRows: b.VatRows, LineAmounts: lineAmounts(b.LineSummaries),
		TransferredTaxLiability: b.TransferredTaxLiability, VatPriceMode: b.VatPriceMode,
	}, nil
}

func (s *IsdocTotals) Mismatch(currency string, p *ExpensePreview) bool {
	return s != nil && (s.Currency != currency ||
		s.Total != nil && !s.Total.Equal(p.Total) ||
		s.VatTotal != nil && !s.VatTotal.Equal(p.VatTotal))
}

func lineAmounts(summaries []models.LineSummary) []numeric.Decimal {
	amounts := make([]numeric.Decimal, 0, len(summaries))
	for _, l := range summaries {
		amounts = append(amounts, l.Amount)
	}
	return amounts
}

type BankAccountOption struct {
	ID        int64                  `json:"id"`
	Name      string                 `json:"name"`
	Currency  string                 `json:"currency"`
	Kind      models.BankAccountKind `json:"kind"`
	IsDefault bool                   `json:"is_default"`
	Number    *string                `json:"number"`
	IBAN      *string                `json:"iban" db:"iban"`
}

func BankAccountOptionsOf(ctx context.Context, accountID int64, banksOnly bool) ([]BankAccountOption, error) {
	q := model.Query[models.BankAccount]().WhereEq("account_id", accountID).WhereEq("active", true)
	if banksOnly {
		q = q.WhereEq("kind", models.BankAccountKindBank)
	}
	return q.OrderByDesc("is_default").OrderBy("kind").OrderBy("id").
		Select("id", "name", "currency", "kind", "is_default", "number", "iban").Get[BankAccountOption](ctx)
}
