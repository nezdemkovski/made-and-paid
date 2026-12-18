package documents

import (
	"fmt"

	"go.laravel.com/date"

	"app/models"
)

type Texts struct {
	Draft                  string
	Invoice                string
	Proforma               string
	TaxDocument            string
	Correction             string
	Estimate               string
	Quote                  string
	ValidUntil             string
	Supplier               string
	Customer               string
	RegNo                  string
	VatNo                  string
	LocalTaxID             string
	NotVatPayer            string
	BankAccount            string
	IBAN                   string
	Swift                  string
	PaymentReference       string
	PaymentReferencePhrase string
	PaymentMethod          string
	IssuedOn               string
	DueOn                  string
	TaxableOn              string
	OrderNumber            string
	Price                  string
	Item                   string
	Quantity               string
	UnitPrice              string
	VatRate                string
	Base                   string
	Vat                    string
	Total                  string
	Rounding               string
	QR                     string
	AlreadyPaid            string
	ProformaNote           string
	ReverseCharge          string
	InCurrency             string
	TaxDocumentLine        string
	Advances               string
	AdvanceProforma        string
	AdvanceTaxDocument     string
	Deposit                string
	Deposits               string
	PaidSoFar              string
	PaymentReceivedOn      string
	Payable                string
	CorrectionReason       string
	Discount               string
	Methods                map[models.PaymentMethod]string
	AmountDue              string
	Rate                   string
	Signature              string
	SupplierTitles         map[models.SupplierTitle]string
}

var czech = Texts{
	Draft:                  "Koncept",
	Invoice:                "Faktura",
	Proforma:               "Zálohová faktura",
	Estimate:               "Nabídka",
	Quote:                  "Nabídka",
	ValidUntil:             "Platí do",
	TaxDocument:            "Daňový doklad k přijaté platbě",
	Correction:             "Opravný daňový doklad",
	Supplier:               "Dodavatel",
	Customer:               "Odběratel",
	RegNo:                  "IČO",
	VatNo:                  "DIČ",
	LocalTaxID:             "Místní daňové číslo",
	NotVatPayer:            "Neplátce DPH",
	BankAccount:            "Bankovní účet",
	IBAN:                   "IBAN",
	Swift:                  "SWIFT",
	PaymentReference:       "Variabilní symbol",
	PaymentReferencePhrase: " s VS %s",
	PaymentMethod:          "Způsob platby",
	IssuedOn:               "Datum vystavení",
	DueOn:                  "Datum splatnosti",
	TaxableOn:              "Datum zdan. plnění",
	OrderNumber:            "Číslo objednávky",
	Price:                  "Cena",
	Item:                   "Položka",
	Quantity:               "Počet",
	UnitPrice:              "Cena za MJ",
	VatRate:                "DPH",
	Base:                   "Základ",
	Vat:                    "DPH",
	Total:                  "Celkem",
	Rounding:               "Zaokrouhlení",
	QR:                     "QR Platba",
	AlreadyPaid:            "Neplaťte, již uhrazeno",
	ProformaNote:           "Toto není daňový doklad.",
	ReverseCharge:          "Faktura je v režimu přenesené daňové povinnosti. Daň odvede zákazník.",
	InCurrency:             "v",
	TaxDocumentLine:        "Daňový doklad k přijaté platbě ze dne %s%s pro zálohovou fakturu č. %s.",
	Advances:               "Zaplacené zálohy",
	AdvanceProforma:        "Zálohová faktura %s",
	AdvanceTaxDocument:     "Daňový doklad %s ze dne %s%s",
	Deposit:                "Záloha",
	Deposits:               "Zálohy",
	PaidSoFar:              "Uhrazeno",
	PaymentReceivedOn:      "Datum přijetí platby",
	Payable:                "Celkem k úhradě",
	CorrectionReason:       "Důvod opravy",
	Discount:               "Sleva",
	Methods: map[models.PaymentMethod]string{
		models.PaymentMethodBank: "Převodem", models.PaymentMethodCard: "Kartou",
		models.PaymentMethodCash: "Hotově", models.PaymentMethodCOD: "Dobírka",
	},
	AmountDue: "Částka k úhradě",
	Rate:      "kurz",
	Signature: "Razítko a podpis",
	SupplierTitles: map[models.SupplierTitle]string{
		models.SupplierTitleThanks: "Díky!", models.SupplierTitleThankYou: "Děkujeme", models.SupplierTitleSupplier: "Dodavatel",
	},
}

