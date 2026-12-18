package isdoc

import (
	"bytes"
	"cmp"
	"encoding/xml"
	"regexp"
	"strings"
	"time"

	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/pay"
	"github.com/invopop/gobl/rules"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

type document struct {
	XMLName             xml.Name
	ID                  string    `xml:"ID"`
	IssueDate           string    `xml:"IssueDate"`
	TaxPointDate        string    `xml:"TaxPointDate"`
	VATApplicable       string    `xml:"VATApplicable"`
	LocalCurrencyCode   string    `xml:"LocalCurrencyCode"`
	ForeignCurrencyCode string    `xml:"ForeignCurrencyCode"`
	CurrRate            string    `xml:"CurrRate"`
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
	UnitPriceCurr string `xml:"UnitPriceCurr"`
	NetAmount     string `xml:"LineExtensionAmount"`
	NetAmountCurr string `xml:"LineExtensionAmountCurr"`
	TaxAmount     string `xml:"LineExtensionTaxAmount"`
	TaxAmountCurr string `xml:"LineExtensionTaxAmountCurr"`
	Percent       string `xml:"ClassifiedTaxCategory>Percent"`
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

var datePrefix = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}`)

func Parse(raw []byte) (*country.ReceivedInvoice, bool) {
	if !bytes.Contains(bytes.ToLower(raw), []byte("isdoc")) {
		return nil, false
	}
	var doc document
	if err := xml.Unmarshal(raw, &doc); err != nil || doc.XMLName.Local != "Invoice" {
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
	if foreign != nil {
		inv.Currency, inv.Total = *foreign, cmp.Or(number(doc.GrossCurr), number(doc.PayableAmountCurr))
		inv.VatTotal = number(doc.TaxAmountCurr)
		inv.ExchangeRate = decimal.Zero()
		if rate := number(doc.CurrRate); rate != nil {
			inv.ExchangeRate = *rate
		}
	}
	supplier := doc.Supplier
	if supplier == nil {
		supplier = doc.Seller
	}
	inv.Supplier = supplier.snapshot()
	for _, l := range doc.Lines {
		inv.Lines = append(inv.Lines, l.documentLine(lineOptions{foreign: foreign != nil, vatApplicable: inv.VatApplicable}))
	}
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

type lineOptions struct {
	foreign       bool
	vatApplicable bool
}

func (l line) documentLine(opts lineOptions) country.ReceivedLine {
	price := number(l.UnitPrice)
	if curr := number(l.UnitPriceCurr); opts.foreign && curr != nil {
		price = curr
	}
	quantity := orNumber(number(l.Quantity.Value), 1)
	net := number(l.NetAmount)
	if opts.foreign {
		net = number(l.NetAmountCurr)
	}
	if net != nil && !quantity.IsZero() {

		amount := orNumber(price, 0)
		if decimal.Mul(amount, quantity).Rescale(decimal.MoneyScale).Compare(*net) != 0 {
			unitPrice := decimal.Div(*net, quantity)
			price = &unitPrice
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

	if !opts.vatApplicable && orNumber(number(l.TaxAmount), 0).IsZero() && orNumber(number(l.TaxAmountCurr), 0).IsZero() {
		rate = num.MakeAmount(0, 0)
	}
	return country.ReceivedLine{
		Name: deref(name), Quantity: quantity, UnitName: unit,
		UnitPrice: orNumber(price, 0), VatRate: rate,
	}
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
	m := datePrefix.FindString(strings.TrimSpace(s))
	if m == "" {
		return nil
	}
	parsed, err := time.Parse(time.DateOnly, m)
	if err != nil {
		return nil
	}
	d := cal.DateOf(parsed)
	return &d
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
