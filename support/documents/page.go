package documents

import (
	"context"
	"encoding/base64"
	"fmt"
	"html/template"
	"io/fs"
	"math"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"go.laravel.com/date"
	"go.laravel.com/lang"
	"go.laravel.com/numeric"
	"golang.org/x/text/language"
	"golang.org/x/text/language/display"

	"app/languages"
	"app/models"
	"app/resources"
	"app/support/money"
)

const defaultColor = "#333333"

var hexColor = regexp.MustCompile(`^#?([0-9a-fA-F]{6})$`)

type Field struct {
	Label string
	Value string
	Wide  bool
}

type PageParty struct {
	Name    string
	Address []string
	IDs     []Field
	Note    string
}

type PageRaw struct {
	BankAccount, ReferenceLabel, PaymentReference, PaymentMethod string
	IssuedOn, TaxableOn, DueOn                                   string
	OriginalInvoice                                              *Field
}

type PageNote struct {
	Label string
	Lines []string
}

type PageLine struct {
	Quantity, Unit, UnitPrice, VatRate, Base, WithVat string
	Name                                              []string
}

type PageLines struct {
	Condensed, Detailed, VatPayer bool
	Rows                          []PageLine
}

type PageVatRow struct {
	Rate, Base, Vat, Total, BaseLocal, VatLocal string
}

type PageVatTable struct {
	LocalColumns  bool
	LocalCurrency string
	Rows          []PageVatRow
}

type PageAdvances struct {
	Total   string
	Items   []Field
	VatRows []PageVatRow
	ShowVat bool
}

type CoverPath struct {
	D       string
	Opacity string
}

type InvoicePage struct {
	Theme         models.Theme
	Title         string
	Number        string
	Color         template.CSS
	OnColor       template.CSS
	FontFace      template.CSS
	Logo          template.URL
	SupplierTitle string
	Supplier      PageParty
	Customer      PageParty
	Payment       []Field
	PaymentRest   []Field
	Dates         []Field
	Raw           PageRaw
	AmountDue     string
	Note          *PageNote
	Lines         PageLines
	VatTable      *PageVatTable
	Rounding      string
	Advances      *PageAdvances
	Total         string
	LocalTotal    string
	AlreadyPaid   bool
	Proforma      bool
	ReverseCharge string
	QrSvg         template.HTML
	Signature     template.URL
	Footer        []string
	Cover         []CoverPath
}

type PageInput struct {
	Invoice          models.Invoice
	Appearance       models.Appearance
	RegistrationNote *string
	LocalCurrency    string
	Estimate         *PageEstimate
	Corrects         *Corrected
}

type PageEstimate struct {
	ExpiresOn date.Date
	Quote     bool
}

