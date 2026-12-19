package actions

import (
	"context"
	"fmt"
	"time"

	"app/models"
	"app/support/documents"
	"app/support/tax/country"
)

const expenseDocumentFormat country.FormatKey = "isdoc"

func ExpenseIsdoc(ctx context.Context, e models.Expense) ([]byte, string, error) {
	company, err := CompanyOf(ctx, e.AccountID)
	if err != nil {
		return nil, "", err
	}
	format, ok := documents.Registry().Format(expenseDocumentFormat)
	if !ok || !CapabilitiesFor(company.Country).SupportsFormat(expenseDocumentFormat) {
		return nil, "", ErrFormatNotFound
	}
	customer, err := SupplierOf(ctx, e.AccountID)
	if err != nil {
		return nil, "", err
	}
	supplier := customer
	supplier.Name = ""
	if e.Supplier != nil {
		supplier = e.Supplier.V
	}
	number := e.Number
	if e.OriginalNumber != nil && *e.OriginalNumber != "" {
		number = e.OriginalNumber
	}
	calc := documents.Calculation{
		ExportUUID: country.DocumentUUID(fmt.Sprintf("made-and-paid/expense/%d/%d/%s", e.AccountID, e.ID, e.CreatedAt.UTC().Format(time.RFC3339Nano))),
		Regime:     company.Country, IssuedOn: e.IssuedOn, Number: number, Currency: e.Currency, ExchangeRate: e.ExchangeRate,
		Supplier: supplier, Client: &customer, Lines: e.Lines.V, ChargeVat: company.VatPayer() || e.TransferredTaxLiability,
		RoundTotal: e.RoundTotal, VatPriceMode: e.VatPriceMode, ReverseCharge: e.TransferredTaxLiability,
		Details: &documents.Details{
			TaxPointDate: e.TaxableFulfillmentDue, DueOn: e.DueOn, PaymentMethod: e.PaymentMethod, PaymentReference: e.PaymentReference,
			BankAccountNumber: e.BankAccountNumber, IBAN: e.IBAN, SwiftBIC: e.SwiftBIC, Paid: e.PaidAmount,
		},
	}
	file, err := documents.Export(calc, expenseDocumentFormat)
	if err != nil {
		return nil, "", err
	}
	return file.Data, format.FileName(numberOr(e.Number, e.ID)), nil
}
