package vat

import (
	"fmt"
	"strings"
	"testing"

	"app/support/tax/country"
)

func TestCrownsRoundHalfAwayFromZero(t *testing.T) {
	t.Parallel()
	lines := RoundReturn(Return{LineDan23: m("1.5"), LineDan5: m("2.49"), LineOdZdp5: m("-1.5")}).Lines
	if got := fmt.Sprint(lines[LineDan23], lines[LineDan5], lines[LineOdZdp5]); got != "2 2 -2" {
		t.Fatalf("crowns %s", got)
	}
}

func TestRoundReturn(t *testing.T) {
	t.Parallel()
	rr := RoundReturn(ComputeReturn(periodDocuments(), Options{}))
	if rr.Lines["dan_psl23_e"] != 513 || rr.DanZocelk != 9453 || rr.OdpZocelk != 7083 || rr.DanoDa != 2370 || rr.DanoNo != 0 {
		t.Fatalf("rounded %+v", rr)
	}
}

func TestRoundReturnWithAnExcessDeduction(t *testing.T) {
	t.Parallel()
	excess := RoundReturn(ComputeReturn([]Document{{Kind: Received, ID: 1, Number: "1", Date: "2026-11-15",
		PartyVatNo: "CZ12345678", PartyCountry: "CZ", Rows: []Row{row(21, "1000", "210")}}}, Options{}))
	if excess.DanoDa != 0 || excess.DanoNo != 210 {
		t.Fatalf("excess %+v", excess)
	}
}

func TestPaidTravellerRefundReducesOutputAfterWholeCrownRounding(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		refund              string
		output, own, excess int64
	}{
		{"420.49", 1680, 1680, 0}, {"420.50", 1679, 1679, 0}, {"2100", 0, 0, 0}, {"2500", -400, 0, 400},
	} {
		r := RoundReturn(Return{LineDan23: m("2100"), LineDanVrac: m(tc.refund)})
		if r.DanZocelk != tc.output || r.DanoDa != tc.own || r.DanoNo != tc.excess {
			t.Errorf("refund %s: output %d, payable %d, excess %d", tc.refund, r.DanZocelk, r.DanoDa, r.DanoNo)
		}
	}
}

func TestOnlyARegularPayerCanClaimTravellerRefundsWithoutNewSales(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		identified bool
		want       int64
	}{{false, 420}, {true, 0}} {
		r := RoundReturn(ComputeReturn(nil, Options{IdentifiedPerson: tc.identified, TravellerRefunds: m("420")}))
		if r.Lines[LineDanVrac] != tc.want || r.DanZocelk != -tc.want || r.DanoNo != tc.want {
			t.Errorf("identified %t: line 61 %d, line 62 %d, line 65 %d", tc.identified, r.Lines[LineDanVrac], r.DanZocelk, r.DanoNo)
		}
	}
}

func TestAnnualSettlementIncludesTheFinalPeriodOnceAndKeepsTheProvisionalCoefficient(t *testing.T) {
	t.Parallel()
	docs := []Document{{Kind: Received, PartyCountry: "CZ", PartyVatNo: "CZ12345678", Date: "2026-12-01", VATCoefficient: new(60), Rows: []Row{row(21, "1000", "210")}}}
	for _, tc := range []struct {
		coefficient                int
		effective, change, allowed int64
	}{
		{70, 70, 39, 165}, {95, 100, 165, 291}, {0, 0, -255, -129},
	} {
		opts := EPOOptions{Form: FormReturn, Documents: docs, Period: Period{Year: 2026, Month: 12}, Taxpayer: testTaxpayer, FiledOn: "2027-01-21", Settlement: &country.VATSettlement{Coefficient: tc.coefficient, PreviousBase: 210, PreviousClaim: 126, Adjustment: -3}}
		xml := string(mustEPO(t, opts))
		for _, want := range []string{`koef_p20_nov="60"`, `odp_uprav_kf="126"`, fmt.Sprintf(`koef_p20_vypor="%d"`, tc.effective), fmt.Sprintf(`vypor_odp="%d"`, tc.change), fmt.Sprintf(`odp_zocelk="%d"`, tc.allowed)} {
			if !strings.Contains(xml, want) {
				t.Fatalf("missing %s: %s", want, xml)
			}
		}
	}
}

