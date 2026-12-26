package accounting

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/invopop/gobl/num"
	"golang.org/x/text/encoding/charmap"

	"app/support/tax/decimal"
)

type Chart string

const (
	SKR03 Chart = "SKR03"
	SKR04 Chart = "SKR04"
)

type Settings struct {
	Chart           Chart
	Advisor, Client string
	Start           time.Time
}

var advisorNumber = regexp.MustCompile("^[1-9][0-9]{3,6}$")
var clientNumber = regexp.MustCompile("^[1-9][0-9]{0,4}$")
var reference = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9/_-]{0,35}$")

func (s Settings) Valid() bool {
	return (s.Chart == SKR03 || s.Chart == SKR04) && advisorNumber.MatchString(s.Advisor) && s.Advisor != "1000" && clientNumber.MatchString(s.Client)
}

type Split struct {
	Rate       string
	Gross, VAT num.Amount
}

type Document struct {
	ID, Contact                   int64
	Number, Original, Party, Date string
	Expense, Small, InputVAT      bool
	Total                         num.Amount
	Splits                        []Split
}

type Batch struct {
	Settings
	rows             strings.Builder
	Sales, Purchases num.Amount
	Count            int
}

func columns() string {
	fields := strings.Split("Umsatz (ohne Soll/Haben-Kz);Soll/Haben-Kennzeichen;WKZ Umsatz;Kurs;Basis-Umsatz;WKZ Basis-Umsatz;Konto;Gegenkonto (ohne BU-Schlüssel);BU-Schlüssel;Belegdatum;Belegfeld 1;Belegfeld 2;Skonto;Buchungstext;Postensperre;Diverse Adressnummer;Geschäftspartnerbank;Sachverhalt;Zinssperre;Beleglink", ";")
	for i := 1; i <= 8; i++ {
		fields = append(fields, fmt.Sprintf("Beleginfo - Art %d", i), fmt.Sprintf("Beleginfo - Inhalt %d", i))
	}
	fields = append(fields, strings.Split("KOST1 - Kostenstelle;KOST2 - Kostenstelle;Kost-Menge;EU-Land u. UStID (Bestimmung);EU-Steuersatz (Bestimmung);Abw. Versteuerungsart;Sachverhalt L+L;Funktionsergänzung L+L;BU 49 Hauptfunktionstyp;BU 49 Hauptfunktionsnummer;BU 49 Funktionsergänzung", ";")...)
	for i := 1; i <= 20; i++ {
		fields = append(fields, fmt.Sprintf("Zusatzinformation - Art %d", i), fmt.Sprintf("Zusatzinformation- Inhalt %d", i))
	}
	fields = append(fields, strings.Split("Stück;Gewicht;Zahlweise;Forderungsart;Veranlagungsjahr;Zugeordnete Fälligkeit;Skontotyp;Auftragsnummer;Buchungstyp;USt-Schlüssel (Anzahlungen);EU-Land (Anzahlungen);Sachverhalt L+L (Anzahlungen);EU-Steuersatz (Anzahlungen);Erlöskonto (Anzahlungen);Herkunft-Kz;Buchungs GUID;KOST-Datum;SEPA-Mandatsreferenz;Skontosperre;Gesellschaftername;Beteiligtennummer;Identifikationsnummer;Zeichnernummer;Postensperre bis;Bezeichnung SoBil-Sachverhalt;Kennzeichen SoBil-Buchung;Festschreibung;Leistungsdatum;Datum Zuord. Steuerperiode;Fälligkeit;Generalumkehr (GU);Steuersatz;Land;Abrechnungsreferenz;BVV-Position;EU-Land u. UStID (Ursprung);EU-Steuersatz (Ursprung);Abw. Skontokonto", ";")...)
	return strings.Join(fields, ";")
}

