package isdoc

import (
	"encoding/xml"
	"fmt"
	"strings"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/pay"
	"github.com/invopop/gobl/tax"
	"github.com/invopop/gobl/uuid"

	"app/support/tax/countries/cz/localcurrency"
	"app/support/tax/country"
	"app/support/tax/decimal"
	"app/support/tax/documents"
	"app/support/tax/reports"
)

const (
	issuingSystem            = "Made & Paid"
	IdentityTypeICO cbc.Code = "ICO"
	taxSchemeVAT             = "VAT"
)

type documentTypeCode string

const (
	typeInvoice              documentTypeCode = "1"
	typeCreditNote           documentTypeCode = "2"
	typeDebitNote            documentTypeCode = "3"
	typeProforma             documentTypeCode = "4"
	typePrepayment           documentTypeCode = "5"
	typePrepaymentCreditNote documentTypeCode = "6"
	typeSimplified           documentTypeCode = "7"
)

type meansCode string

const (
	meansCash     meansCode = "10"
	meansTransfer meansCode = "42"
)

type calculationMethod string

const (
	methodFromNet   calculationMethod = "0"
	methodFromGross calculationMethod = "1"
)

type writer struct{ b strings.Builder }

func (w *writer) el(name, value string) {
	w.b.WriteString("<" + name + ">")
	_ = xml.EscapeText(&w.b, []byte(value))
	w.b.WriteString("</" + name + ">\n")
}

func (w *writer) open(name string)  { w.b.WriteString("<" + name + ">\n") }
func (w *writer) close(name string) { w.b.WriteString("</" + name + ">\n") }

func money(a num.Amount, code currency.Code) string {
	return decimal.NewMoney(a).In(code).Round().String()
}

func linePrice(a num.Amount, code currency.Code) string {
	minimum := decimal.NewMoney(a).In(code).Scale()
	a = a.Rescale(reports.UnitPriceScale)
	for a.Exp() > minimum && a.Value()%10 == 0 {
		a = a.Rescale(a.Exp() - 1)
	}
	return a.String()
}

func documentType(inv *bill.Invoice) documentTypeCode {
	switch inv.Type {
	case bill.InvoiceTypeCreditNote:
		return typeCreditNote
	case bill.InvoiceTypeDebitNote:
		return typeDebitNote
	case bill.InvoiceTypeProforma:
		return typeProforma
	}
	if inv.HasTags(tax.TagPrepayment) {
		return typePrepayment
	}
	return typeInvoice
}

func registration(p *org.Party) string {
	ico := ""
	for _, id := range p.Identities {
		if id.Type == IdentityTypeICO || id.Scope == org.IdentityScopeLegal {
			ico = id.Code.String()
		}
	}
	return ico
}
func (w *writer) party(p *org.Party) {
	w.open("Party")
	ico := registration(p)
	w.open("PartyIdentification")
	w.el("ID", ico)
	w.close("PartyIdentification")
	w.open("PartyName")
	w.el("Name", p.Name)
	w.close("PartyName")
	addr := new(org.Address)
	if len(p.Addresses) > 0 {
		addr = p.Addresses[0]
	}
	country := addr.Country.String()
	if country == "" && p.TaxID != nil {
		country = p.TaxID.Country.String()
	}
	w.open("PostalAddress")
	w.el("StreetName", addr.Street)
	w.el("BuildingNumber", addr.Number)
	w.el("CityName", addr.Locality)
	w.el("PostalZone", addr.Code.String())
	w.b.WriteString("<Country>")
	w.el("IdentificationCode", country)
	w.el("Name", "")
	w.b.WriteString("</Country>\n")
	w.close("PostalAddress")
	if p.TaxID != nil && p.TaxID.Code != "" {
		w.open("PartyTaxScheme")
		w.el("CompanyID", p.TaxID.Country.String()+p.TaxID.Code.String())
		w.el("TaxScheme", taxSchemeVAT)
		w.close("PartyTaxScheme")
	}
	w.close("Party")
}

type Options struct {
	UUID      uuid.UUID
	Invoice   *bill.Invoice
	UnitNames []string
	UnitName  func(cbc.Key) (string, bool)
	Advances  []country.Advance
}

func (o Options) unitCode(i int, l *bill.Line) string {
	if i < len(o.UnitNames) {
		if name := strings.TrimSpace(o.UnitNames[i]); name != "" {
			return name
		}
	}
	if o.UnitName == nil || l.Item == nil || l.Item.Unit == "" {
		return ""
	}
	if name, ok := o.UnitName(l.Item.Unit); ok {
		return name
	}
	return ""
}

