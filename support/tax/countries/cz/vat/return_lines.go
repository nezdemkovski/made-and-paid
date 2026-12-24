package vat

import "slices"

type Line string

const LineSettlementCoefficient Line = "koef_p20_vypor"
const LineSettlementChange Line = "vypor_odp"
const LineImportStandardBase Line = "dov_zb23"
const LineImportStandardTax Line = "dan_dzb23"
const LineImportReducedBase Line = "dov_zb5"
const LineImportReducedTax Line = "dan_dzb5"
const LineVehicleBase Line = "p_dop_nrg"
const LineVehicleTax Line = "dan_pdop_nrg"
const LineAdditionalTax Line = "additional_tax"
const LineCustomsBase Line = "dov_cu"
const LineCustomsClaim Line = "odp_cu_nar"
const LineCorrection Line = "odp_rez_nar"
const LineAssetChange Line = "uprav_odp"
const LineDanVrac Line = "dan_vrac"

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
	LinePlnVyvoz    Line = "pln_vyvoz"
	LinePlnosvKf    Line = "plnosv_kf"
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
	LineNarMaj      Line = "nar_maj"
	LineOdMaj       Line = "od_maj"
	LineOdpTuz23    Line = "odp_tuz23"
	LineOdpTuz5     Line = "odp_tuz5"
	LineOdkrZdp23   Line = "odkr_zdp23"
	LineOdkrZdp5    Line = "odkr_zdp5"
	LineOdkrMaj     Line = "odkr_maj"
	LineCoefficient Line = "koef_p20_nov"
	LineCelkZdA2    Line = "celk_zd_a2"
)

var veta1Keys = []Line{
	LineObrat23, LineDan23, LineObrat5, LineDan5,
	LinePZb23, LineDanPzb23, LinePZb5, LineDanPzb5,
	LinePSl23E, LineDanPsl23E, LinePSl5E, LineDanPsl5E,
	LineImportStandardBase, LineImportStandardTax, LineImportReducedBase, LineImportReducedTax, LineVehicleBase, LineVehicleTax,
	LineRezPren23, LineDanRpren23, LineRezPren5, LineDanRpren5,
	LinePSl23Z, LineDanPsl23Z, LinePSl5Z, LineDanPsl5Z,
}

var veta2Keys = []Line{LineDodZb, LinePlnSluzby, LinePlnVyvoz, LinePlnRezPren, LinePlnOst}

var veta3Keys = []Line{LineTriPozb, LineTriDozb}

var veta4Keys = []Line{
	LinePln23, LineOdpTuz23Nar, LinePln5, LineOdpTuz5Nar,
	LineCustomsBase, LineCustomsClaim, LineCorrection,
	LineNarZdp23, LineOdZdp23, LineNarZdp5, LineOdZdp5, LineNarMaj, LineOdMaj, LineOdpTuz23, LineOdpTuz5, LineOdkrZdp23, LineOdkrZdp5, LineOdkrMaj,
}

var returnKeys = slices.Concat(veta1Keys, veta2Keys, veta3Keys, veta4Keys, []Line{LinePlnosvKf, LineDanVrac, LineAssetChange, LineAdditionalTax})
