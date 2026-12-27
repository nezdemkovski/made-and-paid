package feature_test

import (
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
)

type contact struct {
	ID         int64             `json:"id"`
	Name       string            `json:"name"`
	Type       string            `json:"type"`
	Identities models.Identities `json:"identities"`
}

type contactPage struct {
	Data     []contact `json:"data"`
	Total    int       `json:"total"`
	LastPage int       `json:"last_page"`
}

func addContact(t *testing.T, client *laraveltest.Client, fields map[string]any) contact {
	t.Helper()
	return submit(t, client, http.MethodPost, "/contacts", fields).
		AssertRedirectContains("/contacts/").AssertInertia("Contacts/Show").Prop[contact]("contact")
}

func contactsAt(client *laraveltest.Client, path string) contactPage {
	return client.Get(path).AssertOK().AssertInertia("Contacts/Index").Prop[contactPage]("contacts")
}

func names(page contactPage) []string {
	out := []string{}
	for _, c := range page.Data {
		out = append(out, c.Name)
	}
	return out
}

func TestAContactIsAddedWithDefaultsAndCleanedUp(t *testing.T) {
	client, account := ownerClient(t)

	created := submit(t, client, http.MethodPost, "/contacts", map[string]any{
		"name": "  Asseco Central Europe, a.s. ", "identities": ico("246 80 133"), "vat_no": "cz24680133",
		"email": "fakturace@asseco.cz", "street": " ", "iban": "cz6508000000192000145399",
	}).AssertRedirectContains("/contacts/").AssertFlash("toast.code", "CONTACT_CREATED").
		AssertProp("contact.name", "Asseco Central Europe, a.s.").AssertProp("contact.type", "customer").
		AssertProp("contact.country", "CZ").AssertProp("contact.identities.0.code", "24680133").
		AssertProp("contact.vat_no", "CZ24680133").AssertProp("contact.street", nil).
		AssertProp("contact.suggestion_enabled", true).Prop[contact]("contact")

	client.AssertDatabaseHas("contacts", db.Values{"id": created.ID, "account_id": account.ID, "iban": "CZ6508000000192000145399"})
}

func TestTheContactFormsRender(t *testing.T) {
	client, _ := ownerClient(t)
	c := addContact(t, client, map[string]any{"name": "Alfa"})

	client.Get("/contacts/create").AssertOK().AssertInertia("Contacts/Create").AssertProp("types", []string{"customer", "supplier", "both"}).AssertProp("webinvoiceHistories", []string{"none", "last_5", "portal"})
	client.Get("/contacts/"+itoa(c.ID)+"/edit").AssertOK().AssertInertia("Contacts/Edit").AssertProp("contact.name", "Alfa")
}

func TestContactsAreValidated(t *testing.T) {
	client, _ := ownerClient(t)

	for _, tc := range []struct {
		field   string
		value   any
		message string
	}{
		{"name", " ", "The name field is required."},
		{"type", "friend", "The selected type is invalid."},
		{"email", "x", "The email field must be a valid email address."},
		{"currency", "XYZ", "The currency is not a known currency."},
		{"language", "pl", "The selected language is invalid."},
		{"due", -1, "The due field must be at least 0."},
		{"iban", "CZ6508000000192000145398", "The iban is not a valid IBAN."},
		{"swift_bic", "FIO", "The swift bic is not a valid BIC."},
	} {
		form := validContact()
		form[tc.field] = tc.value
		submit(t, client.From("/contacts/create"), http.MethodPost, "/contacts", form).AssertRedirect("/contacts/create").AssertInvalidMessage(tc.field, tc.message)
	}
	client.AssertDatabaseCount("contacts", 0)
	submit(t, client, http.MethodPost, "/contacts", validContact()).AssertFlash("toast.code", "CONTACT_CREATED")
}

func validContact() map[string]any {
	return map[string]any{"name": "Nová", "type": "customer", "email": "info@nova.cz", "currency": "EUR", "language": "en", "due": 14, "iban": "CZ6508000000192000145399", "swift_bic": "GIBACZPX"}
}

