package statements

import (
	"crypto/sha256"
	"encoding/csv"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"github.com/invopop/gobl/currency"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

type CsvColumns struct {
	Date                *int `json:"date_column,omitempty"`
	Amount              *int `json:"amount_column,omitempty"`
	Credit              *int `json:"credit_column,omitempty"`
	Debit               *int `json:"debit_column,omitempty"`
	PaymentReference    *int `json:"payment_reference_column,omitempty"`
	Counterparty        *int `json:"counterparty_column,omitempty"`
	CounterpartyAccount *int `json:"counterparty_account_column,omitempty"`
	Note                *int `json:"note_column,omitempty"`
	ExternalID          *int `json:"external_id_column,omitempty"`
}

func (c CsvColumns) HasAmount() bool {
	return c.Amount != nil || c.Credit != nil || c.Debit != nil
}

var (
	currencyLabel = regexp.MustCompile(`(?i)^(?:[a-z]{3}|Kč|€|\$|£)|(?:[a-z]{3}|Kč|€|\$|£)$`)
	groupedAmount = regexp.MustCompile(`^\d{1,3}(?:(?: \d{3})+(?:[.,]\d+)?|(?:,\d{3})+\.\d+|(?:\.\d{3})+,\d+)$`)
	amountSpaces  = strings.NewReplacer("\u00a0", " ", "\u202f", " ", "−", "-")
	isoDate       = regexp.MustCompile(`^(\d{4})-(\d{1,2})-(\d{1,2})`)
	czechDate     = regexp.MustCompile(`^(\d{1,2})\s*[./]\s*(\d{1,2})\s*[./]\s*(\d{2,4})`)
	plainNumber   = regexp.MustCompile(`^(\d*)(?:\.(\d+))?$`)
	lineEnds      = strings.NewReplacer("\r\n", "\n", "\r", "\n")
)

func ParseCSV(text string) (headers []string, rows [][]string, err error) {
	reader := csv.NewReader(strings.NewReader(lineEnds.Replace(text)))
	reader.Comma, reader.FieldsPerRecord = delimiterOf(text), -1
	var all [][]string
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, nil, err
		}
		if !slices.ContainsFunc(row, func(c string) bool { return strings.TrimSpace(c) != "" }) {
			continue
		}
		for i := range row {
			row[i] = strings.TrimSpace(row[i])
		}
		all = append(all, row)
	}
	if len(all) == 0 {
		return []string{}, [][]string{}, nil
	}
	return all[0], all[1:], nil
}

func delimiterOf(text string) rune {
	first := lineBreak.Split(text, 2)[0]
	delimiters := []rune{';', ',', '\t'}
	slices.SortStableFunc(delimiters, func(a, b rune) int {
		return strings.Count(first, string(b)) - strings.Count(first, string(a))
	})
	return delimiters[0]
}

func ParseAmount(raw string) (numeric.Decimal, bool) {
	s := strings.TrimSpace(amountSpaces.Replace(raw))
	if s == "" {
		return decimal("", "0", "")
	}
	if label := currencyLabel.FindStringIndex(s); label != nil {
		unit := s[label[0]:label[1]]
		switch strings.ToUpper(unit) {
		case "€", "$", "£", "KČ":
		default:
			if currency.Code(strings.ToUpper(unit)).Validate() != nil {
				return numeric.Decimal{}, false
			}
		}
		s = strings.TrimSpace(s[:label[0]] + s[label[1]:])
	}
	sign := ""
	switch {
	case strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")"):
		sign = "-"
		s = strings.TrimSpace(s[1 : len(s)-1])
	case strings.HasPrefix(s, "-"), strings.HasPrefix(s, "+"):
		sign = s[:1]
		s = strings.TrimSpace(s[1:])
	}
	if groupedAmount.MatchString(s) {
		s = strings.ReplaceAll(s, " ", "")
		if strings.Contains(s, ",") && strings.Contains(s, ".") {
			if strings.LastIndex(s, ",") > strings.LastIndex(s, ".") {
				s = strings.ReplaceAll(s, ".", "")
			} else {
				s = strings.ReplaceAll(s, ",", "")
			}
		}
	}
	m := plainNumber.FindStringSubmatch(strings.Replace(s, ",", ".", 1))
	if m == nil || m[1] == "" && m[2] == "" {
		return numeric.Decimal{}, false
	}
	return decimal(sign, m[1], m[2])
}

func ParseDate(raw string) (date.Date, bool) {
	s := strings.TrimSpace(raw)
	var y, m, d string
	if g := isoDate.FindStringSubmatch(s); g != nil {
		y, m, d = g[1], g[2], g[3]
	} else if g := czechDate.FindStringSubmatch(s); g != nil {
		y, m, d = g[3], g[2], g[1]
		if len(y) == 2 {
			y = "20" + y
		}
	} else {
		return date.Date{}, false
	}
	parsed, err := date.Parse(y + "-" + pad2(m) + "-" + pad2(d))
	return parsed, err == nil
}

func pad2(s string) string {
	if len(s) < 2 {
		return "0" + s
	}
	return s
}

