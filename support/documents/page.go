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
	"go.laravel.com/numeric"
	"golang.org/x/text/language"
	"golang.org/x/text/language/display"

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

type PageLabels struct {
	Supplier, Customer, AmountDue, QR, Signature, SupplierTitle string
	IssuedOn, TaxableOn, DueOn, BankAccount, PaymentReference   string
	PaymentMethod                                               string
}

type PageRaw struct {
	BankAccount, PaymentReference, PaymentMethod, IssuedOn, TaxableOn, DueOn string
	OriginalInvoice                                                          *Field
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
	Condensed, Detailed, VatPayer                          bool
	Item, Quantity, UnitPrice, VatRate, Base, Total, Price string
	Rows                                                   []PageLine
}

type PageVatRow struct {
	Rate, Base, Vat, Total, BaseLocal, VatLocal string
}

type PageVatTable struct {
	LocalColumns                                   bool
	VatRate, Base, Vat, Total, BaseLocal, VatLocal string
	Rows                                           []PageVatRow
}

type PageAdvances struct {
	TotalLabel, Total, Label, PayableLabel string
	Items                                  []Field
	VatRate, Base, Vat                     string
	VatRows                                []PageVatRow
	ShowVat                                bool
}

type CoverPath struct {
	D       string
	Opacity string
}

