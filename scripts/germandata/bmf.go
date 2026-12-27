package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"maps"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"go.laravel.com/date"
	"golang.org/x/text/encoding/charmap"
)

const (
	bmfHost   = "www.bundesfinanzministerium.de"
	bmfPortal = "https://www.bundesfinanzministerium.de/Datenportal/Daten/offene-daten/steuern-zoelle/umsatzsteuer-umrechnungskurse/umsatzsteuer-umrechnungskurse.html"
)

var (
	months       = strings.Fields("Januar Februar März April Mai Juni Juli August September Oktober November Dezember")
	bmfLink      = regexp.MustCompile(`href="([^"]+\.csv(?:\?[^"]*)?)"`)
	currencyCode = regexp.MustCompile(`\b[A-Z]{3}\b`)
	quoteValue   = regexp.MustCompile(`^[0-9]{1,7}\.[0-9]{1,8}$`)
	coreCodes    = []string{"CHF", "CZK", "GBP", "JPY", "USD"}
)

type publication struct {
	Quotes      map[string]string `json:"quotes"`
	Source      string            `json:"source"`
	PublishedOn date.Date         `json:"published_on"`
}

type ledger map[string]publication

func readLedger(raw []byte) (ledger, error) {
	l := ledger{}
	if err := json.Unmarshal(raw, &l); err != nil {
		return nil, err
	}
	return l, nil
}

func (l ledger) encode() ([]byte, error) {
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	err := enc.Encode(l)
	return out.Bytes(), err
}

func bmfTable(raw []byte) (map[int]map[string]string, error) {
	text := bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))
	if !utf8.Valid(text) {
		var err error
		if text, err = charmap.Windows1252.NewDecoder().Bytes(text); err != nil {
			return nil, err
		}
	}
	reader := csv.NewReader(bytes.NewReader(text))
	reader.Comma = ';'
	reader.FieldsPerRecord = -1
	first := -1
	table := map[int]map[string]string{}
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("BMF CSV: %w", err)
		}
		if first < 0 {
			first = monthColumns(row)
			continue
		}
		cells := make([]string, 12)
		published := false
		for m := range cells {
			if first+m < len(row) {
				cells[m] = strings.TrimSpace(row[first+m])
				published = published || cells[m] != ""
			}
		}
		if !published {
			continue
		}
		codes := codesIn(cells)
		if len(codes) == 0 {
			codes = codesIn(row)
		}
		if len(codes) != 1 {
			return nil, fmt.Errorf("BMF CSV: expected one currency code in %q", row)
		}
		code := codes[0]
		for m, cell := range cells {
			if cell == "" {
				continue
			}
			value := strings.ReplaceAll(strings.TrimSpace(strings.TrimSuffix(cell, code)), ",", ".")
			if !quoteValue.MatchString(value) || strings.Trim(value, "0.") == "" {
				return nil, fmt.Errorf("BMF CSV: invalid %s quote %q for %s", code, cell, months[m])
			}
			if table[m+1] == nil {
				table[m+1] = map[string]string{}
			}
			if _, dup := table[m+1][code]; dup {
				return nil, fmt.Errorf("BMF CSV: %s appears twice", code)
			}
			table[m+1][code] = value
		}
	}
	if first < 0 {
		return nil, errors.New("BMF CSV: no header with the months January to December; the layout changed")
	}
	for m := 1; m <= len(table); m++ {
		quotes := table[m]
		if quotes == nil {
			return nil, fmt.Errorf("BMF CSV: %s is missing before a later month", months[m-1])
		}
		if len(quotes) < 25 || !hasAll(quotes, coreCodes) {
			return nil, fmt.Errorf("BMF CSV: %s lists only %d currencies", months[m-1], len(quotes))
		}
		if m > 1 && !slices.Equal(slices.Sorted(maps.Keys(quotes)), slices.Sorted(maps.Keys(table[1]))) {
			return nil, fmt.Errorf("BMF CSV: %s lists different currencies from January", months[m-1])
		}
	}
	return table, nil
}

func monthColumns(row []string) int {
	for i := range row {
		if i+12 > len(row) {
			return -1
		}
		ok := true
		for m, name := range months {
			if !strings.HasPrefix(strings.TrimSpace(row[i+m]), name) {
				ok = false
				break
			}
		}
		if ok {
			return i
		}
	}
	return -1
}

func codesIn(cells []string) []string {
	var codes []string
	for _, c := range currencyCode.FindAllString(strings.Join(cells, " "), -1) {
		if c != "EUR" {
			codes = append(codes, c)
		}
	}
	return slices.Compact(slices.Sorted(slices.Values(codes)))
}

func hasAll(quotes map[string]string, codes []string) bool {
	for _, c := range codes {
		if _, ok := quotes[c]; !ok {
			return false
		}
	}
	return true
}

