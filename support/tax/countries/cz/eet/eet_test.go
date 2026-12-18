package eet_test

import (
	"testing"
	"time"

	gobleet "github.com/invopop/gobl.cz.eet"
	"github.com/invopop/gobl/num"

	"app/support/tax/countries/cz/eet"
)

func sale(number, total string) eet.Sale {
	amount, err := num.AmountFromString(total)
	if err != nil {
		panic(err)
	}
	return eet.Sale{
		TaxID: "CZ25596641", SupplierName: "Kavárna u Mostu s.r.o.", Unit: "303", Device: "Kasa1", Number: number,
		SoldAt: time.Date(2027, 1, 9, 15, 45, 36, 0, time.UTC), Total: amount,
	}
}

func TestSalesBecomeEETMessages(t *testing.T) {
	t.Parallel()
	client, err := gobleet.New()
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, number, total, sent, soldAt string
	}{
		{"an invoice", "2027-0001", "1210.00", "1210.00", "2027-01-09T16:45:36+01:00"},
		{"a cancellation", "2027-0001", "-1210.00", "-1210.00", "2027-01-09T16:45:36+01:00"},
		{"an amount in whole crowns", "FV 2027/12", "250", "250.00", "2027-01-09T16:45:36+01:00"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			env, err := eet.Payment(sale(c.number, c.total))
			if err != nil {
				t.Fatal(err)
			}
			s, err := client.NewSale(env)
			if err != nil {
				t.Fatal(err)
			}
			if s.Data.Total != c.sent || s.Data.Number != c.number || s.Data.SoldAt != c.soldAt {
				t.Errorf("sale = %s %s %s, want %s %s %s", s.Data.Number, s.Data.Total, s.Data.SoldAt, c.number, c.sent, c.soldAt)
			}
			if s.Data.TaxID != "CZ25596641" || s.Data.UnitID != "303" || s.Data.DeviceID != "Kasa1" {
				t.Errorf("sale data = %+v", s.Data)
			}
		})
	}
}

func TestANumberEETCannotTakeIsRefused(t *testing.T) {
	t.Parallel()
	client, err := gobleet.New()
	if err != nil {
		t.Fatal(err)
	}
	env, err := eet.Payment(sale("FAKTURA-2027-ČÍSLO-0000000001", "100.00"))
	if err == nil {
		_, err = client.NewSale(env)
	}
	if err == nil {
		t.Fatal("a number over 25 characters with diacritics was accepted")
	}
}

func TestNumberFormatsEETTakes(t *testing.T) {
	t.Parallel()
	cases := map[string]bool{
		"2027-0001":                  true,
		"FV 2027/12 #3":              true,
		"a.b,c:d;e_f":                true,
		"ŽK-2027-1":                  false,
		"12345678901234567890123456": false,
		"":                           false,
		"2027+1":                     false,
	}
	for number, fits := range cases {
		if got := eet.NumberFits(number); got != fits {
			t.Errorf("NumberFits(%q) = %v, want %v", number, got, fits)
		}
	}
}
