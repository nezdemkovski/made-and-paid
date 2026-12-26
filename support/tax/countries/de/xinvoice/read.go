package xinvoice

import (
	"bytes"
	"context"
	"io"
	"slices"
	"strings"

	"github.com/invopop/gobl"
	goblxinvoice "github.com/invopop/gobl.de.xinvoice"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/tax"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

const maxEmbeddedXML = 16 << 20

var embeddedNames = []string{"factur-x.xml", "zugferd-invoice.xml", "xrechnung.xml"}

func Read(raw []byte) (*country.ReceivedInvoice, bool) {
	if bytes.HasPrefix(raw, []byte("%PDF")) {
		xml, ok := embedded(raw)
		if !ok {
			return nil, false
		}
		raw = xml
	}
	parsed, err := goblxinvoice.Parse(raw)
	if err != nil {
		return nil, false
	}
	return receivedInvoice(parsed.Envelope)
}

func receivedInvoice(env *gobl.Envelope) (*country.ReceivedInvoice, bool) {
	inv, ok := env.Extract().(*bill.Invoice)
	if !ok {
		return nil, false
	}
	out := &country.ReceivedInvoice{
		Number:                text(strings.Trim(inv.Series.String()+"-"+inv.Code.String(), "-")),
		IssuedOn:              &inv.IssueDate,
		TaxableFulfillmentDue: inv.OperationDate,
		Currency:              inv.Currency.String(),
		ExchangeRate:          num.MakeAmount(1, 0),
		Supplier:              received(inv.Supplier),
		Lines:                 make([]country.ReceivedLine, 0, len(inv.Lines)),
	}
	if out.TaxableFulfillmentDue == nil && inv.Delivery != nil {
		out.TaxableFulfillmentDue = inv.Delivery.Date
	}
	if out.TaxableFulfillmentDue == nil && inv.Ordering != nil && inv.Ordering.Period != nil {
		period := inv.Ordering.Period
		if period.Start != nil && period.End != nil && *period.Start == *period.End {
			out.TaxableFulfillmentDue = period.Start
		}
	}
	credit := inv.GetType().Has(bill.InvoiceTypeCreditNote)
	if inv.Currency != currency.EUR {
		out.ExchangeRate = decimal.Zero()
	}
	if t := inv.Totals; t != nil {
		total, vat := t.TotalWithTax, t.Tax
		if credit {
			total, vat = total.Negate(), vat.Negate()
		}
		out.Total, out.VatTotal = &total, &vat
		out.VatApplicable = !t.Tax.IsZero()
	}
	if p := inv.Payment; p != nil {
		if p.Terms != nil && len(p.Terms.DueDates) > 0 {
			out.DueOn = p.Terms.DueDates[0].Date
		}
		if i := p.Instructions; i != nil {
			out.PaymentReference = text(i.Ref.String())
			if len(i.CreditTransfer) > 0 {
				ct := i.CreditTransfer[0]
				out.IBAN, out.SwiftBIC, out.BankAccountNumber = text(ct.IBAN.String()), text(ct.BIC.String()), text(ct.Number.String())
			}
		}
	}
	for _, l := range inv.Lines {
		line := receivedLine(l)
		if credit {
			line.Quantity = line.Quantity.Negate()
		}
		out.Lines = append(out.Lines, line)
	}
	return out, true
}

func embedded(pdf []byte) ([]byte, bool) {
	conf := model.NewDefaultConfiguration()
	conf.ValidationMode = model.ValidationRelaxed
	attachments, err := api.ExtractAttachmentsRaw(context.Background(), bytes.NewReader(pdf), "", nil, conf)
	if err != nil {
		return nil, false
	}
	for _, a := range attachments {
		if slices.Contains(embeddedNames, strings.ToLower(a.FileName)) {
			xml, err := io.ReadAll(io.LimitReader(a.Reader, maxEmbeddedXML+1))
			if err != nil || len(xml) > maxEmbeddedXML {
				return nil, false
			}
			return xml, true
		}
	}
	return nil, false
}

func received(p *org.Party) *country.ReceivedParty {
	if p == nil || strings.TrimSpace(p.Name) == "" {
		return nil
	}
	party := &country.ReceivedParty{Name: p.Name}
	if p.TaxID != nil && p.TaxID.Code != "" {
		party.VatNo = text(p.TaxID.Country.String() + p.TaxID.Code.String())
	}
	if len(p.Addresses) > 0 {
		a := p.Addresses[0]
		party.Street = text(strings.TrimSpace(a.Street + " " + a.Number))
		party.City, party.Zip, party.Country = text(a.Locality), text(a.Code.String()), text(a.Country.String())
	}
	return party
}

func receivedLine(l *bill.Line) country.ReceivedLine {
	line := country.ReceivedLine{Quantity: l.Quantity, VatRate: num.MakeAmount(0, 0)}
	if l.Item != nil {
		line.Name = l.Item.Name
		if l.Item.Unit != org.UnitOne {
			line.UnitName = l.Item.Unit.String()
		}
		if l.Item.Price != nil {
			line.UnitPrice = *l.Item.Price
		}
	}
	if vat := l.Taxes.Get(tax.CategoryVAT); vat != nil && vat.Percent != nil {
		line.VatRate = vat.Percent.Amount()
	}
	return line
}

func text(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}
