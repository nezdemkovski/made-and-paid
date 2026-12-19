package documents

import (
	"fmt"

	"app/support/tax/country"
	taxdocs "app/support/tax/documents"
)

func Export(c Calculation, key country.FormatKey) (country.File, error) {
	format, ok := Registry().Format(key)
	if !ok {
		return country.File{}, fmt.Errorf("documents: no format %s", key)
	}
	built, err := toGobl(c)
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
		return country.File{}, refused(err)
	}
	advances, err := taxAdvances(c.Advances)
	if err != nil {
		return country.File{}, err
	}
	file, err := format.Write(inv, country.FormatOptions{UUID: c.ExportUUID, UnitNames: opts.UnitNames, Advances: advances})
	if err != nil {
		return country.File{}, refused(err)
	}
	return file, nil
}
