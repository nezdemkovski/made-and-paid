package vat

import (
	"regexp"
	"strings"
	"time"

	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/l10n"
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

type SupplyCode string

const (
	SupplyUnspecified   SupplyCode = ""
	SupplyGoods         SupplyCode = "0"
	SupplyTransfer      SupplyCode = "1"
	SupplyTriangulation SupplyCode = "2"
	SupplyServices      SupplyCode = "3"
)

type ZeroLine struct {
	Treatment country.VATTreatment `json:"treatment"`
	Base      *decimal.Money       `json:"base"`
}

func AllocateZeroLines(d Document, lines []ZeroLine) Document {
	exempt, other := decimal.ZeroMoney(), decimal.ZeroMoney()
	var treatment country.VATTreatment
	for _, l := range lines {
		if l.Base == nil {
			return d
		}
		switch l.Treatment {
		case country.VATExemptWithoutDeduction:
			exempt = exempt.Plus(*l.Base)
		case country.VATExport, country.VATIntraCommunity:
			if treatment != "" && treatment != l.Treatment {
				return d
			}
			treatment = l.Treatment
			other = other.Plus(*l.Base)
		default:
			return d
		}
	}
	if treatment == "" || exempt.Plus(other).Compare(zeroBase(d).Amount) != 0 {
		return d
	}
	resolved := d
	resolved.ExemptPart, resolved.ZeroTreatment, resolved.MixedZeroTreatment = exempt, treatment, false
	if !other.IsZero() && classifiedZeroLine(resolved) == "" {
		return d
	}
	return resolved
}

func classifiedBase(d Document) decimal.Money {
	return zeroBase(d).Minus(d.ExemptPart.OrZero())
}

func classifiedZeroLine(d Document) Line {
	if d.Kind != Issued || d.ReverseCharge || classifiedBase(d).IsZero() {
		return ""
	}
	switch d.ZeroTreatment {
	case country.VATExemptWithoutDeduction:
		return LinePlnosvKf
	case country.VATExport:
		if placeOf(d) == Foreign {
			return LinePlnVyvoz
		}
	case country.VATIntraCommunity:
		if placeOf(d) == EU && strings.TrimSpace(d.PartyVatNo) != "" {
			return LineDodZb
		}
	}
	return ""
}

func euSupplyCode(d Document) SupplyCode {
	if !d.ReverseCharge && classifiedZeroLine(d) == LineDodZb {
		return SupplyGoods
	}
	switch code := SupplyCode(d.ReverseChargeCode); code {
	case SupplyGoods, SupplyTransfer, SupplyTriangulation, SupplyServices:
		return code
	default:
		return SupplyUnspecified
	}
}

const (
	homeCountry                  = l10n.CZ
	ukCountry          l10n.Code = "GB"
	northernIrelandVAT           = "XI"
	dateLayout                   = "2006-01-02"
)

var (
	vatNoPrefix = regexp.MustCompile(`^([A-Z]{2})(.+)$`)
	nonDigits   = regexp.MustCompile(`\D`)
)

type Row = country.VATRow

type Document = country.VATDocument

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

func SpecialServiceAllowed(partner, code, date string) bool {
	return placeOf(Document{PartyCountry: partner, Date: date}) != Domestic && (code == "" || SupplyCode(code) == SupplyServices)
}

func placeOf(d Document) Place {
	if d.Kind == Issued && d.ReverseCharge && d.DomesticRC {
		return Domestic
	}
	c := l10n.Code(strings.ToUpper(d.PartyCountry))
	if c == "" || c == homeCountry {
		return Domestic
	}
	if c == ukCountry {
		if d.Date >= "2021-01-01" {
			registration, number := splitVatNo(d)
			if registration == northernIrelandVAT && number != "" && northernIrishGoods(d) {
				return EU
			}
		} else if d.Date >= "2020-02-01" {
			return EU
		}
	}
	if l10n.Union(l10n.EU).HasMemberOn(dateOf(d), c) {
		return EU
	}
	return Foreign
}

func northernIrishGoods(d Document) bool {
	if !d.ReverseCharge {
		return d.ZeroTreatment == country.VATIntraCommunity
	}
	switch SupplyCode(d.ReverseChargeCode) {
	case SupplyGoods, SupplyTransfer, SupplyTriangulation:
		return true
	}
	return false
}

var vatSeparators = strings.NewReplacer(".", "", ",", "")

func splitVatNo(d Document) (string, string) {
	v := vatSeparators.Replace(strings.ToUpper(strings.Join(strings.Fields(d.PartyVatNo), "")))
	code, number := l10n.Code(strings.ToUpper(d.PartyCountry)), v
	if code == "" {
		code = homeCountry
	}
	if m := vatNoPrefix.FindStringSubmatch(v); m != nil {
		code, number = l10n.Code(m[1]), m[2]
	}
	if code == northernIrelandVAT {
		return northernIrelandVAT, number
	}
	if r := tax.RegimeDefFor(code); r != nil {
		code = l10n.Code(r.Country)
	}
	return code.String(), number
}

func czDic(vatNo string) string { return nonDigits.ReplaceAllString(vatNo, "") }

func CarAcquisitionAllowed(partyCountry, vatNo, code string, reverse bool) bool {
	d := Document{PartyCountry: partyCountry, PartyVatNo: vatNo, ReverseChargeCode: code}
	registration, number := splitVatNo(d)
	if number == "" || strings.TrimSpace(partyCountry) == "" {
		return false
	}
	if strings.EqualFold(partyCountry, homeCountry.String()) {
		return !reverse && registration == homeCountry.String() && ValidFilingID(number)
	}
	eu := l10n.Union(l10n.EU)
	if !reverse || !eu.HasMember(l10n.Code(strings.ToUpper(partyCountry))) || registration == homeCountry.String() || !eu.HasMember(l10n.Code(registration)) {
		return false
	}
	supply := euSupplyCode(d)
	return supply == SupplyGoods || supply == SupplyTransfer
}

func IntraCommunityGoodsBuyer(partner, vatNo, date string) bool {
	return placeOf(Document{Kind: Issued, Date: date, PartyCountry: partner, PartyVatNo: vatNo, ZeroTreatment: country.VATIntraCommunity}) == EU
}

func IssuedEUSupply(d Document) SupplyCode {
	if d.Kind != Issued || placeOf(d) != EU {
		return SupplyUnspecified
	}
	if !d.ReverseCharge {
		if d.ZeroTreatment == country.VATIntraCommunity && strings.TrimSpace(d.PartyVatNo) != "" {
			return SupplyGoods
		}
		return SupplyUnspecified
	}
	return euSupplyCode(d)
}
