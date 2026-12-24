package vat

import (
	"testing"

	"app/support/tax/country"
)

func TestPlaceOfThePartyOnTheDocumentsDate(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		country, date string
		want          Place
	}{
		{"CZ", "2026-11-15", Domestic}, {"", "2026-11-15", Domestic}, {"de", "2026-11-15", EU},
		{"GR", "2026-11-15", EU}, {"EL", "2026-11-15", EU}, {"GB", "2020-01-31", EU}, {"GB", "2020-02-01", EU}, {"GB", "2020-12-31", EU}, {"GB", "2021-01-01", Foreign},
		{"HR", "2012-12-31", Foreign}, {"US", "2026-11-15", Foreign},
	} {
		t.Run(tc.country+"/"+tc.date, func(t *testing.T) {
			t.Parallel()
			if got := placeOf(Document{PartyCountry: tc.country, Date: tc.date}); got != tc.want {
				t.Fatalf("place %s, want %s", got, tc.want)
			}
		})
	}
}

func TestSplitVatNo(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ vatNo, country, wantCountry, wantNumber string }{
		{"DE 123456789", "DE", "DE", "123456789"},
		{"GR123", "GR", "EL", "123"},
		{"EL123", "GR", "EL", "123"},
		{"123456", "AT", "AT", "123456"},
		{"123456", "", "CZ", "123456"},
	} {
		t.Run(tc.vatNo+"/"+tc.country, func(t *testing.T) {
			t.Parallel()
			country, number := splitVatNo(Document{PartyVatNo: tc.vatNo, PartyCountry: tc.country})
			if country != tc.wantCountry || number != tc.wantNumber {
				t.Fatalf("%s %s", country, number)
			}
		})
	}
}

func TestInvalidLeapDayCannotSelectTheCurrentVATRate(t *testing.T) {
	t.Parallel()
	doc := Document{Kind: Issued, Date: "2026-02-29", PartyCountry: "CZ", Rows: []Row{row(21, "100", "21")}}
	if issues := Issues(doc); len(issues) != 1 || issues[0] != IssueUnknownRate || !Omitted(doc) {
		t.Fatalf("invalid date selected a VAT schedule: %v", issues)
	}
	doc.Date = "2026-02-28"
	if issues := Issues(doc); len(issues) != 0 || Omitted(doc) {
		t.Fatalf("valid February sale rejected: %v", issues)
	}
}

func TestCarAcquisitionRequiresDomesticVATOrSelfAssessedEUGoods(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		country, vat, code string
		reverse, want      bool
	}{
		{"CZ", "CZ24680133", "", false, true},
		{"cz", "24680133", "", false, true},
		{"CZ", "DE123456788", "", false, false},
		{"CZ", "CZ24680133", "4", true, false},
		{"CZ", "", "", false, false},
		{"", "CZ24680133", "", false, false},
		{"DE", "DE123456788", "0", true, true},
		{"DE", "DE123456788", "1", true, true},
		{"DE", "DE123456788", "0", false, false},
		{"DE", "DE123456788", "2", true, false},
		{"DE", "DE123456788", "3", true, false},
		{"DE", "DE123456788", "", true, false},
		{"DE", "CZ24680133", "0", true, false},
		{"DE", " ", "0", true, false},
		{"US", "DE123456788", "0", true, false},
	} {
		if got := CarAcquisitionAllowed(tc.country, tc.vat, tc.code, tc.reverse); got != tc.want {
			t.Errorf("%+v got %t", tc, got)
		}
	}
}

func TestIntraCommunityGoodsBuyerUsesXIOnlyForNorthernIrishGoodsAfterTransition(t *testing.T) {
	t.Parallel()
	if !IntraCommunityGoodsBuyer("GB", "XI123456789", "2026-04-04") || IntraCommunityGoodsBuyer("GB", "GB123456789", "2026-04-04") || !IntraCommunityGoodsBuyer("GB", "GB123456789", "2020-12-31") {
		t.Fatal("Incorrect UK goods treatment")
	}
}

func TestIssuedEUSupplyRequiresTheDeclaredTreatmentOrReverseCharge(t *testing.T) {
	t.Parallel()
	d := Document{Kind: Issued, Date: "2026-03-12", PartyCountry: "DE", PartyVatNo: "DE123456788", ReverseChargeCode: "2"}
	if got := IssuedEUSupply(d); got != SupplyUnspecified {
		t.Fatal(got)
	}
	d.ZeroTreatment = country.VATIntraCommunity
	if got := IssuedEUSupply(d); got != SupplyGoods {
		t.Fatal(got)
	}
	d.ZeroTreatment, d.ReverseCharge = "", true
	if got := IssuedEUSupply(d); got != SupplyTriangulation {
		t.Fatal(got)
	}
	d.DomesticRC = true
	if got := IssuedEUSupply(d); got != SupplyUnspecified {
		t.Fatal(got)
	}
}
