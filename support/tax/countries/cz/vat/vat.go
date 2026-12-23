package vat

import (
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/num"
	_ "github.com/invopop/gobl/regimes"
	"github.com/invopop/gobl/tax"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

type Kind = country.Kind

const (
	Issued   = country.Issued
	Received = country.Received
)

type Place string

const (
	Domestic Place = "domestic"
	EU       Place = "eu"
	Foreign  Place = "foreign"
)

type RateBand int

const (
	BandNone          RateBand = 0
	BandStandard      RateBand = 1
	BandFirstReduced  RateBand = 2
	BandSecondReduced RateBand = 3
)

type SupplyCode string

const (
	SupplyUnspecified   SupplyCode = ""
	SupplyGoods         SupplyCode = "0"
	SupplyTransfer      SupplyCode = "1"
	SupplyTriangulation SupplyCode = "2"
	SupplyServices      SupplyCode = "3"
)

func euSupplyCode(d Document) SupplyCode {
	switch code := SupplyCode(d.ReverseChargeCode); code {
	case SupplyGoods, SupplyTransfer, SupplyTriangulation, SupplyServices:
		return code
	default:
		return SupplyUnspecified
	}
}

func IssuedEUSupply(d Document) SupplyCode {
	if d.Kind != Issued || !d.ReverseCharge || placeOf(d) != EU {
		return SupplyUnspecified
	}
	return euSupplyCode(d)
}

const (
	homeCountry = l10n.CZ
	dateLayout  = "2006-01-02"
)

var khLimit = num.MakeAmount(10000, 0)
var lastDualReducedRateDay = cal.MakeDate(2023, time.December, 31)
var secondReducedRate = num.MakePercentage(10, 2)

const firstSecondReducedRateYear = 2015

var (
	vatNoPrefix = regexp.MustCompile(`^([A-Z]{2})(.+)$`)
	nonDigits   = regexp.MustCompile(`\D`)
)

type Row = country.VATRow

type Document = country.VATDocument

type BandAmount struct {
	Base decimal.Money
	VAT  decimal.Money
}

type Bands struct {
	B1 BandAmount
	B2 BandAmount
	B3 BandAmount
}

func (b Bands) Any() bool {
	for _, x := range []BandAmount{b.B1, b.B2, b.B3} {
		if !x.Base.IsZero() || !x.VAT.IsZero() {
			return true
		}
	}
	return false
}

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

type RateStatus int

const (
	RateValid RateStatus = iota
	RateBeforeChange
	RateUnknown
)

func classifyRate(rate num.Percentage, on cal.Date) (RateBand, RateStatus) {
	if !rate.IsPositive() {
		return BandNone, RateValid
	}
	vat := tax.RegimeDefFor(homeCountry).CategoryDef(tax.CategoryVAT)
	if general := rateOn(vat, tax.RateGeneral, on); general != nil && rate.Compare(*general) == 0 {
		return BandStandard, RateValid
	}
	if reduced := rateOn(vat, tax.RateReduced, on); reduced != nil && rate.Compare(*reduced) == 0 {
		return BandFirstReduced, RateValid
	}
	if on.Year < firstSecondReducedRateYear {
		return BandNone, RateUnknown
	}
	if on.Year <= lastDualReducedRateDay.Year {
		if rate.Compare(secondReducedRate) == 0 {
			return BandSecondReduced, RateValid
		}
		return BandNone, RateUnknown
	}
	if previous := rateOn(vat, tax.RateReduced, lastDualReducedRateDay); previous != nil && rate.Compare(*previous) == 0 {
		return BandFirstReduced, RateBeforeChange
	}
	if rate.Compare(secondReducedRate) == 0 {
		return BandSecondReduced, RateBeforeChange
	}
	return BandNone, RateUnknown
}

func rateBand(rate num.Percentage, on cal.Date) RateBand {
	band, _ := classifyRate(rate, on)
	return band
}

func rateOn(vat *tax.CategoryDef, rate cbc.Key, on cal.Date) *num.Percentage {
	value := vat.RateDef(tax.KeyStandard, rate).Value(on, tax.Extensions{})
	if value == nil {
		return nil
	}
	return &value.Percent
}

func dateOf(d Document) cal.Date {
	t, err := time.Parse(dateLayout, d.Date)
	if err != nil {
		return cal.Date{}
	}
	return cal.DateOf(t)
}

func MissingSupplierVATID(d Document) bool {
	return d.Kind == Received && strings.TrimSpace(d.PartyVatNo) == "" && placeOf(d) == Domestic
}

func placeOf(d Document) Place {
	c := l10n.Code(strings.ToUpper(d.PartyCountry))
	if c == "" || c == homeCountry {
		return Domestic
	}
	if l10n.Union(l10n.EU).HasMemberOn(dateOf(d), c) {
		return EU
	}
	return Foreign
}

func splitVatNo(d Document) (string, string) {
	v := strings.ToUpper(strings.Join(strings.Fields(d.PartyVatNo), ""))
	code, number := l10n.Code(strings.ToUpper(d.PartyCountry)), v
	if code == "" {
		code = homeCountry
	}
	if m := vatNoPrefix.FindStringSubmatch(v); m != nil {
		code, number = l10n.Code(m[1]), m[2]
	}
	if r := tax.RegimeDefFor(code); r != nil {
		code = l10n.Code(r.Country)
	}
	return code.String(), number
}

func czDic(vatNo string) string { return nonDigits.ReplaceAllString(vatNo, "") }

func sumRows(rows []Row, pick func(Row) decimal.Money) decimal.Money {
	s := decimal.ZeroMoney()
	for _, r := range rows {
		s = s.Plus(pick(r))
	}
	return s
}

func grossOf(d Document) decimal.Money {
	return sumRows(d.Rows, func(r Row) decimal.Money { return r.Base.Plus(r.VAT) })
}

func totalBase(d Document) decimal.Money {
	return sumRows(d.Rows, func(r Row) decimal.Money { return r.Base })
}

func zeroBase(d Document) decimal.Money {
	return sumRows(d.Rows, func(r Row) decimal.Money {
		if !r.Rate.IsPositive() {
			return r.Base
		}
		return decimal.ZeroMoney()
	})
}

func emptyBands() Bands {
	z := BandAmount{decimal.ZeroMoney(), decimal.ZeroMoney()}
	return Bands{z, z, z}
}

func (b *Bands) band(n RateBand) *BandAmount {
	switch n {
	case BandStandard:
		return &b.B1
	case BandFirstReduced:
		return &b.B2
	case BandSecondReduced:
		return &b.B3
	}
	return nil
}

type datedRate struct {
	date cal.Date
	rate num.Percentage
}

type rateBands map[datedRate]RateBand

func (bands rateBands) lookup(rate num.Percentage, date cal.Date) RateBand {
	key := datedRate{date, rate}
	if band, ok := bands[key]; ok {
		return band
	}
	band := rateBand(rate, date)
	bands[key] = band
	return band
}

func (b Bands) plus(d Document, lookup func(num.Percentage, cal.Date) RateBand) Bands {
	on := dateOf(d)
	for _, r := range d.Rows {
		if t := b.band(lookup(r.Rate, on)); t != nil {
			t.Base = t.Base.Plus(r.Base)
			t.VAT = t.VAT.Plus(r.VAT)
		}
	}
	return b
}

func bandsOf(d Document) Bands { return emptyBands().plus(d, rateBand) }

func deductibleBands(b Bands, d Document) Bands {
	if d.DeductionPercent == nil || *d.DeductionPercent == 100 {
		return b
	}
	share := num.MakePercentage(int64(*d.DeductionPercent), 2)
	for _, band := range []*BandAmount{&b.B1, &b.B2, &b.B3} {
		band.Base = decimal.NewMoney(share.Of(band.Base.Amount).Rescale(decimal.MoneyScale))
		band.VAT = decimal.NewMoney(share.Of(band.VAT.Amount).Rescale(decimal.MoneyScale))
	}
	return b
}

type Line string

const (
	LineObrat23     Line = "obrat23"
	LineDan23       Line = "dan23"
	LineObrat5      Line = "obrat5"
	LineDan5        Line = "dan5"
	LinePZb23       Line = "p_zb23"
	LineDanPzb23    Line = "dan_pzb23"
	LinePZb5        Line = "p_zb5"
	LineDanPzb5     Line = "dan_pzb5"
	LinePSl23E      Line = "p_sl23_e"
	LineDanPsl23E   Line = "dan_psl23_e"
	LinePSl5E       Line = "p_sl5_e"
	LineDanPsl5E    Line = "dan_psl5_e"
	LineRezPren23   Line = "rez_pren23"
	LineDanRpren23  Line = "dan_rpren23"
	LineRezPren5    Line = "rez_pren5"
	LineDanRpren5   Line = "dan_rpren5"
	LinePSl23Z      Line = "p_sl23_z"
	LineDanPsl23Z   Line = "dan_psl23_z"
	LinePSl5Z       Line = "p_sl5_z"
	LineDanPsl5Z    Line = "dan_psl5_z"
	LineDodZb       Line = "dod_zb"
	LinePlnSluzby   Line = "pln_sluzby"
	LinePlnRezPren  Line = "pln_rez_pren"
	LinePlnOst      Line = "pln_ost"
	LineTriPozb     Line = "tri_pozb"
	LineTriDozb     Line = "tri_dozb"
	LinePln23       Line = "pln23"
	LineOdpTuz23Nar Line = "odp_tuz23_nar"
	LinePln5        Line = "pln5"
	LineOdpTuz5Nar  Line = "odp_tuz5_nar"
	LineNarZdp23    Line = "nar_zdp23"
	LineOdZdp23     Line = "od_zdp23"
	LineNarZdp5     Line = "nar_zdp5"
	LineOdZdp5      Line = "od_zdp5"
	LineCelkZdA2    Line = "celk_zd_a2"
)

var veta1Keys = []Line{
	LineObrat23, LineDan23, LineObrat5, LineDan5,
	LinePZb23, LineDanPzb23, LinePZb5, LineDanPzb5,
	LinePSl23E, LineDanPsl23E, LinePSl5E, LineDanPsl5E,
	LineRezPren23, LineDanRpren23, LineRezPren5, LineDanRpren5,
	LinePSl23Z, LineDanPsl23Z, LinePSl5Z, LineDanPsl5Z,
}

var veta2Keys = []Line{LineDodZb, LinePlnSluzby, LinePlnRezPren, LinePlnOst}

var veta3Keys = []Line{LineTriPozb, LineTriDozb}

var veta4Keys = []Line{
	LinePln23, LineOdpTuz23Nar, LinePln5, LineOdpTuz5Nar,
	LineNarZdp23, LineOdZdp23, LineNarZdp5, LineOdZdp5,
}

var returnKeys = slices.Concat(veta1Keys, veta2Keys, veta3Keys, veta4Keys)

var issuedReverseCharge = map[Place]Line{Domestic: LinePlnRezPren, EU: LinePlnSluzby, Foreign: LinePlnOst}

var issuedEUSupply = map[SupplyCode]Line{SupplyGoods: LineDodZb, SupplyTransfer: LineDodZb, SupplyTriangulation: LineTriDozb}

var receivedReverseCharge = map[Place][4]Line{
	Domestic: {LineRezPren23, LineDanRpren23, LineRezPren5, LineDanRpren5},
	EU:       {LinePSl23E, LineDanPsl23E, LinePSl5E, LineDanPsl5E},
	Foreign:  {LinePSl23Z, LineDanPsl23Z, LinePSl5Z, LineDanPsl5Z},
}

var euAcquisitionOfGoods = [4]Line{LinePZb23, LineDanPzb23, LinePZb5, LineDanPzb5}

func receivedReverseChargeLines(d Document, place Place) [4]Line {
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
	add := func(k Line, v decimal.Money) {
		if !v.IsZero() || v.Exp() > r[k].Exp() {
			r[k] = r[k].Plus(v)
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
				if eu, ok := issuedEUSupply[euSupplyCode(d)]; ok && place == EU {
					line = eu
				}
				add(line, totalBase(d))
				continue
			}
			add(LineObrat23, high.Base)
			add(LineDan23, high.VAT)
			add(LineObrat5, low.Base)
			add(LineDan5, low.VAT)
			if place != Domestic {
				add(LinePlnOst, zeroBase(d))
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

			if o.IdentifiedPerson {
				continue
			}
			deductible := deductibleBands(bands, d)
			add(LineNarZdp23, deductible.B1.Base)
			add(LineOdZdp23, deductible.B1.VAT)
			add(LineNarZdp5, deductible.B2.Base.Plus(deductible.B3.Base))
			add(LineOdZdp5, deductible.B2.VAT.Plus(deductible.B3.VAT))
			continue
		}

		if o.IdentifiedPerson || place != Domestic {
			continue
		}
		deductible := deductibleBands(bands, d)
		add(LinePln23, deductible.B1.Base)
		add(LineOdpTuz23Nar, deductible.B1.VAT)
		add(LinePln5, deductible.B2.Base.Plus(deductible.B3.Base))
		add(LineOdpTuz5Nar, deductible.B2.VAT.Plus(deductible.B3.VAT))
	}
	return r
}

type roundedLines map[Line]num.Amount

func (r Return) rounded() roundedLines {
	lines := make(roundedLines, len(returnKeys))
	for _, k := range returnKeys {
		lines[k] = r[k].Amount.Rescale(0)
	}
	return lines
}

func (l roundedLines) sum(keys ...Line) decimal.Money {
	total := decimal.Int(0)
	for _, k := range keys {
		total = decimal.Add(total, l[k])
	}
	return decimal.NewMoney(total)
}

func (l roundedLines) summary() country.VATSummary {
	output := l.sum(LineDan23, LineDan5, LineDanPzb23, LineDanPzb5, LineDanPsl23E, LineDanPsl5E, LineDanRpren23, LineDanRpren5, LineDanPsl23Z, LineDanPsl5Z)
	deduction := l.sum(LineOdpTuz23Nar, LineOdpTuz5Nar, LineOdZdp23, LineOdZdp5)
	result := output.Minus(deduction)
	return country.VATSummary{
		OutputVAT: output, Deduction: deduction, Result: result,
		OwnTax:          decimal.NewMoney(decimal.Max(result.Amount, decimal.Int(0))),
		ExcessDeduction: decimal.NewMoney(decimal.Max(result.Negate(), decimal.Int(0))),
		EUServices:      l.sum(LineDodZb, LinePlnSluzby, LineTriDozb),
	}
}

func (r Return) Summary() country.VATSummary { return r.rounded().summary() }

type RoundedReturn struct {
	Lines     map[Line]int64
	OdpSumNar int64
	DanZocelk int64
	OdpZocelk int64
	DanoDa    int64
	DanoNo    int64
}

func RoundReturn(r Return) RoundedReturn {
	rounded := r.rounded()
	s := rounded.summary()
	lines := make(map[Line]int64, len(rounded))
	for k, amount := range rounded {
		lines[k] = amount.Value()
	}
	return RoundedReturn{
		Lines: lines, OdpSumNar: s.Deduction.Value(), DanZocelk: s.OutputVAT.Value(), OdpZocelk: s.Deduction.Value(),
		DanoDa: s.OwnTax.Value(), DanoNo: s.ExcessDeduction.Value(),
	}
}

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
					ks.A1 = append(ks.A1, KhA1{listed, totalBase(d)})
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
				ks.B1 = append(ks.B1, listed)
			} else {
				country, number := splitVatNo(d)
				ks.A2 = append(ks.A2, KhA2{Number: d.Number, Date: d.Date, Bands: bands, Country: country, VatID: number})
				celkA2 = celkA2.Plus(totalBase(d))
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

type RecapRow struct {
	Country string
	VatID   string
	Code    SupplyCode
	Value   int64
	Count   int
}

func ComputeRecapitulative(docs []Document) []RecapRow {
	type acc struct {
		row   RecapRow
		value decimal.Money
	}
	type group struct {
		country, number string
		code            SupplyCode
	}
	rows := map[group]*acc{}
	for _, d := range docs {
		if d.Kind != Issued || !d.ReverseCharge || placeOf(d) != EU {
			continue
		}
		country, number := splitVatNo(d)
		key := group{country, number, euSupplyCode(d)}
		a, ok := rows[key]
		if !ok {
			a = &acc{row: RecapRow{Country: country, VatID: number, Code: key.code}, value: decimal.ZeroMoney()}
			rows[key] = a
		}
		a.value = a.value.Plus(totalBase(d))
		a.row.Count++
	}
	out := make([]RecapRow, 0, len(rows))
	for _, a := range rows {
		a.row.Value = decimal.Ceil(a.value.Amount).Value()
		out = append(out, a.row)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Country != b.Country {
			return a.Country < b.Country
		}
		if a.VatID != b.VatID {
			return a.VatID < b.VatID
		}
		return a.Code < b.Code
	})
	return out
}
