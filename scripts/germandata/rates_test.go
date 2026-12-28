package main

import (
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/date"
)

const (
	recordedLedger   = "testdata/ledger-2026-11.json"
	officialAverages = "testdata/bundesbank-averages-2026-12-28.csv"
	decemberUSD      = "BBK:BBEX3(1.0);M;USD;EUR;BB;AC;A02;2026-12;1.1100;0.3;-4.0\r\n"
)

func read(t *testing.T, path string) []byte {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func withDecember(raw []byte) []byte {
	november := regexp.MustCompile(`(?m)^.*;2026-11;.*\n`).FindAll(raw, -1)
	out := slices.Clone(raw)
	for _, row := range november {
		if bytes.Contains(row, []byte(";USD;")) {
			row = []byte(decemberUSD)
		}
		out = append(out, bytes.Replace(row, []byte(";2026-11;"), []byte(";2026-12;"), 1)...)
	}
	return out
}

func updateRates(t *testing.T, target string, response []byte, today, pending string) (ledger, []byte, error) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "averages.csv")
	if err := os.WriteFile(file, response, 0o600); err != nil {
		t.Fatal(err)
	}
	args := []string{"-target", target, "-file", file, "-today", today}
	if pending != "" {
		args = append(args, "-pending", pending)
	}
	err := runRates(args)
	raw := read(t, target)
	l, readErr := readLedger(raw)
	if readErr != nil {
		t.Fatal(readErr)
	}
	return l, raw, err
}