func NewInvoicePage(ctx context.Context, in PageInput) (InvoicePage, error) {
	inv, look := in.Invoice, in.Appearance
	ctx = languages.In(ctx, inv.Language.Tag())
	inCurrency := func(d numeric.Decimal) string { return FormatMoney(d, inv.Currency, inv.Language) }
	inLocal := func(d numeric.Decimal) string { return FormatMoney(d, in.LocalCurrency, inv.Language) }
	s, c := inv.Supplier.V, inv.Client.V
	crossBorder := value(s.Country) != "" && value(c.Country) != "" && value(s.Country) != value(c.Country)
	vatPayer := s.VatPayer
	foreign := inv.Currency != in.LocalCurrency
	isProforma := inv.DocumentType == models.DocumentTypeProforma
	isTaxDocument := inv.DocumentType == models.DocumentTypeTaxDocument
	isCorrection := inv.DocumentType == models.DocumentTypeCorrection
	color := look.ThemeColor
	if !hexColor.MatchString(color) {
		color = defaultColor
	}
	estimate := in.Estimate
	showBank := estimate == nil && inv.PaymentMethod == models.PaymentMethodBank && !inv.HideBankAccount
	showIban := showBank && (inv.IbanVisibility == models.IbanAlways || foreign || value(inv.BankAccountNumber) == "")
	method := paymentMethodLabel(ctx, inv.PaymentMethod, inv.CustomPaymentMethod)

	var qr template.HTML
	if look.ShowQr && estimate == nil {
		if code := InvoicePaymentCode(inv, QrMessage(inv, look.InvoiceQrMessage)); code != nil {
			svg, err := QrSvg(code.Text)
			if err != nil {
				return InvoicePage{}, err
			}
			qr = svg
		}
	}

	registered, other := identityFields(ctx, s)
	supplierIDs := registered
	displayVATID := vatPayer || (s.VatMode == models.VatModeIdentifiedPerson && value(s.VatNo) != "")
	if displayVATID || s.SmallBusiness {
		supplierIDs = append(supplierIDs, fields(Field{Label: partyLabel(ctx, "documents.vatNo", value(s.Country)), Value: value(s.VatNo)})...)
	}
	switch {
	case displayVATID:
	case s.SmallBusiness:
		supplierIDs = append(supplierIDs, Field{Value: partyLabel(ctx, "documents.smallBusinessExemption", value(s.Country))})
	default:
		supplierIDs = append(supplierIDs, Field{Value: lang.Get(ctx, "documents.notVatPayer")})
	}
	supplierIDs = append(supplierIDs, other...)

	paymentRest := []Field{}
	if showIban {
		paymentRest = append(paymentRest, Field{Label: lang.Get(ctx, "documents.iban"), Value: value(inv.IBAN)}, Field{Label: lang.Get(ctx, "documents.swift"), Value: value(inv.SwiftBIC)})
	}
	if estimate == nil {
		paymentRest = append(paymentRest, Field{Label: referenceLabel(ctx, s), Value: value(inv.PaymentReference)}, Field{Label: lang.Get(ctx, "documents.paymentMethod"), Value: method})
	}
	paymentRest = fields(append(paymentRest, Field{Label: lang.Get(ctx, "documents.orderNumber"), Value: value(inv.OrderNumber)})...)
	rules := Registry().Profile(value(s.Country)).Invoice
	var originalInvoice *Field
	if in.Corrects != nil && isCorrection && rules.PrintCorrectionReference {
		originalInvoice = &Field{Label: lang.Get(ctx, "documents.invoice"), Value: value(in.Corrects.Number) + " (" + FormatDate(in.Corrects.IssuedOn, inv.Language) + ")"}
		paymentRest = append(paymentRest, *originalInvoice)
	}
	payment := paymentRest
	if showBank {
		payment = append(fields(Field{Label: lang.Get(ctx, "documents.bankAccount"), Value: value(inv.BankAccountNumber)}), paymentRest...)
	}

	taxPoint := inv.TaxableFulfillmentDue
	if taxPoint == nil && rules.DefaultSupplyToIssueDate && estimate == nil && (inv.DocumentType == models.DocumentTypeInvoice || isCorrection) {
		taxPoint = &inv.IssuedOn
	}
	dates := []Field{{Label: lang.Get(ctx, "documents.issuedOn"), Value: FormatDate(inv.IssuedOn, inv.Language), Wide: true}}
	if vatPayer && !isProforma && estimate == nil {
		dates = append(dates, Field{Label: lang.Get(ctx, "documents.taxableOn"), Value: formatDatePtr(taxPoint, inv.Language), Wide: true})
	}
	switch {
	case estimate != nil:
		dates = append(dates, Field{Label: lang.Get(ctx, "documents.validUntil"), Value: FormatDate(estimate.ExpiresOn, inv.Language), Wide: true})
	case isTaxDocument:
		dates = append(dates, Field{Label: lang.Get(ctx, "documents.paymentReceivedOn"), Value: formatDatePtr(inv.PaidOn, inv.Language), Wide: true})
	default:
		dates = append(dates, Field{Label: lang.Get(ctx, "documents.dueOn"), Value: FormatDate(inv.DueOn, inv.Language), Wide: true})
	}

	raw := PageRaw{
		OriginalInvoice: originalInvoice,
		ReferenceLabel:  referenceLabel(ctx, s), PaymentReference: value(inv.PaymentReference), PaymentMethod: method,
		IssuedOn: FormatDate(inv.IssuedOn, inv.Language), DueOn: FormatDate(inv.DueOn, inv.Language),
	}
	if showBank {
		raw.BankAccount = value(inv.BankAccountNumber)
		if raw.BankAccount == "" {
			raw.BankAccount = value(inv.IBAN)
		}
	}
	if vatPayer && !isProforma {
		raw.TaxableOn = formatDatePtr(taxPoint, inv.Language)
	}
	title, amountDue := titleOf(ctx, inv.DocumentType), inv.Remaining
	if estimate != nil {
		raw.DueOn, title, amountDue = FormatDate(estimate.ExpiresOn, inv.Language), lang.Get(ctx, "documents.estimate"), inv.Total
		if estimate.Quote {
			title = lang.Get(ctx, "documents.quote")
		}
	}

	page := InvoicePage{
		Theme:         themeOf(inv.Theme),
		Title:         title,
		Number:        value(inv.Number),
		Color:         template.CSS(color),
		OnColor:       template.CSS(textOn(color)),
		FontFace:      fontFace(),
		SupplierTitle: lang.Get(ctx, "documents.supplierTitles."+string(look.SupplierTitle)),
		Supplier:      PageParty{Name: s.Name, Address: addressOf(ctx, s, crossBorder), IDs: supplierIDs, Note: value(in.RegistrationNote)},
		Customer:      PageParty{Name: c.Name, Address: addressOf(ctx, c, crossBorder), IDs: customerIDs(ctx, c)},
		Payment:       payment,
		PaymentRest:   paymentRest,
		Dates:         fields(dates...),
		Raw:           raw,
		AmountDue:     inCurrency(amountDue),
		Lines:         linesOf(inv, look.CondensedLines, inCurrency),
		Total:         inCurrency(inv.Total),
		QrSvg:         qr,
		Footer:        lines(value(inv.FooterNote)),
		Cover:         coverOf(look.HeaderCover),
	}
	if note := value(inv.Note); note != "" {
		page.Note = &PageNote{Lines: lines(note)}
		if isCorrection {
			page.Note.Label = lang.Get(ctx, "documents.correctionReason")
		}
	}
	if vatPayer && len(inv.VatRows.V) > 0 {
		page.VatTable = vatTableOf(inv, foreign && !isProforma, in.LocalCurrency, inCurrency, inLocal)
	}
	if !inv.Rounding.IsZero() {
		page.Rounding = inCurrency(inv.Rounding)
	}
	if len(inv.Advances.V) > 0 {
		page.Advances = advancesOf(ctx, inv, vatPayer, inCurrency, inLocal)
		page.Total = inCurrency(inv.Payable)
	}
	if foreign && look.DomesticTotals && !inv.ExchangeRate.IsZero() {
		page.LocalTotal = lang.Get(ctx, "documents.localTotal", "total", inCurrency(inv.Total), "local", inLocal(inv.TotalLocal), "rate", formatRate(inv.ExchangeRate, inv.Language), "currency", inv.Currency)
	}
	page.AlreadyPaid = inv.Status == models.InvoicePaid && inv.ShowAlreadyPaidNote
	page.Proforma = isProforma
	page.ReverseCharge = supplyNote(ctx, SupplyNoteOf(inv))
	return page, nil
}

