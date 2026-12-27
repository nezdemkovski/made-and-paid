package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type seriesView struct {
	ID        int64  `json:"id"`
	Type      string `json:"type"`
	Format    string `json:"format"`
	IsDefault bool   `json:"is_default"`
	Next      string `json:"next"`
	First     string `json:"first"`
	Last      string `json:"last"`
}

func ownerClient(t *testing.T, with ...laraveltest.Option) (*laraveltest.Client, models.Account) {
	t.Helper()
	client := tests.New(t, with...)
	user := client.Create(factories.User)
	account := memberOf(client, user, models.RoleOwner, "Moje firma")
	return client.ActingAs(&user), account
}

func stranger(client *laraveltest.Client) *laraveltest.Client {
	user := client.Create(factories.User)
	memberOf(client, user, models.RoleOwner, "Cizí firma")
	return client.ActingAs(&user)
}

func joined(client *laraveltest.Client, account models.Account, role models.Role) *laraveltest.Client {
	user := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(user, role)))
	return client.ActingAs(&user)
}

func allSeries(client *laraveltest.Client) []seriesView {
	return client.Get("/settings/number-series").AssertOK().AssertInertia("NumberSeries/Index").Prop[[]seriesView]("series")
}

func seriesOf(client *laraveltest.Client, typ string) []seriesView {
	var out []seriesView
	for _, s := range allSeries(client) {
		if s.Type == typ {
			out = append(out, s)
		}
	}
	return out
}

func nextNumber(client *laraveltest.Client, query string) *webtest.Response {
	return client.Get("/settings/number-series?" + query).AssertOK().AssertPropMissing("nextNumber").ReloadOnly("nextNumber")
}

func TestEveryDocumentTypeStartsWithADefaultSeries(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-03-15"))

	list := allSeries(client)

	want := map[string][2]string{
		"invoice": {"#yyyy#-#dddd#", "2026-0001"}, "proforma": {"1-#yyyy#-#dddd#", "1-2026-0001"},
		"tax_document": {"DDP#yyyy#-#dddd#", "DDP2026-0001"}, "estimate": {"NB#yyyy#-#dddd#", "NB2026-0001"},
		"expense": {"N#yyyy##mm##dd#", "N20260301"},
	}
	if len(list) != len(want) {
		t.Fatalf("series %+v", list)
	}
	for _, s := range list {
		if w := want[s.Type]; s.Format != w[0] || s.Next != w[1] || !s.IsDefault {
			t.Errorf("%s: %+v", s.Type, s)
		}
	}
}