func (b *Batch) Encode(now time.Time) ([]byte, error) {
	stamp := now.Format("20060102150405.000")
	header := fmt.Sprintf(`"EXTF";700;21;"Buchungsstapel";13;%s;;"RE";"";"";%s;%s;%s;4;%s;%s;"Made and Paid";"MP";1;0;0;"EUR";;"";;;"%s";;;"";""`, strings.ReplaceAll(stamp, ".", ""), b.Advisor, b.Client, b.Start.Format("2006")+"0101", b.Start.Format("20060102"), b.Start.AddDate(0, 1, -1).Format("20060102"), b.Chart[3:])
	return charmap.Windows1252.NewEncoder().Bytes([]byte(header + "\r\n" + columns() + "\r\n" + b.rows.String()))
}

func (d Document) Account() string {
	if d.Contact <= 0 || d.Contact > 29999 {
		return ""
	}
	base := 10000
	if d.Expense {
		base = 70000
	}
	return strconv.Itoa(base + int(d.Contact))
}

func (b *Batch) mapping(d Document, r Split) (string, string) {
	skr := func(a, c string) string {
		if b.Chart == SKR04 {
			return c
		}
		return a
	}
	if d.Expense {
		account := skr("4900", "6300")
		switch r.Rate {
		case "0":
			return account, ""
		case "7", "19":
			if !d.InputVAT {
				return account, ""
			}
			if r.Rate == "7" {
				return account, "0008"
			}
			return account, "0009"
		}
	} else if d.Small {
		if r.Rate == "0" {
			return skr("8195", "4185"), ""
		}
	} else {
		switch r.Rate {
		case "7":
			return skr("8300", "4300"), ""
		case "19":
			return skr("8400", "4400"), ""
		}
	}
	return "", ""
}

func (b *Batch) Add(d Document) bool {
	if d.Account() == "" || !reference.MatchString(d.Number) || d.Original != "" && !reference.MatchString(d.Original) || len(d.Splits) == 0 || d.Total.IsZero() {
		return false
	}
	date, err := time.Parse("2006-01-02", d.Date)
	if err != nil || date.Year() != b.Start.Year() || date.Month() != b.Start.Month() {
		return false
	}
	total := decimal.Zero()
	var pending strings.Builder
	count := 0
	for _, r := range d.Splits {
		account, key := b.mapping(d, r)
		if account == "" || r.Gross.Abs().Compare(decimal.MustParse("999999999.99")) > 0 || r.Gross.Compare(r.Gross.Rescale(2)) != 0 {
			return false
		}
		rate := decimal.MustParse(r.Rate)
		if decimal.Proportion(decimal.Share{Amount: r.Gross, Part: rate, Total: decimal.Add(decimal.Int(100), rate)}).Compare(r.VAT) != 0 {
			return false
		}
		if r.Gross.IsZero() {
			continue
		}
		total = decimal.Add(total, r.Gross)
		row := make([]string, 125)
		row[0] = GermanMoney(r.Gross.Abs())
		row[1] = `"S"`
		if d.Expense != r.Gross.IsNegative() {
			row[1] = `"H"`
		}
		row[2] = `"EUR"`
		row[6], row[7] = d.Account(), account
		if key != "" {
			row[8] = `"` + key + `"`
		}
		row[9] = date.Format("0201")
		row[10] = `"` + d.Number + `"`
		row[13] = fmt.Sprintf(`"MP %d"`, d.ID)
		if d.Original != "" {
			row[20], row[21] = `"Original"`, `"`+d.Original+`"`
		}
		row[113] = "0"
		pending.WriteString(strings.Join(row, ";") + "\r\n")
		count++
	}
	if total.Compare(d.Total) != 0 {
		return false
	}
	if d.Expense {
		b.Purchases = decimal.Add(b.Purchases, total)
	} else {
		b.Sales = decimal.Add(b.Sales, total)
	}
	b.Count += count
	b.rows.WriteString(pending.String())
	return true
}

func GermanMoney(a num.Amount) string { return strings.Replace(a.Rescale(2).String(), ".", ",", 1) }