func (p InvoicePage) View() string {
	return "documents.themes." + string(p.Theme)
}

func linesOf(inv models.Invoice, condensed bool, inCurrency func(numeric.Decimal) string) PageLines {
	vatPayer := inv.Supplier.V.VatPayer
	detailed := vatPayer
	for _, l := range inv.Lines.V {
		detailed = detailed || !l.Quantity.Equal(numeric.FromInt(1)) || l.UnitName != ""
	}
	out := PageLines{Condensed: condensed, Detailed: detailed, VatPayer: vatPayer, Rows: make([]PageLine, 0, len(inv.Lines.V))}
	for i, l := range inv.Lines.V {
		var summary models.LineSummary
		if i < len(inv.LineSummaries.V) {
			summary = inv.LineSummaries.V[i]
		}
		unit := l.UnitPrice
		if vatPayer {
			unit = summary.NetUnitPrice
		}
		out.Rows = append(out.Rows, PageLine{
			Quantity: FormatQuantity(l.Quantity, inv.Language), Unit: l.UnitName, Name: lines(l.Name),
			UnitPrice: formatUnitPrice(unit, inv.Currency, inv.Language), VatRate: money.Plain(l.VatRate) + " %", Base: inCurrency(summary.Base), WithVat: inCurrency(summary.WithVat),
		})
	}
	return out
}

func vatTableOf(inv models.Invoice, local bool, localCurrency string, inCurrency, inLocal func(numeric.Decimal) string) *PageVatTable {
	table := &PageVatTable{LocalColumns: local, LocalCurrency: localCurrency}
	for _, r := range inv.VatRows.V {
		table.Rows = append(table.Rows, PageVatRow{
			Rate: money.Plain(r.Rate) + " %", Base: inCurrency(r.Base), Vat: inCurrency(r.Vat), Total: inCurrency(r.Total),
			BaseLocal: inLocal(r.BaseLocal), VatLocal: inLocal(r.VatLocal),
		})
	}
	return table
}

