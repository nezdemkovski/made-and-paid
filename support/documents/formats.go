package documents

import (
	"context"
	"fmt"

	"github.com/invopop/gobl/l10n"

	"app/models"
	"app/support/tax/countries/de/xinvoice"
	"app/support/tax/country"
	taxdocs "app/support/tax/documents"
	"app/support/tax/peppol"
)

func Export(ctx context.Context, c Calculation, key country.FormatKey) (country.File, error) {
	format, ok := Registry().Format(key)
	if !ok {
		return country.File{}, fmt.Errorf("documents: no format %s", key)
	}
	treatment, mixed := goodsTreatments(c.Lines)
	german := c.country() == l10n.DE.String()
	if mixed && german {
		_, err := formProblem([]goblFault{{
			message: "Issue separate e-invoices for exports and intra-Community supplies so each has its own delivery destination.",
			faults:  []country.Fault{{Code: "DOCUMENT_SPLIT_EXPORT_REQUIRED", Field: "lines"}},
		}}, blocksAll)
		return country.File{}, err
	}
	c.Lines = c.settlementLines()
	built, err := toGobl(ctx, c)
	if err != nil {
		return country.File{}, err
	}
	opts, err := taxOptions(c)
	if err != nil {
		return country.File{}, err
	}
	opts.Validate = false
	inv, err := taxdocs.PrepareOwned(built, opts)
	if err != nil {
		return country.File{}, refusedFor(c.Supplier, err, blocksAll)
	}
	advances, err := taxAdvances(c.Advances)
	if err != nil {
		return country.File{}, err
	}
	if german && treatment == models.VatIntraCommunity && key == peppol.Format.Key {
		xinvoice.SetDeliveryOwned(inv, true)
	}
	file, err := format.Write(inv, country.FormatOptions{UUID: c.ExportUUID, UnitNames: opts.UnitNames, Advances: advances})
	if err != nil {
		return country.File{}, refusedFor(c.Supplier, err, blocksAll)
	}
	return file, nil
}
