package main

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"go.laravel.com/date"
)

const officialCSV = "https://www.bundesbank.de/resource/blob/926192/f59abcdcf30c13019223134473b74fe8/472B63F073F071307366337C94F8C870/blz-aktuell-csv-data.csv"

func official(t *testing.T) (bankRelease, []byte) {
	page, err := os.ReadFile("testdata/bundesbank-download-2026-12.html")
	if err != nil {
		t.Fatal(err)
	}
	releases, err := bankReleases(page)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("testdata/blz-2026-12-07.csv")
	if err != nil {
		t.Fatal(err)
	}
	release, err := currentRelease(releases, date.Date{Year: 2026, Month: 12, Day: 28})
	if err != nil {
		t.Fatal(err)
	}
	return release, raw
}

func TestOfficialBundesbankPageGivesTheDirectoryAndItsValidity(t *testing.T) {
	release, _ := official(t)
	if release.URL != officialCSV || release.From.String() != "2026-12-07" || release.Until.String() != "2027-03-07" {
		t.Fatalf("%+v", release)
	}
	page, _ := os.ReadFile("testdata/bundesbank-download-2026-12.html")
	releases, _ := bankReleases(page)
	if _, err := currentRelease(releases, date.Date{Year: 2027, Month: 3, Day: 8}); err == nil {
		t.Fatal("used a directory after its validity ended")
	}
	if _, err := bankReleases(bytes.ReplaceAll(page, []byte("gültig vom"), []byte("valid from"))); err == nil {
		t.Fatal("accepted a page without validity dates")
	}
}

func TestOfficialBundesbankCSVKeepsOnlyActivePrimaryRecordsWithBIC(t *testing.T) {
	release, raw := official(t)
	tsv, err := bankDirectory(release, raw)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(tsv, "\n"), "\n")
	if lines[0] != "#\t2026-12-07\t2027-03-07\t"+officialCSV || lines[1] != "10000000\tMARKDEF1100\tBundesbank" {
		t.Fatal(lines[:2])
	}
	for _, want := range []string{"10010010\tPBNKDEFFXXX\tPostbank Ndl der Deutsche Bank", "10010178\tREVODEB2XXX\tRevolut Bank, Zweigniederlassung Deutschland"} {
		if !strings.Contains(tsv, "\n"+want+"\n") {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(tsv, "\n51091501\t") {
		t.Error("kept a deleted bank code")
	}
	if len(lines)-1 != 39 {
		t.Errorf("%d banks from 33 unchanged, 5 changed and 1 new primary record", len(lines)-1)
	}
}

func TestBundesbankLayoutChangesStopTheImport(t *testing.T) {
	release, raw := official(t)
	for name, changed := range map[string][]byte{
		"renamed column": bytes.Replace(raw, []byte("Bezeichnung;"), []byte("Name;"), 1),
		"extra column":   bytes.Replace(raw, []byte("Nachfolge-Bankleitzahl"), []byte("Nachfolge-Bankleitzahl;IBAN-Regel"), 1),
		"unknown change": bytes.Replace(raw, []byte(`"M";"0"`), []byte(`"X";"0"`), 1),
	} {
		if _, err := bankDirectory(release, changed); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestBundledDirectoryOnlyChangesWithANewValidityPeriod(t *testing.T) {
	release, raw := official(t)
	bundled, err := bankDirectory(release, raw)
	if err != nil {
		t.Fatal(err)
	}
	same, summary, err := updateBanks(bundled, release, raw)
	if err != nil || summary != "" || same != bundled {
		t.Fatalf("replay changed the directory: %q %v", summary, err)
	}
	if _, _, err := updateBanks(bundled, release, bytes.Replace(raw, []byte("MARKDEF1100"), []byte("MARKDEF1101"), 1)); err == nil {
		t.Fatal("accepted a changed BIC in the same release")
	}
	next := bankRelease{URL: officialCSV, From: date.Date{Year: 2027, Month: 3, Day: 8}, Until: date.Date{Year: 2027, Month: 6, Day: 6}}
	updated, summary, err := updateBanks(bundled, next, raw)
	if err != nil || summary != "update the German bank directory valid from 2027-03-08 to 2027-06-06" || !strings.HasPrefix(updated, "#\t2027-03-08\t2027-06-06\t") {
		t.Fatalf("%q %v", summary, err)
	}
	if _, _, err := updateBanks(updated, release, raw); err == nil {
		t.Fatal("went back to an older directory")
	}
}