func TestTheNextNumberContinuesTheDocumentsAndSkipsTakenOnes(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-03-15"))
	buyer := asseco(t, client)
	issue(t, client, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-03-15"}))
	issue(t, client, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-03-15", "number": "2026-0002"}))

	nextNumber(client, "type=invoice").
		AssertProp("nextNumber.number", "2026-0003").
		AssertProp("nextNumber.payment_reference", "20260003").
		AssertPropMissing("series")
}

func TestAFullSeriesRefusesANumber(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	submit(t, client, http.MethodPost, "/settings/number-series", map[string]any{"type": "invoice", "format": "F#d#", "is_default": true}).AssertRedirect("/settings/number-series")
	for n := 1; n <= 9; n++ {
		issue(t, client, invoiceForm(buyer.ID, map[string]any{"number": "F" + itoa(int64(n))}))
	}

	nextNumber(client, "type=invoice").AssertProp("nextNumber.error.code", "NUMBER_SERIES_FULL")
	if full := seriesOf(client, "invoice")[1]; full.Format != "F#d#" || full.Next != "" {
		t.Fatalf("full series %+v", full)
	}
}

func TestANewDefaultSeriesReplacesTheOldDefault(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-03-15"))
	old := seriesOf(client, "invoice")[0]

	created := submit(t, client, http.MethodPost, "/settings/number-series", map[string]any{"type": "invoice", "format": "FA#yy#-#ddd#", "is_default": true}).
		AssertRedirect("/settings/number-series").AssertFlash("toast.code", "NUMBER_SERIES_CREATED")
	added := seriesOf(client, "invoice")
	if s := added[1]; len(added) != 2 || s.Format != "FA#yy#-#ddd#" || s.Next != "FA26-001" || s.Last != "FA26-999" || !s.IsDefault {
		t.Fatalf("added %+v", added)
	}

	created.AssertFlash("createdSettingId", added[1].ID)
	client.AssertDatabaseHas("number_series", db.Values{"id": old.ID, "is_default": false})
	nextNumber(client, "type=invoice").AssertProp("nextNumber.number", "FA26-001")
	nextNumber(client, "type=invoice&series_id="+itoa(old.ID)).AssertProp("nextNumber.number", "2026-0001")
}

func TestASeriesOfAnotherTypeIsRefused(t *testing.T) {
	client, _ := ownerClient(t)
	estimate := seriesOf(client, "estimate")[0]

	nextNumber(client, "type=invoice&series_id="+itoa(estimate.ID)).AssertProp("nextNumber.error.code", "NUMBER_SERIES_TYPE")
}

func TestAnInvalidFormatIsRefusedWithItsProblem(t *testing.T) {
	client, _ := ownerClient(t)

	submit(t, client, http.MethodPost, "/settings/number-series", map[string]any{"type": "invoice", "format": "fa#dddd#"}).AssertInvalid("format")
	submit(t, client, http.MethodPost, "/settings/number-series", map[string]any{"type": "bill", "format": "#dddd#"}).AssertInvalid("type")
	submit(t, client.WithHeader("X-Interface-Language", "cs"), http.MethodPost, "/settings/number-series", map[string]any{"type": "invoice", "format": "#unknown#-#dddd#"}).
		AssertInvalidMessage("format", "Formát čísla obsahuje neznámou značku #unknown#")
	client.Get("/settings/number-series?format=%23yyyy%23").AssertPropMissing("formatPreview").
		ReloadOnly("formatPreview").AssertProp("formatPreview.problem", "sequence")
	client.Get("/settings/number-series?format=%23yyyy%23-%23dd%23&issued_on=2026-05-01").ReloadOnly("formatPreview").
		AssertProp("formatPreview.problem", nil).AssertProp("formatPreview.examples.2", "2026-99")
}

func TestTheDefaultSeriesCannotBeDeleted(t *testing.T) {
	client, _ := ownerClient(t)
	invoices := seriesOf(client, "invoice")
	submit(t, client, http.MethodPost, "/settings/number-series", map[string]any{"type": "invoice", "format": "X#dddd#"}).AssertRedirect("/settings/number-series")
	extra := seriesOf(client, "invoice")[1]

	assertFlashedError(submit(t, client.From("/settings/number-series"), http.MethodDelete, "/settings/number-series/"+itoa(invoices[0].ID), nil), "NUMBER_SERIES_DEFAULT").AssertRedirect("/settings/number-series")
	client.AssertDatabaseHas("number_series", db.Values{"id": invoices[0].ID})
	submit(t, client, http.MethodDelete, "/settings/number-series/"+itoa(extra.ID), nil).AssertRedirect("/settings/number-series").AssertFlash("toast.code", "NUMBER_SERIES_DELETED")
	client.AssertDatabaseMissing("number_series", db.Values{"id": extra.ID})
}

func TestAnotherAccountsSeriesIsNotFound(t *testing.T) {
	client, _ := ownerClient(t)
	foreign := seriesOf(stranger(client), "invoice")[0]

	assertErrorPage(submit(t, client, http.MethodPut, "/settings/number-series/"+itoa(foreign.ID), map[string]any{"format": "X#dddd#"}), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodDelete, "/settings/number-series/"+itoa(foreign.ID), nil), http.StatusNotFound)
	nextNumber(client, "type=invoice&series_id="+itoa(foreign.ID)).AssertProp("nextNumber.error.code", "NUMBER_SERIES_NOT_FOUND")
	client.AssertDatabaseHas("number_series", db.Values{"id": foreign.ID, "format": foreign.Format})
}

func TestOnlyWritersOfSettingsChangeSeries(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-03-15"))
	reader := joined(client, account, models.RoleRead)

	reader.Get("/settings/number-series").AssertOK().AssertInertia("NumberSeries/Index")
	assertErrorPage(submit(t, reader, http.MethodPost, "/settings/number-series", map[string]any{"type": "invoice", "format": "X#dddd#"}), http.StatusForbidden)
	client.AssertDatabaseMissing("number_series", db.Values{"account_id": account.ID, "format": "X#dddd#"})
	nextNumber(reader, "type=invoice").AssertProp("nextNumber.number", "2026-0001")
}

func TestDraftsKeepTheirOwnSeriesAndRejectOtherAccountsSeries(t *testing.T) {
	for _, doc := range []struct {
		kind, prefix string
		form         func(int64, map[string]any) map[string]any
	}{
		{"invoice", "INV", invoiceForm},
		{"estimate", "EST", estimateForm},
	} {
		t.Run(doc.kind, func(t *testing.T) {
			o := newAPIOwner(t)
			buyer := apiContact(o, "Buyer")
			submit(t, o.web, http.MethodPost, "/settings/number-series", map[string]any{"type": doc.kind, "format": doc.prefix + "#dddd#"}).AssertRedirect("/settings/number-series")
			extra := seriesOf(o.web, doc.kind)[1]
			api := apiAs(t, o, &o.user)
			foreign := seriesOf(stranger(o.guest.NewBrowser()), doc.kind)[0]
			list := accountPath(o.account, "/"+doc.kind+"s")
			form := doc.form(buyer.ID, map[string]any{"draft": true, "number_series_id": extra.ID})
			id := idOfJSON(api.PostJSON(list, form).AssertCreated())
			path := list + "/" + itoa(id)
			api.PatchJSON(path, map[string]any{"private_note": "still open"}).AssertOK()
			o.guest.AssertDatabaseHas(doc.kind+"s", db.Values{"id": id, "number_series_id": extra.ID, "number": nil})
			api.PatchJSON(path, map[string]any{"draft": false}).AssertOK().AssertJSONPath("number", doc.prefix+"0001")
			form["number_series_id"] = foreign.ID
			form["number"] = "D-17"
			assertAPIError(api.PostJSON(list, form), http.StatusNotFound, "NUMBER_SERIES_NOT_FOUND")
			form["draft"] = false
			assertAPIError(api.PostJSON(list, form), http.StatusNotFound, "NUMBER_SERIES_NOT_FOUND")
			o.guest.AssertDatabaseCount(doc.kind+"s", 1)
			o.guest.AssertDatabaseHas("number_series", db.Values{"id": foreign.ID, "format": foreign.Format})
		})
	}
}