func TestAContactsVatNumberIsCheckedByItsCountrysRules(t *testing.T) {
	client, _ := ownerClient(t)

	for _, vatNo := range []string{"CZ24680134", "CZ", "DE123456789", "XX123456"} {
		submit(t, client.From("/contacts/create"), http.MethodPost, "/contacts", map[string]any{"name": "Chybná", "vat_no": vatNo}).
			AssertRedirect("/contacts/create").AssertInvalidMessage("vat_no", "The vat no is not a valid VAT number.")
	}
	client.AssertDatabaseCount("contacts", 0)
	for _, c := range []map[string]any{
		{"name": "Bez předpony", "vat_no": "24680133"},
		{"name": "Řecko", "country": "GR", "vat_no": "EL094014201"},
		{"name": "Řecko ISO", "country": "GR", "vat_no": "GR094014201"},
		{"name": "Slovensko", "country": "SK", "vat_no": "SK 2020317068"},
	} {
		submit(t, client, http.MethodPost, "/contacts", c).AssertRedirectContains("/contacts/").AssertFlash("toast.code", "CONTACT_CREATED")
	}
}

func TestContactsAreListedByNameAndSearched(t *testing.T) {
	client, _ := ownerClient(t)
	addContact(t, client, map[string]any{"name": "zeta s.r.o.", "type": "supplier"})
	addContact(t, client, map[string]any{"name": "Alfa a.s.", "email": "info@alfa.cz"})
	addContact(t, client, map[string]any{"name": "Beta", "type": "both", "identities": ico("12345678")})
	addContact(t, client, map[string]any{"name": "Archiv", "archived": true})

	all := contactsAt(client, "/contacts")
	if strings.Join(names(all), "|") != "Alfa a.s.|Beta|zeta s.r.o." || all.Total != 3 {
		t.Fatalf("all %v %d", names(all), all.Total)
	}
	for query, want := range map[string]string{
		"/contacts?q=ALFA":        "Alfa a.s.",
		"/contacts?q=alfa.cz":     "Alfa a.s.",
		"/contacts?q=345":         "Beta",
		"/contacts?type=supplier": "Beta|zeta s.r.o.",
		"/contacts?type=customer": "Alfa a.s.|Beta",
		"/contacts?archived=true": "Archiv",
	} {
		if got := strings.Join(names(contactsAt(client, query)), "|"); got != want {
			t.Errorf("%s: %s, want %s", query, got, want)
		}
	}
	client.Get("/contacts?q=ALFA&type=customer").AssertProp("filters", map[string]any{"q": "ALFA", "type": "customer", "archived": false})
	if url := client.Get("/contacts?q=ALFA&type=customer").Prop[string]("contacts.links.1.url"); !strings.Contains(url, "q=ALFA") || !strings.Contains(url, "type=customer") {
		t.Errorf("page link %q", url)
	}
}

func TestContactsComeFiftyAPage(t *testing.T) {
	client, account := ownerClient(t)
	for i := range 51 {
		client.Create(factories.Contact.For(account), func(c *models.Contact) {
			c.Name = "Firma " + string(rune('A'+i/26)) + string(rune('A'+i%26))
		})
	}

	second := contactsAt(client, "/contacts?page=2")

	if second.Total != 51 || second.LastPage != 2 || len(second.Data) != 1 || second.Data[0].Name != "Firma BY" {
		t.Fatalf("page 2 %+v", second)
	}
}

func TestAContactIsChangedAndDeleted(t *testing.T) {
	client, _ := ownerClient(t)
	c := addContact(t, client, map[string]any{"name": "Alfa", "phone": "123", "city": "Praha", "due": 14})

	submit(t, client, http.MethodPut, "/contacts/"+itoa(c.ID), map[string]any{"name": "Alfa 2", "type": "both", "phone": "", "due": nil}).
		AssertRedirect("/contacts/"+itoa(c.ID)).AssertFlash("toast.code", "CONTACT_SAVED").
		AssertProp("contact.name", "Alfa 2").AssertProp("contact.type", "both").
		AssertProp("contact.phone", nil).AssertProp("contact.due", nil).AssertProp("contact.city", "Praha")
	client.Delete("/contacts/"+itoa(c.ID)).AssertRedirect("/contacts").AssertFlash("toast.code", "CONTACT_DELETED")

	client.AssertDatabaseMissing("contacts", db.Values{"id": c.ID})
}

