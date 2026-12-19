package peppol

import (
	"fmt"

	"github.com/invopop/gobl"
	peppolubl "github.com/invopop/gobl.peppol/ubl"
	goblubl "github.com/invopop/gobl.ubl"
	"github.com/invopop/gobl/bill"

	"app/support/tax/country"
	"app/support/tax/documents"
)

const contentType = "application/xml; charset=utf-8"

var Format = country.Format{
	Key: "peppol-ubl", Suffix: "-ubl.xml", ContentType: contentType, Archive: "ubl.zip", Write: WriteOwned,
}

func WriteOwned(inv *bill.Invoice, _ country.FormatOptions) (country.File, error) {
	env, err := gobl.Envelop(inv)
	if err != nil {
		return country.File{}, fmt.Errorf("peppol: envelope: %w", err)
	}
	doc, err := goblubl.Export(env, goblubl.WithFormat(peppolubl.FormatBIS))
	if err != nil {
		return country.File{}, &documents.RefusedError{Err: err}
	}
	data, err := goblubl.Encode(doc)
	if err != nil {
		return country.File{}, fmt.Errorf("peppol: encode: %w", err)
	}
	return country.File{ContentType: contentType, Data: data}, nil
}
