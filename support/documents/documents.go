package documents

import (
	"github.com/invopop/gobl/uuid"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/models"
)

type Corrected struct {
	Number   *string
	IssuedOn date.Date
	Reason   *string
}

type Details struct {
	TaxPointDate      *date.Date
	DueOn             *date.Date
	Note              *string
	OrderNumber       *string
	PaymentMethod     models.PaymentMethod
	PaymentReference  *string
	BankAccountNumber *string
	IBAN              *string
	SwiftBIC          *string
	Deposits          numeric.Decimal
	Paid              numeric.Decimal
}

type Calculation struct {
	Regime        string
	Language      models.Language
	IssuedOn      date.Date
	TaxPointDate  *date.Date
	Number        *string
	Currency      string
	ExchangeRate  numeric.Decimal
	Supplier      models.PartySnapshot
	Client        *models.PartySnapshot
	Lines         []models.DocumentLine
	ChargeVat     bool
	VatPriceMode  models.VatPriceMode
	ReverseCharge bool
	Type          models.DocumentType
	Corrects      *Corrected
	Details       *Details
	RoundTotal    bool
	Validate      bool
	SelfAssessed  bool
	Advances      []models.InvoiceAdvance
	ExportUUID    uuid.UUID
}

type Totals struct {
	Subtotal             numeric.Decimal        `json:"subtotal"`
	VatTotal             numeric.Decimal        `json:"vat_total"`
	Rounding             numeric.Decimal        `json:"rounding"`
	Total                numeric.Decimal        `json:"total"`
	VatRows              []models.VatRow        `json:"vat_rows"`
	LineSummaries        []models.LineSummary   `json:"line_summaries"`
	AdvancesTotal        numeric.Decimal        `json:"advances_total"`
	Payable              numeric.Decimal        `json:"payable"`
	VatRowsAfterAdvances []models.AdvanceVatRow `json:"vat_rows_after_advances"`
	SubtotalLocal        numeric.Decimal        `json:"subtotal_local"`
	VatTotalLocal        numeric.Decimal        `json:"vat_total_local"`
	TotalLocal           numeric.Decimal        `json:"total_local"`
}

func CleanLines(lines []models.DocumentLine, withVat bool) []models.DocumentLine {
	clean := make([]models.DocumentLine, 0, len(lines))
	for _, l := range lines {
		if l.Name == "" && l.UnitPrice.IsZero() {
			continue
		}
		if !withVat {
			l.VatRate = numeric.Decimal{}
		}
		clean = append(clean, l)
	}
	return clean
}
