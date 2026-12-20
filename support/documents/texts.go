package documents

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/lang"

	"app/languages"
	"app/models"
	"app/support/tax/country"
)

type Texts struct {
	ctx               context.Context
	referencePhrase   string
	Draft             string
	Invoice           string
	Proforma          string
	TaxDocument       string
	Correction        string
	Estimate          string
	Quote             string
	ValidUntil        string
	Supplier          string
	Customer          string
	NotVatPayer       string
	BankAccount       string
	Iban              string
	Swift             string
	PaymentReference  string
	PaymentMethod     string
	IssuedOn          string
	DueOn             string
	TaxableOn         string
	OrderNumber       string
	Price             string
	Item              string
	Quantity          string
	UnitPrice         string
	VatRate           string
	Base              string
	Vat               string
	Total             string
	Rounding          string
	Qr                string
	AlreadyPaid       string
	ProformaNote      string
	Advances          string
	Deposit           string
	Deposits          string
	PaidSoFar         string
	PaymentReceivedOn string
	Payable           string
	CorrectionReason  string
	Discount          string
	AmountDue         string
	Signature         string
	Methods           map[models.PaymentMethod]string
	SupplierTitles    map[models.SupplierTitle]string
}

func TextsFor(ctx context.Context, l models.Language) Texts {
	return textsFor(ctx, l.Tag(), true)
}

func textsFor(ctx context.Context, tag languages.Tag, variableSymbol bool) Texts {
	ctx = languages.In(ctx, tag)
	reference, phrase := "paymentReference", "paymentReferencePhrase"
	if variableSymbol {
		reference, phrase = "variableSymbol", "variableSymbolPhrase"
	}
	m := func(key string) string { return lang.Get(ctx, "documents."+key) }
	t := Texts{
		ctx:               ctx,
		referencePhrase:   phrase,
		Draft:             m("draft"),
		Invoice:           m("invoice"),
		Proforma:          m("proforma"),
		TaxDocument:       m("taxDocument"),
		Correction:        m("correction"),
		Estimate:          m("estimate"),
		Quote:             m("quote"),
		ValidUntil:        m("validUntil"),
		Supplier:          m("supplier"),
		Customer:          m("customer"),
		NotVatPayer:       m("notVatPayer"),
		BankAccount:       m("bankAccount"),
		Iban:              m("iban"),
		Swift:             m("swift"),
		PaymentReference:  m(reference),
		PaymentMethod:     m("paymentMethod"),
		IssuedOn:          m("issuedOn"),
		DueOn:             m("dueOn"),
		TaxableOn:         m("taxableOn"),
		OrderNumber:       m("orderNumber"),
		Price:             m("price"),
		Item:              m("item"),
		Quantity:          m("quantity"),
		UnitPrice:         m("unitPrice"),
		VatRate:           m("vatRate"),
		Base:              m("base"),
		Vat:               m("vat"),
		Total:             m("total"),
		Rounding:          m("rounding"),
		Qr:                m("qr"),
		AlreadyPaid:       m("alreadyPaid"),
		ProformaNote:      m("proformaNote"),
		Advances:          m("advances"),
		Deposit:           m("deposit"),
		Deposits:          m("deposits"),
		PaidSoFar:         m("paidSoFar"),
		PaymentReceivedOn: m("paymentReceivedOn"),
		Payable:           m("payable"),
		CorrectionReason:  m("correctionReason"),
		Discount:          m("discount"),
		AmountDue:         m("amountDue"),
		Signature:         m("signature"),
		Methods:           map[models.PaymentMethod]string{},
		SupplierTitles:    map[models.SupplierTitle]string{},
	}
	for _, method := range models.PaymentMethods {
		if method != models.PaymentMethodCustom {
			t.Methods[method] = m("methods." + string(method))
		}
	}
	for _, title := range models.SupplierTitles {
		t.SupplierTitles[title] = m("supplierTitles." + string(title))
	}
	return t
}

func (t Texts) message(key string, args ...any) string {
	return lang.Get(t.ctx, "documents."+key, args...)
}

func (t Texts) identityFields(p models.PartySnapshot) (registered, other []Field) {
	issued := value(p.Country)
	if issued == "" {
		issued = languages.Of(t.ctx).Language().Country
	}
	for _, kind := range country.IdentityTypes(issued) {
		code := p.Identities.Code(kind.Key)
		if code == "" {
			continue
		}
		field := Field{Label: lang.Get(t.ctx, "identities."+kind.Key), Value: code}
		if kind.Role == country.IdentityRegistration {
			registered = append(registered, field)
		} else {
			other = append(other, field)
		}
	}
	return registered, other
}

func customerIDs(t Texts, c models.PartySnapshot) []Field {
	registered, other := t.identityFields(c)
	ids := append(registered, fields(Field{Label: t.partyLabel("vatNo", value(c.Country)), Value: value(c.VatNo)})...)
	return append(ids, other...)
}

func (t Texts) partyLabel(key, country string) string {
	if country == "" {
		country = languages.Of(t.ctx).Language().Country
	}
	return languages.ForCountry(t.ctx, "documents."+key, country)
}

func (t Texts) PaymentMethodLabel(method models.PaymentMethod, custom *string) string {
	if method == models.PaymentMethodCustom {
		return value(custom)
	}
	return t.Methods[method]
}

func FormatDate(d date.Date, l models.Language) string {
	return d.Format(l.Tag().Format().Date)
}

func formatDatePtr(d *date.Date, l models.Language) string {
	if d == nil {
		return ""
	}
	return FormatDate(*d, l)
}

func issuerTexts(ctx context.Context, i models.Invoice) Texts {
	t := textsFor(ctx, i.Language.Tag(), Registry().Profile(value(i.Supplier.V.Country)).Capabilities.AutomaticPaymentReference)
	if i.Supplier.V.SmallBusiness {
		t.NotVatPayer = t.partyLabel("smallBusinessExemption", value(i.Supplier.V.Country))
	}
	return t
}

func (t Texts) reference(symbol *string) string {
	if value(symbol) == "" {
		return ""
	}
	return " " + t.message(t.referencePhrase, "reference", *symbol)
}

func TaxDocumentLine(ctx context.Context, proforma models.Invoice, paidOn date.Date, paymentReference *string) string {
	t := issuerTexts(ctx, proforma)
	return t.message("taxDocumentLine", "date", FormatDate(paidOn, proforma.Language), "reference", t.reference(paymentReference), "number", value(proforma.Number))
}