var columnHeaders = struct {
	date, amount, credit, debit, paymentReference, counterparty, counterpartyAccount, note, externalID *regexp.Regexp
}{
	date:                regexp.MustCompile(`(?i)datum|date|zaúčtován`),
	amount:              regexp.MustCompile(`(?i)^částka|objem|amount|^suma`),
	credit:              regexp.MustCompile(`(?i)příjem|kredit|credit`),
	debit:               regexp.MustCompile(`(?i)výdej|debet|debit`),
	paymentReference:    regexp.MustCompile(`(?i)variabilní|^vs$|variable|^payment[ _]reference$`),
	counterparty:        regexp.MustCompile(`(?i)název protiúčtu|protistrana|název|counterparty|name`),
	counterpartyAccount: regexp.MustCompile(`(?i)protiúčet|číslo účtu protistrany|account`),
	note:                regexp.MustCompile(`(?i)zpráva|poznámka|popis|message|note`),
	externalID:          regexp.MustCompile(`(?i)^id|id pohybu|id transakce|transaction id`),
}

func SuggestColumns(headers []string) CsvColumns {
	find := func(header *regexp.Regexp) *int {
		i := slices.IndexFunc(headers, func(name string) bool {
			if header == columnHeaders.amount && (columnHeaders.debit.MatchString(name) || columnHeaders.credit.MatchString(name)) {
				return false
			}
			return header.MatchString(name)
		})
		if i < 0 {
			return nil
		}
		return &i
	}
	h := columnHeaders
	return CsvColumns{
		Date:                find(h.date),
		Amount:              find(h.amount),
		Credit:              find(h.credit),
		Debit:               find(h.debit),
		PaymentReference:    find(h.paymentReference),
		Counterparty:        find(h.counterparty),
		CounterpartyAccount: find(h.counterpartyAccount),
		Note:                find(h.note),
		ExternalID:          find(h.externalID),
	}
}

type csvRow []string

func (row csvRow) value(column *int) string {
	if column == nil || *column < 0 || *column >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[*column])
}

func CsvLines(rows [][]string, columns CsvColumns) ([]StatementLine, error) {
	return csvLines(rows, columns, PaymentReference, false)
}

func CSVWithReferences(rows [][]string, columns CsvColumns, normalize func(string) string) ([]StatementLine, error) {
	return csvLines(rows, columns, normalize, true)
}

func csvLines(rows [][]string, columns CsvColumns, normalize func(string) string, full bool) ([]StatementLine, error) {
	previous := map[[sha256.Size]byte]int{}
	seen := map[[sha256.Size]byte]int{}
	var lines []StatementLine
	for i, fields := range rows {
		row := csvRow(fields)
		paidOn, ok := ParseDate(row.value(columns.Date))
		if !ok {
			continue
		}
		amount, column, ok := row.amount(columns)
		if !ok {
			return nil, fmt.Errorf("Invalid amount in CSV data row %d", i+1)
		}
		if amount.IsZero() {
			continue
		}
		reference := normalize(row.value(columns.PaymentReference))

		line := StatementLine{
			PaidOn:              paidOn,
			Amount:              amount,
			PaymentReference:    optional(reference),
			Counterparty:        optional(row.value(columns.Counterparty)),
			CounterpartyAccount: optional(row.value(columns.CounterpartyAccount)),
			Note:                optional(row.value(columns.Note)),
		}
		if bank := row.value(columns.ExternalID); bank != "" {
			line.ExternalID = "csv:" + bank
		} else {
			key := row.fingerprint(columns, column, line)
			seen[key]++
			if full {
				old := line
				old.PaymentReference = optional(PaymentReference(row.value(columns.PaymentReference)))
				oldKey := row.fingerprint(columns, column, old)
				previous[oldKey]++
				line.PreviousID = fmt.Sprintf("csv-row:%x:%d", oldKey, previous[oldKey])
				line.ExternalID = fmt.Sprintf("csv-full:%x:%d", key, seen[key])
			} else {
				line.ExternalID = fmt.Sprintf("csv-row:%x:%d", key, seen[key])
			}
		}
		lines = append(lines, line)
	}
	return lines, nil
}

func (row csvRow) amount(columns CsvColumns) (numeric.Decimal, *int, bool) {
	if columns.Amount != nil {
		amount, ok := ParseAmount(row.value(columns.Amount))
		return amount, columns.Amount, ok
	}
	credit, validCredit := ParseAmount(row.value(columns.Credit))
	debit, validDebit := ParseAmount(row.value(columns.Debit))
	if !validCredit || !validDebit || !credit.IsZero() && !debit.IsZero() {
		return numeric.Decimal{}, nil, false
	}
	if !credit.IsZero() {
		return credit, columns.Credit, true
	}
	return debit.Abs().Neg(), columns.Debit, true
}

func (row csvRow) fingerprint(columns CsvColumns, column *int, line StatementLine) [sha256.Size]byte {
	fields := slices.Clone(row)
	amount := line.Amount.String()
	if line.Amount.Scale() > 0 {
		amount = strings.TrimSuffix(strings.TrimRight(amount, "0"), ".")
	}
	fields[*column] = amount
	rawDate := row.value(columns.Date)
	prefix := isoDate.FindString(rawDate)
	if prefix == "" {
		prefix = czechDate.FindString(rawDate)
	}
	fields[*columns.Date] = line.PaidOn.String() + strings.TrimPrefix(rawDate, prefix)
	if reference := columns.PaymentReference; reference != nil && *reference >= 0 && *reference < len(fields) {
		fields[*reference] = valueOfReference(line)
	}
	if columns.Amount == nil {
		other := columns.Credit
		if column == columns.Credit {
			other = columns.Debit
		}
		if raw := row.value(other); raw != "" {
			if zero, ok := ParseAmount(raw); ok && zero.IsZero() {
				fields[*other] = ""
			}
		}
	}
	return sha256.Sum256(fmt.Appendf(nil, "%s|%s|%s|%q", line.PaidOn, amount, valueOfReference(line), fields))
}
