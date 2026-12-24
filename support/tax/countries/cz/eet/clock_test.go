package eet_test

import (
	"testing"
	"time"

	gobleet "github.com/invopop/gobl.cz.eet"

	sender "app/support/eet"
	"app/support/tax/countries/cz/eet"
)

func TestReceiptTimeKeepsTheOriginalInstantAcrossPragueClockChanges(t *testing.T) {
	client, err := gobleet.New()
	if err != nil {
		t.Fatal(err)
	}
	for _, stamp := range []string{"2027-03-28T00:59:59Z", "2027-03-28T01:00:00Z", "2027-10-31T00:30:00Z", "2027-10-31T01:30:00Z", "2027-06-30T22:15:00Z"} {
		for _, amount := range []string{"1210.00", "-200.00"} {
			p := sale("2027-01", amount)
			p.SoldAt, err = time.Parse(time.RFC3339, stamp)
			if err != nil {
				t.Fatal(err)
			}
			env, err := eet.Payment(p)
			if err != nil {
				t.Fatal(err)
			}
			msg, err := (sender.Message{Envelope: env, SoldAt: p.SoldAt}).NewSale(client)
			if err != nil {
				t.Fatal(err)
			}
			at, err := time.Parse(time.RFC3339, msg.Data.SoldAt)
			if err != nil || !at.Equal(p.SoldAt) || msg.Data.Total != amount {
				t.Errorf("payment %s at %s: sent %s at %s, error %v", amount, stamp, msg.Data.Total, msg.Data.SoldAt, err)
			}
		}
	}
}

func TestEetChecksSignedAmountBeforeBuildingTheReceipt(t *testing.T) {
	for _, amount := range []string{"100000000.00", "-100000000.00", "0.001"} {
		if _, err := eet.Payment(sale("2027-01", amount)); err == nil {
			t.Errorf("accepted %s outside EET format", amount)
		}
	}
	for _, amount := range []string{"99999999.99", "-99999999.99"} {
		if _, err := eet.Payment(sale("2027-01", amount)); err != nil {
			t.Errorf("%s: %v", amount, err)
		}
	}
}
