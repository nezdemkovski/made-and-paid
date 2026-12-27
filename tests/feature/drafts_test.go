package feature_test

import (
	"net/http"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/jobs"
	"app/models"
)

type draftKind struct {
	path, table, page string
	form              func(contactID int64, overrides map[string]any) map[string]any
}

var draftKinds = []draftKind{
	{"/invoices", "invoices", "InvoiceDrafts/Index", invoiceForm},
	{"/estimates", "estimates", "EstimateDrafts/Index", estimateForm},
}

func draftSaved(t *testing.T, client *laraveltest.Client, kind draftKind, form map[string]any) int64 {
	t.Helper()
	if form["autosave"] == true {
		id := int64(submit(t, client.From(kind.path+"/create"), http.MethodPost, kind.path, form).AssertRedirect(kind.path + "/create").Flash[float64]("draftId"))
		if id == 0 {
			t.Fatalf("%s: no draftId", kind.table)
		}
		return id
	}
	res := submit(t, client, http.MethodPost, kind.path, form).AssertRedirectContains(kind.path + "/")
	return int64(res.Prop[map[string]any](kind.table[:len(kind.table)-1])["id"].(float64))
}

func draftsPage(client *laraveltest.Client, kind draftKind) *webtest.Response {
	return client.Get("/drafts" + kind.path).AssertOK().AssertInertia(kind.page)
}

func TestTheDraftsPagesListManualAndAutosavedDrafts(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)

	for _, kind := range draftKinds {
		draftsPage(client, kind).AssertProp("drafts.manual", []any{}).AssertProp("drafts.autosaved", []any{})

		auto := draftSaved(t, client, kind, kind.form(buyer.ID, map[string]any{"draft": true, "autosave": true,
			"lines": []any{line("", "1", "0", "0"), line("Rozepsaná práce", "1", "100", "0")}}))
		manual := draftSaved(t, client, kind, kind.form(buyer.ID, map[string]any{"draft": true}))
		draftSaved(t, client, kind, kind.form(buyer.ID, nil))
		trashed := draftSaved(t, client, kind, kind.form(buyer.ID, map[string]any{"draft": true}))
		submit(t, client, http.MethodDelete, kind.path+"/"+itoa(trashed), nil)

		draftsPage(client, kind).
			AssertProp("drafts.autosaved.0.id", auto).AssertProp("drafts.autosaved.0.autosaved", true).
			AssertProp("drafts.autosaved.0.description", "Rozepsaná práce").AssertProp("drafts.autosaved.0.contact_id", buyer.ID).
			AssertProp("drafts.autosaved.0.contact_name", "Asseco Central Europe, a.s.").AssertPropCount("drafts.autosaved", 1).
			AssertProp("drafts.manual.0.id", manual).AssertProp("drafts.manual.0.autosaved", false).AssertPropCount("drafts.manual", 1)
		client.Get(kind.path+"/"+itoa(auto)).AssertProp(kind.table[:len(kind.table)-1]+".autosaved", true)

		foreign := stranger(client)
		draftsPage(foreign, kind).AssertProp("drafts.manual", []any{}).AssertProp("drafts.autosaved", []any{})
	}
}

