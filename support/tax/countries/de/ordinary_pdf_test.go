package de

import (
	"testing"
	"time"
)

func TestOrdinaryPDFTransitionUsesSupplyAndTransmissionInBerlin(t *testing.T) {
	yes, no := true, false
	first := time.Date(2024, 12, 31, 23, 0, 0, 0, time.UTC)
	start2027 := first.AddDate(2, 0, 0)
	last2026 := start2027.Add(-time.Second)
	start2028 := start2027.AddDate(1, 0, 0)
	last2027 := start2028.Add(-time.Second)
	for _, tc := range []struct {
		name             string
		supply, delivery time.Time
		scope            PDFScope
		consent          *bool
		turnover         string
		want             PDFDecision
	}{
		{"general transition", first, last2026, PDFDomesticB2B, &yes, "", PDFAllowed},
		{"missing consent", first, last2026, PDFDomesticB2B, nil, "", PDFConsentRequired},
		{"refused", first, last2026, PDFDomesticB2B, &no, "", PDFConsentRequired},
		{"old supply sent late", last2026, start2027, PDFDomesticB2B, &yes, "0", PDFStructuredRequired},
		{"inclusive threshold", start2027, last2027, PDFDomesticB2B, &yes, "800000.00", PDFAllowed},
		{"one cent over", start2027, last2027, PDFDomesticB2B, &yes, "800000.01", PDFStructuredRequired},
		{"unknown turnover", start2027, last2027, PDFDomesticB2B, &yes, "", PDFTurnoverUnknown},
		{"negative", start2027, last2027, PDFDomesticB2B, &yes, "-1", PDFTurnoverUnknown},
		{"fractional cent", start2027, last2027, PDFDomesticB2B, &yes, "799999.999", PDFTurnoverUnknown},
		{"turnover relief expired", last2027, start2028, PDFDomesticB2B, &yes, "0", PDFStructuredRequired},
		{"new supply after sunset", start2028, start2028, PDFDomesticB2B, &yes, "0", PDFStructuredRequired},
		{"exception", start2028, start2028, PDFException, &yes, "", PDFAllowed},
		{"exception needs consent", start2028, start2028, PDFException, nil, "", PDFConsentRequired},
		{"outside mandate", start2028, start2028, PDFOutsideMandate, &yes, "", PDFAllowed},
		{"unknown scope", start2028, start2028, "", &yes, "", PDFScopeUnknown},
		{"old regime", first.Add(-time.Second), first, PDFDomesticB2B, &yes, "", PDFDatesUnknown},
		{"missing supply", time.Time{}, first, PDFDomesticB2B, &yes, "", PDFDatesUnknown},
		{"missing delivery", first, time.Time{}, PDFDomesticB2B, &yes, "", PDFDatesUnknown},
		{"future supply", start2027, last2026, PDFDomesticB2B, &yes, "", PDFDatesUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := AssessOrdinaryPDF(PDFFacts{SupplyDate: tc.supply, DeliveryDate: tc.delivery, Scope: tc.scope, Consent: tc.consent, PriorYearTurnoverEUR: tc.turnover})
			if got != tc.want {
				t.Fatalf("got %s, want %s", got, tc.want)
			}
		})
	}
}

func TestOrdinaryPDFDeclaredThresholdNeverOverridesSuppliedTurnover(t *testing.T) {
	yes, no := true, false
	date := time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		amount string
		within *bool
		want   PDFDecision
	}{
		{"", &yes, PDFAllowed},
		{"", &no, PDFStructuredRequired},
		{"800000.01", &yes, PDFStructuredRequired},
		{"800000", &no, PDFAllowed},
		{"invalid", &yes, PDFTurnoverUnknown},
		{"100000000000000000.01", &yes, PDFTurnoverUnknown},
	} {
		got := AssessOrdinaryPDF(PDFFacts{SupplyDate: date, DeliveryDate: date, Scope: PDFDomesticB2B, Consent: &yes, PriorYearTurnoverEUR: tc.amount, PriorYearWithinLimit: tc.within})
		if got != tc.want {
			t.Errorf("amount %q, declaration %t: got %s, want %s", tc.amount, *tc.within, got, tc.want)
		}
	}
}
