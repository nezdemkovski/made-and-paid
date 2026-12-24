package isdoc

import (
	"bytes"
	"cmp"
	"encoding/xml"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/pay"
	"github.com/invopop/gobl/rules"

	"app/support/tax/country"
	"app/support/tax/decimal"
	"app/support/tax/reports"
)

type document struct {
	XMLName             xml.Name
	DocumentType        string    `xml:"DocumentType"`
	ID                  string    `xml:"ID"`
	IssueDate           string    `xml:"IssueDate"`
	TaxPointDate        string    `xml:"TaxPointDate"`
	VATApplicable       string    `xml:"VATApplicable"`
	LocalCurrencyCode   string    `xml:"LocalCurrencyCode"`
	ForeignCurrencyCode string    `xml:"ForeignCurrencyCode"`
	CurrRate            string    `xml:"CurrRate"`
	RefCurrRate         string    `xml:"RefCurrRate"`
	Supplier            *party    `xml:"AccountingSupplierParty"`
	Seller              *party    `xml:"SellerSupplierParty"`
	Lines               []line    `xml:"InvoiceLines>InvoiceLine"`
	TaxAmount           string    `xml:"TaxTotal>TaxAmount"`
	TaxAmountCurr       string    `xml:"TaxTotal>TaxAmountCurr"`
	Gross               string    `xml:"LegalMonetaryTotal>TaxInclusiveAmount"`
	GrossCurr           string    `xml:"LegalMonetaryTotal>TaxInclusiveAmountCurr"`
	PayableAmount       string    `xml:"LegalMonetaryTotal>PayableAmount"`
	PayableAmountCurr   string    `xml:"LegalMonetaryTotal>PayableAmountCurr"`
	Payments            []payment `xml:"PaymentMeans>Payment"`
}

type party struct {
	ID             string `xml:"Party>PartyIdentification>ID"`
	Name           string `xml:"Party>PartyName>Name"`
	StreetName     string `xml:"Party>PostalAddress>StreetName"`
	BuildingNumber string `xml:"Party>PostalAddress>BuildingNumber"`
	CityName       string `xml:"Party>PostalAddress>CityName"`
	PostalZone     string `xml:"Party>PostalAddress>PostalZone"`
	Country        string `xml:"Party>PostalAddress>Country>IdentificationCode"`
	CompanyID      string `xml:"Party>PartyTaxScheme>CompanyID"`
}

type line struct {
	Quantity struct {
		Value    string `xml:",chardata"`
		UnitCode string `xml:"unitCode,attr"`
	} `xml:"InvoicedQuantity"`
	UnitPrice     string `xml:"UnitPrice"`
	NetAmount     string `xml:"LineExtensionAmount"`
	NetAmountCurr string `xml:"LineExtensionAmountCurr"`
	TaxAmount     string `xml:"LineExtensionTaxAmount"`
	Percent       string `xml:"ClassifiedTaxCategory>Percent"`
	VATApplicable string `xml:"ClassifiedTaxCategory>VATApplicable"`
	Description   string `xml:"Item>Description"`
	Note          string `xml:"Note"`
}

type payment struct {
	Details *struct {
		PaymentDueDate string `xml:"PaymentDueDate"`
		ID             string `xml:"ID"`
		BankCode       string `xml:"BankCode"`
		VariableSymbol string `xml:"VariableSymbol"`
		IBAN           string `xml:"IBAN"`
		BIC            string `xml:"BIC"`
	} `xml:"Details"`
}

const pieceUnitCode = "C62"

var calendarDate = regexp.MustCompile(`^([0-9]{4}|[1-9][0-9]{4,})-([0-9]{2})-([0-9]{2})(Z|[+-]((0[0-9]|1[0-3]):[0-5][0-9]|14:00))?$`)