func TestAContactWithADealIsNotDeleted(t *testing.T) {
	client, account := ownerClient(t)
	buyer := dealContact(client, account, "Obchodní partner")
	openDeal(t, client, map[string]any{"contact_id": buyer.ID, "name": "Nový web", "deal_flow_id": newDealFlow(t, client, "Typ 1")})
	page := "/contacts/" + itoa(buyer.ID)

	assertFlashedError(submit(t, client.From(page), http.MethodDelete, page, nil).AssertRedirect(page), "CONTACT_IN_USE")
	client.AssertDatabaseHas("contacts", db.Values{"id": buyer.ID})
}

func TestAContactWithDocumentsIsNotDeleted(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := addContact(t, client, map[string]any{"name": "Odběratel"})
	inv := issue(t, client, invoiceForm(buyer.ID, nil))
	supplier := addContact(t, client, map[string]any{"name": "Dodavatel"})
	e := record(t, client, expenseForm(supplier.ID, nil))

	for _, c := range []contact{buyer, supplier} {
		page := "/contacts/" + itoa(c.ID)
		assertFlashedError(submit(t, client.From(page), http.MethodDelete, page, nil).AssertRedirect(page), "CONTACT_IN_USE")
		client.AssertDatabaseHas("contacts", db.Values{"id": c.ID})
	}
	client.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "contact_id": buyer.ID})
	client.AssertDatabaseHas("expenses", db.Values{"id": e.ID, "contact_id": supplier.ID})
	assertErrorPage(submit(t, stranger(client), http.MethodDelete, "/contacts/"+itoa(buyer.ID), nil), http.StatusNotFound)
	client.AssertDatabaseHas("contacts", db.Values{"id": buyer.ID, "name": "Odběratel"})
}

func TestAContactCopiesEmailsToAtMostThreeAddresses(t *testing.T) {
	client, _ := ownerClient(t)
	c := addContact(t, client, map[string]any{"name": "Kopie", "email_copy": "a@example.com; b@example.com,c@example.com"})
	client.AssertDatabaseHas("contacts", db.Values{"id": c.ID, "email_copy": "a@example.com, b@example.com, c@example.com"})

	page := "/contacts/" + itoa(c.ID) + "/edit"
	four := map[string]any{"name": "Kopie", "email_copy": "a@example.com, b@example.com, c@example.com, d@example.com"}
	submit(t, client.From(page), http.MethodPut, "/contacts/"+itoa(c.ID), four).AssertRedirect(page).
		AssertInvalidMessage("email_copy", "The email copy may contain up to three email addresses.")
	client.PutJSON("/contacts/"+itoa(c.ID), four).AssertUnprocessable().
		AssertInvalidMessage("email_copy", "The email copy may contain up to three email addresses.")
	submit(t, client.From(page), http.MethodPut, "/contacts/"+itoa(c.ID), map[string]any{"name": "Kopie", "email_copy": "a@example.com, nikdo"}).
		AssertRedirectBackWithErrors("email_copy")
	client.AssertDatabaseHas("contacts", db.Values{"id": c.ID, "email_copy": "a@example.com, b@example.com, c@example.com"})

	submit(t, client, http.MethodPut, "/contacts/"+itoa(c.ID), map[string]any{"name": "Kopie", "email_copy": ""}).AssertRedirect("/contacts/" + itoa(c.ID))
	client.AssertDatabaseHas("contacts", db.Values{"id": c.ID, "email_copy": nil})
}

