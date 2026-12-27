package main

import (
	"bytes"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/date"
)

const bmfSource = "https://www.bundesfinanzministerium.de/Datenportal/umsatzsteuer-umrechnungskurse-2026.csv"

func bundled(t *testing.T) ([]byte, ledger) {
	raw, err := os.ReadFile("../../support/tax/countries/de/bmf.json")
	if err != nil {
		t.Fatal(err)
	}
	l, err := readLedger(raw)
	if err != nil {
		t.Fatal(err)
	}
	return raw, l
}

func table2026(l ledger, december map[string]string) []byte {
	var out strings.Builder
	out.WriteString("Umsatzsteuer-Umrechnungskurse 2026;;;;;;;;;;;;;\r\nLand;Währung;" + strings.Join(months, ";") + "\r\n")
	for _, code := range slices.Sorted(maps.Keys(l["2026-01"].Quotes)) {
		out.WriteString("Land " + code + ";1 Euro")
		for m := 1; m <= 12; m++ {
			value := l[monthKey(2026, m)].Quotes[code]
			if m == 12 {
				value = december[code]
			}
			if value != "" {
				value = strings.Replace(value, ".", ",", 1) + " " + code
			}
			out.WriteString(";" + value)
		}
		out.WriteString("\r\n")
	}
	out.WriteString("[1] BMF-Schreiben vom 2. Februar 2026;;;;;;;;;;;;;\r\n")
	return []byte(out.String())
}

func december(l ledger) map[string]string {
	quotes := maps.Clone(l["2026-11"].Quotes)
	quotes["USD"] = "1.1100"
	return quotes
}

func TestBMFTableAddsTheNextMonthAndLeavesPublishedMonthsByteIdentical(t *testing.T) {
	raw, l := bundled(t)
	if again, err := l.encode(); err != nil || !bytes.Equal(again, raw) {
		t.Fatal("re-encoding changed the bundled ledger")
	}
	table, err := bmfTable(table2026(l, december(l)))
	if err != nil {
		t.Fatal(err)
	}
	day := date.Date{Year: 2027, Month: 1, Day: 5}
	added, err := mergeBMF(l, ledger{}, 2026, table, bmfSource, day)
	if err != nil || !slices.Equal(added, []string{"2026-12"}) {
		t.Fatal(added, err)
	}
	got := l["2026-12"]
	if got.Quotes["USD"] != "1.1100" || got.Quotes["CZK"] != l["2026-11"].Quotes["CZK"] || got.PublishedOn != day || got.Source != bmfSource {
		t.Fatalf("%+v", got)
	}
	out, _ := l.encode()
	if !bytes.HasPrefix(out, raw[:bytes.Index(raw, []byte(`  "2026-11"`))]) {
		t.Fatal("earlier months changed")
	}
	if again, err := mergeBMF(l, ledger{}, 2026, table, bmfSource, day.AddDays(3)); err != nil || len(again) != 0 || l["2026-12"].PublishedOn != day {
		t.Fatal("replay changed the ledger", again, err)
	}
}

func TestPendingProposalKeepsItsFirstObservationDate(t *testing.T) {
	_, l := bundled(t)
	table, err := bmfTable(table2026(l, december(l)))
	if err != nil {
		t.Fatal(err)
	}
	first := date.Date{Year: 2027, Month: 1, Day: 4}
	pending := ledger{"2026-12": {Quotes: december(l), PublishedOn: first}}
	if _, err := mergeBMF(l, pending, 2026, table, bmfSource, first.AddDays(2)); err != nil || l["2026-12"].PublishedOn != first {
		t.Fatal(l["2026-12"].PublishedOn, err)
	}
}

func TestBMFChangesToPublishedValuesOrLayoutStopTheImport(t *testing.T) {
	_, l := bundled(t)
	day := date.Date{Year: 2027, Month: 1, Day: 5}
	valid := table2026(l, december(l))
	partial := december(l)
	delete(partial, "JPY")
	for name, raw := range map[string][]byte{
		"revised January quote": bytes.Replace(valid, []byte("1,1738 USD"), []byte("1,1739 USD"), 1),
		"renamed month column":  bytes.Replace(valid, []byte(";Mai;"), []byte(";May;"), 1),
		"currency missing":      table2026(l, partial),
		"malformed quote":       bytes.Replace(valid, []byte("1,1738 USD"), []byte("1.173,8 USD"), 1),
		"two codes in one row":  bytes.Replace(valid, []byte("1,1738 USD"), []byte("1,1738 USD CAD"), 1),
	} {
		_, l := bundled(t)
		table, err := bmfTable(raw)
		if err == nil {
			_, err = mergeBMF(l, ledger{}, 2026, table, bmfSource, day)
		}
		if err == nil {
			t.Errorf("%s accepted", name)
		}
	}
	table, _ := bmfTable(valid)
	if _, err := mergeBMF(l, ledger{}, 2026, table, bmfSource, date.Date{Year: 2026, Month: 12, Day: 31}); err == nil {
		t.Error("accepted December before the month ended")
	}
}

func TestBMFIsFetchedOnlyWhenAClosedMonthIsMissing(t *testing.T) {
	_, l := bundled(t)
	for _, tc := range []struct {
		today date.Date
		want  []int
	}{
		{date.Date{Year: 2026, Month: 12, Day: 28}, nil},
		{date.Date{Year: 2027, Month: 1, Day: 1}, []int{2026}},
		{date.Date{Year: 2027, Month: 2, Day: 3}, []int{2026, 2027}},
	} {
		if got := dueYears(l, tc.today); !slices.Equal(got, tc.want) {
			t.Errorf("%s: %v", tc.today, got)
		}
	}
	l["2026-12"] = publication{}
	if got := dueYears(l, date.Date{Year: 2027, Month: 2, Day: 3}); !slices.Equal(got, []int{2027}) {
		t.Error(got)
	}
}

func TestBMFPortalNeedsExactlyOneTableForTheYear(t *testing.T) {
	page := []byte(`<a href="/Datenportal/x/umsatzsteuer-umrechnungskurse-2026.csv?__blob=publicationFile&amp;v=3">2026</a><a href="/Datenportal/x/umsatzsteuer-umrechnungskurse-2025.csv?__blob=publicationFile&amp;v=2">2025</a>`)
	link, err := bmfLinkFor(page, 2026)
	if err != nil || link != "https://www.bundesfinanzministerium.de/Datenportal/x/umsatzsteuer-umrechnungskurse-2026.csv?__blob=publicationFile&v=3" {
		t.Fatal(link, err)
	}
	if _, err := bmfLinkFor(page, 2027); err == nil {
		t.Fatal("found a table for a year the page does not list")
	}
}