func advancesOf(ctx context.Context, inv models.Invoice, vatPayer bool, inCurrency, inLocal func(numeric.Decimal) string) *PageAdvances {
	a := &PageAdvances{Total: inCurrency(inv.Total)}
	for _, adv := range inv.Advances.V {
		label := lang.Get(ctx, "documents.advanceProforma", "number", value(adv.Number))
		if len(adv.VatRows) > 0 {
			label = lang.Get(ctx, "documents.advanceTaxDocument", "number", value(adv.Number), "date", FormatDate(adv.IssuedOn, inv.Language), "reference", referencePhrase(ctx, inv.Supplier.V, adv.PaymentReference))
			a.ShowVat = true
		}
		a.Items = append(a.Items, Field{Label: label, Value: "−" + inCurrency(adv.Total)})
	}
	if vatPayer && inv.VatRowsAfterAdvances != nil {
		for _, r := range inv.VatRowsAfterAdvances.V {
			a.VatRows = append(a.VatRows, PageVatRow{
				Rate: money.Plain(r.Rate) + " %", Base: inCurrency(r.Base), Vat: inCurrency(r.Vat),
				BaseLocal: inLocal(r.BaseLocal), VatLocal: inLocal(r.VatLocal),
			})
		}
	}
	return a
}

func titleOf(ctx context.Context, docType models.DocumentType) string {
	switch docType {
	case models.DocumentTypeProforma:
		return lang.Get(ctx, "documents.proforma")
	case models.DocumentTypeTaxDocument:
		return lang.Get(ctx, "documents.taxDocument")
	case models.DocumentTypeCorrection:
		return lang.Get(ctx, "documents.correction")
	}
	return lang.Get(ctx, "documents.invoice")
}

func themeOf(theme models.Theme) models.Theme {
	for _, known := range models.Themes {
		if theme == known {
			return theme
		}
	}
	return models.ThemeFolio
}

func fields(list ...Field) []Field {
	out := make([]Field, 0, len(list))
	for _, f := range list {
		if f.Value != "" {
			out = append(out, f)
		}
	}
	return out
}

func addressOf(ctx context.Context, p models.PartySnapshot, crossBorder bool) []string {
	out := []string{}
	if street := value(p.Street); street != "" {
		out = append(out, street)
	}
	place := strings.TrimSpace(strings.Join(nonEmpty(value(p.Zip), value(p.City)), " "))
	if place != "" {
		out = append(out, place)
	}
	if crossBorder {
		code := value(p.Country)
		region, err := language.ParseRegion(code)
		if err == nil {
			if name := display.Regions(language.Make(lang.Locale(ctx))).Name(region); name != "" {
				code = name
			}
		}
		out = append(out, code)
	}
	return out
}

func nonEmpty(values ...string) []string {
	out := []string{}
	for _, v := range values {
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}

func lines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

func textOn(hex string) string {
	m := hexColor.FindStringSubmatch(strings.TrimSpace(hex))
	if m == nil {
		return "#ffffff"
	}
	n, _ := strconv.ParseUint(m[1], 16, 32)
	channel := func(shift uint) float64 {
		s := float64((n>>shift)&255) / 255
		if s <= 0.03928 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	if 0.2126*channel(16)+0.7152*channel(8)+0.0722*channel(0) > 0.45 {
		return "#1f1f1f"
	}
	return "#ffffff"
}

var fontFace = sync.OnceValue(func() template.CSS {
	return embeddedFont("IBM Plex Sans", "ibm-plex-sans", "400", "700")
})

var bodoniModa = sync.OnceValue(func() template.CSS {
	return embeddedFont("Bodoni Moda", "bodoni-moda", "400")
})

func (InvoicePage) BodoniModa() template.CSS {
	return bodoniModa()
}

func embeddedFont(family, file string, weights ...string) template.CSS {
	var b strings.Builder
	for _, weight := range weights {
		for _, subset := range []string{"latin", "latin-ext"} {
			data, err := fs.ReadFile(resources.Fonts, "fonts/"+file+"-"+subset+"-"+weight+"-normal.woff2")
			if err != nil {
				continue
			}
			fmt.Fprintf(&b, `@font-face{font-family:"%s";font-weight:%s;src:url(data:font/woff2;base64,%s) format("woff2");}`,
				family, weight, base64.StdEncoding.EncodeToString(data))
		}
	}
	return template.CSS(b.String())
}
