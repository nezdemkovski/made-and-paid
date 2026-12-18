package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"
)

func TestADraftIsAutosavedInTheBackground(t *testing.T) {
	client, account := ownerClient(t)
	buyer := asseco(t, client)

	for _, kind := range []struct{ path, table string }{{"/invoices", "invoices"}, {"/estimates", "estimates"}} {
		form := invoiceForm(buyer.ID, map[string]any{"draft": true, "autosave": true})
		if kind.table == "estimates" {
			form = estimateForm(buyer.ID, map[string]any{"draft": true, "autosave": true})
		}
		created := submit(t, client.From(kind.path+"/create"), http.MethodPost, kind.path, form).AssertRedirect(kind.path + "/create")
		id := int64(created.Flash[float64]("draftId"))
		if id == 0 {
			t.Fatalf("%s: no draftId", kind.table)
		}
		client.AssertDatabaseHas(kind.table, db.Values{"id": id, "account_id": account.ID, "draft": true, "autosaved": true})

		form["note"] = "Rozepsáno"
		submit(t, client.From(kind.path+"/create"), http.MethodPut, kind.path+"/"+itoa(id), form).AssertRedirect(kind.path + "/create")
		client.AssertDatabaseHas(kind.table, db.Values{"id": id, "note": "Rozepsáno", "autosaved": true})

		foreign := stranger(client)
		form["note"] = "Cizí"
		assertErrorPage(submit(t, foreign.From(kind.path+"/create"), http.MethodPut, kind.path+"/"+itoa(id), form), http.StatusNotFound)
		client.AssertDatabaseHas(kind.table, db.Values{"id": id, "note": "Rozepsáno"})
	}
}
