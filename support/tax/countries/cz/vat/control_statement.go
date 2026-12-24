package vat

import (
	"github.com/invopop/gobl/num"

	"app/support/tax/decimal"
)

var khLimit = num.MakeAmount(10000, 0)

type KhListed struct {
	Dic               string
	Number            string
	Date              string
	Bands             Bands
	ReverseChargeCode string
	Proportional      bool
}

type KhA1 struct {
	KhListed
	Base decimal.Money
}

type KhA2 struct {
	Number  string
	Date    string
	Bands   Bands
	Country string
	VatID   string
}

type ControlStatement struct {
	A1 []KhA1
	A2 []KhA2
	A4 []KhListed
	A5 Bands
	B1 []KhListed
	B2 []KhListed
	B3 Bands
	C  map[Line]decimal.Money
}

var controlKeys = []Line{LineObrat23, LineObrat5, LinePln23, LinePln5, LinePlnRezPren, LineRezPren23, LineRezPren5, LineCelkZdA2}

func ComputeControlStatement(docs []Document) ControlStatement {
	ks := ControlStatement{A1: []KhA1{}, A2: []KhA2{}, A4: []KhListed{}, A5: emptyBands(),
		B1: []KhListed{}, B2: []KhListed{}, B3: emptyBands(), C: map[Line]decimal.Money{}}
	celkA2 := decimal.ZeroMoney()
	for _, d := range docs {
		if Omitted(d) {
			continue
		}
		place := placeOf(d)
		bands := bandsOf(d)
		listed := KhListed{Dic: czDic(d.PartyVatNo), Number: d.Number, Date: d.Date, Bands: bands, ReverseChargeCode: d.ReverseChargeCode}
		if d.Kind == Issued {
			if d.ReverseCharge {
				if place == Domestic {
					if len(d.CodeBases) == 0 {
						ks.A1 = append(ks.A1, KhA1{listed, totalBase(d)})
					} else {
						index := map[string]int{}
						for _, part := range d.CodeBases {
							if i, ok := index[part.Code]; ok {
								ks.A1[i].Base = ks.A1[i].Base.Plus(part.Base)
								continue
							}
							listed.ReverseChargeCode = part.Code
							index[part.Code] = len(ks.A1)
							ks.A1 = append(ks.A1, KhA1{listed, part.Base})
						}
					}
				}
				continue
			}
			if !bands.Any() {
				continue
			}
			if place == Domestic && listed.Dic != "" && grossOf(d).Abs().Compare(khLimit) > 0 {
				ks.A4 = append(ks.A4, listed)
			} else {
				ks.A5 = ks.A5.plus(d, rateBand)
			}
			continue
		}
		if middlePersonAcquisition(d) {
			continue
		}
		if d.ReverseCharge {
			if place == Domestic {
				if len(d.CodeBases) == 0 {
					ks.B1 = append(ks.B1, listed)
				} else {
					index := map[string]int{}
					for _, part := range d.CodeBases {
						i, ok := index[part.Code]
						if !ok {
							i = len(ks.B1)
							index[part.Code] = i
							listed.ReverseChargeCode = part.Code
							listed.Bands = emptyBands()
							ks.B1 = append(ks.B1, listed)
						}
						if band := ks.B1[i].Bands.band(rateBand(part.Rate, dateOf(d))); band != nil {
							band.Base = band.Base.Plus(part.Base)
							band.VAT = band.VAT.Plus(part.VAT)
						}
					}
				}
			} else {
				country, number := splitVatNo(d)
				ks.A2 = append(ks.A2, KhA2{Number: d.Number, Date: d.Date, Bands: bands, Country: country, VatID: number})
				celkA2 = celkA2.Plus(bands.B1.Base).Plus(bands.B2.Base).Plus(bands.B3.Base)
			}
			continue
		}
		listed.Bands = deductibleBands(bands, d)
		listed.Proportional = d.DeductionPercent != nil && *d.DeductionPercent < 100
		if place != Domestic || !listed.Bands.Any() {
			continue
		}
		if listed.Dic != "" && grossOf(d).Abs().Compare(khLimit) > 0 {
			ks.B2 = append(ks.B2, listed)
		} else {
			for _, band := range []RateBand{BandStandard, BandFirstReduced, BandSecondReduced} {
				target, source := ks.B3.band(band), listed.Bands.band(band)
				target.Base, target.VAT = target.Base.Plus(source.Base), target.VAT.Plus(source.VAT)
			}
		}
	}
	ret := ComputeReturn(docs, Options{})
	for _, k := range controlKeys[:len(controlKeys)-1] {
		ks.C[k] = ret[k]
	}
	ks.C[LineCelkZdA2] = celkA2
	return ks
}