func copyLedger(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "bmf.json")
	if err := os.WriteFile(path, read(t, recordedLedger), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestNextMonthIsAddedAndRecordedMonthsStayByteIdentical(t *testing.T) {
	target, before := copyLedger(t), read(t, recordedLedger)
	response := withDecember(read(t, officialAverages))
	l, after, err := updateRates(t, target, response, "2027-01-05", "")
	if err != nil {
		t.Fatal(err)
	}
	got := l["2026-12"]
	if got.Quotes["USD"] != "1.1100" || got.Quotes["CZK"] != l["2026-11"].Quotes["CZK"] || len(got.Quotes) != 29 || got.PublishedOn.String() != "2027-01-05" {
		t.Fatalf("%+v", got)
	}
	if !strings.HasPrefix(got.Source, "https://api.statistiken.bundesbank.de/") {
		t.Fatal(got.Source)
	}
	if !bytes.HasPrefix(after, bytes.TrimSuffix(before, []byte("\n}\n"))) {
		t.Fatal("recorded months changed")
	}
	if _, again, err := updateRates(t, target, response, "2027-01-08", ""); err != nil || !bytes.Equal(again, after) {
		t.Fatal("replay changed the ledger", err)
	}
}

func TestOpenProposalKeepsReviewerEdits(t *testing.T) {
	response := withDecember(read(t, officialAverages))
	pending := copyLedger(t)
	l, _, err := updateRates(t, pending, response, "2027-01-04", "")
	if err != nil {
		t.Fatal(err)
	}
	entry := l["2026-12"]
	entry.Quotes["USD"] = "1.1101"
	entry.Source = "https://www.bundesfinanzministerium.de/letter.pdf"
	entry.PublishedOn = date.Date{Year: 2027, Month: 1, Day: 4}
	l["2026-12"] = entry
	edited, err := l.encode()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pending, edited, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, after, err := updateRates(t, copyLedger(t), response, "2027-01-06", pending); err != nil || !bytes.Equal(after, edited) {
		t.Fatal("the reviewed proposal was replaced", err)
	}
	if err := os.WriteFile(pending, bytes.Replace(edited, []byte("1.1101"), []byte("1.1102"), 1), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, after, err := updateRates(t, copyLedger(t), response, "2027-01-06", pending); err == nil || !bytes.Equal(after, read(t, recordedLedger)) {
		t.Fatal("accepted a proposed quote two units away from the average")
	}
}

func TestUnpublishedMonthIsAwaitedForTenDays(t *testing.T) {
	november := read(t, officialAverages)
	december := withDecember(november)
	for _, tc := range []struct {
		name, today string
		response    []byte
		added       []string
		fails       bool
	}{
		{"open month is ignored", "2026-12-31", december, nil, false},
		{"month just closed", "2027-01-01", november, nil, false},
		{"tenth day", "2027-01-10", november, nil, false},
		{"eleventh day", "2027-01-11", november, nil, true},
		{"December waits for review while January is open", "2027-01-31", december, []string{"2026-12"}, false},
		{"January is not out yet", "2027-02-01", december, []string{"2026-12"}, false},
		{"December is skipped", "2027-02-01", bytes.ReplaceAll(december, []byte(";2026-12;"), []byte(";2027-01;")), nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l, after, err := updateRates(t, copyLedger(t), tc.response, tc.today, "")
			if (err != nil) != tc.fails {
				t.Fatal(err)
			}
			if tc.added == nil && !bytes.Equal(after, read(t, recordedLedger)) {
				t.Fatal("ledger changed")
			}
			if tc.added != nil && !slices.Equal(l.months()[11:], tc.added) {
				t.Fatal(l.months())
			}
		})
	}
}

func TestRevisionsAndLayoutChangesStopTheImport(t *testing.T) {
	valid := withDecember(read(t, officialAverages))
	for name, change := range map[string][2]string{
		"recorded quote revised by two units": {";USD;EUR;BB;AC;A02;2026-01;1.1738;", ";USD;EUR;BB;AC;A02;2026-01;1.1740;"},
		"recorded quote with fewer decimals":  {";USD;EUR;BB;AC;A02;2026-01;1.1738;", ";USD;EUR;BB;AC;A02;2026-01;1.174;"},
		"recorded month without a currency":   {";USD;EUR;BB;AC;A02;2026-01;1.1738;", ";USD;EUR;BB;AC;A02;2026-01;;"},
		"new month without a currency":        {";2026-12;1.1100;", ";2026-12;;"},
		"new currency":                        {";USD;EUR;BB;AC;A02;2026-12;", ";RUB;EUR;BB;AC;A02;2026-12;"},
		"end of month series":                 {";USD;EUR;BB;AC;A02;2026-12;", ";USD;EUR;BB;AC;A01;2026-12;"},
		"renamed column":                      {";OBS_VALUE;", ";VALUE;"},
		"decimal comma":                       {";2026-12;1.1100;", ";2026-12;1,1100;"},
		"zero quote":                          {";2026-12;1.1100;", ";2026-12;0.0000;"},
		"month given as a quarter":            {";USD;EUR;BB;AC;A02;2026-12;", ";USD;EUR;BB;AC;A02;2026-Q4;"},
		"repeated row":                        {decemberUSD, decemberUSD + decemberUSD},
	} {
		t.Run(name, func(t *testing.T) {
			broken := bytes.Replace(valid, []byte(change[0]), []byte(change[1]), 1)
			if bytes.Equal(broken, valid) {
				t.Fatal("the change did not apply")
			}
			if _, after, err := updateRates(t, copyLedger(t), broken, "2027-01-05", ""); err == nil || !bytes.Equal(after, read(t, recordedLedger)) {
				t.Fatal("accepted", err)
			}
		})
	}
}

func TestOneUnitOfRoundingAgainstTheMinistryTableIsAccepted(t *testing.T) {
	official, err := parseAverages(read(t, officialAverages))
	if err != nil {
		t.Fatal(err)
	}
	l, err := readLedger(read(t, recordedLedger))
	if err != nil {
		t.Fatal(err)
	}
	var different []string
	for month, entry := range l {
		if !maps.Equal(entry.Quotes, official[month]) {
			different = append(different, month)
		}
		if err := checkQuotes(month, entry.Quotes, official[month]); err != nil {
			t.Error(err)
		}
	}
	if !slices.Equal(different, []string{"2026-03"}) || l["2026-03"].Quotes["NOK"] != "11.1657" || official["2026-03"]["NOK"] != "11.1658" {
		t.Fatal(different)
	}
}
