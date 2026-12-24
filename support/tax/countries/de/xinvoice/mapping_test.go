package xinvoice

import (
	"testing"

	"github.com/invopop/gobl"
	goblxinvoice "github.com/invopop/gobl.de.xinvoice"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/tax"

	"app/support/tax/country"
)

func TestReceivedInvoiceRejectsOtherEnvelopeDocuments(t *testing.T) {
	env, err := gobl.Envelop(&org.Party{Name: "Supplier"})
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := receivedInvoice(env); ok || got != nil {
		t.Fatalf("imported a party as an invoice: %+v", got)
	}
}

func TestExportDeliveryUsesTheTaxPointWithoutABuyerAddress(t *testing.T) {
	on := cal.MakeDate(2026, 11, 30)
	inv := &bill.Invoice{
		IssueDate:     cal.MakeDate(2026, 12, 1),
		OperationDate: &on,
		Customer:      &org.Party{Name: "Buyer"},
		Lines:         []*bill.Line{{Taxes: tax.Set{{Category: tax.CategoryVAT, Key: tax.KeyExport}}}},
	}
	deliveredOnTheTaxPoint(inv, goblxinvoice.FormatZUGFeRD)
	if d := inv.Delivery; d == nil || d.Receiver != nil || d.Date == nil || *d.Date != on {
		t.Fatalf("export delivery: %+v", d)
	}
	deliveredOnTheTaxPoint(inv, goblxinvoice.FormatXRechnungUBL)
	if inv.Delivery != nil || inv.Ordering == nil || inv.Ordering.Period == nil {
		t.Fatalf("expected only an invoice period: %+v", inv)
	}
	if p := inv.Ordering.Period; p.Start == nil || p.End == nil || *p.Start != on || *p.End != on {
		t.Fatalf("wrong export period: %+v", p)
	}
}

func TestSupplierTaxNumberOnlyFillsAMissingLegalIdentifier(t *testing.T) {
	number := &org.Identity{Scope: org.IdentityScopeTax, Code: "12345678901"}
	party := &org.Party{Identities: []*org.Identity{number}}
	identifiedByTaxNumber(party)
	if ids := party.Identities; len(ids) != 2 || ids[0] != number || ids[1].Code != number.Code || ids[1].Scope != "" || number.Scope != org.IdentityScopeTax {
		t.Fatalf("tax number fallback: %+v", ids)
	}
	legal := &org.Identity{Scope: org.IdentityScopeLegal, Code: "HRB1234"}
	party.Identities = []*org.Identity{number, legal}
	identifiedByTaxNumber(party)
	if ids := party.Identities; len(ids) != 2 || ids[1] != legal || legal.Code != "HRB1234" {
		t.Fatalf("overrode legal identifier: %+v", ids)
	}
}

func TestMissingPartiesDoNotCreateDeliveryOrSupplierRecords(t *testing.T) {
	inv := &bill.Invoice{IssueDate: cal.MakeDate(2026, 12, 1)}
	deliveredOnTheTaxPoint(inv, goblxinvoice.FormatZUGFeRD)
	if inv.Delivery != nil || inv.Ordering != nil {
		t.Fatalf("delivery without a buyer: %+v", inv)
	}
	if got := received(&org.Party{Name: "  ", TaxID: &tax.Identity{Code: "111111125"}}); got != nil {
		t.Fatalf("imported a nameless supplier: %+v", got)
	}
}

func TestExplicitVATDoesNotGainASmallBusinessExemptionNote(t *testing.T) {
	inv := &bill.Invoice{
		Meta:  cbc.Meta{country.MetaSmallBusiness: "Exemption"},
		Lines: []*bill.Line{{Taxes: tax.Set{{Category: tax.CategoryVAT, Key: tax.KeyStandard}}}},
	}
	exemptSmallBusiness(inv)
	if inv.Tax != nil && len(inv.Tax.Notes) > 0 {
		t.Fatalf("unexpected exemption notes: %+v", inv.Tax.Notes)
	}
	if taxes := inv.Lines[0].Taxes; len(taxes) != 1 || taxes[0].Key != tax.KeyStandard {
		t.Fatalf("changed explicit VAT: %+v", taxes)
	}
}