var slovak = func() Texts {
	t := czech
	t.VatNo = "IČ DPH"
	t.PaymentReference = "Variabilný symbol"
	t.QR = "QR platba"
	t.LocalTaxID = "DIČ"
	t.Invoice = "Faktúra"
	t.Proforma = "Zálohová faktúra"
	t.Estimate = "Ponuka"
	t.Quote = "Ponuka"
	t.TaxDocument = "Daňový doklad k prijatej platbe"
	t.Supplier = "Dodávateľ"
	t.Customer = "Odberateľ"
	t.NotVatPayer = "Neplatiteľ DPH"
	t.BankAccount = "Bankový účet"
	t.PaymentMethod = "Spôsob platby"
	t.IssuedOn = "Dátum vystavenia"
	t.DueOn = "Dátum splatnosti"
	t.TaxableOn = "Dátum dodania"
	t.Total = "Celkom"
	t.Rounding = "Zaokrúhlenie"
	t.AlreadyPaid = "Neplaťte, už uhradené"
	t.ProformaNote = "Toto nie je daňový doklad."
	t.ReverseCharge = "Prenesenie daňovej povinnosti. Daň odvedie zákazník."
	t.TaxDocumentLine = "Daňový doklad k prijatej platbe zo dňa %s%s k zálohovej faktúre č. %s."
	t.Advances = "Zaplatené zálohy"
	t.AdvanceProforma = "Zálohová faktúra %s"
	t.AdvanceTaxDocument = "Daňový doklad %s zo dňa %s%s"
	t.Deposit = "Záloha"
	t.Deposits = "Zálohy"
	t.PaidSoFar = "Uhradené"
	t.PaymentReceivedOn = "Dátum prijatia platby"
	t.Payable = "Celkom k úhrade"
	t.CorrectionReason = "Dôvod opravy"
	t.Discount = "Zľava"
	t.Methods = map[models.PaymentMethod]string{
		models.PaymentMethodBank: "Prevodom", models.PaymentMethodCard: "Kartou",
		models.PaymentMethodCash: "V hotovosti", models.PaymentMethodCOD: "Dobierka",
	}
	t.AmountDue = "Suma na úhradu"
	t.Signature = "Pečiatka a podpis"
	t.SupplierTitles = map[models.SupplierTitle]string{
		models.SupplierTitleThanks: "Vďaka!", models.SupplierTitleThankYou: "Ďakujeme", models.SupplierTitleSupplier: "Dodávateľ",
	}
	return t
}()

var english = Texts{
	Draft:                  "Draft",
	Invoice:                "Invoice",
	Proforma:               "Proforma invoice",
	Estimate:               "Estimate",
	Quote:                  "Quote",
	ValidUntil:             "Valid until",
	TaxDocument:            "Tax document for payment received",
	Correction:             "Corrective tax document",
	Supplier:               "Supplier",
	Customer:               "Customer",
	RegNo:                  "Registration number",
	VatNo:                  "VAT ID",
	LocalTaxID:             "Local tax ID",
	NotVatPayer:            "Not a VAT payer",
	BankAccount:            "Bank account",
	IBAN:                   "IBAN",
	Swift:                  "SWIFT",
	PaymentReference:       "Variable symbol",
	PaymentReferencePhrase: " with VS %s",
	PaymentMethod:          "Payment method",
	IssuedOn:               "Issue date",
	DueOn:                  "Due date",
	TaxableOn:              "Taxable supply date",
	OrderNumber:            "Order number",
	Price:                  "Price",
	Item:                   "Item",
	Quantity:               "Qty",
	UnitPrice:              "Unit price",
	VatRate:                "VAT",
	Base:                   "Base",
	Vat:                    "VAT",
	Total:                  "Total",
	Rounding:               "Rounding",
	QR:                     "QR Payment",
	AlreadyPaid:            "Paid in full",
	ProformaNote:           "This is not a tax document.",
	ReverseCharge:          "Reverse charge: the customer is liable to account for the VAT.",
	InCurrency:             "in",
	TaxDocumentLine:        "Tax document for the payment received on %s%s for proforma invoice No. %s.",
	Advances:               "Advances paid",
	AdvanceProforma:        "Proforma invoice %s",
	AdvanceTaxDocument:     "Tax document %s of %s%s",
	Deposit:                "Advance payment",
	Deposits:               "Advance payments",
	PaidSoFar:              "Paid",
	PaymentReceivedOn:      "Payment received on",
	Payable:                "Total to be paid",
	CorrectionReason:       "Reason for correction",
	Discount:               "Discount",
	Methods: map[models.PaymentMethod]string{
		models.PaymentMethodBank: "Bank transfer", models.PaymentMethodCard: "Card",
		models.PaymentMethodCash: "Cash", models.PaymentMethodCOD: "Cash on delivery",
	},
	AmountDue: "Amount due",
	Rate:      "rate",
	Signature: "Stamp and signature",
	SupplierTitles: map[models.SupplierTitle]string{
		models.SupplierTitleThanks: "Thanks!", models.SupplierTitleThankYou: "Thank you", models.SupplierTitleSupplier: "Supplier",
	},
}

