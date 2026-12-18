package feature_test

import "testing"

func TestEditFractionalStockReceipt(t *testing.T) {
	for _, tc := range []struct{ unit, total string }{
		{"1.00", "100.00"}, {"1.005", "100.50"}, {"0.00499", "0.50"}, {"0.00501", "0.50"},
	} {
		t.Run(tc.unit, func(t *testing.T) {
			s := newInvoicesAPI(t)
			item := addStock(t, s.web, "Micro", map[string]any{"quantity": "0"})
			l := line("Product", "100", tc.unit, "0")
			l["inventory_item_id"] = item.ID
			e := apiRecord(t, s.api, s.account, expenseForm(s.buyer.ID, map[string]any{"lines": []any{l}}))
			path := s.path("/expenses/" + itoa(e.ID))
			check := func(stage string) {
				t.Helper()
				s.api.Get(path).AssertOK().AssertJSONPath("total", tc.total)
				stock := stockOf(s.web, item.ID)
				move := expenseMove(stock, e.ID)
				if move == nil || str(stock.Quantity) != "100.000" {
					t.Fatalf("%s: expected one receipt for 100 units", stage)
				}
				if str(stock.PurchaseValue) != tc.total {
					t.Errorf("%s: 100 units at %s CZK, document %s, receipt unit price %s, stock value %s", stage, tc.unit, tc.total, move.Price, str(stock.PurchaseValue))
				}
			}
			check("created")
			s.api.PatchJSON(path, map[string]any{"private_note": "Details"}).AssertOK()
			check("edited")
			s.api.Delete(path).AssertNoContent()
			if got := str(stockOf(s.web, item.ID).Quantity); got != "0.000" {
				t.Fatalf("trashed: %s", got)
			}
			submit(t, s.web, "PUT", "/trashed-expenses/"+itoa(e.ID), nil).AssertRedirect("/expenses/" + itoa(e.ID))
			check("restored")
			tc.unit, tc.total = "1.005", "100.50"
			l["unit_price"] = tc.unit
			s.api.PatchJSON(path, map[string]any{"lines": []any{l}}).AssertOK()
			check("repriced")
		})
	}
}

func TestMarginUsesNetPrice(t *testing.T) {
	c, _ := ownerClient(t)
	c.TravelTo(day(t, "2026-11-01"))
	becomeVatPayer(t, c)
	b := asseco(t, c)
	for mode, p := range map[string]string{"without_vat": "100", "from_total_with_vat": "121"} {
		item := addStock(t, c, p, map[string]any{"purchase_price": "80"})
		l := line("Product", "1", p, "21")
		l["inventory_item_id"] = item.ID
		inv := stockInvoice(t, c, invoiceForm(b.ID, map[string]any{"vat_price_mode": mode, "lines": []any{l}}))
		if inv.Total.String() != "121.00" {
			t.Fatal(inv.Total)
		}
		found := false
		for _, m := range stockOf(c, item.ID).Moves {
			if m.InvoiceID != nil && *m.InvoiceID == inv.ID {
				found = true
				if str(m.Margin) != "20.0" {
					t.Errorf("%s margin %s, want 20.0", mode, str(m.Margin))
				}
			}
		}
		if !found {
			t.Fatal("missing invoice movement")
		}
	}
}
