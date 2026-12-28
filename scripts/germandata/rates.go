package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/invopop/gobl/num"
	"go.laravel.com/date"
)

const (
	ratesHost    = "api.statistiken.bundesbank.de"
	ratesQuery   = "https://api.statistiken.bundesbank.de/rest/data/BBEX3/M..EUR.BB.AC.A02?format=sdmx_csv&detail=dataonly&startPeriod="
	daysToAppear = 10
)

var (
	quoteValue   = regexp.MustCompile(`^[0-9]{1,7}\.[0-9]{1,8}$`)
	currencyCode = regexp.MustCompile(`^[A-Z]{3}$`)
	monthPeriod  = regexp.MustCompile(`^20[0-9]{2}-(0[1-9]|1[0-2])$`)
	seriesKey    = map[string]string{
		"BBK_STD_FREQ":             "M",
		"BBK_ERX_PARTNER_CURRENCY": "EUR",
		"BBK_ERX_SERIES_TYPE":      "BB",
		"BBK_ERX_RATE_TYPE":        "AC",
		"BBK_ERX_SUFFIX":           "A02",
	}
)

type publication struct {
	Quotes      map[string]string `json:"quotes"`
	Source      string            `json:"source"`
	PublishedOn date.Date         `json:"published_on"`
}

type ledger map[string]publication

type averages map[string]map[string]string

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

func (l ledger) months() []string { return slices.Sorted(maps.Keys(l)) }

func monthKey(day date.Date) string { return fmt.Sprintf("%04d-%02d", day.Year, day.Month) }

func parseAverages(raw []byte) (averages, error) {
	reader := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))))
	reader.Comma = ';'
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("Bundesbank averages: %w", err)
	}
	if len(rows) == 0 {
		return nil, errors.New("Bundesbank averages: empty response")
	}
	column := map[string]int{}
	for i, name := range rows[0] {
		column[name] = i
	}
	for _, name := range slices.Concat(slices.Sorted(maps.Keys(seriesKey)), []string{"BBK_STD_CURRENCY", "TIME_PERIOD", "OBS_VALUE"}) {
		if _, ok := column[name]; !ok {
			return nil, fmt.Errorf("Bundesbank averages: no column %s; the layout changed", name)
		}
	}
	out := averages{}
	for _, row := range rows[1:] {
		for name, want := range seriesKey {
			if row[column[name]] != want {
				return nil, fmt.Errorf("Bundesbank averages: unexpected series in %q", row)
			}
		}
		month, code, value := row[column["TIME_PERIOD"]], row[column["BBK_STD_CURRENCY"]], row[column["OBS_VALUE"]]
		if value == "" {
			continue
		}
		if !monthPeriod.MatchString(month) || !currencyCode.MatchString(code) || !quoteValue.MatchString(value) || strings.Trim(value, "0.") == "" {
			return nil, fmt.Errorf("Bundesbank averages: invalid row %q", row)
		}
		if out[month] == nil {
			out[month] = map[string]string{}
		}
		if _, dup := out[month][code]; dup {
			return nil, fmt.Errorf("Bundesbank averages: %s appears twice in %s", code, month)
		}
		out[month][code] = value
	}
	return out, nil
}

func checkQuotes(month string, recorded, official map[string]string) error {
	if !maps.EqualFunc(recorded, official, func(string, string) bool { return true }) {
		return fmt.Errorf("%s: the Bundesbank lists other currencies than expected", month)
	}
	for _, code := range slices.Sorted(maps.Keys(recorded)) {
		a, err := num.AmountFromString(recorded[code])
		if err != nil {
			return err
		}
		b, err := num.AmountFromString(official[code])
		if err != nil {
			return err
		}
		if a.Exp() != b.Exp() || a.Subtract(b).Abs().Compare(num.MakeAmount(1, a.Exp())) > 0 {
			return fmt.Errorf("%s: %s is recorded as %s, but the Bundesbank average is %s", month, code, recorded[code], official[code])
		}
	}
	return nil
}

func dueMonths(l ledger, today date.Date) ([]date.Date, error) {
	recorded := l.months()
	if len(recorded) == 0 {
		return nil, errors.New("the ledger is empty")
	}
	latest, err := date.Parse(recorded[len(recorded)-1] + "-01")
	if err != nil {
		return nil, err
	}
	var due []date.Date
	for month := latest.AddMonths(1); !today.Before(month.AddMonths(1)); month = month.AddMonths(1) {
		due = append(due, month)
	}
	return due, nil
}

func addMonths(l, pending ledger, official averages, source string, today date.Date) ([]string, error) {
	due, err := dueMonths(l, today)
	if err != nil {
		return nil, err
	}
	recorded := l.months()
	for _, month := range recorded {
		if err := checkQuotes(month, l[month].Quotes, official[month]); err != nil {
			return nil, err
		}
	}
	currencies := l[recorded[len(recorded)-1]].Quotes
	var added []string
	for i, month := range due {
		key, quotes := monthKey(month), official[monthKey(month)]
		if quotes == nil {
			if i < len(due)-1 || !today.Before(month.AddMonths(1).AddDays(daysToAppear)) {
				return nil, fmt.Errorf("the Bundesbank has not published the averages for %s", key)
			}
			break
		}
		if !maps.EqualFunc(currencies, quotes, func(string, string) bool { return true }) {
			return nil, fmt.Errorf("%s: the Bundesbank lists other currencies than the month before", key)
		}
		entry := publication{Quotes: quotes, Source: source, PublishedOn: today}
		if proposed, ok := pending[key]; ok {
			if err := checkQuotes(key, proposed.Quotes, quotes); err != nil {
				return nil, fmt.Errorf("open proposal: %w", err)
			}
			entry = proposed
		}
		l[key] = entry
		added = append(added, key)
	}
	return added, nil
}

func runRates(args []string) error {
	set, target, today := flags("rates", "support/tax/countries/de/bmf.json")
	pendingFile := set.String("pending", "", "ledger from the open update pull request, to keep the reviewer's edits")
	file := set.String("file", "", "saved Bundesbank response instead of downloading it")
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
	due, err := dueMonths(l, day)
	if err != nil || len(due) == 0 {
		return err
	}
	link := ratesQuery + l.months()[0]
	data, err := source(*file, link, ratesHost)
	if err != nil {
		return err
	}
	official, err := parseAverages(data)
	if err != nil {
		return err
	}
	added, err := addMonths(l, pending, official, link, day)
	if err != nil || len(added) == 0 {
		return err
	}
	out, err := l.encode()
	if err != nil {
		return err
	}
	fmt.Printf("add VAT exchange rates for %s\n", strings.Join(added, ", "))
	return writeFile(*target, out)
}
