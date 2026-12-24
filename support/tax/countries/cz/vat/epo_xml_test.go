package vat

import (
	"strings"
	"testing"
)

func TestOptionalFilingAttributes(t *testing.T) {
	t.Parallel()
	type rowNumber int
	var absent *string
	number := "A&B"
	got := el("VetaA4", attr{"c_radku", rowNumber(12)}, attr{"c_evid_dd", &number}, attr{"dic_odb", absent}, attr{"zakl_dane1", rowNumber(0)})
	if got != `<VetaA4 c_radku="12" c_evid_dd="A&amp;B"/>` {
		t.Fatal(got)
	}
}

func TestEmptyFilingDateOmitsTheSubmissionAttribute(t *testing.T) {
	t.Parallel()
	opts := EPOOptions{Form: FormReturn, Period: Period{Year: 2026, Month: 11}, Taxpayer: testTaxpayer}
	if xml := string(mustEPO(t, opts)); strings.Contains(xml, "d_poddp=") {
		t.Fatalf("unexpected submission date in %s", xml)
	}
	opts.FiledOn = "2026-12-07"
	if xml := string(mustEPO(t, opts)); !strings.Contains(xml, `d_poddp="07.12.2026"`) {
		t.Fatalf("missing submission date in %s", xml)
	}
}

func TestFilingRejectsFloatingPointVATAmounts(t *testing.T) {
	t.Parallel()
	if got := el("VetaA5", attr{"dan1", kc(m("0.10"))}); got != `<VetaA5 dan1="0.10"/>` {
		t.Fatal(got)
	}
	defer func() {
		if got := recover(); got != "epo: attribute of unsupported type float64" {
			t.Fatalf("unexpected result for a floating-point VAT amount: %v", got)
		}
	}()
	el("VetaA5", attr{"dan1", 0.10})
}
