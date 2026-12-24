package feature_test

import (
	"net/http"
	"strings"
	"testing"
)

func TestVATDomesticPurchaseWaitsForReceiptWithoutChangingSupplierTaxPoint(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-03-03"))
	becomeVatPayer(t, client)
	setFilingTaxOffice(t, client)
	supplier := asseco(t, client)
	for _, item := range []struct {
		number, issued, received, price string
		reverse                         bool
	}{
		{"LATE", "2026-01-31", "2026-02-02", "10000", false},
		{"OLD", "2025-12-29", "2026-02-02", "20000", false},
		{"REVERSE", "2026-01-31", "2026-02-02", "1000", true},
	} {
		record(t, client, expenseForm(supplier.ID, map[string]any{"issued_on": item.issued, "received_on": item.received, "original_number": item.number, "transferred_tax_liability": item.reverse, "lines": []any{line("Goods", "1", item.price, "21")}}))
	}
	periods := vatPeriods(client, "2026")
	if p := periods["1m"]; p.Documents != 1 || p.Deduction != "210.00" || p.OutputVat != "210.00" {
		t.Errorf("January %+v", p)
	}
	if p := periods["2m"]; p.Documents != 2 || p.Deduction != "6300.00" || p.OutputVat != "0.00" {
		t.Errorf("February %+v", p)
	}
	if p := vatPeriods(client, "2025")["12m"]; p.Documents != 0 {
		t.Errorf("December %+v", p)
	}
	control := vatFile(t, client, "/vat-statements/2026/control-statement?period=2m", "KH-2026-02.xml")
	assertContains(t, control, `c_evid_dd="LATE" dppd="31.01.2026"`, `c_evid_dd="OLD" dppd="29.12.2025"`)
	ret := vatFile(t, client, "/vat-statements/2026/vat-return?period=2m", "DPH-2026-02.xml")
	assertContains(t, ret, `pln23="30000" odp_tuz23_nar="6300"`)
}

func TestVATExplicitZeroRateTreatmentRoutesExportsExemptRentAndIntraCommunityGoods(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-13"))
	becomeVatPayer(t, client)
	setFilingTaxOffice(t, client)
	domestic := asseco(t, client)
	american := addContact(t, client, map[string]any{"name": "US buyer", "country": "US", "identities": []any{}})
	german := addContact(t, client, map[string]any{"name": "DE buyer", "country": "DE", "vat_no": "DE123456788"})
	for _, item := range []struct {
		buyer                              int64
		month, treatment, price, attribute string
	}{
		{domestic.ID, "10", "exempt-without-deduction", "15000", `<Veta5 plnosv_kf="15000"`},
		{american.ID, "11", "export", "5000", `pln_vyvoz="5000"`},
		{german.ID, "12", "intra-community", "2000", `dod_zb="2000"`},
	} {
		sale := line("Sale", "1", item.price, "0")
		sale["vat_treatment"] = item.treatment
		sell(t, client, item.buyer, "2026-"+item.month+"-02", item.price, map[string]any{"lines": []any{sale}})
		ret := vatFile(t, client, "/vat-statements/2026/vat-return?period="+item.month+"m", "DPH-2026-"+item.month+".xml")
		assertContains(t, ret, `trans="A"`, item.attribute)
		if strings.Contains(ret, "pln_ost=") {
			t.Errorf("Unexpected line 26: %s", ret)
		}
		checkFilingSchema(t, "dphdp3.xsd", ret)
	}
	if p := vatPeriods(client, "2026")["4q"]; len(p.Issues) > 0 || !p.HasRecapitulative || p.EuServices != "2000.00" {
		t.Errorf("Unexpected Q4 %+v", p)
	}
}

func TestVATFilingUsesDeclaredReverseChargeScopeAndNumberOfSupplies(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-13"))
	becomeVatPayer(t, client)
	setFilingTaxOffice(t, client)
	german := addContact(t, client, map[string]any{"name": "DE buyer", "country": "DE", "vat_no": "DE123456788"})
	branch := addContact(t, client, map[string]any{"name": "Prague work", "country": "DE", "vat_no": "CZ25596641"})
	sell(t, client, german.ID, "2026-12-04", "800", map[string]any{"transferred_tax_liability": true, "reverse_charge_code": "3", "vat_supply_count": 4})
	local := sell(t, client, branch.ID, "2026-12-05", "1200", map[string]any{"transferred_tax_liability": true, "reverse_charge_code": "4", "vat_domestic_rc": true})
	record(t, client, expenseForm(german.ID, map[string]any{"issued_on": "2026-12-08", "transferred_tax_liability": true, "vat_special_service": true, "lines": []any{line("Prague work", "1", "4000", "21")}}))
	ret := vatFile(t, client, "/vat-statements/2026/vat-return?period=12m", "DPH-2026-12.xml")
	assertContains(t, ret, `pln_sluzby="800"`, `pln_rez_pren="1200"`, `p_sl23_z="4000" dan_psl23_z="840"`, `od_zdp23="840"`)
	control := vatFile(t, client, "/vat-statements/2026/control-statement?period=12m", "KH-2026-12.xml")
	assertContains(t, control, `<VetaA1 `, `dic_odb="25596641" c_evid_dd="`+*local.Number+`"`, `<VetaA2 `, `celk_zd_a2="4000.00"`)
	sh := vatFile(t, client, "/vat-statements/2026/recapitulative-statement?period=12m", "SH-2026-12.xml")
	assertContains(t, sh, `k_pln_eu="3" pln_pocet="4" pln_hodnota="800"`)
	checkFilingSchema(t, "dphshv.xsd", sh)
}

