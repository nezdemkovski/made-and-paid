package feature_test

import (
	"net/http"
	"testing"
)

func TestBankPairingLifecycle(t *testing.T) {
	for _, kind := range []string{"invoice", "expense"} {
		for _, mode := range []string{"automatic", "manual", "partial"} {
			t.Run(kind+"/"+mode, func(t *testing.T) {
				s := newInvoicesAPI(t)
				bank := newBankAccount(s.web, "CZK")
				onLedger(t, s.web, http.MethodPatch, bank.ID, "", map[string]any{"expense_pairing": true}, "LEDGER_ACCOUNT_SAVED")
				form := map[string]any{"payment_reference": "87452", "lines": []any{line("Parts", "1", "1000", "0")}}
				var id int64
				direction, sign := "incoming", ""
				if kind == "expense" {
					direction, sign = "outgoing", "-"
					id = apiRecord(t, s.api, s.account, expenseForm(s.buyer.ID, form)).ID
				} else {
					id = s.create(t, form).ID
				}
				doc := "/" + kind + "s/" + itoa(id)
				path := s.path(doc)
				amount, status, remaining := "1000.00", "paid", "0.00"
				if mode == "partial" {
					amount, status, remaining = "400.00", "open", "600.00"
				}
				vs := "87452"
				if mode == "manual" {
					vs = "99999"
				}
				file := "Date;Amount;VS\n2026-11-04;" + sign + amount + ";" + vs + "\n"
				mapping := columns("date_column", "0", "amount_column", "1", "payment_reference_column", "2")
				first := imported(t, s.web, bank.ID, "first.csv", file, mapping)
				if first.Imported != 1 || (first.Paired == 1) != (mode == "automatic") {
					t.Fatalf("import: %+v", first)
				}
				ledger := ledgerOf(s.web, bank.ID)
				if len(ledger.Movements) != 1 {
					t.Fatal(ledger)
				}
				mid := ledger.Movements[0].ID
				movement := "/bank/movements/" + itoa(mid)
				body := map[string]any{kind + "_id": id}
				checkLedger := func(paired bool) {
					t.Helper()
					l := ledgerOf(s.web, bank.ID)
					if l.Account.Balance != sign+amount || l.Account.MovementCount != 1 || len(l.Movements) != 1 {
						t.Fatalf("expected one movement for %s%s: %+v", sign, amount, l)
					}
					m := l.Movements[0]
					if m.ID != mid || m.Unpaired == paired || (m.Document != nil) != paired || paired && (m.Document.ID != id || m.Document.Type != kind) {
						t.Fatalf("expected paired=%t on %s: %+v", paired, doc, m)
					}
				}
				pair := func() {
					t.Helper()
					checkLedger(false)
					onMovement(t, s.web, movement, "/pairing", body, "MOVEMENT_PAIRED")
				}
				query := "?category=unpaired_payments&direction=" + direction
				if mode != "automatic" {
					active := todosOf(s.web, query)
					if len(active) != 1 || active[0].Movement == nil || active[0].Movement.ID != mid {
						t.Fatalf("expected a bank task for %d before pairing: %+v", mid, active)
					}
					pair()
				}
				for cycle := range 2 {
					checkLedger(true)
					assertFlashedError(submit(t, s.web.From(movement), http.MethodPost, movement+"/pairing", body), "MOVEMENT_RESOLVED")
					retry := imported(t, s.web, bank.ID, "retry.csv", file, mapping)
					if retry.Duplicates != 1 || retry.Imported != 0 {
						t.Fatal(retry)
					}
					if cycle == 1 {
						s.api.Delete(path).AssertNoContent()
						submit(t, s.web, http.MethodPut, "/trashed-"+kind+"s/"+itoa(id), nil)
					}
					checkLedger(true)
					paid := s.api.Get(path).AssertOK().AssertJSONPath("status", status).AssertJSONPath("remaining", remaining).AssertJSONPath("paid_amount", amount).AssertJSONCount("payments", 1).JSON[paymentsView]()
					if len(paid.Payments) != 1 {
						t.Fatal(paid)
					}
					s.api.Delete(path + "/payments/" + itoa(paid.Payments[0].ID)).AssertNoContent()
					checkLedger(false)
					s.api.Get(path).AssertOK().AssertJSONPath("remaining", "1000.00").AssertJSONCount("payments", 0)
					if list := unpairedOf(s.web, direction); len(list) != 1 || list[0].ID != mid {
						t.Fatalf("missing unpaired movement: %+v", list)
					}
					if cycle == 1 {
						s.guest.Command("todos:scan").AssertSuccessful()
					}
					todos := todosOf(s.web, query)
					if len(todos) != 1 || todos[0].Movement == nil || todos[0].Movement.ID != mid {
						t.Errorf("cycle %d: movement %d became unpaired but active bank tasks are %+v", cycle, mid, todos)
					}
					pair()
					checkLedger(true)
					if list := todosOf(s.web, query); len(list) != 0 {
						t.Errorf("tasks remain after pairing: %+v", list)
					}
				}
			})
		}
	}
}
