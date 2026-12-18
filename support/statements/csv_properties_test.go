package statements

import (
	"fmt"
	"strings"
	"testing"
)

func checkCSVAmount(t *testing.T, whole uint32, cents uint8) int {
	t.Helper()
	digits := fmt.Sprint(whole)
	fraction := fmt.Sprintf("%02d", cents%100)
	canonical := digits + "." + fraction
	columns := SuggestColumns([]string{"Date", "Amount", "VS"})
	rows := [][]string{{"2026-12-01", canonical, "00123"}, {"2026-12-01", "-" + canonical, "00123"}}
	want := mustCSVLines(t, rows, columns)
	inputs := len(rows)
	zero := whole == 0 && fraction == "00"
	if zero && len(want) != 0 || !zero && (len(want) != 2 || want[0].Amount.String() != canonical || want[1].Amount.String() != "-"+canonical || want[0].ExternalID == want[1].ExternalID) {
		t.Fatalf("canonical %q: %+v", canonical, want)
	}
	for _, format := range []struct{ group, point string }{{" ", ","}, {".", ","}, {",", "."}, {"\u00a0", "."}} {
		grouped := digits
		for i := len(digits) - 3; i > 0; i -= 3 {
			grouped = grouped[:i] + format.group + grouped[i:]
		}
		raw := grouped + format.point + fraction + " Kč"
		rows[0][1], rows[1][1] = "+"+raw, "-"+raw
		got := mustCSVLines(t, rows, columns)
		inputs += len(rows)
		if len(got) != len(want) {
			t.Fatalf("%q: got %d lines, want %d", raw, len(got), len(want))
		}
		for i, line := range got {
			if line.Amount.String() != want[i].Amount.String() || line.ExternalID != want[i].ExternalID {
				t.Fatalf("%q: got %s, expected %s and stable identity", rows[i][1], line.Amount, want[i].Amount)
			}
		}
	}
	return inputs
}

func TestCSVAmounts(t *testing.T) {
	t.Parallel()
	inputs := 0
	for _, whole := range []uint32{0, 1, 9, 10, 99, 100, 999, 1000, 1001, 999999, 1000000, 4294967295} {
		for cents := range uint8(100) {
			inputs += checkCSVAmount(t, whole, cents)
		}
	}
	t.Logf("%d signed amount inputs", inputs)
}

func FuzzCSVAmounts(f *testing.F) {
	f.Add(uint32(0), uint8(0))
	f.Add(uint32(1234), uint8(50))
	f.Add(uint32(1000000), uint8(1))
	f.Fuzz(func(t *testing.T, whole uint32, cents uint8) {
		checkCSVAmount(t, whole, cents)
	})
}

func checkSplitCSV(t *testing.T, debit, credit string) {
	t.Helper()
	inputs, failures := 0, 0
	for _, delimiter := range []string{";", ",", "\t"} {
		for _, end := range []string{"\r\n", "\n", "\r"} {
			for _, blank := range []string{"", "0", "0.00"} {
				for _, order := range [][]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}} {
					row := func(fields ...string) string {
						return strings.Join([]string{fields[order[0]], fields[order[1]], fields[order[2]]}, delimiter) + end
					}
					csv := row("Date", debit, credit) + row("2026-12-01", "70", blank) + row("2026-12-02", blank, "100")
					headers, rows, err := ParseCSV(csv)
					if err != nil {
						t.Fatal(err)
					}
					lines := mustCSVLines(t, rows, SuggestColumns(headers))
					inputs++
					if len(lines) != 2 || lines[0].Amount.String() != "-70" || lines[1].Amount.String() != "100" {
						failures++
						if failures == 1 {
							t.Errorf("%q: got %+v, want -70 and +100", csv, lines)
						}
					}
				}
			}
		}
	}
	t.Logf("%s / %s: %d failures in %d statements", debit, credit, failures, inputs)
}

func TestCSVSplitColumns(t *testing.T) {
	t.Parallel()
	checkSplitCSV(t, "Debit", "Credit")
	checkSplitCSV(t, "Výdej", "Příjem")
}

func TestCSVPreservesCounterpartyDetails(t *testing.T) {
	t.Parallel()
	headers, rows, err := ParseCSV(read(t, "fio.csv"))
	if err != nil {
		t.Fatal(err)
	}
	for i := range headers {
		lines := mustCSVLines(t, rows, SuggestColumns(headers))
		if len(lines) != 2 || str(lines[0].Counterparty) != "Klient s.r.o." || str(lines[0].CounterpartyAccount) != "19-123457/0800" || str(lines[0].Note) != "Faktura; prosinec" || lines[1].CounterpartyAccount != nil || str(lines[1].Counterparty) != "Dodavatel" {
			t.Fatalf("column shift %d: unexpected counterparty or note in %+v", i, lines)
		}
		headers = append(headers[1:], headers[0])
		for j, row := range rows {
			rows[j] = append(row[1:], row[0])
		}
	}
}