func TestReviewUsesTheAccumulatedLineBeforeCrownRounding(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		base         string
		tie, hasData bool
	}{
		{"-0.50", true, true}, {"-20.50", true, true}, {"-20.51", false, true}, {"-20.49", false, true}, {"0.50", false, true}, {"0.49", false, false}, {"0.00", false, false},
	} {
		summary := Return{LineObrat23: m(tc.base)}.Summary()
		if summary.NegativeHalfTie != tc.tie || summary.HasRoundedReturnData != tc.hasData {
			t.Errorf("%s: negative half tie %t, section C %t", tc.base, summary.NegativeHalfTie, summary.HasRoundedReturnData)
		}
	}
	for _, tc := range []struct {
		lines   Return
		present bool
	}{
		{Return{LineCoefficient: m("0")}, false},
		{Return{LineCoefficient: m("70")}, true},
		{Return{LineSettlementCoefficient: m("70"), LineSettlementChange: m("0")}, false},
		{Return{LineSettlementCoefficient: m("70"), LineSettlementChange: m("1")}, true},
	} {
		if tc.lines.Summary().HasRoundedReturnData != tc.present {
			t.Errorf("wrong section C flag for %v", tc.lines)
		}
	}
}

func TestSupplementOnlyChangesThePayersSelectedReturn(t *testing.T) {
	t.Parallel()
	extra := &country.VATSupplement{ImportStandardBase: 1000, ImportStandardTax: 210, ImportReducedBase: 500, ImportReducedTax: 60, VehicleBase: 2000, VehicleTax: 420, AdditionalTax: 20, CustomsBase: 500, CustomsClaim: 105, StandardBase: 3000, StandardClaim: 630, ReducedBase: 500, ReducedClaim: 60, Correction: -11, AssetChange: -30}
	docs := []Document{{Kind: Issued, Date: "2026-12-01", PartyCountry: "CZ", Rows: []Row{row(21, "1000", "210")}}}
	r := RoundReturn(ComputeReturn(docs, Options{Supplement: extra}))
	if r.DanZocelk != 920 || r.OdpSumNar != 784 || r.OdpZocelk != 754 || r.DanoDa != 166 || r.DanoNo != 0 {
		t.Fatal(r)
	}
	if identified := RoundReturn(ComputeReturn(nil, Options{Supplement: extra, IdentifiedPerson: true})); identified.DanZocelk != 0 || identified.OdpZocelk != 0 {
		t.Fatal(identified)
	}
}

func TestOnlyTheNegativeHalfCrownFromTwoDocumentsRequiresReview(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		base, tax   string
		crowns, vat int64
		review      bool
	}{
		{"10.25", "2.15", 21, 4, false},
		{"-10.25", "-2.15", -21, -4, true},
	} {
		docs := []Document{
			{Kind: Issued, ID: 1, Number: "A", Date: "2026-02-01", PartyCountry: "CZ", Rows: []Row{row(21, tc.base, tc.tax)}},
			{Kind: Issued, ID: 2, Number: "B", Date: "2026-02-02", PartyCountry: "CZ", Rows: []Row{row(21, tc.base, tc.tax)}},
		}
		r := ComputeReturn(docs, Options{})
		lines := RoundReturn(r).Lines
		if lines[LineObrat23] != tc.crowns || lines[LineDan23] != tc.vat || r.Summary().NegativeHalfTie != tc.review {
			t.Errorf("two bases of %s: base %d, VAT %d, review %t", tc.base, lines[LineObrat23], lines[LineDan23], r.Summary().NegativeHalfTie)
		}
	}
}

func TestEPOReviewDistinguishesAdjustmentOnlyReturnsFromEmptySections(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		lines  Return
		review bool
	}{
		{Return{LineSettlementCoefficient: m("70"), LineSettlementChange: m("18")}, true},
		{Return{LineAssetChange: m("-15")}, true},
		{Return{LineAssetChange: m("-15"), LineDanVrac: m("1")}, false},
		{Return{LineSettlementCoefficient: m("70"), LineSettlementChange: m("0")}, false},
	} {
		if tc.lines.Summary().AdjustmentOnly != tc.review {
			t.Errorf("wrong EPO review for %v", tc.lines)
		}
	}
}
