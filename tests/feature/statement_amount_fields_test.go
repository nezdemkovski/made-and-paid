package feature_test

import "testing"

func TestStatementAmountFields(t *testing.T) {
	for _, tc := range []struct{ name, amount, balance string }{
		{"credit", "250.00", "250.00"},
		{"minus", "−250,00", "-250.00"},
		{"grouped", "1 234,50 Kč", "1234.50"},
		{"exponent", "1E3", ""},
		{"broken digits", "12x34", ""},
		{"two amounts", "10 CZK 20 EUR", ""},
		{"unicode dash", "–250.00", ""},
		{"split sides", "100;75", ""},
		{"subcent", "0.004", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := ownerClient(t)
			bank := newBankAccount(c, "CZK")
			mapping := columns("date_column", "0", "amount_column", "1")
			header := "Date;Amount"
			if tc.name == "split sides" {
				mapping = columns("date_column", "0", "credit_column", "1", "debit_column", "2")
				header = "Date;Credit;Debit"
			}
			if tc.balance == "" {
				first := "2026-11-04;50"
				if tc.name == "split sides" {
					first += ";0"
				}
				importStatement(c, bank.ID, "amount.csv", header+"\n"+first+"\n2026-11-05;"+tc.amount+"\n", mapping).AssertRedirectBackWithErrors("file")
				c.AssertDatabaseCount("bank_statements", 0)
			} else {
				importStatement(c, bank.ID, "amount.csv", header+"\n2026-11-05;"+tc.amount+"\n", mapping).AssertRedirectBack()
			}
			ledger := ledgerOf(c, bank.ID)
			if tc.balance != "" {
				if ledger.Account.MovementCount != 1 || ledger.Account.Balance != tc.balance {
					t.Errorf("valid input %q: %+v", tc.amount, ledger.Account)
				}
				return
			}
			if ledger.Account.MovementCount == 0 && ledger.Account.Balance == "0.00" {
				return
			}
			t.Errorf("input %q created %d movements, balance %s CZK", tc.amount, ledger.Account.MovementCount, ledger.Account.Balance)
		})
	}
}
