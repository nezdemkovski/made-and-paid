package de

import (
	"regexp"
	"strings"
	"time"

	"github.com/invopop/gobl/num"

	"app/support/tax/decimal"
)

type PDFScope string

const (
	PDFDomesticB2B    PDFScope = "domestic_b2b"
	PDFOutsideMandate PDFScope = "outside_mandate"
	PDFException      PDFScope = "exception"
)

type PDFDecision string

const (
	PDFAllowed            PDFDecision = "allowed"
	PDFConsentRequired    PDFDecision = "consent_required"
	PDFScopeUnknown       PDFDecision = "scope_unknown"
	PDFDatesUnknown       PDFDecision = "dates_unknown"
	PDFTurnoverUnknown    PDFDecision = "turnover_unknown"
	PDFStructuredRequired PDFDecision = "structured_required"
)

type PDFFacts struct {
	SupplyDate           time.Time
	DeliveryDate         time.Time
	Scope                PDFScope
	Consent              *bool
	PriorYearTurnoverEUR string
	PriorYearWithinLimit *bool
}

var turnoverEUR = regexp.MustCompile(`^[0-9]+(\.[0-9]{1,2})?$`)

func AssessOrdinaryPDF(f PDFFacts) PDFDecision {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil || f.SupplyDate.IsZero() || f.DeliveryDate.IsZero() {
		return PDFDatesUnknown
	}
	supply, delivery := f.SupplyDate.In(berlin), f.DeliveryDate.In(berlin)
	if supply.Year() < 2025 || supply.Format(time.DateOnly) > delivery.Format(time.DateOnly) {
		return PDFDatesUnknown
	}
	switch f.Scope {
	case PDFDomesticB2B:
		if delivery.Year() > 2027 || delivery.Year() == 2027 && supply.Year() < 2027 {
			return PDFStructuredRequired
		}
		if delivery.Year() == 2027 {
			within := f.withinTransitionLimit()
			if within == nil {
				return PDFTurnoverUnknown
			}
			if !*within {
				return PDFStructuredRequired
			}
		}
	case PDFOutsideMandate, PDFException:
	default:
		return PDFScopeUnknown
	}
	if f.Consent == nil || !*f.Consent {
		return PDFConsentRequired
	}
	return PDFAllowed
}

func (f PDFFacts) withinTransitionLimit() *bool {
	raw := f.PriorYearTurnoverEUR
	if raw == "" {
		return f.PriorYearWithinLimit
	}
	if !turnoverEUR.MatchString(raw) {
		return nil
	}
	_, fraction, _ := strings.Cut(raw, ".")
	amount, err := num.AmountFromString(raw)
	if err != nil || int(amount.Exp()) != len(fraction) {
		return nil
	}
	within := amount.Compare(decimal.Int(800_000)) <= 0
	return &within
}
