package statements

import (
	"os"
	"testing"
)

func read(t *testing.T, name string) string {
	t.Helper()
	content, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return Decode(content)
}

func str(p *string) string {
	if p == nil {
		return "<nil>"
	}
	return *p
}

func TestAGpcStatementInWindows1250(t *testing.T) {
	text := read(t, "vypis.gpc")
	if !IsGPC(text) {
		t.Fatal("not recognised as GPC")
	}
	lines := ParseGPC(text)
	if len(lines) != 3 {
		t.Fatalf("lines: %d", len(lines))
	}
	credit := lines[0]
	if credit.PaidOn.String() != "2026-12-01" || credit.Amount.String() != "1210.50" || str(credit.PaymentReference) != "2026001" ||
		str(credit.Counterparty) != "Klient s.r.o." || str(credit.CounterpartyAccount) != "19-123457/0800" {
		t.Fatalf("credit: %+v %s %s %s", credit, str(credit.PaymentReference), str(credit.Counterparty), str(credit.CounterpartyAccount))
	}
	if credit.ExternalID != "gpc:0000000004711:2026-12-01:121050:2026001" {
		t.Fatalf("external id: %s", credit.ExternalID)
	}
	if debit := lines[1]; debit.Amount.String() != "-99.00" || debit.PaymentReference != nil {
		t.Fatalf("debit: %s %s", debit.Amount, str(debit.PaymentReference))
	}
	if hellers := lines[2]; hellers.Amount.String() != "-0.29" || str(hellers.Counterparty) != "Žluťoučký kůň" {
		t.Fatalf("hellers: %s %q", hellers.Amount, str(hellers.Counterparty))
	}
}

func TestACsvStatementWithItsDelimiterAndQuotes(t *testing.T) {
	text := read(t, "fio.csv")
	if IsGPC(text) {
		t.Fatal("a CSV taken for GPC")
	}
	headers, rows, err := ParseCSV(text)
	if err != nil {
		t.Fatal(err)
	}
	if len(headers) != 8 || headers[0] != "Datum" || len(rows) != 2 || rows[0][6] != "Faktura; prosinec" || rows[0][1] != "1 210,00" {
		t.Fatalf("headers %q rows %q", headers, rows)
	}
	columns := SuggestColumns(headers)
	want := map[string]*int{"date": columns.Date, "amount": columns.Amount, "vs": columns.PaymentReference, "counterparty": columns.Counterparty,
		"account": columns.CounterpartyAccount, "note": columns.Note, "id": columns.ExternalID}
	for name, at := range map[string]int{"date": 0, "amount": 1, "vs": 3, "counterparty": 4, "account": 5, "note": 6, "id": 7} {
		if want[name] == nil || *want[name] != at {
			t.Errorf("%s column: %v, want %d", name, want[name], at)
		}
	}
	lines := mustCSVLines(t, rows, columns)
	if len(lines) != 2 || lines[0].Amount.String() != "1210.00" || str(lines[0].PaymentReference) != "2026001" || lines[0].ExternalID != "csv:26001" ||
		lines[1].Amount.String() != "-99.00" || lines[1].PaymentReference != nil || str(lines[1].Note) != "Nákup" {
		t.Fatalf("lines: %+v", lines)
	}
}

func TestCzechAndEnglishNumbersAndDates(t *testing.T) {
	for raw, want := range map[string]string{"1 234,50 Kč": "1234.50", "-1,234.50": "-1234.50", "1.234,5": "1234.5", "+42": "42", ".5": "0.5", "": "0"} {
		got, ok := ParseAmount(raw)
		if !ok || got.String() != want {
			t.Errorf("ParseAmount(%q) = %s %v, want %s", raw, got, ok, want)
		}
	}
	if _, ok := ParseAmount("1.234.567"); ok {
		t.Error("two decimal points read as a number")
	}
	for raw, want := range map[string]string{"1. 2. 2026": "2026-02-01", "2026-12-31": "2026-12-31", "31/12/26": "2026-12-31", "2026-1-5 10:00": "2026-01-05"} {
		got, ok := ParseDate(raw)
		if !ok || got.String() != want {
			t.Errorf("ParseDate(%q) = %s %v, want %s", raw, got, ok, want)
		}
	}
	if _, ok := ParseDate("31. 2. 2026"); ok {
		t.Error("an impossible date was read")
	}
}