type InvoicePage struct {
	Lang          string
	Theme         models.Theme
	Title         string
	Number        string
	Color         template.CSS
	OnColor       template.CSS
	FontFace      template.CSS
	Logo          template.URL
	Labels        PageLabels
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
	RoundingLabel string
	Advances      *PageAdvances
	Total         string
	LocalTotal    string
	AlreadyPaid   string
	ProformaNote  string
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
	t := issuerTexts(ctx, inv)
	lang := inv.Language
	inCurrency := func(d numeric.Decimal) string { return FormatMoney(d, inv.Currency, lang) }
	inLocal := func(d numeric.Decimal) string { return FormatMoney(d, in.LocalCurrency, lang) }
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
	method := t.PaymentMethodLabel(inv.PaymentMethod, inv.CustomPaymentMethod)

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

	registered, other := t.identityFields(s)
	supplierIDs := registered
	displayVATID := vatPayer || (s.VatMode == models.VatModeIdentifiedPerson && value(s.VatNo) != "")
	if displayVATID || s.SmallBusiness {
		supplierIDs = append(supplierIDs, fields(Field{Label: t.partyLabel("vatNo", value(s.Country)), Value: value(s.VatNo)})...)
	}
	if !displayVATID {
		supplierIDs = append(supplierIDs, Field{Value: t.NotVatPayer})
	}
	supplierIDs = append(supplierIDs, other...)

	paymentRest := []Field{}
	if showIban {
		paymentRest = append(paymentRest, Field{Label: t.Iban, Value: value(inv.IBAN)}, Field{Label: t.Swift, Value: value(inv.SwiftBIC)})
	}
	if estimate == nil {
		paymentRest = append(paymentRest, Field{Label: t.PaymentReference, Value: value(inv.PaymentReference)}, Field{Label: t.PaymentMethod, Value: method})
	}
	paymentRest = fields(append(paymentRest, Field{Label: t.OrderNumber, Value: value(inv.OrderNumber)})...)
	rules := Registry().Profile(value(s.Country)).Invoice
	var originalInvoice *Field
	if in.Corrects != nil && isCorrection && rules.PrintCorrectionReference {
		originalInvoice = &Field{Label: t.Invoice, Value: value(in.Corrects.Number) + " (" + FormatDate(in.Corrects.IssuedOn, lang) + ")"}
		paymentRest = append(paymentRest, *originalInvoice)
	}
	payment := paymentRest
	if showBank {
		payment = append(fields(Field{Label: t.BankAccount, Value: value(inv.BankAccountNumber)}), paymentRest...)
	}

	taxPoint := inv.TaxableFulfillmentDue
	if taxPoint == nil && rules.DefaultSupplyToIssueDate && estimate == nil && (inv.DocumentType == models.DocumentTypeInvoice || isCorrection) {
		taxPoint = &inv.IssuedOn
	}
	dates := []Field{{Label: t.IssuedOn, Value: FormatDate(inv.IssuedOn, lang), Wide: true}}
	if vatPayer && !isProforma && estimate == nil {
		dates = append(dates, Field{Label: t.TaxableOn, Value: formatDatePtr(taxPoint, lang), Wide: true})
	}
	switch {
	case estimate != nil:
		dates = append(dates, Field{Label: t.ValidUntil, Value: FormatDate(estimate.ExpiresOn, lang), Wide: true})
	case isTaxDocument:
		dates = append(dates, Field{Label: t.PaymentReceivedOn, Value: formatDatePtr(inv.PaidOn, lang), Wide: true})
	default:
		dates = append(dates, Field{Label: t.DueOn, Value: FormatDate(inv.DueOn, lang), Wide: true})
	}

	raw := PageRaw{
		OriginalInvoice:  originalInvoice,
		PaymentReference: value(inv.PaymentReference), PaymentMethod: method,
		IssuedOn: FormatDate(inv.IssuedOn, lang), DueOn: FormatDate(inv.DueOn, lang),
	}
	if showBank {
		raw.BankAccount = value(inv.BankAccountNumber)
		if raw.BankAccount == "" {
			raw.BankAccount = value(inv.IBAN)
		}
	}
	if vatPayer && !isProforma {
		raw.TaxableOn = formatDatePtr(taxPoint, lang)
	}
	title, amountDue := titleOf(t, inv.DocumentType), inv.Remaining
	if estimate != nil {
		raw.DueOn, title, amountDue = FormatDate(estimate.ExpiresOn, lang), t.Estimate, inv.Total
		if estimate.Quote {
			title = t.Quote
		}
	}

	page := InvoicePage{
		Lang:     htmlLang(lang),
		Theme:    themeOf(inv.Theme),
		Title:    title,
		Number:   value(inv.Number),
		Color:    template.CSS(color),
		OnColor:  template.CSS(textOn(color)),
		FontFace: fontFace(),
		Labels: PageLabels{
			Supplier: t.Supplier, Customer: t.Customer, AmountDue: t.AmountDue, QR: t.Qr, Signature: t.Signature,
			SupplierTitle: t.SupplierTitles[look.SupplierTitle], IssuedOn: t.IssuedOn, TaxableOn: t.TaxableOn, DueOn: t.DueOn,
			BankAccount: t.BankAccount, PaymentReference: t.PaymentReference, PaymentMethod: t.PaymentMethod,
		},
		Supplier:    PageParty{Name: s.Name, Address: addressOf(s, lang, crossBorder), IDs: supplierIDs, Note: value(in.RegistrationNote)},
		Customer:    PageParty{Name: c.Name, Address: addressOf(c, lang, crossBorder), IDs: customerIDs(t, c)},
		Payment:     payment,
		PaymentRest: paymentRest,
		Dates:       fields(dates...),
		Raw:         raw,
		AmountDue:   inCurrency(amountDue),
		Lines:       linesOf(inv, t, look.CondensedLines, inCurrency),
		Total:       inCurrency(inv.Total),
		QrSvg:       qr,
		Footer:      lines(value(inv.FooterNote)),
		Cover:       coverOf(look.HeaderCover),
	}
	if note := value(inv.Note); note != "" {
		page.Note = &PageNote{Lines: lines(note)}
		if isCorrection {
			page.Note.Label = t.CorrectionReason
		}
	}
	if vatPayer && len(inv.VatRows.V) > 0 {
		page.VatTable = vatTableOf(inv, t, foreign && !isProforma, in.LocalCurrency, inCurrency, inLocal)
	}
	if !inv.Rounding.IsZero() {
		page.Rounding, page.RoundingLabel = inCurrency(inv.Rounding), t.Rounding
	}
	if len(inv.Advances.V) > 0 {
		page.Advances = advancesOf(inv, t, vatPayer, inCurrency, inLocal)
		page.Total = inCurrency(inv.Payable)
	}
	if foreign && look.DomesticTotals && !inv.ExchangeRate.IsZero() {
		page.LocalTotal = t.message("localTotal", "total", inCurrency(inv.Total), "local", inLocal(inv.TotalLocal), "rate", formatRate(inv.ExchangeRate, lang), "currency", inv.Currency)
	}
	if inv.Status == models.InvoicePaid && inv.ShowAlreadyPaidNote {
		page.AlreadyPaid = t.AlreadyPaid
	}
	if isProforma {
		page.ProformaNote = t.ProformaNote
	}
	page.ReverseCharge = t.supplyNote(SupplyNoteOf(inv))
	return page, nil
}