var german = Texts{
	Draft:                  "Entwurf",
	Invoice:                "Rechnung",
	Proforma:               "Vorauszahlungsrechnung",
	Estimate:               "Angebot",
	Quote:                  "Angebot",
	ValidUntil:             "Gültig bis",
	TaxDocument:            "Steuerbeleg zur erhaltenen Zahlung",
	Correction:             "Korrekturrechnung",
	Supplier:               "Lieferant",
	Customer:               "Kunde",
	RegNo:                  "ID-Nr.",
	VatNo:                  "USt-IdNr.",
	LocalTaxID:             "Steuernummer",
	NotVatPayer:            "Nicht umsatzsteuerpflichtig",
	BankAccount:            "Bankkonto",
	IBAN:                   "IBAN",
	Swift:                  "SWIFT",
	PaymentReference:       "Verwendungszweck",
	PaymentReferencePhrase: " mit VS %s",
	PaymentMethod:          "Zahlungsart",
	IssuedOn:               "Rechnungsdatum",
	DueOn:                  "Fälligkeitsdatum",
	TaxableOn:              "Leistungsdatum",
	OrderNumber:            "Bestellnummer",
	Price:                  "Preis",
	Item:                   "Position",
	Quantity:               "Menge",
	UnitPrice:              "Einzelpreis",
	VatRate:                "MwSt.",
	Base:                   "Netto",
	Vat:                    "MwSt.",
	Total:                  "Gesamt",
	Rounding:               "Rundung",
	QR:                     "QR-Zahlung",
	AlreadyPaid:            "Bereits bezahlt",
	ProformaNote:           "Dies ist kein Steuerbeleg.",
	ReverseCharge:          "Steuerschuldnerschaft des Leistungsempfängers (Reverse Charge).",
	InCurrency:             "in",
	TaxDocumentLine:        "Steuerbeleg zur am %s erhaltenen Zahlung%s zur Vorauszahlungsrechnung Nr. %s.",
	Advances:               "Bezahlte Anzahlungen",
	AdvanceProforma:        "Vorauszahlungsrechnung %s",
	AdvanceTaxDocument:     "Steuerbeleg %s vom %s%s",
	Deposit:                "Anzahlung",
	Deposits:               "Anzahlungen",
	PaidSoFar:              "Bezahlt",
	PaymentReceivedOn:      "Zahlungseingang",
	Payable:                "Zu zahlen",
	CorrectionReason:       "Korrekturgrund",
	Discount:               "Rabatt",
	Methods: map[models.PaymentMethod]string{
		models.PaymentMethodBank: "Überweisung", models.PaymentMethodCard: "Karte",
		models.PaymentMethodCash: "Bar", models.PaymentMethodCOD: "Nachnahme",
	},
	AmountDue: "Zu zahlender Betrag",
	Rate:      "Kurs",
	Signature: "Stempel und Unterschrift",
	SupplierTitles: map[models.SupplierTitle]string{
		models.SupplierTitleThanks: "Danke!", models.SupplierTitleThankYou: "Vielen Dank", models.SupplierTitleSupplier: "Lieferant",
	},
}

var texts = map[models.Language]Texts{
	models.LanguageCzech:   czech,
	models.LanguageSlovak:  slovak,
	models.LanguageEnglish: english,
	models.LanguageGerman:  german,
}

func TextsFor(l models.Language) Texts {
	if t, ok := texts[l]; ok {
		return t
	}
	return english
}

func (t Texts) PaymentMethodLabel(method models.PaymentMethod, custom *string) string {
	if method == models.PaymentMethodCustom {
		return value(custom)
	}
	return t.Methods[method]
}

func FormatDate(d date.Date, l models.Language) string {
	switch l {
	case models.LanguageCzech, models.LanguageSlovak:
		return d.Format("02. 01. 2006")
	case models.LanguageGerman:
		return d.Format("02.01.2006")
	}
	return d.Format("02/01/2006")
}

func formatDatePtr(d *date.Date, l models.Language) string {
	if d == nil {
		return ""
	}
	return FormatDate(*d, l)
}

func issuerTexts(i models.Invoice) Texts {
	t := TextsFor(i.Language)
	if Registry().Profile(value(i.Supplier.V.Country)).Capabilities.AutomaticPaymentReference {
		return t
	}
	switch i.Language {
	case models.LanguageCzech:
		t.PaymentReference = "Reference platby"
		t.PaymentReferencePhrase = " s referencí platby %s"
	case models.LanguageSlovak:
		t.PaymentReference = "Referencia platby"
		t.PaymentReferencePhrase = " s referenciou platby %s"
	case models.LanguageGerman:
		t.PaymentReferencePhrase = " mit Verwendungszweck %s"
	default:
		t.PaymentReference = "Payment reference"
		t.PaymentReferencePhrase = " with payment reference %s"
	}
	return t
}

func (t Texts) reference(symbol *string) string {
	if value(symbol) == "" {
		return ""
	}
	return fmt.Sprintf(t.PaymentReferencePhrase, *symbol)
}

func TaxDocumentLine(proforma models.Invoice, paidOn date.Date, paymentReference *string) string {
	t := issuerTexts(proforma)
	return fmt.Sprintf(t.TaxDocumentLine, FormatDate(paidOn, proforma.Language), t.reference(paymentReference), value(proforma.Number))
}