func TestDuplicateContactsMatchRegistrationNumbersWithinOneCountry(t *testing.T) {
	client, account := ownerClient(t)
	first := client.Create(factories.Contact.For(account), func(c *models.Contact) {
		c.Name, c.Identities = "Asseco", db.NewJSON(models.Identities{{Type: "cz-ico", Code: "24680133"}})
	})
	foreign := stranger(client)
	addContact(t, foreign, map[string]any{"name": "Cizí", "identities": ico("11111111")})

	client.Get("/contacts/create?country=DE&registration=24680133").ReloadOnly("duplicate").AssertProp("duplicate.contact", nil)
	addContact(t, client, map[string]any{"country": "DE", "name": "Other business", "identities": partyIdentity("registration", "24680133")})
	client.Get("/contacts/create?country=DE&registration=24680133").ReloadOnly("duplicate").AssertProp("duplicate.country", "DE").AssertProp("duplicate.contact.name", "Other business")
	mergeCandidates(client, first.ID).AssertPropCount("merge.candidates", 0)
	client.Get("/contacts/create?registration=246%2080%20133").AssertPropMissing("duplicate").
		ReloadOnly("duplicate").AssertProp("duplicate.contact.name", "Asseco")
	client.Get("/contacts/"+itoa(first.ID)+"/edit?registration=24680133").ReloadOnly("duplicate").AssertProp("duplicate.contact", nil)
	client.Get("/contacts/create?registration=").ReloadOnly("duplicate").AssertProp("duplicate.contact", nil)
	client.Get("/contacts/create?registration=11111111").ReloadOnly("duplicate").AssertProp("duplicate.contact", nil)
}

func TestAContactIsAVCard(t *testing.T) {
	client, account := ownerClient(t)
	c := client.Create(factories.Contact.For(account), func(c *models.Contact) {
		c.Name, c.Email, c.City, c.Zip = "Alfa; Beta", new("a@b.cz"), new("Praha"), new("110 00")
	})

	res := client.Get("/contacts/"+itoa(c.ID)+"/vcard").AssertOK().AssertHeader("Content-Type", "text/vcard; charset=utf-8").
		AssertHeader("Content-Disposition", `attachment; filename="kontakt-`+itoa(c.ID)+`.vcf"`)

	for _, want := range []string{"BEGIN:VCARD", `FN:Alfa\; Beta`, "EMAIL;TYPE=WORK:a@b.cz", "ADR;TYPE=WORK:;;;Praha;;110 00;CZ", "END:VCARD"} {
		res.AssertSee(want)
	}
}

func TestAnotherAccountsContactIsNotFound(t *testing.T) {
	client, _ := ownerClient(t)
	foreign := addContact(t, stranger(client), map[string]any{"name": "Cizí"})

	assertErrorPage(client.Get("/contacts/"+itoa(foreign.ID)), http.StatusNotFound)
	assertErrorPage(client.Get("/contacts/"+itoa(foreign.ID)+"/edit"), http.StatusNotFound)
	assertErrorPage(client.Get("/contacts/"+itoa(foreign.ID)+"/vcard"), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodPut, "/contacts/"+itoa(foreign.ID), map[string]any{"name": "Moje"}), http.StatusNotFound)
	assertErrorPage(client.Delete("/contacts/"+itoa(foreign.ID)), http.StatusNotFound)
	client.AssertDatabaseHas("contacts", db.Values{"id": foreign.ID, "name": "Cizí"})
	if got := contactsAt(client, "/contacts").Total; got != 0 {
		t.Fatalf("sees %d foreign contacts", got)
	}
}

func TestReadersSeeContactsButCannotChangeThem(t *testing.T) {
	client, account := ownerClient(t)
	reader := joined(client, account, models.RoleRead)

	reader.Get("/contacts").AssertOK().AssertInertia("Contacts/Index")
	assertErrorPage(submit(t, reader, http.MethodPost, "/contacts", map[string]any{"name": "Alfa"}), http.StatusForbidden)
	client.AssertDatabaseCount("contacts", 0)
}

func partyIdentity(kind, code string) []map[string]any {
	return []map[string]any{{"type": kind, "code": code}}
}

func ico(code string) []map[string]any { return partyIdentity("cz-ico", code) }
