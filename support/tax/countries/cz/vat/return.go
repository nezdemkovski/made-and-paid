package vat

import (
	"github.com/invopop/gobl/num"

	"app/support/tax/decimal"
)

var issuedReverseCharge = map[Place]Line{Domestic: LinePlnRezPren, Foreign: LinePlnOst}

var issuedEUSupply = map[SupplyCode]Line{SupplyGoods: LineDodZb, SupplyTransfer: LineDodZb, SupplyTriangulation: LineTriDozb, SupplyServices: LinePlnSluzby}

var receivedReverseCharge = map[Place][4]Line{
	Domestic: {LineRezPren23, LineDanRpren23, LineRezPren5, LineDanRpren5},
	EU:       {LinePSl23E, LineDanPsl23E, LinePSl5E, LineDanPsl5E},
	Foreign:  {LinePSl23Z, LineDanPsl23Z, LinePSl5Z, LineDanPsl5Z},
}

var euAcquisitionOfGoods = [4]Line{LinePZb23, LineDanPzb23, LinePZb5, LineDanPzb5}

func receivedReverseChargeLines(d Document, place Place) [4]Line {
	if d.SpecialService {
		return receivedReverseCharge[Foreign]
	}
	if place == EU {
		switch euSupplyCode(d) {
		case SupplyGoods, SupplyTransfer:
			return euAcquisitionOfGoods
		}
	}
	return receivedReverseCharge[place]
}

func middlePersonAcquisition(d Document) bool {
	return d.Kind == Received && d.ReverseCharge && placeOf(d) == EU && euSupplyCode(d) == SupplyTriangulation
}

type Return map[Line]decimal.Money

