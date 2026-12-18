package feature_test

import (
	"testing"
	"time"
)

func TestPagesShareTheAccountsBusinessDate(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(time.Date(2026, 11, 5, 23, 30, 0, 0, time.UTC))
	client.Get("/invoices").AssertOK().AssertProp("today", "2026-11-06")
	client.Get("/expenses").AssertOK().AssertProp("today", "2026-11-06")
}
