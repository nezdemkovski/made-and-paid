package vat

import (
	"errors"
	"testing"

	"app/support/tax/country"
)

var testTaxpayer = Taxpayer{VatNo: "CZ87654321", Type: "P", Name: "Plátce DPH s.r.o.", Street: "Dlouhá 12/3",
	City: "Praha", Zip: "110 00", Email: "ucetni@example.cz", TaxOffice: "451", TaxOfficeBranch: "2001", ActivityCode: "620000"}

func TestEPORefusesAnUnknownForm(t *testing.T) {
	t.Parallel()
	if _, err := EPO(EPOOptions{Form: "DPHXX"}); !errors.Is(err, ErrUnknownForm) {
		t.Fatalf("err %v", err)
	}
}

func mustEPO(t *testing.T, opts EPOOptions) []byte {
	t.Helper()
	x, err := EPO(opts)
	if err != nil {
		t.Fatal(err)
	}
	return x
}

func TestEPORejectsInvalidTaxpayerFieldsBeforeWritingXML(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ field, invalid string }{
		{"filer.taxOffice", "1234"},
		{"filer.vatNo", "CZ12345678901"},
	} {
		opts := EPOOptions{Form: FormReturn, Period: Period{Year: 2026, Month: 11}, Taxpayer: testTaxpayer, FiledOn: "2026-12-12"}
		if tc.field == "filer.taxOffice" {
			opts.Taxpayer.TaxOffice = tc.invalid
		} else {
			opts.Taxpayer.VatNo = tc.invalid
		}
		data, err := EPO(opts)
		var input *country.InputError
		if !errors.As(err, &input) || input.Location != tc.field || len(data) != 0 {
			t.Errorf("%s = %q: error %v, output %q", tc.field, tc.invalid, err, data)
		}
	}
}