func Parse(raw []byte) (*country.ReceivedInvoice, bool) {
	if !bytes.Contains(bytes.ToLower(raw), []byte("isdoc")) {
		return nil, false
	}
	var doc document
	if err := xml.Unmarshal(raw, &doc); err != nil || doc.XMLName.Local != "Invoice" {
		return nil, false
	}

	sign, ok := signOf(documentTypeCode(strings.TrimSpace(doc.DocumentType)))
	if !ok {
		return nil, false
	}

	foreign := text(doc.ForeignCurrencyCode)
	currency := "CZK"
	if local := text(doc.LocalCurrencyCode); local != nil {
		currency = *local
	}
	inv := &country.ReceivedInvoice{
		Number:                text(doc.ID),
		IssuedOn:              day(doc.IssueDate),
		TaxableFulfillmentDue: day(doc.TaxPointDate),
		Currency:              currency,
		ExchangeRate:          num.MakeAmount(1, 0),
		VatApplicable:         strings.TrimSpace(doc.VATApplicable) == "true",
		Lines:                 make([]country.ReceivedLine, 0, len(doc.Lines)),
		Total:                 cmp.Or(number(doc.Gross), number(doc.PayableAmount)),
		VatTotal:              number(doc.TaxAmount),
	}
	opts := lineOptions{vatApplicable: inv.VatApplicable}
	if foreign != nil {
		inv.Currency, inv.Total = *foreign, cmp.Or(number(doc.GrossCurr), number(doc.PayableAmountCurr))
		inv.VatTotal = number(doc.TaxAmountCurr)
		opts.rate = doc.rate()
		inv.ExchangeRate = decimal.Zero()
		if opts.rate != nil {
			inv.ExchangeRate = compact(opts.rate.value().Rescale(decimal.RateScale))
		}
	}
	supplier := doc.Supplier
	if supplier == nil {
		supplier = doc.Seller
	}
	inv.Supplier = supplier.snapshot()
	for _, l := range doc.Lines {
		lineOpts := opts
		switch strings.TrimSpace(l.VATApplicable) {
		case "":
		case "true":
			if !inv.VatApplicable {
				return nil, false
			}
		case "false":
			lineOpts.vatApplicable = false
			if inv.VatApplicable && !orNumber(number(l.TaxAmount), 0).IsZero() {
				return nil, false
			}
		default:
			return nil, false
		}
		line, ok := l.documentLine(foreign != nil, lineOpts)
		line.OutsideVAT = inv.VatApplicable && !lineOpts.vatApplicable
		if !ok {
			return nil, false
		}
		line.Quantity = sign(line.Quantity)
		inv.Lines = append(inv.Lines, line)
	}
	inv.Total, inv.VatTotal = signed(inv.Total, sign), signed(inv.VatTotal, sign)
	for _, p := range doc.Payments {
		if p.Details == nil {
			continue
		}
		d := p.Details
		inv.DueOn, inv.PaymentReference, inv.IBAN, inv.SwiftBIC = day(d.PaymentDueDate), text(d.VariableSymbol), checked(strings.Join(strings.Fields(d.IBAN), ""), pay.IsIBAN), checked(d.BIC, pay.IsBIC)
		if account := text(d.ID); account != nil {
			if code := text(d.BankCode); code != nil {
				*account += "/" + *code
			}
			inv.BankAccountNumber = account
		}
		break
	}
	return inv, true
}

func signOf(t documentTypeCode) (func(num.Amount) num.Amount, bool) {
	switch t {
	case typeCreditNote, typePrepaymentCreditNote:
		return num.Amount.Negate, true
	case "", typeInvoice, typeDebitNote, typeProforma, typePrepayment, typeSimplified:
		return func(a num.Amount) num.Amount { return a }, true
	}
	return nil, false
}

func signed(a *num.Amount, sign func(num.Amount) num.Amount) *num.Amount {
	if a == nil {
		return nil
	}
	return new(sign(*a))
}

func (p *party) snapshot() *country.ReceivedParty {
	if p == nil || text(p.Name) == nil {
		return nil
	}
	street := strings.TrimSpace(strings.TrimSpace(p.StreetName) + " " + strings.TrimSpace(p.BuildingNumber))
	return &country.ReceivedParty{
		Name: *text(p.Name), RegistrationNo: text(p.ID), VatNo: text(p.CompanyID), Street: text(street),
		City: text(p.CityName), Zip: text(p.PostalZone), Country: text(p.Country),
	}
}