func TestADraftSavedByHandOrKeptStaysManual(t *testing.T) {
	client, account := ownerClient(t)
	buyer := asseco(t, client)

	for _, kind := range draftKinds {
		auto := draftSaved(t, client, kind, kind.form(buyer.ID, map[string]any{"draft": true, "autosave": true}))
		submit(t, client, http.MethodPut, kind.path+"/"+itoa(auto), kind.form(buyer.ID, map[string]any{"draft": true})).
			AssertRedirect(kind.path + "/" + itoa(auto))
		client.AssertDatabaseHas(kind.table, db.Values{"id": auto, "draft": true, "autosaved": false})

		auto = draftSaved(t, client, kind, kind.form(buyer.ID, map[string]any{"draft": true, "autosave": true}))
		foreign := stranger(client)
		assertErrorPage(submit(t, foreign, http.MethodPut, "/drafts"+kind.path+"/"+itoa(auto), nil), http.StatusNotFound)
		client.AssertDatabaseHas(kind.table, db.Values{"id": auto, "autosaved": true})

		submit(t, client.From("/drafts"+kind.path), http.MethodPut, "/drafts"+kind.path+"/"+itoa(auto), nil).
			AssertRedirect("/drafts"+kind.path).AssertInertia(kind.page).AssertFlash("toast.code", "DRAFT_KEPT").
			AssertProp("drafts.autosaved", []any{})
		client.AssertDatabaseHas(kind.table, db.Values{"id": auto, "account_id": account.ID, "draft": true, "autosaved": false})

		submit(t, client.From(kind.path+"/"+itoa(auto)+"/edit"), http.MethodPut, kind.path+"/"+itoa(auto),
			kind.form(buyer.ID, map[string]any{"draft": true, "autosave": true, "note": "Dál rozepsáno"}))
		client.AssertDatabaseHas(kind.table, db.Values{"id": auto, "note": "Dál rozepsáno", "autosaved": false})

		final := draftSaved(t, client, kind, kind.form(buyer.ID, nil))
		assertErrorPage(submit(t, client, http.MethodPut, "/drafts"+kind.path+"/"+itoa(final), nil), http.StatusNotFound)
	}
}

func TestADraftIsDeletedForGood(t *testing.T) {
	client, _ := inboxOwner(t)
	buyer := asseco(t, client)

	for _, kind := range draftKinds {
		draft := draftSaved(t, client, kind, kind.form(buyer.ID, map[string]any{"draft": true, "autosave": true}))
		file := uploadFile(t, client, kind.path+"/create", "priloha.pdf", pdf)
		submit(t, client, http.MethodPut, kind.path+"/"+itoa(draft), kind.form(buyer.ID, map[string]any{"draft": true, "attachment_ids": []int64{file.ID}}))
		path := client.Find[models.File](file.ID).Path

		foreign := stranger(client)
		assertErrorPage(submit(t, foreign, http.MethodDelete, "/drafts"+kind.path+"/"+itoa(draft), nil), http.StatusNotFound)
		client.AssertDatabaseHas(kind.table, db.Values{"id": draft})

		submit(t, client.From("/drafts"+kind.path), http.MethodDelete, "/drafts"+kind.path+"/"+itoa(draft), nil).
			AssertRedirect("/drafts"+kind.path).AssertFlash("toast.code", "DRAFT_DELETED").AssertProp("drafts.manual", []any{})
		client.AssertDatabaseMissing(kind.table, db.Values{"id": draft})
		client.AssertDatabaseMissing("files", db.Values{"id": file.ID})
		client.Disk("local").AssertMissing(path)

		final := draftSaved(t, client, kind, kind.form(buyer.ID, nil))
		assertErrorPage(submit(t, client, http.MethodDelete, "/drafts"+kind.path+"/"+itoa(final), nil), http.StatusNotFound)
		client.AssertDatabaseHas(kind.table, db.Values{"id": final, "deleted_at": nil})
	}
}

func TestAutosavedDraftsAreKeptForSevenDays(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	client.TravelTo(day(t, "2026-11-20"))
	old := map[string]int64{}
	manual := map[string]int64{}
	for _, kind := range draftKinds {
		old[kind.table] = draftSaved(t, client, kind, kind.form(buyer.ID, map[string]any{"draft": true, "autosave": true}))
		manual[kind.table] = draftSaved(t, client, kind, kind.form(buyer.ID, map[string]any{"draft": true}))
	}
	client.TravelTo(day(t, "2026-11-24"))
	recent := map[string]int64{}
	for _, kind := range draftKinds {
		recent[kind.table] = draftSaved(t, client, kind, kind.form(buyer.ID, map[string]any{"draft": true, "autosave": true}))
	}

	client.TravelTo(day(t, "2026-11-27").Add(12 * time.Hour))
	client.Attempt(jobs.PurgeAutosavedDrafts{}).AssertSucceeded()

	for _, kind := range draftKinds {
		client.AssertDatabaseMissing(kind.table, db.Values{"id": old[kind.table]})
		client.AssertDatabaseHas(kind.table, db.Values{"id": manual[kind.table]})
		client.AssertDatabaseHas(kind.table, db.Values{"id": recent[kind.table]})
	}
}
