package actions

import (
	"context"
	"fmt"
	"slices"
	"time"

	"app/models"
	"app/support/documents"
	"app/support/tax/country"
)

func expenseDocumentFormat(code string) (country.Format, bool) {
	return documents.Registry().Format(CapabilitiesFor(code).ExpenseFormat)
}

func ExpenseIsdoc(ctx context.Context, e models.Expense) ([]byte, string, error) {
	company, err := CompanyOf(ctx, e.AccountID)
	if err != nil {
		return nil, "", err
	}
	format, ok := expenseDocumentFormat(company.Country)
	if !ok {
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
		Supplier: supplier, Client: &customer, Lines: e.Lines.V, ChargeVat: e.TransferredTaxLiability || (e.Supplier != nil && supplier.VatPayer) || slices.ContainsFunc(e.Lines.V, func(line models.DocumentLine) bool { return !line.VatRate.IsZero() }),
		RoundTotal: e.RoundTotal, VatPriceMode: e.VatPriceMode, ReverseCharge: e.TransferredTaxLiability,
		Details: &documents.Details{
			TaxPointDate: e.TaxableFulfillmentDue, DueOn: e.DueOn, PaymentMethod: e.PaymentMethod, PaymentReference: e.PaymentReference,
			BankAccountNumber: e.BankAccountNumber, IBAN: e.IBAN, SwiftBIC: e.SwiftBIC, Paid: e.PaidAmount,
		},
	}
	file, err := documents.Export(ctx, calc, format.Key)
	if err != nil {
		return nil, "", err
	}
	return file.Data, format.FileName(numberOr(e.Number, e.ID)), nil
}
