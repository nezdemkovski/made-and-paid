package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/models"
)

func mergeCandidates(client *laraveltest.Client, id int64) *webtest.Response {
	return contactDetail(client, id, "").ReloadOnly("merge")
}

func TestAContactMergesAnotherWithEverythingItHas(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	keep := addContact(t, client, map[string]any{"name": "Dvojnik s.r.o.", "identities": ico("24680133"), "city": "Praha", "email": ""})
	other := addContact(t, client, map[string]any{"name": " DVOJNIK S.R.O. ", "type": "supplier", "city": "Brno", "phone": "123456789", "email": "dvojnik@example.com", "due": 30})
	sameIco := addContact(t, client, map[string]any{"name": "Jiné jméno", "identities": ico("246 80 133")})
	addContact(t, client, map[string]any{"name": "Někdo jiný"})

	inv := sell(t, client, other.ID, "2026-11-02", "1000", nil)
	est := offer(t, client, estimateForm(other.ID, map[string]any{"lines": []any{line("MP line", "1", "100", "21")}}))
	exp := buy(t, client, other.ID, "2026-11-03", "300")
	gen := saveGenerator(t, client, recurringForm(other.ID, map[string]any{"start_on": "2027-01-10"}))
	saveGenerator(t, client, generatorForm(other.ID, map[string]any{"name": "One-off hosting"}))
	deletedInvoice := sell(t, client, other.ID, "2026-11-04", "200", nil)
	deletedExpense := buy(t, client, other.ID, "2026-11-05", "80")
	submit(t, client, http.MethodDelete, "/invoices/"+itoa(deletedInvoice.ID), nil).AssertFlash("toast.code", "INVOICE_TRASHED")
	submit(t, client, http.MethodDelete, "/expenses/"+itoa(deletedExpense.ID), nil).AssertFlash("toast.code", "EXPENSE_TRASHED")
	deal := openDeal(t, client, map[string]any{"contact_id": other.ID, "name": "Nový web", "deal_flow_id": newDealFlow(t, client, "Obchody")})

	candidates := mergeCandidates(client, keep.ID).AssertProp("merge.contact.id", keep.ID).AssertProp("merge.contact.invoice_count", 0).
		AssertProp("merge.candidates.0.id", other.ID).AssertProp("merge.candidates.0.invoice_count", 1).
		AssertProp("merge.candidates.0.expense_count", 1).AssertProp("merge.candidates.0.recurring_count", 1).
		AssertProp("merge.candidates.1.id", sameIco.ID).AssertProp("merge.candidates.1.invoice_count", 0).
		AssertProp("merge.candidates.1.expense_count", 0).AssertProp("merge.candidates.1.recurring_count", 0).
		Prop[[]any]("merge.candidates")
	if len(candidates) != 2 {
		t.Fatalf("candidates %v", candidates)
	}

	submit(t, client, http.MethodPost, "/contacts/"+itoa(keep.ID)+"/merges", map[string]any{"other_id": other.ID}).
		AssertRedirect("/contacts/"+itoa(keep.ID)).AssertFlash("toast.code", "CONTACTS_MERGED").
		AssertProp("contact.name", "Dvojnik s.r.o.").AssertProp("contact.type", "both").AssertProp("contact.city", "Praha").
		AssertProp("contact.email", nil).AssertProp("contact.phone", nil).AssertProp("contact.due", 30).AssertProp("contact.identities.0.code", "24680133").
		AssertPropMissing("contact.invoice_count").AssertPropMissing("contact.expense_count").AssertPropMissing("contact.recurring_count")
	estimatePage(client, est.ID).AssertProp("estimate.client.city", "Brno").AssertProp("estimate.total", "121.00")
	for table, id := range map[string]int64{"invoices": inv.ID, "estimates": est.ID, "expenses": exp.ID, "generators": gen.ID, "deals": deal.ID} {
		client.AssertDatabaseHas(table, db.Values{"id": id, "contact_id": keep.ID})
	}
	client.AssertDatabaseHas("events", db.Values{"invoice_id": inv.ID, "contact_id": keep.ID})
	client.AssertDatabaseMissing("events", db.Values{"contact_id": other.ID})
	client.AssertDatabaseMissing("contacts", db.Values{"id": other.ID})
	assertErrorPage(client.Get("/contacts/"+itoa(other.ID)), http.StatusNotFound)
	mergeCandidates(client, keep.ID).AssertProp("merge.contact.invoice_count", 1).AssertProp("merge.candidates.0.id", sameIco.ID)

	submit(t, client.From("/contacts/"+itoa(keep.ID)), http.MethodPost, "/contacts/"+itoa(keep.ID)+"/merges", map[string]any{"other_id": keep.ID}).
		AssertRedirectBackWithErrors("other_id")
	submit(t, client.From("/contacts/"+itoa(keep.ID)), http.MethodPost, "/contacts/"+itoa(keep.ID)+"/merges", map[string]any{}).
		AssertRedirectBackWithErrors("other_id")
	assertErrorPage(submit(t, client, http.MethodPost, "/contacts/"+itoa(keep.ID)+"/merges", map[string]any{"other_id": other.ID}), http.StatusNotFound)

	reader := joined(client, account, models.RoleRead)
	mergeCandidates(reader, keep.ID).AssertProp("merge.candidates.0.id", sameIco.ID)
	submit(t, reader, http.MethodPost, "/contacts/"+itoa(keep.ID)+"/merges", map[string]any{"other_id": sameIco.ID}).AssertForbidden()
	client.AssertDatabaseHas("contacts", db.Values{"id": sameIco.ID})
}

