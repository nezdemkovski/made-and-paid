package main

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/date"
	"golang.org/x/text/encoding/charmap"
)

const (
	bundesbankHost = "www.bundesbank.de"
	bundesbankPage = "https://www.bundesbank.de/de/aufgaben/unbarer-zahlungsverkehr/serviceangebot/bankleitzahlen/download-bankleitzahlen-602592"
	minBanks       = 2000
)

var (
	bankLink     = regexp.MustCompile(`(?s)<a href="([^"]+-csv-data\.csv)"[^>]*>(.*?)</a>`)
	bankValidity = regexp.MustCompile(`gültig vom (\d{2})\.(\d{2})\.(\d{4}) bis (\d{2})\.(\d{2})\.(\d{4})`)
	bankCode     = regexp.MustCompile(`^[0-9]{8}$`)
	bankBIC      = regexp.MustCompile(`^[A-Z0-9]{8}([A-Z0-9]{3})?$`)
	bankColumns  = []string{"Bankleitzahl", "Merkmal", "Bezeichnung", "PLZ", "Ort", "Kurzbezeichnung", "PAN", "BIC", "Prüfzifferberechnungsmethode", "Datensatznummer", "Änderungskennzeichen", "Bankleitzahllöschung", "Nachfolge-Bankleitzahl"}
)

type bankRelease struct {
	URL         string
	From, Until date.Date
}

func bankReleases(page []byte) ([]bankRelease, error) {
	base, _ := url.Parse(bundesbankPage)
	var out []bankRelease
	for _, m := range bankLink.FindAllSubmatch(page, -1) {
		v := bankValidity.FindSubmatch(m[2])
		if v == nil {
			return nil, fmt.Errorf("Bundesbank page: no validity period next to %s", m[1])
		}
		link, err := base.Parse(string(m[1]))
		if err != nil {
			return nil, err
		}
		from, err := date.Parse(fmt.Sprintf("%s-%s-%s", v[3], v[2], v[1]))
		if err != nil {
			return nil, err
		}
		until, err := date.Parse(fmt.Sprintf("%s-%s-%s", v[6], v[5], v[4]))
		if err != nil || until.Before(from) {
			return nil, fmt.Errorf("Bundesbank page: invalid validity period %q", v[0])
		}
		out = append(out, bankRelease{link.String(), from, until})
	}
	if len(out) == 0 {
		return nil, errors.New("Bundesbank page: no CSV directory with a validity period; the page layout changed")
	}
	return out, nil
}

func currentRelease(releases []bankRelease, today date.Date) (bankRelease, error) {
	var found []bankRelease
	for _, r := range releases {
		if !today.Before(r.From) && !today.After(r.Until) {
			found = append(found, r)
		}
	}
	if len(found) != 1 {
		return bankRelease{}, fmt.Errorf("Bundesbank page: expected one directory valid on %s, found %d", today, len(found))
	}
	return found[0], nil
}

func bankDirectory(r bankRelease, raw []byte) (string, error) {
	text, err := charmap.ISO8859_1.NewDecoder().Bytes(raw)
	if err != nil {
		return "", err
	}
	reader := csv.NewReader(bytes.NewReader(text))
	reader.Comma = ';'
	header, err := reader.Read()
	if err != nil {
		return "", err
	}
	if !slices.Equal(header, bankColumns) {
		return "", fmt.Errorf("Bundesbank CSV: unexpected columns %q", header)
	}
	banks := map[string]string{}
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fmt.Errorf("Bundesbank CSV: %w", err)
		}
		code, primary, name, bic, change := row[0], row[1], row[2], row[7], row[10]
		if !bankCode.MatchString(code) || primary != "1" && primary != "2" || !strings.Contains("ADMU", change) || len(change) != 1 {
			return "", fmt.Errorf("Bundesbank CSV: unexpected row %q", row)
		}
		if primary != "1" || change == "D" || bic == "" {
			continue
		}
		if !bankBIC.MatchString(bic) || name == "" || strings.ContainsAny(name, "\t\r\n") || banks[code] != "" {
			return "", fmt.Errorf("Bundesbank CSV: unexpected bank %q", row)
		}
		banks[code] = bic + "\t" + name
	}
	var out strings.Builder
	fmt.Fprintf(&out, "#\t%s\t%s\t%s\n", r.From, r.Until, r.URL)
	for _, code := range slices.Sorted(maps.Keys(banks)) {
		fmt.Fprintf(&out, "%s\t%s\n", code, banks[code])
	}
	return out.String(), nil
}

func bundledRelease(tsv string) (bankRelease, error) {
	header, _, _ := strings.Cut(tsv, "\n")
	fields := strings.Split(header, "\t")
	if len(fields) != 4 || fields[0] != "#" {
		return bankRelease{}, fmt.Errorf("bundled directory header %q", header)
	}
	from, err := date.Parse(fields[1])
	if err != nil {
		return bankRelease{}, err
	}
	until, err := date.Parse(fields[2])
	return bankRelease{fields[3], from, until}, err
}

func updateBanks(bundled string, release bankRelease, csv []byte) (string, string, error) {
	current, err := bundledRelease(bundled)
	if err != nil {
		return "", "", err
	}
	if release.From.Before(current.From) {
		return "", "", fmt.Errorf("Bundesbank offers a directory from %s, older than the bundled one from %s", release.From, current.From)
	}
	next, err := bankDirectory(release, csv)
	if err != nil {
		return "", "", err
	}
	if release.From == current.From && release.Until == current.Until {
		_, old, _ := strings.Cut(bundled, "\n")
		_, now, _ := strings.Cut(next, "\n")
		if old != now {
			return "", "", fmt.Errorf("Bundesbank changed the published directory valid from %s to %s; review the differences before importing", release.From, release.Until)
		}
		return bundled, "", nil
	}
	return next, fmt.Sprintf("update the German bank directory valid from %s to %s", release.From, release.Until), nil
}

func runBanks(args []string) error {
	set, target, today := flags("banks", "support/tax/countries/de/banks.tsv")
	pageFile := set.String("page", "", "saved Bundesbank download page instead of downloading it")
	csvFile := set.String("csv", "", "saved Bundesbank CSV instead of downloading it")
	_ = set.Parse(args)
	day, err := today()
	if err != nil {
		return err
	}
	page, err := source(*pageFile, bundesbankPage, bundesbankHost)
	if err != nil {
		return err
	}
	releases, err := bankReleases(page)
	if err != nil {
		return err
	}
	release, err := currentRelease(releases, day)
	if err != nil {
		return err
	}
	raw, err := source(*csvFile, release.URL, bundesbankHost)
	if err != nil {
		return err
	}
	bundled, err := os.ReadFile(*target)
	if err != nil {
		return err
	}
	next, summary, err := updateBanks(string(bundled), release, raw)
	if err != nil || summary == "" {
		return err
	}
	if n := strings.Count(next, "\n") - 1; n < minBanks {
		return fmt.Errorf("Bundesbank CSV: only %d banks, expected at least %d", n, minBanks)
	}
	fmt.Println(summary)
	return writeFile(*target, []byte(next))
}

func source(file, link, host string) ([]byte, error) {
	if file != "" {
		return os.ReadFile(file)
	}
	return fetch(link, host)
}

func writeFile(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
