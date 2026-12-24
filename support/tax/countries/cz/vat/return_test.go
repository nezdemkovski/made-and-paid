package vat

import (
	"strings"
	"testing"

	"app/support/tax/decimal"
)

func TestReturn(t *testing.T) {
	t.Parallel()
	r := ComputeReturn(periodDocuments(), Options{})
	for keys, want := range map[string]string{
		"obrat23 dan23 obrat5 dan5":             "31000.00 6510.00 1000.40 120.05",
		"pln_rez_pren pln_sluzby pln_ost":       "50000.00 25410.50 3000.00",
		"rez_pren23 dan_rpren23":                "10000.00 2100.00",
		"p_sl23_e dan_psl23_e":                  "2441.00 512.61",
		"p_sl23_z dan_psl23_z":                  "1000.00 210.00",
		"nar_zdp23 od_zdp23":                    "13441.00 2822.61",
		"pln23 odp_tuz23_nar pln5 odp_tuz5_nar": "20000.00 4200.00 500.00 60.00",
	} {
		t.Run(keys, func(t *testing.T) {
			t.Parallel()
			var got []decimal.Money
			for _, k := range strings.Fields(keys) {
				got = append(got, r[Line(k)])
			}
			if s(got...) != want {
				t.Fatalf("%s, want %s", s(got...), want)
			}
		})
	}
}

func TestDomesticPurchaseCombinesHistoricalReducedBands(t *testing.T) {
	t.Parallel()
	purchase := Document{Kind: Received, Date: "2023-12-31", PartyCountry: "CZ", PartyVatNo: "CZ12345678", Rows: []Row{row(15, "100.00", "15.00"), row(10, "200.00", "20.00")}}
	r := ComputeReturn([]Document{purchase}, Options{})
	if got := s(r[LinePln5], r[LineOdpTuz5Nar]); got != "300.00 35.00" {
		t.Errorf("combined base and deductible VAT %s", got)
	}
}