func TestVATDomesticSupplyCodesSplitOneInvoiceAndKeepItsTotal(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-13"))
	becomeVatPayer(t, client)
	setFilingTaxOffice(t, client)
	buyer := asseco(t, client)
	coded := line("Building work", "1", "500", "0")
	coded["vat_rc_code"] = "4"
	sale := sell(t, client, buyer.ID, "2026-12-05", "1500", map[string]any{"transferred_tax_liability": true, "reverse_charge_code": "5", "lines": []any{line("Goods", "1", "650", "0"), coded, line("More goods", "1", "350", "0")}})
	control := vatFile(t, client, "/vat-statements/2026/control-statement?period=12m", "KH-2026-12.xml")
	assertContains(t, control, `zakl_dane1="500.00" kod_pred_pl="4"`, `zakl_dane1="1000.00" kod_pred_pl="5"`, `pln_rez_pren="1500.00"`)
	if strings.Count(control, `c_evid_dd="`+*sale.Number+`"`) != 2 {
		t.Fatal(control)
	}
	checkFilingSchema(t, "dphkh1.xsd", control)
}

func TestVATDomesticPurchaseCodesKeepRateBandsAndRejectUnreconciledTax(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-13"))
	becomeVatPayer(t, client)
	setFilingTaxOffice(t, client)
	buyer := asseco(t, client)
	coded := line("Reduced work", "1", "500", "12")
	coded["vat_rc_code"] = "4"
	standard := line("Standard work", "1", "100", "21")
	standard["vat_rc_code"] = "4"
	form := expenseForm(buyer.ID, map[string]any{"issued_on": "2026-12-09", "original_number": "WORK", "transferred_tax_liability": true, "reverse_charge_code": "5", "vat_deduction_percent": 50, "lines": []any{line("Goods", "1", "1000", "21"), coded, standard}})
	record(t, client, form)
	control := vatFile(t, client, "/vat-statements/2026/control-statement?period=12m", "KH-2026-12.xml")
	assertContains(t, control, `zakl_dane1="1000.00" dan1="210.00" kod_pred_pl="5"`, `zakl_dane1="100.00" dan1="21.00" zakl_dane2="500.00" dan2="60.00" kod_pred_pl="4"`, `rez_pren23="1100.00" rez_pren5="500.00"`)
	if strings.Count(control, `c_evid_dd="WORK"`) != 2 {
		t.Fatal(control)
	}
	checkFilingSchema(t, "dphkh1.xsd", control)
	ret := vatFile(t, client, "/vat-statements/2026/vat-return?period=12m", "DPH-2026-12.xml")
	assertContains(t, ret, `dan_rpren23="231"`, `dan_rpren5="60"`, `od_zdp23="116"`, `od_zdp5="30"`)
	form["original_number"] = "REJECT"
	delete(form, "reverse_charge_code")
	submit(t, client.From("/expenses/create"), http.MethodPost, "/expenses", form).AssertRedirectBackWithErrors("reverse_charge_code")
	form["reverse_charge_code"] = "5"
	standard["unit_price"] = "0.02"
	form["lines"] = []any{line("Item", "1", "0.02", "21"), standard}
	submit(t, client.From("/expenses/create"), http.MethodPost, "/expenses", form).AssertRedirectBackWithErrors("lines")
	client.AssertDatabaseCount("expenses", 1)
}

func TestVATConflictingZeroTreatmentsCannotDefaultToForeignOtherOrDisappearFromEUStatement(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-13"))
	becomeVatPayer(t, client)
	setFilingTaxOffice(t, client)
	german := addContact(t, client, map[string]any{"name": "DE buyer", "country": "DE", "vat_no": "DE123456788"})
	goods := line("Goods", "1", "1500", "0")
	goods["vat_treatment"] = "intra-community"
	exempt := line("Exempt supply", "1", "500", "0")
	exempt["vat_treatment"] = "exempt-without-deduction"
	sell(t, client, german.ID, "2026-12-02", "2000", map[string]any{"lines": []any{goods, exempt, line("Taxed", "1", "100", "21")}})
	ret := vatFile(t, client, "/vat-statements/2026/vat-return?period=12m", "DPH-2026-12.xml")
	checkFilingSchema(t, "dphdp3.xsd", ret)
	assertContains(t, ret, `dod_zb="1500"`, `plnosv_kf="500"`, `obrat23="100"`, `dan23="21"`)
	sh := vatFile(t, client, "/vat-statements/2026/recapitulative-statement?period=12m", "SH-2026-12.xml")
	checkFilingSchema(t, "dphshv.xsd", sh)
	assertContains(t, sh, `pln_hodnota="1500"`)
	client.Get("/vat-statements/2026/overview?period=12m").AssertOK()
	delete(exempt, "vat_treatment")
	sell(t, client, german.ID, "2026-12-03", "2000", map[string]any{"lines": []any{goods, exempt}})
	for _, file := range []string{"vat-return", "overview", "recapitulative-statement"} {
		client.Get("/vat-statements/2026/" + file + "?period=12m").AssertStatus(http.StatusUnprocessableEntity)
	}
}
