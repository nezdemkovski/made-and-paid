package vat

import (
	"errors"
	"fmt"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

type Form string

const (
	FormReturn           Form = "DPHDP3"
	FormControlStatement Form = "DPHKH1"
	FormRecapitulative   Form = "DPHSHV"
)

var ErrUnknownForm = errors.New("vat: unknown form")

type Period = country.Period

type EPOOptions struct {
	Supplement       *country.VATSupplement
	CommissionedCars []Document
	Settlement       *country.VATSettlement
	TravellerRefunds decimal.Money
	Form             Form
	Documents        []Document
	EarlierDocuments []Document
	Period           Period
	Taxpayer         Taxpayer
	FiledOn          string
	RcCode           string
}

func exceedsAmountLimit(v int64) bool {
	const limit = 99_999_999_999_999
	return v > limit || v < -limit
}

func invalidAmount() error {
	return &country.InputError{Location: "filing.amount", Message: "The VAT amount exceeds the 14-digit limit."}
}

func EPO(opts EPOOptions) ([]byte, error) {
	if opts.Form != FormReturn && opts.Form != FormControlStatement && opts.Form != FormRecapitulative {
		return nil, fmt.Errorf("%w %s", ErrUnknownForm, opts.Form)
	}
	if err := prepareTaxpayer(&opts.Taxpayer, opts.Form); err != nil {
		return nil, err
	}
	if reason := opts.Restrictions()[opts.Form]; reason != "" {
		return nil, &country.InputError{Location: "filing", Message: "The selected form cannot be exported for this period. Check the VAT exports page.", Value: reason}
	}
	switch opts.Form {
	case FormReturn:
		values := ComputeReturn(opts.Documents, Options{IdentifiedPerson: opts.Taxpayer.IdentifiedPerson, Supplement: opts.Supplement, CommissionedCars: opts.CommissionedCars, Settlement: opts.Settlement, TravellerRefunds: opts.TravellerRefunds})
		r := RoundReturn(values)
		for _, v := range r.Lines {
			if exceedsAmountLimit(v) {
				return nil, invalidAmount()
			}
		}
		for _, v := range []int64{r.OdpSumNar, r.OdpSumKr, r.OdpUpravKf, r.DanZocelk, r.OdpZocelk, r.DanoDa, r.DanoNo} {
			if exceedsAmountLimit(v) {
				return nil, invalidAmount()
			}
		}
		return []byte(returnXML(r, opts)), nil
	case FormControlStatement:
		statement := ComputeControlStatement(opts.Documents)
		if err := statement.validateAmounts(); err != nil {
			return nil, err
		}
		return []byte(controlStatementXML(statement, opts)), nil
	default:
		rows := ComputeRecapitulative(opts.Documents)
		for _, r := range rows {
			if r.Count > 999999 {
				return nil, &country.InputError{Location: "filing", Message: "The number of supplies exceeds the 6-digit limit."}
			}
			if exceedsAmountLimit(r.Value) {
				return nil, invalidAmount()
			}
		}
		return []byte(recapitulativeXML(rows, opts)), nil
	}
}
