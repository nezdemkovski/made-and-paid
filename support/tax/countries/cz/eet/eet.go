package eet

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/invopop/gobl"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/pay"
	"github.com/invopop/gobl/tax"

	"github.com/invopop/gobl.cz.eet/addon"

	"app/support/tax/decimal"
)

const (
	saleZone    = "Europe/Prague"
	taxIDPrefix = "CZ"
)

var (
	numberPattern = regexp.MustCompile(`^[0-9a-zA-Z\.,:;/#\-_ ]{1,25}$`)
	devicePattern = regexp.MustCompile(`^[0-9a-zA-Z\.,:;/#\-_ ]{1,20}$`)
	unitPattern   = regexp.MustCompile(`^[1-9][0-9]{0,8}$`)
	taxIDPattern  = regexp.MustCompile(`^CZ[0-9]{8,10}$`)
)

type Sale struct {
	TaxID        string
	SupplierName string
	Unit         string
	Device       string
	Number       string
	SoldAt       time.Time
	Total        num.Amount
}

func NumberFits(number string) bool {
	return numberPattern.MatchString(number)
}

func DeviceFits(device string) bool {
	return devicePattern.MatchString(device)
}

func UnitFits(unit string) bool {
	return unitPattern.MatchString(unit)
}

func TaxIDFits(taxID string) bool {
	return taxIDPattern.MatchString(taxID)
}

func Payment(s Sale) (*gobl.Envelope, error) {
	if s.Total.Abs().Compare(decimal.Int(100000000)) >= 0 || s.Total.Compare(s.Total.Rescale(decimal.MoneyScale)) != 0 {
		return nil, fmt.Errorf("EET amount must be between -99999999.99 and 99999999.99 CZK with at most two decimal places")
	}
	zone, err := time.LoadLocation(saleZone)
	if err != nil {
		return nil, fmt.Errorf("eet sale time zone: %w", err)
	}
	at := s.SoldAt.In(zone)
	soldOn := cal.MakeTime(at.Hour(), at.Minute(), at.Second())
	pmt := &bill.Payment{
		Addons:    tax.WithAddons(addon.V1),
		Type:      bill.PaymentTypeReceipt,
		Code:      cbc.Code(s.Number),
		IssueDate: cal.DateOf(at),
		IssueTime: &soldOn,
		Currency:  currency.CZK,
		Supplier: &org.Party{
			Name:  s.SupplierName,
			TaxID: &tax.Identity{Country: l10n.CZ.Tax(), Code: cbc.Code(strings.TrimPrefix(s.TaxID, taxIDPrefix))},
		},
		Ordering: &bill.Ordering{Identities: []*org.Identity{
			{Key: addon.IdentityKeyUnit, Code: cbc.Code(s.Unit)},
			{Key: addon.IdentityKeyDevice, Code: cbc.Code(s.Device)},
		}},
		Lines:   []*bill.PaymentLine{{Amount: s.Total.Abs(), Refund: s.Total.IsNegative()}},
		Methods: []*pay.Record{{Key: pay.MeansKeyAny}},
	}
	env, err := gobl.Envelop(pmt)
	if err != nil {
		return nil, fmt.Errorf("eet sale %s: %w", s.Number, err)
	}
	return env, nil
}