func ComputeReturn(docs []Document, o Options) Return {
	r := Return{}
	for _, k := range returnKeys {
		r[k] = decimal.ZeroMoney()
	}
	if !o.IdentifiedPerson {
		r[LineDanVrac] = o.TravellerRefunds.OrZero()
	}
	add := func(k Line, v decimal.Money) {
		if !v.IsZero() || v.Exp() > r[k].Exp() {
			r[k] = r[k].Plus(v)
		}
	}
	addAsset := func(d Document, bands Bands) {
		key := LineOdMaj
		if d.VATCoefficient != nil {
			key = LineOdkrMaj
		}
		add(LineNarMaj, bands.B1.Base)
		add(key, bands.B1.VAT)
	}
	if !o.IdentifiedPerson {
		for _, car := range o.CommissionedCars {
			addAsset(car, deductibleBands(bandsOf(car), car))
		}
	}
	rates := rateBands{}
	for _, d := range docs {
		if Omitted(d) {
			continue
		}
		place := placeOf(d)
		bands := emptyBands().plus(d, rates.lookup)
		high := bands.B1
		low := BandAmount{bands.B2.Base.Plus(bands.B3.Base), bands.B2.VAT.Plus(bands.B3.VAT)}
		if d.Kind == Issued {
			if d.ReverseCharge {
				line := issuedReverseCharge[place]
				if place == EU {
					line = issuedEUSupply[euSupplyCode(d)]
				}
				if line != "" {
					add(line, totalBase(d))
				}
				continue
			}
			add(LineObrat23, high.Base)
			add(LineDan23, high.VAT)
			add(LineObrat5, low.Base)
			add(LineDan5, low.VAT)
			add(LinePlnosvKf, d.ExemptPart.OrZero())
			if line := classifiedZeroLine(d); line != "" {
				add(line, classifiedBase(d))
			} else if place != Domestic {
				add(LinePlnOst, classifiedBase(d))
			}
			continue
		}
		if middlePersonAcquisition(d) {
			add(LineTriPozb, totalBase(d))
			continue
		}
		if d.ReverseCharge {
			keys := receivedReverseChargeLines(d, place)
			add(keys[0], high.Base)
			add(keys[1], high.VAT)
			add(keys[2], low.Base)
			add(keys[3], low.VAT)
		}
		if o.IdentifiedPerson || (!d.ReverseCharge && place != Domestic) {
			continue
		}
		deductible := deductibleBands(bands, d)
		domesticHigh, domesticLow, reverseHigh, reverseLow := LineOdpTuz23Nar, LineOdpTuz5Nar, LineOdZdp23, LineOdZdp5
		if d.VATCoefficient != nil {
			r[LineCoefficient] = decimal.NewMoney(decimal.Int(*d.VATCoefficient))
			domesticHigh, domesticLow, reverseHigh, reverseLow = LineOdpTuz23, LineOdpTuz5, LineOdkrZdp23, LineOdkrZdp5
		}
		if d.VATCarLimit && !d.CarUseDated {
			addAsset(d, deductible)
		}
		if d.ReverseCharge {
			add(LineNarZdp23, deductible.B1.Base)
			add(reverseHigh, deductible.B1.VAT)
			add(LineNarZdp5, deductible.B2.Base.Plus(deductible.B3.Base))
			add(reverseLow, deductible.B2.VAT.Plus(deductible.B3.VAT))
			continue
		}

		add(LinePln23, deductible.B1.Base)
		add(domesticHigh, deductible.B1.VAT)
		add(LinePln5, deductible.B2.Base.Plus(deductible.B3.Base))
		add(domesticLow, deductible.B2.VAT.Plus(deductible.B3.VAT))
	}
	if s := o.Supplement; s != nil && !o.IdentifiedPerson {
		add(LineImportStandardBase, decimal.NewMoney(num.MakeAmount(s.ImportStandardBase, 0)))
		add(LineImportStandardTax, decimal.NewMoney(num.MakeAmount(s.ImportStandardTax, 0)))
		add(LineImportReducedBase, decimal.NewMoney(num.MakeAmount(s.ImportReducedBase, 0)))
		add(LineImportReducedTax, decimal.NewMoney(num.MakeAmount(s.ImportReducedTax, 0)))
		add(LineVehicleBase, decimal.NewMoney(num.MakeAmount(s.VehicleBase, 0)))
		add(LineVehicleTax, decimal.NewMoney(num.MakeAmount(s.VehicleTax, 0)))
		add(LineAdditionalTax, decimal.NewMoney(num.MakeAmount(s.AdditionalTax, 0)))
		add(LineCustomsBase, decimal.NewMoney(num.MakeAmount(s.CustomsBase, 0)))
		add(LineCustomsClaim, decimal.NewMoney(num.MakeAmount(s.CustomsClaim, 0)))
		add(LineNarZdp23, decimal.NewMoney(num.MakeAmount(s.StandardBase, 0)))
		add(LineOdZdp23, decimal.NewMoney(num.MakeAmount(s.StandardClaim, 0)))
		add(LineNarZdp5, decimal.NewMoney(num.MakeAmount(s.ReducedBase, 0)))
		add(LineOdZdp5, decimal.NewMoney(num.MakeAmount(s.ReducedClaim, 0)))
		add(LineCorrection, decimal.NewMoney(num.MakeAmount(s.Correction, 0)))
		add(LineAssetChange, decimal.NewMoney(num.MakeAmount(s.AssetChange, 0)))
	}
	if settlement := o.Settlement; settlement != nil && !o.IdentifiedPerson {
		coefficient := settlement.Coefficient
		if coefficient >= 95 {
			coefficient = 100
		}
		_, mixed, claimed := r.rounded().deductions()
		annual := decimal.ProportionAt(decimal.Share{Amount: num.MakeAmount(mixed+settlement.PreviousBase, 0), Part: decimal.Int(coefficient), Total: decimal.Int(100)}, 0)
		r[LineSettlementCoefficient] = decimal.NewMoney(decimal.Int(coefficient))
		r[LineSettlementChange] = decimal.NewMoney(num.MakeAmount(annual.Value()-settlement.PreviousClaim-claimed+settlement.Adjustment, 0))
	}
	return r
}
