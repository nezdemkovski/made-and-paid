package statements

import "testing"

func TestCSVSplitAmountColumns(t *testing.T) {
	t.Parallel()
	checkSplitCSV(t, "Debit Amount", "Credit Amount")
}

func TestCSVNegativeNotation(t *testing.T) {
	t.Parallel()
	inputs, failures := 0, 0
	for _, raw := range []string{"0.01", "70", "1 000,00", "1,000.00", "1.000,00"} {
		for _, suffix := range []string{"", " Kč", " EUR"} {
			for _, signed := range []string{"−" + raw, "(" + raw + ")"} {
				inputs++
				amount, ok := ParseAmount(signed + suffix)
				if !ok || amount.Sign() >= 0 {
					failures++
					if failures == 1 {
						t.Errorf("%q not parsed as a debit, got %s", signed+suffix, amount)
					}
				}
			}
		}
	}
	t.Logf("%d inverted signs in %d inputs", failures, inputs)
}

func TestCSVNormalizedIdentity(t *testing.T) {
	t.Parallel()
	columns := SuggestColumns([]string{"Date", "Amount", "VS"})
	key := func(date, vs string) string {
		t.Helper()
		row := []string{date, "100", vs}
		lines := mustCSVLines(t, [][]string{row, row}, columns)
		if len(lines) != 2 || lines[0].ExternalID == lines[1].ExternalID || lines[0].PaidOn.String() != "2026-12-01" || str(lines[0].PaymentReference) != "123" {
			t.Fatalf("invalid pair for %q: %+v", row, lines)
		}
		return lines[0].ExternalID
	}
	want := key("2026-12-01", "123")
	inputs, failures := 0, 0
	for _, date := range []string{"2026-12-01", "01.12.2026", "1. 12. 26", "1/12/2026"} {
		for _, vs := range []string{"123", "000123", "VS: 123"} {
			inputs++
			if key(date, vs) != want {
				failures++
				if failures == 1 {
					t.Errorf("date %q and symbol %q changed identity", date, vs)
				}
			}
		}
	}
	t.Logf("%d unstable identities in %d equivalent statements", failures, inputs)
}

func TestBankCodeSuffix(t *testing.T) {
	t.Parallel()
	for code, want := range map[string]string{"0100": "123/0100", "0000": "123", "010": "123", "ABCD": "123", "": "123"} {
		got := gpcAccount("000123", code)
		if got == nil || *got != want {
			t.Errorf("bank code %q: want %s, got %v", code, want, got)
		}
	}
}

func TestCSVShortRowsAndWholeAmounts(t *testing.T) {
	t.Parallel()
	columns := SuggestColumns([]string{"Date", "Amount", "VS"})
	key := func(amount string) string {
		t.Helper()
		lines := mustCSVLines(t, [][]string{{"2026-12-01", amount}}, columns)
		if len(lines) != 1 || lines[0].PaymentReference != nil {
			t.Fatalf("expected one row without a variable symbol, got %+v", lines)
		}
		return lines[0].ExternalID
	}
	if key("100") != key("100.00") || key("10") == key("100") {
		t.Error("whole amount changed identity with trailing zeroes")
	}
}
