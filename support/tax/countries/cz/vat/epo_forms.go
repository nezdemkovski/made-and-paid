package vat

import (
	"cmp"
	"slices"
	"strconv"

	"app/support/tax/decimal"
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

func returnXML(rr RoundedReturn, opts EPOOptions) string {
	l := rr.Lines
	typ, trans := payerVAT, withoutSupplies
	if opts.Taxpayer.IdentifiedPerson {
		typ = payerIdentified
	}
	if rr.HasSectionCData {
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
	body = append(body, el("Veta4", append(line(veta4Keys...), attr{"odp_sum_nar", rr.OdpSumNar}, attr{"odp_sum_kr", rr.OdpSumKr})...))
	coefficient, mixed := l[LineCoefficient]
	annual, settling := l[LineSettlementCoefficient]
	if l[LinePlnosvKf] != 0 || mixed || settling {
		fields := line(LinePlnosvKf)
		if mixed {
			fields = append(fields, attr{string(LineCoefficient), strconv.FormatInt(coefficient, 10)}, attr{"odp_uprav_kf", rr.OdpUpravKf})
		}
		if settling {
			fields = append(fields, attr{string(LineSettlementCoefficient), strconv.FormatInt(annual, 10)}, attr{string(LineSettlementChange), l[LineSettlementChange]})
		}
		body = append(body, el("Veta5", fields...))
	}
	return envelope(FormReturn, append(body,
		el("Veta6", attr{string(LineAssetChange), l[LineAssetChange]}, attr{string(LineDanVrac), l[LineDanVrac]}, attr{"dan_zocelk", rr.DanZocelk}, attr{"odp_zocelk", rr.OdpZocelk}, attr{"dano_da", rr.DanoDa}, attr{"dano_no", rr.DanoNo}),
	))
}

func controlStatementXML(ks ControlStatement, opts EPOOptions) string {
	vetaD := append([]attr{{"dokument", documentControlStatement}, {"k_uladis", agendaVAT}, {"khdph_forma", regularFiling}}, periodAttrs(opts.Period)...)
	vetaD = append(vetaD, attr{"d_poddp", epoDate(opts.FiledOn)})
	body := []string{el("VetaD", vetaD...), vetaP(opts.Taxpayer)}
	for i, a := range ks.A1 {
		body = append(body, el("VetaA1", attr{"c_radku", epoRowNumber(i, sixDigitLastRow)}, attr{"dic_odb", a.Dic}, attr{"c_evid_dd", a.Number},
			attr{"duzp", epoDate(a.Date)}, attr{"zakl_dane1", a.Base.Rescale(decimal.MoneyScale).String()}, attr{"kod_pred_pl", cmp.Or(a.ReverseChargeCode, opts.RcCode)}))
	}
	for i, a := range ks.A2 {
		attrs := []attr{{"c_radku", epoRowNumber(i, sixDigitLastRow)}, {"k_stat", a.Country}, {"vatid_dod", a.VatID}, {"c_evid_dd", a.Number}, {"dppd", epoDate(a.Date)}}
		body = append(body, el("VetaA2", append(attrs, bandAttrs(a.Bands)...)...))
	}
	for i, a := range ks.A4 {
		attrs := []attr{{"c_radku", epoRowNumber(i, nineDigitLastRow)}, {"dic_odb", a.Dic}, {"c_evid_dd", a.Number}, {"dppd", epoDate(a.Date)}}
		attrs = append(attrs, bandAttrs(a.Bands)...)
		body = append(body, el("VetaA4", append(attrs, attr{"kod_rezim_pl", ordinarySupply}, attr{"zdph_44", no})...))
	}
	if ks.A5.Any() {
		body = append(body, el("VetaA5", bandAttrs(ks.A5)...))
	}
	for i, b := range ks.B1 {
		attrs := []attr{{"c_radku", epoRowNumber(i, sixDigitLastRow)}, {"dic_dod", b.Dic}, {"c_evid_dd", b.Number}, {"duzp", epoDate(b.Date)}}
		body = append(body, el("VetaB1", append(append(attrs, bandAttrs(b.Bands)...), attr{"kod_pred_pl", cmp.Or(b.ReverseChargeCode, opts.RcCode)})...))
	}
	for i, b := range ks.B2 {
		attrs := []attr{{"c_radku", epoRowNumber(i, nineDigitLastRow)}, {"dic_dod", b.Dic}, {"c_evid_dd", b.Number}, {"dppd", epoDate(b.Date)}}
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
		number := epoRowNumber(i, recapLastRow)
		body = append(body, el("VetaR", attr{"c_rad", number}, attr{"k_stat", r.Country}, attr{"c_vat", r.VatID},
			attr{"k_pln_eu", r.Code}, attr{"pln_pocet", r.Count}, attr{"pln_hodnota", strconv.FormatInt(r.Value, 10)}))
	}
	return envelope(FormRecapitulative, body)
}