func Write(opts Options) ([]byte, error) {
	inv := opts.Invoice
	lines, err := documents.NetLines(inv)
	if err != nil {
		return nil, fmt.Errorf("isdoc: %w", err)
	}
	zero := decimal.Zero()
	payment := inv.Payment
	vatApplicable := false
	for _, l := range inv.Lines {
		if l.Taxes.Get(tax.CategoryVAT) != nil {
			vatApplicable = true
		}
	}
	gross := inv.Tax != nil && inv.Tax.PricesInclude != ""
	localCode := inv.Currency
	if local := inv.RegimeDef(); local != nil {
		localCode = local.Currency
	}
	typ := documentType(inv)
	reverseSigns := typ == typeCreditNote && inv.Totals.TotalWithTax.Compare(zero) < 0
	amounts, err := documentMoney(inv, localCode, opts.Advances, reverseSigns)
	if err != nil {
		return nil, err
	}
	w := new(writer)
	w.b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	w.b.WriteString(`<Invoice xmlns="http://isdoc.cz/namespace/2013" version="6.0.2">` + "\n")
	w.el("DocumentType", string(typ))
	w.el("ID", inv.Code.String())
	id := opts.UUID
	if id.IsZero() {
		id = inv.UUID
	}
	if id.IsZero() {
		supplier := ""
		if inv.Supplier.TaxID != nil && inv.Supplier.TaxID.Code != "" {
			supplier = inv.Supplier.TaxID.String()
		} else if reg := registration(inv.Supplier); reg != "" {
			supplier = "registration/" + reg
		}
		if supplier == "" || inv.Code == "" {
			id = uuid.V4()
		} else {
			id = country.DocumentUUID(fmt.Sprintf("made-and-paid/isdoc/%s/%s/%s", supplier, inv.IssueDate, inv.Code))
		}
	}
	w.el("UUID", strings.ToUpper(id.String()))
	w.el("IssuingSystem", issuingSystem)
	w.el("IssueDate", inv.IssueDate.String())
	if inv.OperationDate != nil {
		w.el("TaxPointDate", inv.OperationDate.String())
	}
	w.el("VATApplicable", fmt.Sprint(vatApplicable))
	w.el("ElectronicPossibilityAgreementReference", "")
	note := ""
	for _, n := range inv.Notes {
		if n.Key == org.NoteKeyGeneral {
			note = n.Text
		}
	}
	w.el("Note", note)
	w.el("LocalCurrencyCode", localCode.String())
	rate := num.MakeAmount(1, 0)
	if amounts.foreign {
		w.el("ForeignCurrencyCode", inv.Currency.String())
		for _, r := range inv.ExchangeRates {
			if r.From == inv.Currency && r.To == localCode {
				rate = r.Amount
			}
		}
	}
	w.el("CurrRate", rate.String())
	w.el("RefCurrRate", "1")

	w.open("AccountingSupplierParty")
	w.party(inv.Supplier)
	w.close("AccountingSupplierParty")
	w.open("AccountingCustomerParty")
	customer := inv.Customer
	if customer == nil {
		customer = &org.Party{}
	}
	w.party(customer)
	w.close("AccountingCustomerParty")
	if inv.Ordering != nil && inv.Ordering.Code != "" {
		order := inv.Ordering.Code.String()
		w.open("OrderReferences")
		w.open("OrderReference")

		w.el("SalesOrderID", order)
		w.el("ExternalOrderID", order)
		w.close("OrderReference")
		w.close("OrderReferences")
	}

	if len(inv.Preceding) > 0 && (typ == typeCreditNote || typ == typeDebitNote) {
		w.open("OriginalDocumentReferences")
		for _, original := range inv.Preceding {
			w.open("OriginalDocumentReference")
			w.el("ID", original.Code.String())
			if original.IssueDate != nil {
				w.el("IssueDate", original.IssueDate.String())
			}
			w.close("OriginalDocumentReference")
		}
		w.close("OriginalDocumentReferences")
	}

	w.open("InvoiceLines")
	for i, l := range inv.Lines {
		n := lines[i]
		total := n.Total
		percent := "0"
		vat := l.Taxes.Get(tax.CategoryVAT)
		if vat != nil && vat.Percent != nil {
			percent = vat.Percent.Amount().MinimalString()
		}
		unitPriceWithTax := zero
		if !l.Quantity.IsZero() {
			unitPriceWithTax = decimal.Div(total, l.Quantity)
		}
		quantity, unitPrice := l.Quantity, n.Price
		if reverseSigns {
			if unitPrice.Compare(zero) < 0 {
				unitPrice, unitPriceWithTax = unitPrice.Negate(), unitPriceWithTax.Negate()
			} else {
				quantity = quantity.Negate()
			}
		}
		method := methodFromNet
		if gross {
			method = methodFromGross
		}
		w.open("InvoiceLine")
		w.el("ID", fmt.Sprint(i+1))
		w.b.WriteString(`<InvoicedQuantity unitCode="`)
		_ = xml.EscapeText(&w.b, []byte(opts.unitCode(i, l)))
		w.b.WriteString(`">` + quantity.String() + "</InvoicedQuantity>\n")
		net, inclusive := amounts.pair(n.Sum), amounts.pair(total)
		if amounts.foreign && gross && vat != nil && vat.Percent != nil {
			net.local = decimal.Sub(inclusive.local, localcurrency.GrossVAT(inclusive.local, *vat.Percent, localCode))
		}
		amounts.write(w, "LineExtensionAmount", net, false)
		amounts.write(w, "LineExtensionAmountTaxInclusive", inclusive, false)
		lineTax := decimal.Sub(inclusive.local, net.local)
		if reverseSigns {
			lineTax = lineTax.Negate()
		}
		w.el("LineExtensionTaxAmount", money(lineTax, localCode))
		unit := func(a num.Amount) string {
			if amounts.foreign {
				a = reports.LocalUnitPrice(reports.Conversion{Amount: a, Rate: rate}).Amount
			}
			return linePrice(a, localCode)
		}
		w.el("UnitPrice", unit(unitPrice))
		w.el("UnitPriceTaxInclusive", unit(unitPriceWithTax))

		w.b.WriteString("<ClassifiedTaxCategory>")
		w.el("Percent", percent)
		w.el("VATCalculationMethod", string(method))
		if vat == nil {
			w.el("VATApplicable", "false")
		}
		w.b.WriteString("</ClassifiedTaxCategory>\n")
		w.b.WriteString("<Item>")
		w.el("Description", l.Item.Name)
		w.b.WriteString("</Item>\n")
		w.close("InvoiceLine")
	}
	w.close("InvoiceLines")
	amounts.writeDeposits(w, false)
	amounts.writeDeposits(w, true)
	payable := amounts.writeTotals(w)

	code, ref := meansTransfer, ""
	var dues []*pay.DueDate
	transfer := new(pay.CreditTransfer)
	if payment != nil {
		if in := payment.Instructions; in != nil {
			if in.Key == pay.MeansKeyCash {
				code = meansCash
			}
			ref = in.Ref.String()
			if len(in.CreditTransfer) > 0 {
				transfer = in.CreditTransfer[0]
			}
		}
		if payment.Terms != nil {
			dues = payment.Terms.DueDates
		}
	}
	if len(dues) > 0 && !payable.local.IsZero() && (len(dues) > 1 || dues[0] != nil && dues[0].Date != nil) {
		w.open("PaymentMeans")
		remaining := payable
		for i, due := range dues {
			paid := remaining.local
			if len(dues) > 1 {
				if due == nil || due.Date == nil || due.Amount == nil || due.Currency != "" && due.Currency != inv.Currency {
					return nil, fmt.Errorf("isdoc: incomplete instalment %d", i+1)
				}
				remaining.document = decimal.Sub(remaining.document, *due.Amount)
				if i == len(dues)-1 {
					if !remaining.document.IsZero() {
						return nil, fmt.Errorf("isdoc: instalments do not match payable amount")
					}
				} else {
					paid = decimal.ProportionAt(decimal.Share{Amount: payable.local, Part: *due.Amount, Total: payable.document}, payable.local.Exp())
					remaining.local = decimal.Sub(remaining.local, paid)
				}
			}
			w.open("Payment")
			if reverseSigns {
				paid = paid.Negate()
			}
			w.el("PaidAmount", money(paid, localCode))
			w.el("PaymentMeansCode", string(code))
			w.open("Details")
			w.el("PaymentDueDate", due.Date.String())
			w.el("ID", transfer.Number.String())
			w.el("BankCode", transfer.Clearing.String())
			w.el("Name", "")
			w.el("IBAN", transfer.IBAN.String())
			w.el("BIC", transfer.BIC.String())
			w.el("VariableSymbol", ref)
			w.close("Details")
			w.close("Payment")
		}
		w.close("PaymentMeans")
	}
	w.b.WriteString("</Invoice>\n")
	return []byte(w.b.String()), nil
}
