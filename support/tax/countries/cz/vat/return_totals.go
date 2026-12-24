package vat

import (
	"github.com/invopop/gobl/num"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

type roundedLines map[Line]num.Amount

func (r Return) rounded() roundedLines {
	lines := make(roundedLines, len(returnKeys))
	for _, k := range returnKeys {
		lines[k] = r[k].Amount.Rescale(0)
	}
	if c, ok := r[LineCoefficient]; ok {
		lines[LineCoefficient] = c.Amount
	}
	if c, ok := r[LineSettlementCoefficient]; ok {
		lines[LineSettlementCoefficient] = c.Amount
		lines[LineSettlementChange] = r[LineSettlementChange].Amount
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

func (l roundedLines) deductions() (decimal.Money, decimal.Money, decimal.Money) {
	full := l.sum(LineCustomsClaim, LineCorrection, LineOdpTuz23Nar, LineOdpTuz5Nar, LineOdZdp23, LineOdZdp5)
	mixed := l.sum(LineOdpTuz23, LineOdpTuz5, LineOdkrZdp23, LineOdkrZdp5)
	allowed := decimal.ProportionAt(decimal.Share{Amount: mixed.Amount, Part: l[LineCoefficient], Total: decimal.Int(100)}, 0)
	return full, mixed, decimal.NewMoney(allowed)
}

func (l roundedLines) summary() country.VATSummary {
	output := l.sum(LineImportStandardTax, LineImportReducedTax, LineVehicleTax, LineAdditionalTax, LineDan23, LineDan5, LineDanPzb23, LineDanPzb5, LineDanPsl23E, LineDanPsl5E, LineDanRpren23, LineDanRpren5, LineDanPsl23Z, LineDanPsl5Z).Minus(l.sum(LineDanVrac))
	full, _, allowed := l.deductions()
	change := l.sum(LineSettlementChange)
	deduction := full.Plus(allowed).Plus(change).Plus(l.sum(LineAssetChange))
	result := output.Minus(deduction)
	return country.VATSummary{
		SettlementChange: change, TravellerRefunds: l.sum(LineDanVrac),
		OutputVAT: output, Deduction: deduction, Result: result,
		OwnTax:          decimal.NewMoney(decimal.Max(result.Amount, decimal.Int(0))),
		ExcessDeduction: decimal.NewMoney(decimal.Max(result.Negate(), decimal.Int(0))),
		EUServices:      l.sum(LineDodZb, LinePlnSluzby, LineTriDozb),
	}
}

func reportedLine(k Line, amount int64) bool {
	return amount != 0 && k != LineSettlementCoefficient
}

func (r Return) Summary() country.VATSummary {
	lines := r.rounded()
	summary := lines.summary()
	otherData := false
	for key, amount := range lines {
		if reportedLine(key, amount.Value()) {
			summary.HasRoundedReturnData = true
			if key != LineSettlementChange && key != LineAssetChange {
				otherData = true
			}
		}
		if amount.Value() < 0 && decimal.Sub(r[key].Amount, amount).Compare(num.MakeAmount(5, 1)) == 0 {
			summary.NegativeHalfTie = true
		}
	}
	summary.AdjustmentOnly = summary.HasRoundedReturnData && !otherData
	return summary
}

type RoundedReturn struct {
	HasSectionCData bool
	Lines           map[Line]int64
	OdpSumNar       int64
	OdpSumKr        int64
	OdpUpravKf      int64
	DanZocelk       int64
	OdpZocelk       int64
	DanoDa          int64
	DanoNo          int64
}

func RoundReturn(r Return) RoundedReturn {
	rounded := r.rounded()
	s := rounded.summary()
	lines := make(map[Line]int64, len(rounded))
	hasData := false
	for k, amount := range rounded {
		lines[k] = amount.Value()
		hasData = hasData || reportedLine(k, amount.Value())
	}
	full, mixed, allowed := rounded.deductions()
	return RoundedReturn{
		HasSectionCData: hasData, Lines: lines, OdpSumNar: full.Value(), OdpSumKr: mixed.Value(), OdpUpravKf: allowed.Value(), DanZocelk: s.OutputVAT.Value(), OdpZocelk: s.Deduction.Value(),
		DanoDa: s.OwnTax.Value(), DanoNo: s.ExcessDeduction.Value(),
	}
}
