package documents

import (
	"cmp"
	"context"

	"go.laravel.com/date"
	"go.laravel.com/lang"

	"app/languages"
	"app/models"
	"app/support/tax/country"
)

func identityFields(ctx context.Context, p models.PartySnapshot) (registered, other []Field) {
	for _, kind := range country.IdentityTypes(partyCountry(ctx, value(p.Country))) {
		code := p.Identities.Code(kind.Key)
		if code == "" {
			continue
		}
		field := Field{Label: lang.Get(ctx, "identities."+kind.Key), Value: code}
		if kind.Role == country.IdentityRegistration {
			registered = append(registered, field)
		} else {
			other = append(other, field)
		}
	}
	return registered, other
}

func customerIDs(ctx context.Context, c models.PartySnapshot) []Field {
	registered, other := identityFields(ctx, c)
	ids := append(registered, fields(Field{Label: partyLabel(ctx, "documents.vatNo", value(c.Country)), Value: value(c.VatNo)})...)
	return append(ids, other...)
}

func partyCountry(ctx context.Context, issued string) string {
	return cmp.Or(issued, languages.Of(ctx).Language().Country)
}

func partyLabel(ctx context.Context, key, issued string) string {
	return languages.ForCountry(ctx, key, partyCountry(ctx, issued))
}

func paymentMethodLabel(ctx context.Context, method models.PaymentMethod, custom *string) string {
	if method == models.PaymentMethodCustom {
		return value(custom)
	}
	return lang.Get(ctx, "documents.methods."+string(method))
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

func automaticReference(supplier models.PartySnapshot) bool {
	return Registry().Profile(value(supplier.Country)).Capabilities.AutomaticPaymentReference
}

func referenceLabel(ctx context.Context, supplier models.PartySnapshot) string {
	if automaticReference(supplier) {
		return lang.Get(ctx, "documents.variableSymbol")
	}
	return lang.Get(ctx, "documents.paymentReference")
}

func referencePhrase(ctx context.Context, supplier models.PartySnapshot, symbol *string) string {
	if value(symbol) == "" {
		return ""
	}
	key := "documents.paymentReferencePhrase"
	if automaticReference(supplier) {
		key = "documents.variableSymbolPhrase"
	}
	return " " + lang.Get(ctx, key, "reference", *symbol)
}

func TaxDocumentLine(ctx context.Context, proforma models.Invoice, paidOn date.Date, paymentReference *string) string {
	ctx = languages.In(ctx, proforma.Language.Tag())
	return lang.Get(ctx, "documents.taxDocumentLine", "date", FormatDate(paidOn, proforma.Language),
		"reference", referencePhrase(ctx, proforma.Supplier.V, paymentReference), "number", value(proforma.Number))
}
