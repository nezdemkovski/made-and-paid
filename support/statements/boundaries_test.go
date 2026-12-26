package statements

import (
	"strings"
	"testing"
)

func TestAmountColumnSelection(t *testing.T) {
	t.Parallel()
	first := 0
	if (CsvColumns{}).HasAmount() {
		t.Fatal("empty mapping has an amount")
	}
	for _, mapping := range []CsvColumns{{Amount: &first}, {Credit: &first}, {Debit: &first}} {
		if !mapping.HasAmount() {
			t.Fatalf("missing amount for %+v", mapping)
		}
	}
	for _, raw := range []string{"1,2,3", "(120", "120)"} {
		if amount, ok := ParseAmount(raw); ok {
			t.Errorf("%q accepted as %s", raw, amount)
		}
	}
}

func TestStatementRowIdentity(t *testing.T) {
	t.Parallel()
	vs, date, credit, debit, note := 0, 1, 2, 3, 4
	mapping := CsvColumns{PaymentReference: &vs, Date: &date, Credit: &credit, Debit: &debit, Note: &note}
	rows := mustCSVLines(t, [][]string{{"00123", "2026-02-01", "25", "0"}, {"123", "2026-02-01", "25", ""}}, mapping)
	if len(rows) != 2 || rows[0].Note != nil || !strings.HasSuffix(rows[1].ExternalID, ":2") {
		t.Fatalf("expected two occurrences of the same transaction: %+v", rows)
	}
	a := csvRow{"123", "2026-02-01", "25", "12"}
	b := csvRow{"123", "2026-02-01", "25", ""}
	if a.fingerprint(mapping, &credit, rows[0]) == b.fingerprint(mapping, &credit, rows[0]) {
		t.Fatal("nonzero debit omitted from transaction identity")
	}
}

func TestStatementWithoutOptionalBankDetails(t *testing.T) {
	t.Parallel()
	record := "075" + strings.Repeat("0", 45) + "000000012345" + "1" + strings.Repeat("0", 30) + "010226"
	lines := ParseGPC(record)
	if len(lines) != 1 || lines[0].PaidOn.String() != "2026-02-01" || lines[0].Amount.String() != "-123.45" || lines[0].Counterparty != nil {
		t.Fatalf("short record: %+v", lines)
	}
	if len(ParseGPC(record[:96])) != 0 {
		t.Fatal("incomplete date accepted")
	}
}

func TestGPCSeparatesThePrefixOnlyBeyondTenAccountDigits(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ account, want string }{
		{"0000001234567890", "1234567890/0800"},
		{"0000011234567890", "1-1234567890/0800"},
		{"0000190000123457", "19-123457/0800"},
	} {
		if got := str(gpcAccount(tc.account, "0800")); got != tc.want {
			t.Errorf("%s: got %s, want %s", tc.account, got, tc.want)
		}
	}
}

func TestGPCRecordTypeAndCentury(t *testing.T) {
	t.Parallel()
	raw := read(t, "vypis.gpc")
	for _, row := range strings.Split(raw, "\n") {
		if !strings.HasPrefix(row, "075") {
			continue
		}
		record := []rune(row)
		for _, tc := range []struct{ stamp, want string }{{"311269", "2069-12-31"}, {"010170", "1970-01-01"}} {
			copy(record[91:97], []rune(tc.stamp))
			input := strings.Join([]string{"076" + string(record[3:]), string(record[:96]), string(record)}, "\n")
			lines := ParseGPC(input)
			if len(lines) != 1 || lines[0].PaidOn.String() != tc.want {
				t.Fatalf("%s: expected one payment on %s, got %+v", tc.stamp, tc.want, lines)
			}
		}
		return
	}
	t.Fatal("missing GPC payment fixture")
}

func TestGPCSkipsZeroMovementsOfEitherSignButKeepsOneHeller(t *testing.T) {
	t.Parallel()
	for code, want := range map[string]string{"1": "-0.01", "2": "0.01", "5": "-0.01"} {
		prefix := "075" + strings.Repeat("0", 45)
		suffix := code + strings.Repeat("0", 30) + "010226"
		got := ParseGPC(prefix + "000000000000" + suffix + "\r\n" + prefix + "000000000001" + suffix)
		if len(got) != 1 || got[0].Amount.String() != want {
			t.Errorf("code %s: %+v", code, got)
		}
	}
}

func TestCSVRejectsBrokenQuotingAndSkipsRowsWithoutBookingDates(t *testing.T) {
	if _, _, err := ParseCSV("Date;Amount\n2026-12-01;\"10"); err == nil {
		t.Fatal("truncated amount accepted")
	}
	if h, r, err := ParseCSV(" ; ; "); err != nil || len(h)+len(r) != 0 {
		t.Fatal(h, r, err)
	}
	h, r, err := ParseCSV("Date;Amount;Payment Reference\nTotal;12;\n2026-12-01;12;INV-03\n2026-12-01;12;ORDER-03")
	if err != nil {
		t.Fatal(err)
	}
	lines, err := CSVWithReferences(r, SuggestColumns(h), FullReference)
	if err != nil || len(lines) != 2 || lines[0].ExternalID == lines[1].ExternalID || lines[0].LegacyFirstID == "" || lines[0].LegacyFirstID != lines[1].LegacyFirstID {
		t.Fatalf("%+v %v", lines, err)
	}
}

func TestGPCBlankDocumentAndMalformedFields(t *testing.T) {
	raw := "075" + strings.Repeat("0", 32) + strings.Repeat(" ", 13) + "000000012345" + "1" + strings.Repeat("0", 30) + "010226"
	lines := ParseGPC(raw + "\n" + strings.Replace(raw, "12345", "1234X", 1) + "\n" + strings.Replace(raw, "010226", "310226", 1))
	if len(lines) != 1 || lines[0].ExternalID != "gpc:-:2026-02-01:-12345:" {
		t.Fatalf("%+v", lines)
	}
	if _, ok := gpcDate("01226"); ok {
		t.Fatal("truncated date accepted")
	}
}
