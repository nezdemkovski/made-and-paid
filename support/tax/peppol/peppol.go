package peppol

import (
	"fmt"

	"github.com/invopop/gobl"
	peppolubl "github.com/invopop/gobl.peppol/ubl"
	goblubl "github.com/invopop/gobl.ubl"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/l10n"

	"app/support/tax/countries/cz/localcurrency"
	"app/support/tax/country"
	"app/support/tax/documents"
)

const contentType = "application/xml; charset=utf-8"

var Format = country.Format{
	Key: "peppol-ubl", Suffix: "-ubl.xml", ContentType: contentType, Archive: "ubl.zip", SingleDelivery: true, Write: WriteOwned,
}

func NormalizeCreditOwned(inv *bill.Invoice) error {
	if inv.Type != bill.InvoiceTypeCreditNote || inv.Totals == nil || inv.Totals.TotalWithTax.IsPositive() {
		return nil
	}
	rounding := inv.Totals.Rounding
	if rounding != nil {
		inv.Totals.Rounding = nil
		if err := inv.Calculate(); err != nil {
			return err
		}
	}
	if err := inv.Invert(); err != nil {
		return err
	}
	if rounding != nil {
		adjustment := rounding.Negate()
		inv.Totals.Rounding = &adjustment
		return inv.Calculate()
	}
	return nil
}

func WriteOwned(inv *bill.Invoice, opts country.FormatOptions) (country.File, error) {
	if opts.DeliverToBuyer {
		documents.SetDeliveryOwned(inv, true)
	}
	if err := NormalizeCreditOwned(inv); err != nil {
		return country.File{}, &documents.RefusedError{Err: err}
	}
	env, err := gobl.Envelop(inv)
	if err != nil {
		return country.File{}, fmt.Errorf("peppol: envelope: %w", err)
	}
	var accountingVAT string
	if inv.GetRegime().String() == l10n.CZ.String() && inv.Currency != currency.CZK && currency.MatchExchangeRate(inv.ExchangeRates, inv.Currency, currency.CZK) != nil {
		amount, err := localcurrency.AccountingVAT(inv, opts.Advances)
		if err != nil {
			return country.File{}, &documents.RefusedError{Err: err}
		}
		accountingVAT = currency.CZK.Def().Rescale(amount).String()
	}
	doc, err := goblubl.ExportInvoice(env, goblubl.WithFormat(peppolubl.FormatBIS))
	if err != nil {
		return country.File{}, &documents.RefusedError{Err: err}
	}
	if accountingVAT != "" {
		for i := range doc.TaxTotal {
			amount := &doc.TaxTotal[i].TaxAmount
			if amount.CurrencyID != nil && *amount.CurrencyID == currency.CZK.String() {
				amount.Value = accountingVAT
			}
		}
	}
	data, err := goblubl.Encode(doc)
	if err != nil {
		return country.File{}, fmt.Errorf("peppol: encode: %w", err)
	}
	return country.File{ContentType: contentType, Data: data}, nil
}
