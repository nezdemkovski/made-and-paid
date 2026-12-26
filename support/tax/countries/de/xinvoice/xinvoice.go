package xinvoice

import (
	"fmt"

	"github.com/invopop/gobl"
	goblxinvoice "github.com/invopop/gobl.de.xinvoice"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/tax"

	"app/support/tax/country"
	"app/support/tax/documents"
	"app/support/tax/peppol"
)

const (
	FormatXRechnung country.FormatKey = "xrechnung"
	FormatZUGFeRD   country.FormatKey = "zugferd"
	xmlContentType                    = "application/xml; charset=utf-8"
)

var (
	XRechnung = country.Format{
		Key: FormatXRechnung, Suffix: "-xrechnung.xml", ContentType: xmlContentType, Archive: "xrechnung.zip", BuyerReference: true,
		Write: writeOwned(goblxinvoice.FormatXRechnungUBL), Read: Read,
	}
	ZUGFeRD = country.Format{
		Key: FormatZUGFeRD, Suffix: ".pdf", ContentType: "application/pdf", EmbedInPDF: true,
		Write: writeOwned(goblxinvoice.FormatZUGFeRD), Read: Read,
	}
)

func writeOwned(format cbc.Key) country.FormatWriter {
	return func(inv *bill.Invoice, _ country.FormatOptions) (country.File, error) {
		if err := peppol.NormalizeCreditOwned(inv); err != nil {
			return country.File{}, &documents.RefusedError{Err: err}
		}
		exemptSmallBusiness(inv)
		identifiedByTaxNumber(inv.Supplier)
		addressedByEmail(inv.Supplier)
		addressedByEmail(inv.Customer)
		SetDeliveryOwned(inv, format == goblxinvoice.FormatXRechnungUBL)
		env, err := gobl.Envelop(inv)
		if err != nil {
			return country.File{}, &documents.RefusedError{Err: fmt.Errorf("xinvoice: envelope: %w", err)}
		}
		doc, err := goblxinvoice.Convert(env, format)
		if err != nil {
			return country.File{}, &documents.RefusedError{Err: err}
		}
		return country.File{ContentType: xmlContentType, Data: doc.Data}, nil
	}
}

func SetDeliveryOwned(inv *bill.Invoice, ubl bool) {
	if inv.Customer == nil {
		return
	}
	on := inv.OperationDate
	if on == nil {
		on = &inv.IssueDate
	}
	if !hasExportLine(inv) {
		receiver := org.Party{Name: inv.Customer.Name, Addresses: inv.Customer.Addresses}
		inv.Delivery = &bill.DeliveryDetails{Date: on, Receiver: &receiver}
		return
	}
	if ubl {
		if inv.Ordering == nil {
			inv.Ordering = new(bill.Ordering)
		}
		inv.Ordering.Period = &cal.Period{Start: on, End: on}
		inv.Delivery = nil
		return
	}
	inv.Delivery = &bill.DeliveryDetails{Date: on}
}

func hasExportLine(inv *bill.Invoice) bool {
	for _, line := range inv.Lines {
		if vat := line.Taxes.Get(tax.CategoryVAT); vat != nil && vat.Key == tax.KeyExport {
			return true
		}
	}
	return false
}

func identifiedByTaxNumber(p *org.Party) {
	if p == nil || (p.TaxID != nil && p.TaxID.Code != "") {
		return
	}
	var number *org.Identity
	for _, id := range p.Identities {
		if id.Scope == org.IdentityScopeLegal {
			return
		}
		if id.Scope == org.IdentityScopeTax {
			number = id
		}
	}
	if number != nil {
		p.Identities = append(p.Identities, &org.Identity{Code: number.Code})
	}
}

func addressedByEmail(p *org.Party) {
	if p == nil || len(p.Emails) == 0 {
		return
	}
	p.Inboxes = []*org.Inbox{{Email: p.Emails[0].Address}}
}

func exemptSmallBusiness(inv *bill.Invoice) {
	note := inv.Meta[country.MetaSmallBusiness]
	if note == "" {
		return
	}
	exempt := false
	for _, l := range inv.Lines {
		if l.Taxes.Get(tax.CategoryVAT) == nil {
			l.Taxes = append(l.Taxes, &tax.Combo{Category: tax.CategoryVAT, Key: tax.KeyExempt})
			exempt = true
		}
	}
	if !exempt {
		return
	}
	if inv.Tax == nil {
		inv.Tax = new(bill.Tax)
	}
	inv.Tax.Notes = append(inv.Tax.Notes, &tax.Note{Category: tax.CategoryVAT, Key: tax.KeyExempt, Text: note})
}
