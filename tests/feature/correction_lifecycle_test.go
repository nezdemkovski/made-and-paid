package feature_test

import (
	"context"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/actions"
	"app/models"
)

func TestEditCorrectedInvoice(t *testing.T) {
	for _, state := range []string{"issued", "draft", "cancelled"} {
		for _, field := range []string{"currency", "contact_id", "document_type"} {
			t.Run(state+"/"+field, func(t *testing.T) {
				s := newInvoicesAPI(t)
				becomeVatPayer(t, s.web)
				i := s.create(t, map[string]any{"lines": []any{line("Work", "1", "1000", "0")}})
				j := s.create(t, map[string]any{"draft": state == "draft", "document_type": "correction", "corrected_invoice_id": i.ID, "note": "Rebate", "lines": []any{line("Discount", "1", "-10", "0")}})
				if state == "cancelled" {
					s.api.PostJSON(s.on(j.ID, "/cancellation"), nil).AssertOK()
				}
				s.api.PatchJSON(s.on(i.ID, ""), map[string]any{"private_note": "Details"}).AssertOK()
				patch := map[string]any{}
				switch field {
				case "currency":
					patch["currency"] = "EUR"
					patch["exchange_rate"] = "25"
				case "contact_id":
					patch["contact_id"] = asseco(t, s.web).ID
				case "document_type":
					patch["document_type"] = "proforma"
				}
				r := s.api.PatchJSON(s.on(i.ID, ""), patch)
				s.api.Get(s.on(j.ID, "")).AssertOK()
				assertAPIError(r, 400, "INVOICE_HAS_CORRECTION")
				s.api.Get(s.on(i.ID, "")).AssertOK().AssertJSONPath("currency", "CZK").AssertJSONPath("document_type", "invoice").AssertJSONPath("contact_id", float64(s.buyer.ID))
				result := s.api.PatchJSON(s.on(j.ID, ""), map[string]any{"private_note": "More details"})
				if result.Status != 200 {
					t.Errorf("after %v the correction no longer accepts a note (HTTP %d)", patch, result.Status)
				}
			})
		}
	}

}
func TestEditCorrectionAfterOriginalTrash(t *testing.T) {
	for _, step := range []string{"create", "restore", "purge"} {
		t.Run(step, func(t *testing.T) {
			s := newInvoicesAPI(t)
			becomeVatPayer(t, s.web)
			i := s.create(t, map[string]any{"lines": []any{line("Work", "1", "1000", "0")}})
			fields := map[string]any{"document_type": "correction", "corrected_invoice_id": i.ID, "note": "Rebate", "lines": []any{line("Discount", "1", "-10", "0")}}
			var id int64
			if step != "create" {
				id = s.create(t, fields).ID
				s.api.Delete(s.on(id, "")).AssertNoContent()
			}
			s.api.Delete(s.on(i.ID, "")).AssertNoContent()
			if step == "create" {
				assertAPIError(s.api.PostJSON(s.path("/invoices"), invoiceForm(s.buyer.ID, fields)), 400, "CORRECTION_INVOICE_NOT_FOUND")
				s.guest.AssertDatabaseCount("invoices", 1)
				return
			}
			if step == "purge" {
				submit(t, s.web, "DELETE", "/trashed-invoices/"+itoa(i.ID), nil).AssertRedirect("/trashed-invoices")
			}
			response := submit(t, s.web.From("/trashed-invoices"), "PUT", "/trashed-invoices/"+itoa(id), nil)
			assertFlashedError(response, "CORRECTION_INVOICE_NOT_FOUND").AssertRedirect("/trashed-invoices")
			s.api.Get(s.on(id, "")).AssertOK().AssertJSONPathWhere[string]("deleted_at", func(value string) bool { return value != "" })
		})
	}
}

func TestCorrectionRestoreAndOriginalTrash(t *testing.T) {
	for _, first := range []string{"restore", "trash"} {
		t.Run(first, func(t *testing.T) {
			c, user := committedClient(t)
			a := memberOf(c, user, models.RoleOwner, "Corrections")
			removeCommittedRow(t, c, "accounts", a.ID)
			web := c.ActingAs(&user)
			becomeVatPayer(t, web)
			buyer := asseco(t, web)
			i := issue(t, web, invoiceForm(buyer.ID, map[string]any{"lines": []any{line("Product", "1", "100", "0")}}))
			j := issue(t, web, invoiceForm(buyer.ID, map[string]any{"document_type": "correction", "corrected_invoice_id": i.ID, "note": "Rebate", "lines": []any{line("Discount", "1", "-10", "0")}}))
			ctx, cancel := context.WithTimeout(c.Context(), 10*time.Second)
			defer cancel()
			if err := actions.TrashInvoice(ctx, a.ID, j.ID); err != nil {
				t.Fatal(err)
			}
			restore := func(ctx context.Context) error { return actions.RestoreInvoice(ctx, a.ID, j.ID) }
			trash := func(ctx context.Context) error { return actions.TrashInvoice(ctx, a.ID, i.ID) }
			if first == "restore" {
				if err := overlappingWrites(t, ctx, restore, trash); !hasErrorCode(err, "INVOICE_HAS_CORRECTION") {
					t.Fatal(err)
				}
				for _, id := range []int64{i.ID, j.ID} {
					c.AssertDatabaseHas("invoices", db.Values{"id": id, "deleted_at": nil})
				}
			} else {
				if err := overlappingWrites(t, ctx, trash, restore); !hasErrorCode(err, "CORRECTION_INVOICE_NOT_FOUND") {
					t.Fatal(err)
				}
				for _, id := range []int64{i.ID, j.ID} {
					c.AssertDatabaseMissing("invoices", db.Values{"id": id, "deleted_at": nil})
				}
			}
		})
	}
}
