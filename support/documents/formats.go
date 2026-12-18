package documents

import (
	"fmt"

	"app/models"
	"app/support/tax/country"
	taxdocs "app/support/tax/documents"
)

func Export(c Calculation, format models.DocumentFormat) (country.File, error) {
	writer, ok := Registry().Format(country.FormatKey(format))
	if !ok {
		return country.File{}, fmt.Errorf("documents: no format %s", format)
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
	file, err := writer(inv, country.FormatOptions{UUID: c.ExportUUID, UnitNames: opts.UnitNames, Advances: advances})
	if err != nil {
		return country.File{}, refused(err)
	}
	return file, nil
}