type exchangeRate struct{ quote, units num.Amount }

func (r exchangeRate) value() num.Amount { return decimal.Div(r.quote, r.units) }

func (r exchangeRate) foreign(a num.Amount) num.Amount {
	return decimal.Div(decimal.Mul(a, r.units), r.quote)
}

func (d document) rate() *exchangeRate {
	quote := number(d.CurrRate)
	if quote == nil || !quote.IsPositive() {
		return nil
	}
	units := number(d.RefCurrRate)
	if units == nil || !units.IsPositive() {
		one := num.MakeAmount(1, 0)
		units = &one
	}
	return &exchangeRate{*quote, *units}
}

type lineOptions struct {
	rate          *exchangeRate
	vatApplicable bool
}

func (l line) documentLine(foreign bool, opts lineOptions) (country.ReceivedLine, bool) {
	price := number(l.UnitPrice)
	quantity := orNumber(number(l.Quantity.Value), 1)
	net := number(l.NetAmount)
	if foreign {
		price, net = nil, number(l.NetAmountCurr)
		if net == nil {
			if opts.rate == nil {
				return country.ReceivedLine{}, false
			}
			if local := number(l.NetAmount); local != nil {
				net = new(opts.rate.foreign(*local))
			} else if local := number(l.UnitPrice); local != nil {
				price = new(unitPrice(opts.rate.foreign(*local)))
			}
		}
	}
	if net != nil && !quantity.IsZero() {
		amount := orNumber(price, 0)
		if price == nil || decimal.Mul(amount, quantity).Rescale(decimal.MoneyScale).Compare(*net) != 0 {
			price = new(unitPrice(decimal.Div(*net, quantity)))
		}
	}
	name := text(l.Description)
	if name == nil {
		name = text(l.Note)
	}
	unit := strings.TrimSpace(l.Quantity.UnitCode)
	if unit == pieceUnitCode {
		unit = ""
	}
	rate := orNumber(number(l.Percent), 0)

	if !opts.vatApplicable && orNumber(number(l.TaxAmount), 0).IsZero() {
		rate = num.MakeAmount(0, 0)
	}
	return country.ReceivedLine{
		Name: deref(name), Quantity: quantity, UnitName: unit,
		UnitPrice: orNumber(price, 0), VatRate: rate,
	}, true
}

func unitPrice(a num.Amount) num.Amount { return compact(a.Rescale(reports.UnitPriceScale)) }

func compact(a num.Amount) num.Amount {
	trimmed, err := num.AmountFromString(a.MinimalString())
	if err != nil {
		return a
	}
	return trimmed
}

func text(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}

func checked(s string, test rules.Test) *string {
	v := text(strings.ToUpper(s))
	if v == nil || !test.Check(*v) {
		return nil
	}
	return v
}

func number(s string) *num.Amount {
	d, err := num.AmountFromString(strings.TrimSpace(s))
	if err != nil {
		return nil
	}
	return &d
}

func day(s string) *cal.Date {
	s = strings.TrimSpace(s)
	if strings.Contains(s, "T") {
		for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05"} {
			if parsed, err := time.Parse(layout, s); err == nil && parsed.Year() > 0 {
				return new(cal.DateOf(parsed))
			}
		}
		return nil
	}
	m := calendarDate.FindStringSubmatch(s)
	if m == nil {
		return nil
	}
	year, err := strconv.Atoi(m[1])
	if err != nil || year == 0 {
		return nil
	}
	month, _ := strconv.Atoi(m[2])
	day, _ := strconv.Atoi(m[3])
	d := cal.NewDate(year, time.Month(month), day)
	if !d.IsValid() {
		return nil
	}
	return d
}

func orNumber(d *num.Amount, fallback int64) num.Amount {
	if d == nil {
		return num.MakeAmount(fallback, 0)
	}
	return *d
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
