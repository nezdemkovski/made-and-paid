package main

import (
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/support/tax/countries/cz/vat"
	"app/tests"
)

func TestSampleSeedsConsistentBooks(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	ctx := client.Context()
	if err := sampleFor(ctx, user); err != nil {
		t.Fatal(err)
	}

	membership, err := model.Query[models.Membership]().WhereEq("user_id", user.ID).WhereEq("is_default", true).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	account := membership.AccountID

	outside, err := db.Table("bank_movements").Join("bank_accounts", "bank_accounts.id", "=", "bank_movements.bank_account_id").
		WhereEq("bank_movements.account_id", account).WhereEq("bank_accounts.kind", models.BankAccountKindBank).
		WhereNe("bank_movements.origin", models.MovementImport).Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if outside != 0 {
		t.Errorf("bank accounts hold %d movements that are not on an imported statement", outside)
	}

	corrections, err := model.Query[models.Invoice]().WhereEq("account_id", account).WhereEq("document_type", models.DocumentTypeCorrection).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(corrections) == 0 {
		t.Fatal("no credit notes were seeded")
	}
	for _, c := range corrections {
		refunds, err := db.Table("bank_movements").Join("invoice_payments", "invoice_payments.id", "=", "bank_movements.matched_invoice_payment_id").
			WhereEq("invoice_payments.invoice_id", c.ID).WhereEq("bank_movements.origin", models.MovementImport).
			WhereEq("bank_movements.pairing_state", models.PairingPaired).Count(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if c.Status != models.InvoicePaid || refunds != 1 {
			t.Errorf("credit note %s is %s with %d paired statement refunds, want paid with 1", *c.Number, c.Status, refunds)
		}
	}

	codes, err := db.Table("invoices").WhereEq("account_id", account).WhereEq("transferred_tax_liability", true).
		Distinct().Pluck[*string](ctx, "reverse_charge_code")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, c := range codes {
		if c == nil {
			t.Fatal("an EU invoice has no supply code")
		}
		seen[*c] = true
	}
	if !seen[string(vat.SupplyGoods)] || !seen[string(vat.SupplyServices)] {
		t.Errorf("EU supply codes = %v, want both goods and services", seen)
	}

	paid, err := db.Table("bank_movements").WhereEq("account_id", account).WhereLike("external_id", "csv:vat-____-__", true).Sum[numeric.Decimal](ctx, "amount")
	if err != nil {
		t.Fatal(err)
	}
	ctx, err = actions.WithAccountLocation(models.WithMembership(auth.WithUser(ctx, &user), membership), account)
	if err != nil {
		t.Fatal(err)
	}
	var owed numeric.Decimal
	today := models.Today(ctx)
	first := date.Date{Year: today.Year, Month: today.Month, Day: 1}.AddMonths(1 - sampleMonths)
	years := map[int][]actions.VatPeriodSummary{}
	for month := first; month.Before(today); month = month.AddMonths(1) {
		if _, ok := years[month.Year]; !ok {
			summary, err := actions.VatYearOf(ctx, account, month.Year)
			if err != nil {
				t.Fatal(err)
			}
			years[month.Year] = summary.Periods
		}
		if !month.AddMonths(1).AddDays(21).Before(today) {
			continue
		}
		for _, p := range years[month.Year] {
			if p.Month != nil && *p.Month == int(month.Month) && p.OwnTax.Sign() > 0 {
				owed = owed.Add(p.OwnTax)
			}
		}
	}
	if owed.Sign() == 0 || paid.Neg().Cmp(owed) != 0 {
		t.Errorf("VAT paid to the tax office = %s, want %s", paid.Neg(), owed)
	}
}
