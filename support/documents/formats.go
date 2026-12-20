package documents

import (
	"context"
	"fmt"

	"app/support/tax/country"
	taxdocs "app/support/tax/documents"
)

func Export(ctx context.Context, c Calculation, key country.FormatKey) (country.File, error) {
	format, ok := Registry().Format(key)
	if !ok {
		return country.File{}, fmt.Errorf("documents: no format %s", key)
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
	file, err := format.Write(inv, country.FormatOptions{UUID: c.ExportUUID, UnitNames: opts.UnitNames, Advances: advances})
	if err != nil {
		return country.File{}, refusedFor(c.Supplier, err, blocksAll)
	}
	return file, nil
}
