package cz

import (
	"slices"

	"github.com/invopop/gobl/num"

	"app/support/tax/countries/cz/vat"
	"app/support/tax/country"
	"app/support/tax/decimal"
)

var vatReturnLines = []struct {
	no, label string
	base, tax vat.Line
}{
	{"1", "Dodání zboží / poskytnutí služeb v tuzemsku, základní sazba", vat.LineObrat23, vat.LineDan23},
	{"2", "Dodání zboží / poskytnutí služeb v tuzemsku, snížená sazba", vat.LineObrat5, vat.LineDan5},
	{"3", "Pořízení zboží z jiného členského státu, základní sazba", vat.LinePZb23, vat.LineDanPzb23},
	{"4", "Pořízení zboží z jiného členského státu, snížená sazba", vat.LinePZb5, vat.LineDanPzb5},
	{"5", "Přijetí služby z jiného členského státu, základní sazba", vat.LinePSl23E, vat.LineDanPsl23E},
	{"6", "Přijetí služby z jiného členského státu, snížená sazba", vat.LinePSl5E, vat.LineDanPsl5E},
	{"7", "Dovoz zboží, základní sazba", vat.LineImportStandardBase, vat.LineImportStandardTax},
	{"8", "Dovoz zboží, snížená sazba", vat.LineImportReducedBase, vat.LineImportReducedTax},
	{"9", "Pořízení nového dopravního prostředku", vat.LineVehicleBase, vat.LineVehicleTax},
	{"10", "Přenesení daňové povinnosti – příjemce, základní sazba", vat.LineRezPren23, vat.LineDanRpren23},
	{"11", "Přenesení daňové povinnosti – příjemce, snížená sazba", vat.LineRezPren5, vat.LineDanRpren5},
	{"12", "Ostatní plnění s povinností přiznat daň příjemcem, základní sazba", vat.LinePSl23Z, vat.LineDanPsl23Z},
	{"13", "Ostatní plnění s povinností přiznat daň příjemcem, snížená sazba", vat.LinePSl5Z, vat.LineDanPsl5Z},
	{"20", "Dodání zboží do jiného členského státu", vat.LineDodZb, ""},
	{"21", "Poskytnutí služeb do jiného členského státu", vat.LinePlnSluzby, ""},
	{"22", "Vývoz zboží", vat.LinePlnVyvoz, ""},
	{"25", "Přenesení daňové povinnosti – dodavatel", vat.LinePlnRezPren, ""},
	{"26", "Ostatní uskutečněná plnění s nárokem na odpočet", vat.LinePlnOst, ""},
	{"30", "Třístranný obchod – prostřední osoba, pořízení zboží", vat.LineTriPozb, ""},
	{"31", "Třístranný obchod – prostřední osoba, dodání zboží", vat.LineTriDozb, ""},
	{"40", "Přijatá plnění od plátců v tuzemsku, základní sazba", vat.LinePln23, vat.LineOdpTuz23Nar},
	{"41", "Přijatá plnění od plátců v tuzemsku, snížená sazba", vat.LinePln5, vat.LineOdpTuz5Nar},
	{"42", "Dovoz zboží, celní úřad", vat.LineCustomsBase, vat.LineCustomsClaim},
	{"43", "Odpočet z plnění na ř. 3–13, základní sazba", vat.LineNarZdp23, vat.LineOdZdp23},
	{"44", "Odpočet z plnění na ř. 3–13, snížená sazba", vat.LineNarZdp5, vat.LineOdZdp5},
	{"50", "Plnění osvobozená bez nároku na odpočet daně", vat.LinePlnosvKf, ""},
}