func (p InvoicePage) View() string {
	return "documents.themes." + string(p.Theme)
}

func linesOf(inv models.Invoice, t Texts, condensed bool, inCurrency func(numeric.Decimal) string) PageLines {
	vatPayer := inv.Supplier.V.VatPayer
	detailed := vatPayer
	for _, l := range inv.Lines.V {
		detailed = detailed || !l.Quantity.Equal(numeric.FromInt(1)) || l.UnitName != ""
	}
	out := PageLines{
		Condensed: condensed, Detailed: detailed, VatPayer: vatPayer,
		Item: t.Item, Quantity: t.Quantity, UnitPrice: t.UnitPrice, VatRate: t.VatRate, Base: t.Base, Total: t.Total, Price: t.Price,
		Rows: make([]PageLine, 0, len(inv.Lines.V)),
	}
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

func vatTableOf(inv models.Invoice, t Texts, local bool, localCurrency string, inCurrency, inLocal func(numeric.Decimal) string) *PageVatTable {
	table := &PageVatTable{
		LocalColumns: local, VatRate: t.VatRate, Base: t.Base, Vat: t.Vat, Total: t.Total,
		BaseLocal: t.message("baseIn", "currency", localCurrency), VatLocal: t.message("vatIn", "currency", localCurrency),
	}
	for _, r := range inv.VatRows.V {
		table.Rows = append(table.Rows, PageVatRow{
			Rate: money.Plain(r.Rate) + " %", Base: inCurrency(r.Base), Vat: inCurrency(r.Vat), Total: inCurrency(r.Total),
			BaseLocal: inLocal(r.BaseLocal), VatLocal: inLocal(r.VatLocal),
		})
	}
	return table
}

func advancesOf(inv models.Invoice, t Texts, vatPayer bool, inCurrency, inLocal func(numeric.Decimal) string) *PageAdvances {
	a := &PageAdvances{
		TotalLabel: t.Total, Total: inCurrency(inv.Total), Label: t.Advances, PayableLabel: t.Payable,
		VatRate: t.VatRate, Base: t.Base, Vat: t.Vat,
	}
	for _, adv := range inv.Advances.V {
		label := t.message("advanceProforma", "number", value(adv.Number))
		if len(adv.VatRows) > 0 {
			label = t.message("advanceTaxDocument", "number", value(adv.Number), "date", FormatDate(adv.IssuedOn, inv.Language), "reference", t.reference(adv.PaymentReference))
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

func titleOf(t Texts, docType models.DocumentType) string {
	switch docType {
	case models.DocumentTypeProforma:
		return t.Proforma
	case models.DocumentTypeTaxDocument:
		return t.TaxDocument
	case models.DocumentTypeCorrection:
		return t.Correction
	}
	return t.Invoice
}

func htmlLang(l models.Language) string {
	return string(l.Tag().Language().Tag)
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

func addressOf(p models.PartySnapshot, lang models.Language, crossBorder bool) []string {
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
			if name := display.Regions(language.Make(htmlLang(lang))).Name(region); name != "" {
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