func TestCreditAndDebitColumnsAndRepeatedLines(t *testing.T) {
	credit, debit, vs := 1, 2, 3
	lines := mustCSVLines(t, [][]string{
		{"2026-12-01", "500", "", "123"},
		{"2026-12-02", "", "80", "0042"},
		{"2026-12-02", "", "80", "0042"},
		{"2026-12-03", "", "", "1"},
	}, CsvColumns{Date: new(0), Credit: &credit, Debit: &debit, PaymentReference: &vs})
	if len(lines) != 3 || lines[0].Amount.String() != "500" || str(lines[0].PaymentReference) != "123" ||
		lines[1].Amount.String() != "-80" || str(lines[1].PaymentReference) != "42" {
		t.Fatalf("lines: %+v", lines)
	}
	if lines[1].ExternalID == lines[2].ExternalID || lines[0].ExternalID == lines[1].ExternalID {
		t.Fatalf("ids: %s %s %s", lines[0].ExternalID, lines[1].ExternalID, lines[2].ExternalID)
	}
}

func TestPaymentReferencesKeepOnlyTheirDigits(t *testing.T) {
	if got := PaymentReference(" VS: 000123/4 "); got != "1234" {
		t.Fatal(got)
	}
}

func TestCsvIdentityKeepsAmountsAndTransactionDetailsDistinct(t *testing.T) {
	t.Parallel()
	columns := CsvColumns{Date: new(0), Credit: new(1), Debit: new(2)}
	identity := func(row ...string) StatementLine {
		t.Helper()
		return mustCSVLines(t, [][]string{row}, columns)[0]
	}
	in := identity("2026-12-01 10:00", "1234.50", "0.00", "A")
	out := identity("2026-12-01 10:00", "0.00", "1234.50", "A")
	if in.ExternalID != identity("2026-12-01 10:00", "1 234,5", "0", "A").ExternalID ||
		out.ExternalID != identity("2026-12-01 10:00", "0", "1234.5", "A").ExternalID {
		t.Error("equivalent amounts changed the movement ID")
	}
	for _, different := range []StatementLine{
		out, identity("2026-12-01 10:01", "1234.50", "0.00", "A"),
		identity("2026-12-01 10:00", "1234.50", "0.00", "B"),
		identity("2026-12-01 10:00", "1234.51", "0.00", "A"),
	} {
		if in.ExternalID == different.ExternalID {
			t.Errorf("different movement has the same ID: %v", different)
		}
	}
}

func mustCSVLines(t *testing.T, rows [][]string, columns CsvColumns) []StatementLine {
	t.Helper()
	lines, err := CsvLines(rows, columns)
	if err != nil {
		t.Fatal(err)
	}
	return lines
}

func TestStatementAmountsRequireOneUnambiguousValue(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{"XYZ 100", "12x34", "1E3", "–250", "-", "10 CZK 20 EUR", "1.2.3,40", "(−5)", "12 34", "EUR 100 Kč", "+"} {
		if got, ok := ParseAmount(raw); ok {
			t.Errorf("%q parsed as %s", raw, got)
		}
	}
	for raw, want := range map[string]string{"−1 234,50 Kč": "-1234.50", "(1,234.50) EUR": "-1234.50", "HUF 100": "100", "CZK 1234.500": "1234.500", "0.004": "0.004", "1 234,504 KWD": "1234.504"} {
		if got, ok := ParseAmount(raw); !ok || got.String() != want {
			t.Errorf("%q parsed as %s", raw, got)
		}
	}
	for _, row := range [][]string{{"100", "75"}, {"100", "bad"}, {"broken", "75"}} {
		_, err := CsvLines([][]string{append([]string{"2026-01-01"}, row...)}, CsvColumns{Date: new(0), Credit: new(1), Debit: new(2)})
		if err == nil {
			t.Errorf("accepted split amounts %v", row)
		}
	}
}

func TestPaymentReferenceColumn(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"Payment reference", "payment_reference", "VS"} {
		columns := SuggestColumns([]string{"Date", "Amount", name})
		if columns.PaymentReference == nil || *columns.PaymentReference != 2 {
			t.Errorf("missing column %q", name)
		}
	}
}
