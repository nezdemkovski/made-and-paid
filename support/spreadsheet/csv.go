package spreadsheet

import (
	"bytes"
	"encoding/csv"
	"strings"
)

type Record map[string]string

func (r Record) Has(key string) bool {
	_, ok := r[key]
	return ok
}

func ReadCSV(text string, separator rune) ([]string, []Record, error) {
	reader := csv.NewReader(strings.NewReader(strings.TrimPrefix(text, "\ufeff")))
	reader.Comma, reader.LazyQuotes, reader.FieldsPerRecord = separator, true, -1
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, nil, err
	}
	rows = withoutBlankRows(rows)
	if len(rows) == 0 {
		return []string{}, []Record{}, nil
	}
	keys := make([]string, len(rows[0]))
	for i, k := range rows[0] {
		keys[i] = strings.ToLower(strings.TrimSpace(k))
	}
	records := make([]Record, 0, len(rows)-1)
	for _, row := range rows[1:] {
		r := Record{}
		for i, k := range keys {
			if i < len(row) {
				r[k] = strings.TrimSpace(row[i])
			} else {
				r[k] = ""
			}
		}
		records = append(records, r)
	}
	return keys, records, nil
}

func withoutBlankRows(rows [][]string) [][]string {
	out := rows[:0]
	for _, row := range rows {
		if strings.TrimSpace(strings.Join(row, "")) != "" {
			out = append(out, row)
		}
	}
	return out
}

func PlainCSV(rows [][]string) []byte {
	var b bytes.Buffer
	_ = csv.NewWriter(&b).WriteAll(rows)
	return b.Bytes()
}
