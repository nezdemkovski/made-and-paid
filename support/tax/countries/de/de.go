package de

import (
	"github.com/invopop/gobl/l10n"

	"app/models"
	"app/support/tax/countries/de/xinvoice"
	"app/support/tax/country"
)

const code = l10n.DE

type Germany struct{}

var (
	_ country.MonthlyExchangeRates = Germany{}
	_ country.Formats              = Germany{}
	_ country.Faults               = Germany{}
	_ country.MissingTaxNumber     = Germany{}
)

var (
	taxNumberRequired = country.Fault{Field: "supplier_tax_number", Code: "SUPPLIER_TAX_NUMBER_REQUIRED", Context: "vat_id", EInvoiceOnly: true}
	supplierContact   = country.Fault{Field: "supplier_contact", Code: "SUPPLIER_CONTACT_REQUIRED"}
	clientEmail       = country.Fault{Field: "client_email", Code: "CONTACT_EMAIL_REQUIRED"}
	buyerReference    = country.Fault{Field: "order_number", Code: "DOCUMENT_BUYER_REFERENCE_REQUIRED"}
)

func Register(r *country.Registry) {
	r.Register(Germany{})
}

func (Germany) Code() string { return code.String() }

func (Germany) AnnualTurnoverRule() country.AnnualTurnoverRule {
	return country.GermanSmallBusiness
}

func (Germany) AccountingReports() []country.AccountingReport {
	return []country.AccountingReport{country.GermanVATWorksheet, country.DATEV, country.GermanCashLedger}
}

func (Germany) Profile() country.Profile {
	return country.Profile{
		Invoice: country.InvoiceRules{ReportGoodsDestination: true, PrintCorrectionReference: true, DefaultSupplyToIssueDate: true},
		Capabilities: country.Capabilities{
			DocumentArchive: true, IBANBankLookup: true,
			EUPurchaseClassification: true, VATDeduction: true,
			SmallBusinessExemption: true, TurnoverExclusion: true,
		},
		Defaults: country.Defaults{DocumentLanguage: string(models.LanguageGerman)},
	}
}

func (Germany) IssuedSupplyNote(d country.VATDocument) country.SupplyNote {
	if d.ReverseCharge {
		return country.SupplyNoteReverseCharge
	}
	if d.MixedZeroTreatment {
		return country.SupplyNoteExemptMixedGoods
	}
	switch d.ZeroTreatment {
	case country.VATIntraCommunity:
		return country.SupplyNoteExemptEUGoods
	case country.VATExport:
		return country.SupplyNoteExemptExportGoods
	default:
		return country.SupplyNoteNone
	}
}

func (Germany) Formats() []country.Format {
	return []country.Format{xinvoice.XRechnung, xinvoice.ZUGFeRD}
}

func (Germany) MissingTaxNumber() country.Fault { return taxNumberRequired }

func (Germany) Faults() map[string]country.Fault {
	return map[string]country.Fault{
		"GOBL-DE-BILL-INVOICE-01":           taxNumberRequired,
		"GOBL-DE-ORG-IDENTITY-01":           {Field: "supplier_tax_number", Code: "SUPPLIER_TAX_NUMBER_INVALID"},
		"GOBL-DE-XRECHNUNG-BILL-INVOICE-04": supplierContact,
		"GOBL-DE-XRECHNUNG-BILL-INVOICE-08": supplierContact,
		"GOBL-DE-XRECHNUNG-BILL-INVOICE-09": supplierContact,
		"GOBL-DE-XRECHNUNG-BILL-INVOICE-10": supplierContact,
		"GOBL-DE-XRECHNUNG-BILL-INVOICE-15": clientEmail,
		"GOBL-DE-XRECHNUNG-BILL-INVOICE-29": buyerReference,
		"GOBL-DE-XRECHNUNG-BILL-INVOICE-30": buyerReference,
		"GOBL-DE-XRECHNUNG-BILL-INVOICE-05": country.FaultSupplierAddress,
		"GOBL-DE-XRECHNUNG-BILL-INVOICE-06": country.FaultSupplierAddress,
		"GOBL-DE-XRECHNUNG-BILL-INVOICE-07": country.FaultSupplierAddress,
		"GOBL-DE-XRECHNUNG-BILL-INVOICE-12": country.FaultClientAddress,
		"GOBL-DE-XRECHNUNG-BILL-INVOICE-13": country.FaultClientAddress,
		"GOBL-DE-XRECHNUNG-BILL-INVOICE-14": country.FaultClientAddress,
		"GOBL-DE-XRECHNUNG-BILL-INVOICE-25": country.FaultClientAddress,
		"GOBL-DE-XRECHNUNG-BILL-INVOICE-26": country.FaultClientAddress,
		"GOBL-DE-XRECHNUNG-BILL-INVOICE-27": country.FaultClientAddress,
		"GOBL-DE-XRECHNUNG-BILL-INVOICE-28": country.FaultClientAddress,
	}
}
