package vat

import (
	"app/support/tax/country"
	"app/support/tax/decimal"
)

type DocumentBands struct {
	ID       int
	Kind     Kind
	Place    Place
	Bands    Bands
	ZeroBase decimal.Money
}

type Filings struct {
	Return           Return
	Rounded          RoundedReturn
	ControlStatement ControlStatement
	Recapitulative   []RecapRow
	Documents        []DocumentBands
}

type Options struct {
	Supplement       *country.VATSupplement
	CommissionedCars []Document
	Settlement       *country.VATSettlement
	TravellerRefunds decimal.Money
	IdentifiedPerson bool
}

func Compute(docs []Document, o Options) Filings {
	f := Filings{
		Return:           ComputeReturn(docs, o),
		ControlStatement: ComputeControlStatement(docs),
		Recapitulative:   ComputeRecapitulative(docs),
		Documents:        make([]DocumentBands, 0, len(docs)),
	}
	f.Rounded = RoundReturn(f.Return)
	for _, d := range docs {
		f.Documents = append(f.Documents, DocumentBands{
			ID: d.ID, Kind: d.Kind, Place: placeOf(d), Bands: bandsOf(d), ZeroBase: zeroBase(d),
		})
	}
	return f
}
