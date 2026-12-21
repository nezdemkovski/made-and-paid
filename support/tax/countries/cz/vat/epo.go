package vat

import (
	"cmp"
	"encoding/xml"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

type Form string

const (
	FormReturn           Form = "DPHDP3"
	FormControlStatement Form = "DPHKH1"
	FormRecapitulative   Form = "DPHSHV"
)

type TaxpayerType string

const (
	NaturalPerson TaxpayerType = "F"
	LegalPerson   TaxpayerType = "P"
)

const (
	softwareName    = "Fakturace"
	softwareVersion = "1.0"
	homeState       = "ČESKÁ REPUBLIKA"
	filingPhoneMax  = 14
)

type epoDocument string

const (
	documentReturn           epoDocument = "DP3"
	documentControlStatement epoDocument = "KH1"
	documentRecapitulative   epoDocument = "SHV"
)

type taxAgenda string

const agendaVAT taxAgenda = "DPH"

type filingKind string

const (
	regularFiling         filingKind = "B"
	regularRecapitulative filingKind = "R"
)

type payerType string

const (
	payerVAT        payerType = "P"
	payerIdentified payerType = "I"
)

type suppliesCode string

const (
	withSupplies    suppliesCode = "A"
	withoutSupplies suppliesCode = "N"
)

type supplyRegime string

const ordinarySupply supplyRegime = "0"

type yesNo string

const (
	no  yesNo = "N"
	yes yesNo = "A"
)

var ErrUnknownForm = errors.New("vat: unknown form")

var filingTaxOffice = regexp.MustCompile(`^[0-9]{1,3}$`)
var filingTaxID = regexp.MustCompile(`^(?i:CZ)?[0-9]{1,10}$`)
var phoneSeparators = strings.NewReplacer("-", "", "(", "", ")", "")
var streetNumbers = regexp.MustCompile(`^(.*?)\s+(\d+)(?:\s*/\s*(\w+))?$`)

type Period = country.Period

type Taxpayer struct {
	VatNo            string
	Type             TaxpayerType
	Name             string
	FirstName        string
	LastName         string
	Street           string
	City             string
	Zip              string
	Email            string
	Phone            string
	TaxOffice        string
	TaxOfficeBranch  string
	ActivityCode     string
	IdentifiedPerson bool
}

type EPOOptions struct {
	Form      Form
	Documents []Document
	Period    Period
	Taxpayer  Taxpayer
	FiledOn   string
	RcCode    string
}

func EPO(opts EPOOptions) ([]byte, error) {
	if opts.Form != FormReturn && opts.Form != FormControlStatement && opts.Form != FormRecapitulative {
		return nil, fmt.Errorf("%w %s", ErrUnknownForm, opts.Form)
	}
	if err := prepareTaxpayer(&opts.Taxpayer, opts.Form); err != nil {
		return nil, err
	}
	switch opts.Form {
	case FormReturn:
		return []byte(returnXML(ComputeReturn(opts.Documents, Options{IdentifiedPerson: opts.Taxpayer.IdentifiedPerson}), opts)), nil
	case FormControlStatement:
		return []byte(controlStatementXML(ComputeControlStatement(opts.Documents), opts)), nil
	default:
		return []byte(recapitulativeXML(ComputeRecapitulative(opts.Documents), opts)), nil
	}
}

func ValidFilingID(vatNo string) bool {
	return filingTaxID.MatchString(strings.TrimSpace(vatNo))
}

func prepareTaxpayer(t *Taxpayer, form Form) error {
	t.TaxOffice = strings.TrimSpace(t.TaxOffice)
	if !filingTaxOffice.MatchString(t.TaxOffice) {
		return &country.InputError{Location: "filer.taxOffice", Message: "Enter the tax office code in the VAT filing profile."}
	}
	if !ValidFilingID(t.VatNo) {
		return &country.InputError{Location: "filer.vatNo", Message: "Enter the Czech VAT ID in the company details."}
	}
	if form == FormRecapitulative {
		t.Phone, t.Email = "", ""
	} else if utf8.RuneCountInString(t.Phone) > filingPhoneMax {
		t.Phone = phoneSeparators.Replace(strings.Join(strings.Fields(t.Phone), ""))
		if utf8.RuneCountInString(t.Phone) > filingPhoneMax {
			t.Phone = ""
		}
	}
	return nil
}

type attr struct {
	name  string
	value any
}

func el(name string, attrs ...attr) string {
	var b strings.Builder
	b.WriteString("<" + name)
	for _, a := range attrs {
		v := attrValue(a.value)
		if v == "" && a.name != "k_pln_eu" {
			continue
		}
		b.WriteString(" " + a.name + `="`)
		_ = xml.EscapeText(&b, []byte(v))
		b.WriteString(`"`)
	}
	b.WriteString("/>")
	return b.String()
}

func attrValue(value any) string {
	switch x := value.(type) {
	case string:
		return x
	case int:
		if x != 0 {
			return fmt.Sprint(x)
		}
	case int64:
		if x != 0 {
			return fmt.Sprint(x)
		}
	case *string:
		if x != nil {
			return *x
		}
	case nil:
	default:

		switch v := reflect.ValueOf(value); v.Kind() {
		case reflect.String:
			return v.String()
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			if v.Int() != 0 {
				return fmt.Sprint(v.Int())
			}
		default:
			panic(fmt.Sprintf("epo: attribute of unsupported type %T", value))
		}
	}
	return ""
}

func envelope(form Form, body []string) string {
	lines := append([]string{
		`<?xml version="1.0" encoding="UTF-8"?>`,
		`<Pisemnost nazevSW="` + softwareName + `" verzeSW="` + softwareVersion + `">`,
		"<" + string(form) + ">",
	}, body...)
	lines = append(lines, "</"+string(form)+">", "</Pisemnost>", "")
	return strings.Join(lines, "\n")
}

func epoDate(d string) string {
	if len(d) < len("YYYY-MM-DD") {
		return d
	}
	return d[8:10] + "." + d[5:7] + "." + d[0:4]
}

func periodAttrs(p Period) []attr {
	return []attr{{"rok", p.Year}, {"mesic", p.Month}, {"ctvrt", p.Quarter}}
}

func splitStreet(street string) (name, number, orientation string) {
	s := strings.TrimSpace(street)
	if m := streetNumbers.FindStringSubmatch(s); m != nil {
		return m[1], m[2], m[3]
	}
	return s, "", ""
}

func vetaP(t Taxpayer) string {
	ulice, pop, orient := splitStreet(t.Street)
	attrs := []attr{{"c_ufo", t.TaxOffice}, {"c_pracufo", t.TaxOfficeBranch}, {"dic", czDic(t.VatNo)}, {"typ_ds", t.Type}}
	if t.Type == LegalPerson {
		attrs = append(attrs, attr{"zkrobchjm", t.Name})
	} else {
		attrs = append(attrs, attr{"jmeno", t.FirstName}, attr{"prijmeni", t.LastName})
	}
	attrs = append(attrs,
		attr{"ulice", ulice}, attr{"c_pop", pop}, attr{"c_orient", orient},
		attr{"naz_obce", t.City}, attr{"psc", strings.Join(strings.Fields(t.Zip), "")},
		attr{"stat", homeState}, attr{"email", t.Email}, attr{"c_telef", t.Phone},
	)
	return el("VetaP", attrs...)
}

func kc(m decimal.Money) any {
	if m.IsZero() {
		return nil
	}
	return m.Rescale(decimal.MoneyScale).String()
}

func bandAttrs(b Bands) []attr {
	var out []attr
	for i, x := range []BandAmount{b.B1, b.B2, b.B3} {
		out = append(out, attr{fmt.Sprintf("zakl_dane%d", i+1), kc(x.Base)}, attr{fmt.Sprintf("dan%d", i+1), kc(x.VAT)})
	}
	return out
}

func returnXML(r Return, opts EPOOptions) string {
	rr := RoundReturn(r)
	l := rr.Lines
	anySupply := false
	for _, v := range l {
		if v != 0 {
			anySupply = true
		}
	}
	typ, trans := payerVAT, withoutSupplies
	if opts.Taxpayer.IdentifiedPerson {
		typ = payerIdentified
	}
	if anySupply {
		trans = withSupplies
	}
	line := func(keys ...Line) []attr {
		out := make([]attr, len(keys))
		for i, k := range keys {
			out[i] = attr{string(k), l[k]}
		}
		return out
	}
	vetaD := append([]attr{{"dokument", documentReturn}, {"k_uladis", agendaVAT}, {"dapdph_forma", regularFiling}, {"typ_platce", typ}, {"trans", trans}},
		periodAttrs(opts.Period)...)
	vetaD = append(vetaD, attr{"d_poddp", epoDate(opts.FiledOn)}, attr{"c_okec", opts.Taxpayer.ActivityCode})
	body := []string{el("VetaD", vetaD...), vetaP(opts.Taxpayer), el("Veta1", line(veta1Keys...)...), el("Veta2", line(veta2Keys...)...)}
	if slices.ContainsFunc(veta3Keys, func(k Line) bool { return l[k] != 0 }) {
		body = append(body, el("Veta3", line(veta3Keys...)...))
	}
	return envelope(FormReturn, append(body,
		el("Veta4", append(line(veta4Keys...), attr{"odp_sum_nar", rr.OdpSumNar})...),
		el("Veta6", attr{"dan_zocelk", rr.DanZocelk}, attr{"odp_zocelk", rr.OdpZocelk}, attr{"dano_da", rr.DanoDa}, attr{"dano_no", rr.DanoNo}),
	))
}

func controlStatementXML(ks ControlStatement, opts EPOOptions) string {
	vetaD := append([]attr{{"dokument", documentControlStatement}, {"k_uladis", agendaVAT}, {"khdph_forma", regularFiling}}, periodAttrs(opts.Period)...)
	vetaD = append(vetaD, attr{"d_poddp", epoDate(opts.FiledOn)})
	body := []string{el("VetaD", vetaD...), vetaP(opts.Taxpayer)}
	for i, a := range ks.A1 {
		body = append(body, el("VetaA1", attr{"c_radku", i + 1}, attr{"dic_odb", a.Dic}, attr{"c_evid_dd", a.Number},
			attr{"duzp", epoDate(a.Date)}, attr{"zakl_dane1", kc(a.Base)}, attr{"kod_pred_pl", cmp.Or(a.ReverseChargeCode, opts.RcCode)}))
	}
	for i, a := range ks.A2 {
		attrs := []attr{{"c_radku", i + 1}, {"k_stat", a.Country}, {"vatid_dod", a.VatID}, {"c_evid_dd", a.Number}, {"dppd", epoDate(a.Date)}}
		body = append(body, el("VetaA2", append(attrs, bandAttrs(a.Bands)...)...))
	}
	for i, a := range ks.A4 {
		attrs := []attr{{"c_radku", i + 1}, {"dic_odb", a.Dic}, {"c_evid_dd", a.Number}, {"dppd", epoDate(a.Date)}}
		attrs = append(attrs, bandAttrs(a.Bands)...)
		body = append(body, el("VetaA4", append(attrs, attr{"kod_rezim_pl", ordinarySupply}, attr{"zdph_44", no})...))
	}
	if ks.A5.Any() {
		body = append(body, el("VetaA5", bandAttrs(ks.A5)...))
	}
	for i, b := range ks.B1 {
		attrs := []attr{{"c_radku", i + 1}, {"dic_dod", b.Dic}, {"c_evid_dd", b.Number}, {"duzp", epoDate(b.Date)}}
		body = append(body, el("VetaB1", append(append(attrs, bandAttrs(b.Bands)...), attr{"kod_pred_pl", cmp.Or(b.ReverseChargeCode, opts.RcCode)})...))
	}
	for i, b := range ks.B2 {
		attrs := []attr{{"c_radku", i + 1}, {"dic_dod", b.Dic}, {"c_evid_dd", b.Number}, {"dppd", epoDate(b.Date)}}
		attrs = append(attrs, bandAttrs(b.Bands)...)
		pomer := no
		if b.Proportional {
			pomer = yes
		}
		body = append(body, el("VetaB2", append(attrs, attr{"pomer", pomer}, attr{"zdph_44", no})...))
	}
	if ks.B3.Any() {
		body = append(body, el("VetaB3", bandAttrs(ks.B3)...))
	}
	c := make([]attr, len(controlKeys))
	for i, k := range controlKeys {
		c[i] = attr{string(k), kc(ks.C[k])}
	}
	body = append(body, el("VetaC", c...))
	return envelope(FormControlStatement, body)
}

func recapitulativeXML(rows []RecapRow, opts EPOOptions) string {
	vetaD := append([]attr{{"dokument", documentRecapitulative}, {"k_uladis", agendaVAT}, {"shvies_forma", regularRecapitulative}}, periodAttrs(opts.Period)...)
	vetaD = append(vetaD, attr{"d_poddp", epoDate(opts.FiledOn)})
	body := []string{el("VetaD", vetaD...), vetaP(opts.Taxpayer)}
	for i, r := range rows {
		body = append(body, el("VetaR", attr{"c_rad", i + 1}, attr{"k_stat", r.Country}, attr{"c_vat", r.VatID},
			attr{"k_pln_eu", r.Code}, attr{"pln_pocet", r.Count}, attr{"pln_hodnota", r.Value}))
	}
	return envelope(FormRecapitulative, body)
}
