package accounting

import (
	"encoding/csv"
	"strings"
	"testing"
	"time"

	"golang.org/x/text/encoding/charmap"

	"app/support/tax/decimal"
)

func TestEXTFReversesCreditsAndSeparatesAutomaticAccountsFromInputTaxKeys(t *testing.T) {
	a := decimal.MustParse
	for _, tc := range []struct {
		chart                   Chart
		standard, reduced, cost string
	}{{SKR03, "8400", "8300", "4900"}, {SKR04, "4400", "4300", "6300"}} {
		date := time.Date(2026, 2, 1, 13, 2, 1, 0, time.UTC)
		b := Batch{Settings: Settings{Chart: tc.chart, Start: date, Advisor: "1001", Client: "12"}}
		doc := Document{ID: 91, Contact: 15, Number: "A-91", Date: "2026-02-13", Total: a("-226"), Original: "A-90", Splits: []Split{{"19", a("-119"), a("-19")}, {"7", a("-107"), a("-7")}}}
		if !b.Add(doc) {
			t.Fatal(doc)
		}
		doc.Expense, doc.InputVAT, doc.Original = true, true, ""
		if !b.Add(doc) {
			t.Fatal(doc)
		}
		encoded, err := b.Encode(date)
		if err != nil {
			t.Fatal(err)
		}
		reader := csv.NewReader(charmap.Windows1252.NewDecoder().Reader(strings.NewReader(string(encoded))))
		reader.Comma = ';'
		reader.FieldsPerRecord = -1
		rows, err := reader.ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		if len(rows[0]) != 31 || rows[0][12] != "20260101" || rows[0][15] != "20260228" || rows[0][26] != string(tc.chart)[3:] || rows[1][113] != "Festschreibung" {
			t.Fatal(rows[0])
		}
		for i, expected := range []string{"119,00 H 10015 " + tc.standard + " ", "107,00 H 10015 " + tc.reduced + " ", "119,00 S 70015 " + tc.cost + " 0009", "107,00 S 70015 " + tc.cost + " 0008"} {
			r := rows[i+2]
			if len(r) != 125 || strings.Join([]string{r[0], r[1], r[6], r[7], r[8]}, " ") != expected || r[9] != "1302" || r[10] != "A-91" || i < 2 && r[21] != "A-90" {
				t.Fatalf("expected %s, got %v", expected, r)
			}
		}
		doc.Splits[1].VAT = a("-6.99")
		if b.Add(doc) || b.Count != 4 {
			t.Fatal("unreconciled VAT included")
		}
		doc.Splits[1].VAT = a("-7")
		doc.Number = "=1+1"
		if b.Add(doc) {
			t.Fatal("unsafe reference")
		}
	}
}

func TestCashSplitCarriesHalfCentAcrossYearsAndMovesTheExpenseField(t *testing.T) {
	a := decimal.MustParse
	c := Cash{Field: Supplies, Gross: a("0.06"), VAT: a("0.01"), Paid: a("0.03")}
	var first, second Statement
	first.Add(c, true)
	c.Before = c.Paid
	second.Add(c, true)
	if !strings.Contains(first.Worksheet(2025), "51;229;Arbeitsmittel;0,02") || !strings.Contains(first.Worksheet(2025), "57;185;Abziehbare Vorsteuer;0,01") || !strings.Contains(second.Worksheet(2026), "52;229;Arbeitsmittel;0,03") || !strings.Contains(second.Worksheet(2026), "58;185;Abziehbare Vorsteuer;0,00") {
		t.Fatal(first.Worksheet(2025), second.Worksheet(2026))
	}
	pending := second.Worksheet(2027)
	if !strings.Contains(pending, "2027;;;Anlage EÜR 2027 noch nicht veröffentlicht: Zeilen offen, Kennzahlen nach Anlage EÜR 2026 prüfen;\r\n") || !strings.Contains(pending, "\r\n2027;;229;Arbeitsmittel;0,03\r\n") || !strings.Contains(pending, "\r\n2027;;185;Abziehbare Vorsteuer;0,00\r\n") {
		t.Fatal(pending)
	}
	if strings.Contains(second.Worksheet(2026), "veröffentlicht") {
		t.Fatal("published form marked as pending")
	}
	if _, ok := ExpenseField([]string{"EUR-229", "EUR-224"}); ok {
		t.Fatal("two conflicting expense tags")
	}
}