func (Czechia) VATFilingOverview(in country.VATFilingsInput) country.VATOverview {
	f := vat.Compute(in.Documents, vat.Options{IdentifiedPerson: in.IdentifiedPerson, Supplement: in.Supplement, CommissionedCars: in.CommissionedCars, Settlement: in.Settlement, TravellerRefunds: in.TravellerRefunds})
	out := country.VATOverview{
		DocumentColumns: []string{
			"Typ", "Číslo dokladu", "Datum zdanitelného plnění", "Partner", "DIČ", "Země", "Přenesená DPH", "Kód plnění", "Poměrný odpočet DPH (%)",
		},
		Documents: make([]country.VATOverviewDocument, 0, len(in.Documents)),
	}
	rates := []num.Amount{num.MakeAmount(21, 0), num.MakeAmount(12, 0), num.MakeAmount(10, 0)}
	for _, d := range in.Documents {
		if vat.Omitted(d) {
			continue
		}
		for _, row := range d.Rows {
			rate := row.Rate.Amount()
			if rate.IsPositive() && !slices.ContainsFunc(rates, func(r num.Amount) bool { return r.Compare(rate) == 0 }) {
				rates = append(rates, rate)
			}
		}
	}
	slices.SortFunc(rates, func(a, b num.Amount) int { return b.Compare(a) })
	for _, rate := range rates {
		label := rate.MinimalString() + " %"
		out.DocumentColumns = append(out.DocumentColumns, "Základ "+label, "DPH "+label)
	}
	out.DocumentColumns = append(out.DocumentColumns, "Základ 0 %")
	for i, d := range in.Documents {
		if vat.Omitted(d) {
			continue
		}
		bands := f.Documents[i]
		kind, place, reverse := "Přijatý", d.PartyCountry, "Ne"
		if d.Kind == country.Issued {
			kind = "Vydaný"
		}
		if place == "" {
			place = code.String()
		}
		if bands.Place == vat.EU {
			place += " (EU)"
		}
		var code string
		if d.ReverseCharge {
			reverse = "Ano"
			code = d.ReverseChargeCode
		}
		var deduction *int
		if d.Kind == country.Received {
			deduction = d.DeductionPercent
			if deduction == nil {
				deduction = new(100)
			}
		}
		amounts := make([]decimal.Money, 0, len(rates)*2+1)
		for _, rate := range rates {
			base, tax := decimal.ZeroMoney(), decimal.ZeroMoney()
			for _, row := range d.Rows {
				if row.Rate.Amount().Compare(rate) == 0 {
					base, tax = base.Plus(row.Base), tax.Plus(row.VAT)
				}
			}
			amounts = append(amounts, base, tax)
		}
		out.Documents = append(out.Documents, country.VATOverviewDocument{
			Labels:           []string{kind, d.Number, d.Date, d.PartyName, d.PartyVatNo, place, reverse, code},
			DeductionPercent: deduction,
			Amounts:          append(amounts, bands.ZeroBase),
		})
	}
	r := f.Rounded
	for _, line := range vatReturnLines {
		base := r.Lines[line.base]
		row := country.VATOverviewRow{Number: line.no, Label: line.label, Base: &base}
		if line.tax != "" {
			tax := r.Lines[line.tax]
			row.Tax = &tax
		}
		out.ReturnRows = append(out.ReturnRows, row)
	}
	if coefficient, ok := r.Lines[vat.LineCoefficient]; ok {
		for _, item := range []struct {
			number string
			line   vat.Line
		}{{"40", vat.LineOdpTuz23}, {"41", vat.LineOdpTuz5}, {"43", vat.LineOdkrZdp23}, {"44", vat.LineOdkrZdp5}} {
			if tax := r.Lines[item.line]; tax != 0 {
				out.ReturnRows = append(out.ReturnRows, country.VATOverviewRow{Number: item.number, Label: "Krácený odpočet", Tax: &tax})
			}
		}
		out.ReturnRows = append(out.ReturnRows, country.VATOverviewRow{Number: "46", Label: "Krácený odpočet celkem", Tax: &r.OdpSumKr}, country.VATOverviewRow{Number: "52", Label: "Koeficient (%) a odpočet", Base: &coefficient, Tax: &r.OdpUpravKf})
	}
	if tax := r.Lines[vat.LineOdkrMaj]; tax != 0 {
		out.ReturnRows = append(out.ReturnRows, country.VATOverviewRow{Number: "47", Label: "Krácený odpočet", Tax: &tax})
	}
	if coefficient, ok := r.Lines[vat.LineSettlementCoefficient]; ok {
		out.ReturnRows = append(out.ReturnRows, country.VATOverviewRow{Number: "53", Label: "Vypořádání odpočtu", Base: &coefficient, Tax: new(r.Lines[vat.LineSettlementChange])})
	}
	out.ReturnRows = append(out.ReturnRows,
		country.VATOverviewRow{Number: "45", Label: "Korekce odpočtu", Tax: new(r.Lines[vat.LineCorrection])},
		country.VATOverviewRow{Number: "46", Label: "Odpočet daně celkem", Tax: &r.OdpSumNar},
		country.VATOverviewRow{Number: "47", Label: "Pořízený dlouhodobý majetek", Base: new(r.Lines[vat.LineNarMaj]), Tax: new(r.Lines[vat.LineOdMaj])},
		country.VATOverviewRow{Number: "60", Label: "Úprava odpočtu podle § 78", Tax: new(r.Lines[vat.LineAssetChange])},
		country.VATOverviewRow{Number: "§ 108", Label: "Další daň na výstupu", Tax: new(r.Lines[vat.LineAdditionalTax])},
		country.VATOverviewRow{Number: "61", Label: "Vrácení daně cestujícím podle § 84", Tax: new(r.Lines[vat.LineDanVrac])},
		country.VATOverviewRow{Number: "62", Label: "Daň na výstupu", Tax: &r.DanZocelk},
		country.VATOverviewRow{Number: "63", Label: "Odpočet daně", Tax: &r.OdpZocelk},
		country.VATOverviewRow{Number: "64", Label: "Vlastní daňová povinnost", Tax: &r.DanoDa},
		country.VATOverviewRow{Number: "65", Label: "Nadměrný odpočet", Tax: &r.DanoNo},
	)
	return out
}