func monthKey(year, month int) string { return fmt.Sprintf("%04d-%02d", year, month) }

func mergeBMF(l, pending ledger, year int, table map[int]map[string]string, source string, today date.Date) ([]string, error) {
	var added []string
	for key := range l {
		if strings.HasPrefix(key, strconv.Itoa(year)+"-") {
			m, _ := strconv.Atoi(key[5:])
			if table[m] == nil {
				return nil, fmt.Errorf("BMF no longer lists %s; review the publication before importing", key)
			}
		}
	}
	for m := 1; m <= len(table); m++ {
		key, quotes := monthKey(year, m), table[m]
		if old, ok := l[key]; ok {
			if !maps.Equal(old.Quotes, quotes) {
				return nil, fmt.Errorf("BMF changed the published quotes for %s; review the differences before importing", key)
			}
			continue
		}
		next := date.Date{Year: year, Month: 1, Day: 1}.AddMonths(m)
		if today.Before(next) {
			return nil, fmt.Errorf("BMF lists %s before the month ended", key)
		}
		published := today
		if p, ok := pending[key]; ok && maps.Equal(p.Quotes, quotes) && !p.PublishedOn.Before(next) {
			published = p.PublishedOn
		}
		l[key] = publication{Quotes: quotes, Source: source, PublishedOn: published}
		added = append(added, key)
	}
	return added, nil
}

func bmfLinkFor(page []byte, year int) (string, error) {
	base, _ := url.Parse(bmfPortal)
	var found []string
	for _, m := range bmfLink.FindAllSubmatch(page, -1) {
		link, err := base.Parse(html.UnescapeString(string(m[1])))
		if err == nil && strings.Contains(link.Path, strconv.Itoa(year)) && !slices.Contains(found, link.String()) {
			found = append(found, link.String())
		}
	}
	if len(found) != 1 {
		return "", fmt.Errorf("BMF portal: expected one CSV for %d, found %d; the page layout changed", year, len(found))
	}
	return found[0], nil
}

func dueYears(l ledger, today date.Date) []int {
	latest := ""
	for key := range l {
		latest = max(latest, key)
	}
	closed := date.Date{Year: today.Year, Month: today.Month, Day: 1}.AddMonths(-1)
	start := closed.Year
	if latest != "" {
		d, err := date.Parse(latest + "-01")
		if err == nil {
			start = d.AddMonths(1).Year
		}
	}
	if latest >= monthKey(closed.Year, int(closed.Month)) {
		return nil
	}
	var years []int
	for y := start; y <= closed.Year; y++ {
		years = append(years, y)
	}
	return years
}

func runBMF(args []string) error {
	set, target, today := flags("bmf", "support/tax/countries/de/bmf.json")
	pendingFile := set.String("pending", "", "ledger from the open update pull request, to keep its first observation dates")
	file := set.String("file", "", "saved BMF CSV instead of downloading it")
	source := set.String("source", "", "official URL of the saved BMF CSV")
	_ = set.Parse(args)
	day, err := today()
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(*target)
	if err != nil {
		return err
	}
	l, err := readLedger(raw)
	if err != nil {
		return err
	}
	pending := ledger{}
	if *pendingFile != "" {
		data, err := os.ReadFile(*pendingFile)
		if err != nil {
			return err
		}
		if pending, err = readLedger(data); err != nil {
			return err
		}
	}
	years := dueYears(l, day)
	if *file != "" {
		u, err := url.Parse(*source)
		if err != nil || u.Scheme != "https" || u.Host != bmfHost {
			return errors.New("a saved BMF CSV needs its official -source URL")
		}
		year, err := strconv.Atoi(regexp.MustCompile(`20[0-9]{2}`).FindString(u.Path))
		if err != nil {
			return errors.New("the -source URL does not name the year of the table")
		}
		years = []int{year}
	}
	var page []byte
	var added []string
	for _, year := range years {
		link, data := *source, []byte(nil)
		if *file != "" {
			if data, err = os.ReadFile(*file); err != nil {
				return err
			}
		} else {
			if page == nil {
				if page, err = fetch(bmfPortal, bmfHost); err != nil {
					return err
				}
			}
			if link, err = bmfLinkFor(page, year); err != nil {
				return err
			}
			if data, err = fetch(link, bmfHost); err != nil {
				return err
			}
		}
		table, err := bmfTable(data)
		if err != nil {
			return err
		}
		got, err := mergeBMF(l, pending, year, table, link, day)
		if err != nil {
			return err
		}
		added = append(added, got...)
	}
	if len(added) == 0 {
		return nil
	}
	out, err := l.encode()
	if err != nil {
		return err
	}
	fmt.Printf("add BMF VAT exchange rates for %s\n", strings.Join(added, ", "))
	return writeFile(*target, out)
}