func TestContactsOfAnotherAccountAreNeitherMergedNorMergedInto(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	mine := addContact(t, client, map[string]any{"name": "Dvojnik s.r.o."})
	inv := sell(t, client, mine.ID, "2026-11-02", "1000", nil)

	foreign := stranger(client)
	theirs := addContact(t, foreign, map[string]any{"name": "Dvojnik s.r.o."})
	theirInv := sell(t, foreign, theirs.ID, "2026-11-02", "500", nil)

	mergeCandidates(client, mine.ID).AssertProp("merge.candidates", []any{}).AssertProp("merge.contact.id", mine.ID).
		AssertProp("merge.contact.invoice_count", 1).AssertProp("merge.contact.expense_count", 0).
		AssertProp("merge.contact.recurring_count", 0)
	assertErrorPage(submit(t, foreign, http.MethodPost, "/contacts/"+itoa(theirs.ID)+"/merges", map[string]any{"other_id": mine.ID}), http.StatusNotFound)
	assertErrorPage(submit(t, foreign, http.MethodPost, "/contacts/"+itoa(mine.ID)+"/merges", map[string]any{"other_id": theirs.ID}), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodPost, "/contacts/"+itoa(mine.ID)+"/merges", map[string]any{"other_id": theirs.ID}), http.StatusNotFound)

	client.AssertDatabaseHas("contacts", db.Values{"id": mine.ID, "name": "Dvojnik s.r.o.", "type": "customer"})
	client.AssertDatabaseHas("contacts", db.Values{"id": theirs.ID, "type": "customer"})
	client.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "contact_id": mine.ID})
	client.AssertDatabaseHas("invoices", db.Values{"id": theirInv.ID, "contact_id": theirs.ID})
}

func TestAContactsEventsArePaged(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	quiet := addContact(t, client, map[string]any{"name": "Klidný s.r.o."})
	for range 8 {
		sell(t, client, buyer.ID, "2026-11-02", "100", nil)
	}
	sell(t, client, quiet.ID, "2026-11-02", "100", nil)

	page := contactDetail(client, buyer.ID, "").AssertDeferred("events", "moreEvents").AssertPropMissing("eventPage").AssertPropMissing("merge").
		LoadDeferredProps().AssertProp("moreEvents", true)
	if events := page.Prop[[]any]("events"); len(events) != 6 {
		t.Fatalf("events %d", len(events))
	}
	contactDetail(client, buyer.ID, "?events_page=1").ReloadOnly("eventPage").
		AssertProp("eventPage.total", 9).AssertProp("eventPage.current_page", 1).AssertProp("eventPage.per_page", 15).
		AssertProp("eventPage.data.0.contact_id", buyer.ID)
	contactDetail(client, buyer.ID, "?events_page=2").ReloadOnly("eventPage").
		AssertProp("eventPage.current_page", 2).AssertProp("eventPage.data", []any{})
	contactDetail(client, quiet.ID, "").LoadDeferredProps().AssertProp("moreEvents", false)
	contactDetail(client, quiet.ID, "").ReloadOnly("eventPage").AssertProp("eventPage.total", 2)

	assertErrorPage(stranger(client).Get("/contacts/"+itoa(buyer.ID)+"?events_page=1"), http.StatusNotFound)
}

func TestMergingAFederalContactKeepsRoutingRequirementsWithoutTransferringConsent(t *testing.T) {
	client, kept := germanSeller(t)
	other := addContact(t, client, map[string]any{"country": "DE", "name": "Kunde AG", "email": "other@example.org", "federal_recipient": true, "federal_references_required": true, "pdf_consent": true})
	client.AssertDatabaseHas("contacts", db.Values{"id": other.ID, "pdf_consent": true, "federal_recipient": true, "federal_references_required": true})
	submit(t, client, http.MethodPost, "/contacts/"+itoa(kept.ID)+"/merges", map[string]any{"other_id": other.ID}).AssertFlash("toast.code", "CONTACTS_MERGED")
	client.AssertDatabaseHas("contacts", db.Values{"id": kept.ID, "pdf_consent": false, "federal_recipient": true, "federal_references_required": true})
}
