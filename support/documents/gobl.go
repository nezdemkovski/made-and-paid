package documents

import (
	"cmp"
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/catalogues/cef"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/pay"
	"github.com/invopop/gobl/tax"
	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/money"
	"app/support/registries"
	"app/support/tax/countries/cz/vat"
	"app/support/tax/countries/de"
	"app/support/tax/country"
	taxdocs "app/support/tax/documents"
)

const (
	unnamed                      = "—"
	vatexExport         cbc.Code = "VATEX-EU-G"
	vatexIntraCommunity cbc.Code = "VATEX-EU-IC"
)

var vatexCodes = map[cbc.Key]cbc.Code{tax.KeyExport: vatexExport, tax.KeyIntraCommunity: vatexIntraCommunity}

var paymentKeys = map[models.PaymentMethod]cbc.Key{
	models.PaymentMethodBank: pay.MeansKeyCreditTransfer,
	models.PaymentMethodCash: pay.MeansKeyCash,
	models.PaymentMethodCard: pay.MeansKeyCard,
	models.PaymentMethodCOD:  pay.MeansKeyCash,
}

var (
	countryPrefix = regexp.MustCompile(`^[A-Z]{2}$`)
	streetNumber  = regexp.MustCompile(`^(.*?)\s+(\d[\w/-]*)$`)
	whitespace    = regexp.MustCompile(`\s`)
)

func calDate(d date.Date) cal.Date {
	if d.IsZero() {
		return cal.Date{}
	}
	return cal.DateOf(d.In(time.UTC))
}

func trim(s string) string { return strings.TrimSpace(s) }

