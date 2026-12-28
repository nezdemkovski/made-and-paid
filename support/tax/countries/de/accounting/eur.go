package accounting

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/invopop/gobl/num"
	"go.laravel.com/date"

	"app/support/tax/decimal"
)

type Field string

const (
	Small       Field = "111"
	Taxable     Field = "112"
	Exempt      Field = "103"
	OutputVAT   Field = "140"
	Phone       Field = "280"
	Advice      Field = "194"
	IT          Field = "228"
	Supplies    Field = "229"
	Advertising Field = "224"
	InputVAT    Field = "185"
	Other       Field = "183"
)

type category struct {
	field Field
	label string
}

var categories = []category{
	{Small, "Kleinunternehmer"},
	{Taxable, "Steuerpflichtige Erlöse"},
	{Exempt, "Steuerfreie und nicht steuerbare Erlöse"},
	{OutputVAT, "Vereinnahmte Umsatzsteuer"},
	{Phone, "Telekommunikation"},
	{Advice, "Rechtsberatung und Buchführung"},
	{IT, "Laufende EDV-Kosten"},
	{Supplies, "Arbeitsmittel"},
	{Advertising, "Werbung"},
	{InputVAT, "Abziehbare Vorsteuer"},
	{Other, "Übrige unbeschränkt abziehbare Ausgaben"},
}

func ExpenseField(tags []string) (Field, bool) {
	var result Field
	for _, tag := range tags {
		code, ok := strings.CutPrefix(strings.ToUpper(tag), "EUR-")
		if !ok {
			continue
		}
		if result != "" {
			return "", false
		}
		switch Field(code) {
		case Phone, Advice, IT, Supplies, Advertising, Other:
			result = Field(code)
		default:
			return "", false
		}
	}
	return result, true
}

type Cash struct {
	Field                    Field
	Gross, VAT, Before, Paid num.Amount
}

func (c Cash) split() (num.Amount, num.Amount, bool) {
	after := decimal.Add(c.Before, c.Paid)
	low, high := decimal.Min(c.Gross, decimal.Zero()), decimal.Max(c.Gross, decimal.Zero())
	within := func(paid num.Amount) bool {
		return low.Compare(paid) <= 0 && paid.Compare(high) <= 0
	}
	if c.Gross.IsZero() || !within(c.Before) || !within(after) {
		return num.Amount{}, num.Amount{}, false
	}
	share := func(value num.Amount) num.Amount {
		return decimal.Proportion(decimal.Share{Amount: c.VAT, Part: value, Total: c.Gross})
	}
	vat := decimal.Sub(share(after), share(c.Before))
	return decimal.Sub(c.Paid, vat), vat, true
}

type Statement struct {
	totals       map[Field]num.Amount
	Income, Cost num.Amount
	Review       bool
}

func ReviewPaymentDate(day date.Date) bool {
	return day.Month == 1 && day.Day <= 10 || day.Month == 12 && day.Day >= 22
}

func (s *Statement) Add(c Cash, expense bool) (num.Amount, num.Amount, bool) {
	net, vat, ok := c.split()
	if !ok {
		return net, vat, false
	}
	if s.totals == nil {
		s.totals = make(map[Field]num.Amount)
	}
	tax := OutputVAT
	if expense {
		tax = InputVAT
		if c.Field == "" {
			s.Review = true
		}
		s.Cost = decimal.Add(s.Cost, c.Paid)
	} else {
		s.Income = decimal.Add(s.Income, c.Paid)
	}
	s.totals[c.Field] = decimal.Add(s.totals[c.Field], net)
	s.totals[tax] = decimal.Add(s.totals[tax], vat)
	return net, vat, true
}

func (s *Statement) Worksheet(year int) string {
	var out strings.Builder
	out.WriteString("Jahr;Zeile;Kennzahl;Anlage EÜR - Arbeitsblatt;EUR\r\n")
	lines := Years[year].Lines
	if lines == nil {
		fmt.Fprintf(&out, "%d;;;Anlage EÜR %d noch nicht veröffentlicht: Zeilen offen, Kennzahlen nach Anlage EÜR %d prüfen;\r\n", year, year, latestForm(year))
	}
	for _, cat := range categories {
		line := ""
		if n, ok := lines[cat.field]; ok {
			line = strconv.Itoa(n)
		}
		fmt.Fprintf(&out, "%d;%s;%s;%s;%s\r\n", year, line, cat.field, cat.label, GermanMoney(s.totals[cat.field]))
	}
	if s.Review {
		fmt.Fprintf(&out, "%d;;;Ausgaben ohne Zuordnung - prüfen;%s\r\n", year, GermanMoney(s.totals[""]))
	}
	fmt.Fprintf(&out, "%d;;;Einnahmen;%s\r\n%d;;;Ausgaben;%s\r\n%d;;;Vorläufiger Überschuss;%s\r\n", year, GermanMoney(s.Income), year, GermanMoney(s.Cost), year, GermanMoney(decimal.Sub(s.Income, s.Cost)))
	return out.String()
}