func value(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func taxID(country, vatNo string) *tax.Identity {
	if id, err := registries.ParseVatNo(country, vatNo); err == nil {
		return id
	}
	code := whitespace.ReplaceAllString(vatNo, "")
	if len(code) >= 2 {
		if prefix := strings.ToUpper(code[:2]); countryPrefix.MatchString(prefix) {
			return &tax.Identity{Country: l10n.TaxCountryCode(prefix), Code: cbc.Code(code[2:])}
		}
	}
	return &tax.Identity{Country: l10n.TaxCountryCode(strings.ToUpper(country)), Code: cbc.Code(code)}
}

type partyOptions struct {
	country string
}

func toGoblParty(p models.PartySnapshot, o partyOptions) *org.Party {
	var address org.Address
	if street := value(p.Street); street != "" {
		if m := streetNumber.FindStringSubmatch(street); m != nil {
			address.Street, address.Number = m[1], m[2]
		} else {
			address.Street = street
		}
	}
	address.Locality = value(p.City)
	address.Code = cbc.Code(whitespace.ReplaceAllString(value(p.Zip), ""))
	name := p.Name
	if name == "" {
		name = unnamed
	}
	party := &org.Party{Name: name, TaxID: taxID(o.country, value(p.VatNo))}
	party.Identities = goblIdentities(p, cmp.Or(strings.ToUpper(value(p.Country)), strings.ToUpper(o.country)))
	if address.Street != "" || address.Locality != "" || address.Code != "" {
		country := strings.ToUpper(value(p.Country))
		if country == "" {
			country = strings.ToUpper(o.country)
		}
		address.Country = l10n.ISOCountryCode(country)
		party.Addresses = []*org.Address{&address}
	}
	if email := value(p.Email); email != "" {
		party.Emails = []*org.Email{{Address: email}}
	}
	if person := trim(value(p.FullName)); person != "" {
		party.People = []*org.Person{{Name: &org.Name{Given: person}}}
	}
	if phone := trim(value(p.Phone)); phone != "" {
		party.Telephones = []*org.Telephone{{Number: phone}}
	}
	return party
}

func advance(description string, d numeric.Decimal, kind taxdocs.AdvanceKind) (*pay.Record, error) {
	a, err := money.ToAmount(money.Trim(d))
	if err != nil {
		return nil, err
	}
	r := &pay.Record{Description: description, Amount: a}
	if kind != "" {
		r.Meta = cbc.Meta{taxdocs.MetaKeyAdvanceKind: string(kind)}
	}
	return r, nil
}

func toGoblPayment(d Details, t Texts) (*bill.PaymentDetails, error) {
	number, clearing, _ := strings.Cut(value(d.BankAccountNumber), "/")
	transfer := pay.CreditTransfer{
		IBAN:     cbc.Code(whitespace.ReplaceAllString(value(d.IBAN), "")),
		BIC:      cbc.Code(value(d.SwiftBIC)),
		Number:   cbc.Code(number),
		Clearing: cbc.Code(clearing),
	}
	method := d.PaymentMethod
	if method == "" {
		method = models.PaymentMethodBank
	}
	key, ok := paymentKeys[method]
	if !ok {
		key = pay.MeansKeyAny
	}
	instructions := &pay.Instructions{Key: key, Ref: cbc.Code(value(d.PaymentReference))}
	if key == pay.MeansKeyCreditTransfer && (transfer.IBAN != "" || transfer.BIC != "" || transfer.Number != "" || transfer.Clearing != "") {
		instructions.CreditTransfer = []*pay.CreditTransfer{&transfer}
	}
	payment := &bill.PaymentDetails{Instructions: instructions}
	if d.DueOn != nil {
		due, whole := calDate(*d.DueOn), num.MakePercentage(100, 2)
		payment.Terms = &pay.Terms{DueDates: []*pay.DueDate{{Date: &due, Percent: &whole}}}
	}
	if !d.Deposits.IsZero() {
		r, err := advance(t.Deposits, d.Deposits, taxdocs.AdvanceDeposit)
		if err != nil {
			return nil, err
		}
		payment.Advances = append(payment.Advances, r)
	}
	if !d.Paid.IsZero() {
		r, err := advance(t.PaidSoFar, d.Paid, taxdocs.AdvancePayment)
		if err != nil {
			return nil, err
		}
		payment.Advances = append(payment.Advances, r)
	}
	return payment, nil
}

func (c Calculation) CrossBorderTreatment() models.VatTreatment {
	return models.VatTreatment(zeroRatedKey(c, c.country()))
}

func zeroRatedKey(c Calculation, regime string) cbc.Key {
	if c.Client == nil || c.ReverseCharge {
		return cbc.KeyEmpty
	}
	country := l10n.Code(strings.ToUpper(value(c.Client.Country)))
	if country == "" || country == l10n.Code(regime) {
		return cbc.KeyEmpty
	}
	day := c.IssuedOn
	if c.TaxPointDate != nil {
		day = *c.TaxPointDate
	}
	eu, on := l10n.Union(l10n.EU), calDate(day)
	if regime == l10n.DE.String() && country == l10n.GB && de.NorthernIrelandGoods(on, value(c.Supplier.VatNo), value(c.Client.VatNo)) {
		return tax.KeyIntraCommunity
	}
	member := eu.HasMemberOn(on, country)
	if regime == "CZ" {
		member = vat.IntraCommunityGoodsBuyer(country.String(), value(c.Client.VatNo), day.String())
	}
	if !eu.HasMemberOn(on, l10n.Code(regime)) || !member {
		return tax.KeyExport
	}
	if value(c.Client.VatNo) == "" {
		return cbc.KeyEmpty
	}
	if regime == l10n.DE.String() && !de.EUIdentifiers(on, value(c.Supplier.VatNo), country.String(), value(c.Client.VatNo)) {
		return cbc.KeyEmpty
	}
	return tax.KeyIntraCommunity
}

func toGoblLine(l models.DocumentLine, c Calculation, zeroKey cbc.Key) (*bill.Line, error) {
	name := l.Name
	if name == "" {
		name = unnamed
	}
	qty, err := money.ToAmount(money.Trim(l.Quantity))
	if err != nil {
		return nil, err
	}
	price, err := money.ToAmount(money.Trim(l.UnitPrice))
	if err != nil {
		return nil, err
	}
	line := &bill.Line{Quantity: qty, Item: &org.Item{Name: name, Price: &price}}
	if !c.ChargeVat || l.OutsideVAT && l.VatRate.IsZero() && !c.ReverseCharge && !c.SelfAssessed {
		return line, nil
	}
	combo := &tax.Combo{Category: tax.CategoryVAT, Key: tax.KeyReverseCharge}
	if !c.ReverseCharge && l.VatRate.IsZero() && zeroKey != cbc.KeyEmpty {
		combo = &tax.Combo{Category: tax.CategoryVAT, Key: zeroKey}
		if code, ok := vatexCodes[zeroKey]; ok {
			combo.Ext = tax.ExtensionsOf(cbc.CodeMap{cef.ExtKeyVATEX: code})
		}
	} else if !c.ReverseCharge {
		p, err := money.ToPercentage(l.VatRate)
		if err != nil {
			return nil, err
		}
		combo = &tax.Combo{Category: tax.CategoryVAT, Percent: &p}
	}
	line.Taxes = tax.Set{combo}
	return line, nil
}

func (c Calculation) country() string {
	regime := strings.ToUpper(c.Regime)
	if regime == "" {
		regime = strings.ToUpper(value(c.Supplier.Country))
	}
	return regime
}

func pricingInvoice(ctx context.Context, c Calculation) (*bill.Invoice, error) {
	inv, err := toGobl(ctx, c)
	if err != nil {
		return nil, err
	}
	if _, ok := Registry().Get(c.country()); !ok {
		inv.Regime = tax.Regime{}
		inv.Supplier.TaxID = nil
	}
	return inv, nil
}

func smallBusinessMeta(ctx context.Context, c Calculation) cbc.Meta {
	if !c.Supplier.SmallBusiness {
		return nil
	}
	return cbc.Meta{country.MetaSmallBusiness: TextsFor(ctx, c.Language).partyLabel("smallBusinessExemption", c.country())}
}

func toGobl(ctx context.Context, c Calculation) (*bill.Invoice, error) {
	regime := c.country()
	inv := &bill.Invoice{
		Regime:    tax.WithRegime(l10n.TaxCountryCode(regime)),
		Type:      bill.InvoiceTypeStandard,
		Currency:  currency.Code(c.Currency),
		IssueDate: calDate(c.IssuedOn),
		Code:      cbc.Code(value(c.Number)),

		Tax:      &bill.Tax{Rounding: tax.RoundingRuleCurrency},
		Supplier: toGoblParty(c.Supplier, partyOptions{country: regime}),
		Meta:     smallBusinessMeta(ctx, c),
		Lines:    make([]*bill.Line, 0, len(c.Lines)),
	}
	switch c.Type {
	case models.DocumentTypeProforma:
		inv.Type = bill.InvoiceTypeProforma
	case models.DocumentTypeCorrection:
		inv.Type = bill.InvoiceTypeCreditNote
		if c.Corrects != nil {
			code := value(c.Corrects.Number)
			if code == "" {
				code = unnamed
			}
			issued := calDate(c.Corrects.IssuedOn)
			inv.Preceding = []*org.DocumentRef{{Code: cbc.Code(code), IssueDate: &issued, Reason: trim(value(c.Corrects.Reason))}}
		}
	}
	if c.VatPriceMode == models.VatPriceFromTotalWithVat && !c.ReverseCharge {
		inv.Tax.PricesInclude = tax.CategoryVAT
	}
	var tags []cbc.Key
	if c.ReverseCharge {
		tags = append(tags, tax.TagReverseCharge)
	}
	if c.Type == models.DocumentTypeTaxDocument {
		tags = append(tags, tax.TagPrepayment)
	}
	inv.SetTags(tags...)
	if c.Client != nil {
		country := strings.ToUpper(value(c.Client.Country))
		if country == "" {
			country = regime
		}
		inv.Customer = toGoblParty(*c.Client, partyOptions{country: country})
	}
	zeroKey := zeroRatedKey(c, regime)
	module, registered := Registry().Get(regime)
	explicitGoods := registered && module.Profile().Capabilities.CrossBorderGoods
	for _, l := range c.Lines {
		key := zeroKey
		if regime == l10n.DE.String() && l.VatTreatment == models.VatExport {
			key = tax.KeyExport
		} else if regime == "CZ" && l.VatTreatment == models.VatExemptWithoutDeduction {
			key = tax.KeyExempt
		} else if explicitGoods && cbc.Key(l.VatTreatment) != key {
			key = cbc.KeyEmpty
		}
		line, err := toGoblLine(l, c, key)
		if err != nil {
			return nil, err
		}
		inv.Lines = append(inv.Lines, line)
	}
	if c.Type == models.DocumentTypeCorrection && len(inv.Lines) > 0 {
		if err := inv.Calculate(); err != nil {
			return nil, refused(&taxdocs.RefusedError{Err: err})
		}
		if inv.Totals.TotalWithTax.IsPositive() {
			inv.Type = bill.InvoiceTypeDebitNote
		}
	}
	if d := c.Details; d != nil {
		if d.TaxPointDate != nil {
			op := calDate(*d.TaxPointDate)
			inv.OperationDate = &op
		}
		if order := value(d.OrderNumber); order != "" {
			inv.Ordering = &bill.Ordering{Code: cbc.Code(order)}
		}
		payment, err := toGoblPayment(*d, TextsFor(ctx, c.Language))
		if err != nil {
			return nil, err
		}
		inv.Payment = payment
		if note := trim(value(d.Note)); note != "" {
			inv.Notes = []*org.Note{{Key: org.NoteKeyGeneral, Text: note}}
		}
		return inv, nil
	}
	var deposits []*pay.Record
	for _, d := range c.Advances {
		if d.Total.IsZero() {
			continue
		}
		r, err := advance(TextsFor(ctx, c.Language).Deposit, d.Total, "")
		if err != nil {
			return nil, err
		}
		deposits = append(deposits, r)
	}
	if len(deposits) > 0 {
		inv.Payment = &bill.PaymentDetails{Advances: deposits}
	}
	return inv, nil
}

func goblIdentities(p models.PartySnapshot, issued string) []*org.Identity {
	var out []*org.Identity
	for _, kind := range country.IdentityTypes(issued) {
		code := p.Identities.Code(kind.Key)
		if code == "" {
			continue
		}
		id := &org.Identity{Type: kind.Gobl.Type, Key: kind.Gobl.Key, Scope: kind.Gobl.Scope, Code: cbc.Code(code)}
		if kind.Role == country.IdentityRegistration {
			id.Scope = org.IdentityScopeLegal
		} else if kind.Gobl.IsZero() {
			continue
		}
		out = append(out, id)
	}
	return out
}
