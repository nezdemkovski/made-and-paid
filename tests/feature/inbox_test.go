package feature_test

import (
	"archive/zip"
	"bytes"
	"io"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

type inboxFileView struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Status     string `json:"status"`
	Structured bool   `json:"structured"`
}

func inboxOwner(t *testing.T) (*laraveltest.Client, models.Account) {
	t.Helper()
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	account := memberOf(client, user, models.RoleOwner, "Moje firma")
	return client.ActingAs(&user), account
}

func upload(client *laraveltest.Client, name string, content []byte) *webtest.Response {
	return client.From("/inbox").Upload("/inbox/files", nil, webtest.File{Field: "file", Name: name, Content: content})
}

func uploaded(t *testing.T, client *laraveltest.Client, name string, content []byte) inboxFileView {
	t.Helper()
	return upload(client, name, content).AssertRedirect("/inbox").AssertInertia("Inbox/Show").
		AssertFlash("toast.code", "INBOX_FILE_UPLOADED").AssertFlash("toast.params.name", name).Prop[inboxFileView]("files.0")
}

func inboxPage(client *laraveltest.Client) *webtest.Response {
	return client.Get("/inbox").AssertOK().AssertInertia("Inbox/Show")
}

func onInbox(t *testing.T, client *laraveltest.Client, method, path string, body any, code string) *webtest.Response {
	t.Helper()
	return submit(t, client, method, path, body).AssertRedirect("/inbox").AssertInertia("Inbox/Show").AssertFlash("toast.code", code)
}

func candidates(client *laraveltest.Client, q string) *webtest.Response {
	return client.Get("/inbox?q=" + url.QueryEscape(q)).AssertOK().AssertPropMissing("candidates").ReloadOnly("candidates")
}

func storedFile(t *testing.T, client *laraveltest.Client, id int64) models.File {
	t.Helper()
	f, err := model.Find[models.File](client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func isdocInvoice(number, registrationNo, supplier, vatApplicable string) []byte {
	return []byte(`<?xml version="1.0" encoding="UTF-8"?>
<Invoice xmlns="http://isdoc.cz/namespace/2013" version="6.0.2">
  <DocumentType>1</DocumentType>
  <ID>` + number + `</ID>
  <IssueDate>2026-11-20</IssueDate>
  <VATApplicable>` + vatApplicable + `</VATApplicable>
  <LocalCurrencyCode>CZK</LocalCurrencyCode>
  <CurrRate>1</CurrRate>
  <AccountingSupplierParty><Party>
    <PartyIdentification><ID>` + registrationNo + `</ID></PartyIdentification>
    <PartyName><Name>` + supplier + `</Name></PartyName>
    <PostalAddress><StreetName>Dlouhá</StreetName><BuildingNumber>5</BuildingNumber>
      <CityName>Brno</CityName><PostalZone>60200</PostalZone>
      <Country><IdentificationCode>CZ</IdentificationCode></Country></PostalAddress>
  </Party></AccountingSupplierParty>
  <InvoiceLines>
    <InvoiceLine><ID>1</ID><InvoicedQuantity unitCode="hod">3</InvoicedQuantity>
      <UnitPrice>450</UnitPrice>
      <ClassifiedTaxCategory><Percent>21</Percent></ClassifiedTaxCategory>
      <Item><Description>Konzultace</Description></Item></InvoiceLine>
  </InvoiceLines>
  <LegalMonetaryTotal><PayableAmount>1350</PayableAmount></LegalMonetaryTotal>
  <PaymentMeans><Payment><PaymentMeansCode>42</PaymentMeansCode>
    <Details><PaymentDueDate>2026-12-04</PaymentDueDate><ID>19-2000145399</ID><BankCode>0800</BankCode>
    <VariableSymbol>202611</VariableSymbol></Details></Payment></PaymentMeans>
</Invoice>`)
}

var pdf = []byte("%PDF-1.4\n%âãÏÓ\n1 0 obj\n<<>>\nendobj\ntrailer\n<<>>\n%%EOF\n")

func TestAnUploadedFileBecomesAnExpenseAndLeavesTheInbox(t *testing.T) {
	client, _ := inboxOwner(t)
	client.TravelTo(day(t, "2026-12-03"))
	supplier := asseco(t, client)

	f := upload(client, "faktura.pdf", pdf).AssertRedirect("/inbox").
		AssertProp("files.0.name", "faktura.pdf").AssertProp("files.0.status", "new").AssertProp("files.0.structured", false).
		AssertProp("files.0.mime_type", "application/pdf").AssertProp("files.0.note", nil).Prop[inboxFileView]("files.0")
	client.Disk("local").AssertContents(storedFile(t, client, f.ID).Path, string(pdf))
	inboxPage(client).AssertProp("files.0.id", f.ID).
		AssertProp("limits.max_files", 250).AssertProp("limits.remaining_files", 249).AssertProp("limits.max_file_bytes", 4194304).
		AssertProp("inboxCount", 1)
	client.Get("/inbox/files/"+itoa(f.ID)).AssertOK().AssertHeader("Content-Type", "application/pdf")

	client.Get("/expenses/create?inbox_file_id="+itoa(f.ID)).AssertOK().
		AssertProp("values.inbox_file.id", f.ID).AssertProp("values.inbox_file.status", "new").AssertProp("values.isdoc", nil).
		AssertProp("values.issued_on", "2026-12-03").AssertProp("values.contact_id", nil)
	inboxPage(client).AssertProp("files.0.status", "in_progress")

	e := record(t, client, expenseForm(supplier.ID, map[string]any{"inbox_file_id": f.ID}))
	client.AssertDatabaseHas("files", db.Values{"id": f.ID, "expense_id": e.ID})
	inboxPage(client).AssertProp("files", []any{})
	assertErrorPage(client.Get("/inbox/files/"+itoa(f.ID)), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodPost, "/expenses", expenseForm(supplier.ID, map[string]any{"inbox_file_id": f.ID})), http.StatusNotFound)
	client.AssertDatabaseCount("expenses", 1)
}

func TestAnIsdocInvoiceSuggestsItsSupplierUntilExplicitCreation(t *testing.T) {
	client, _ := inboxOwner(t)
	client.TravelTo(day(t, "2026-12-03"))
	f := uploaded(t, client, "FV-117.isdoc", isdocInvoice("FV-117", "27082440", "Konzultant s.r.o.", "false"))
	if !f.Structured {
		t.Error("an .isdoc file is not marked as structured")
	}

	client.Get("/expenses/create?inbox_file_id="+itoa(f.ID)).AssertOK().
		AssertProp("values.isdoc.currency", "CZK").AssertProp("values.original_number", "FV-117").AssertProp("values.payment_reference", "202611").
		AssertProp("values.issued_on", "2026-11-20").AssertProp("values.taxable_fulfillment_due", "2026-11-20").AssertProp("values.due_on", "2026-12-04").
		AssertProp("values.received_on", "2026-12-03").AssertProp("values.bank_account_number", "19-2000145399/0800").
		AssertProp("values.vat_price_mode", "without_vat").AssertProp("values.document_type", "invoice").
		AssertProp("values.lines.0.name", "Konzultace").AssertProp("values.lines.0.unit_name", "hod").AssertProp("values.lines.0.quantity", "3").
		AssertProp("values.lines.0.unit_price", "450").AssertProp("values.lines.0.vat_rate", "0").
		AssertProp("values.contact_id", nil).AssertProp("values.suggested_supplier.name", "Konzultant s.r.o.")
	client.AssertDatabaseCount("contacts", 0)
	id := createSuggestedSupplier(t, client, "/expenses/create?inbox_file_id="+itoa(f.ID))
	client.AssertDatabaseHas("events", db.Values{"name": models.EventContactCreated, "contact_id": id})
	client.Get("/contacts/"+itoa(id)).AssertOK().
		AssertProp("contact.name", "Konzultant s.r.o.").AssertProp("contact.type", "supplier").AssertProp("contact.identities.0.code", "27082440").
		AssertProp("contact.street", "Dlouhá 5").AssertProp("contact.city", "Brno")

	client.Get("/expenses/create?inbox_file_id="+itoa(f.ID)).AssertProp("values.contact_id", id).
		ReloadOnly("contacts").AssertProp("contacts.0.name", "Konzultant s.r.o.").AssertPropMissing("values")
	other := uploaded(t, client, "FV-118.xml", isdocInvoice("FV-118", "27082440", "Konzultant přejmenovaný", "true"))
	client.Get("/expenses/create?inbox_file_id="+itoa(other.ID)).AssertProp("values.contact_id", id).AssertProp("values.lines.0.vat_rate", "21")
	client.AssertDatabaseCount("contacts", 1)

	recorded(t, client, expenseForm(id, map[string]any{"inbox_file_id": f.ID, "lines": []any{line("Konzultace", "3", "450", "0")}})).
		AssertProp("expense.supplier.name", "Konzultant s.r.o.").AssertProp("expense.total", "1350.00")
	notIsdoc := uploaded(t, client, "export.xml", []byte(`<root><ID>1</ID></root>`))
	client.Get("/expenses/create?inbox_file_id="+itoa(notIsdoc.ID)).AssertProp("values.isdoc", nil).AssertProp("values.original_number", nil)
}

func TestAForeignIsdocInvoicePrefillsTheRatePerReferenceUnitsAndForeignPrices(t *testing.T) {
	client, _ := inboxOwner(t)
	raw := strings.NewReplacer("<CurrRate>1</CurrRate>", "<ForeignCurrencyCode>JPY</ForeignCurrencyCode><CurrRate>15.5</CurrRate><RefCurrRate>100</RefCurrRate>",
		"<UnitPrice>450</UnitPrice>", "<UnitPrice>155</UnitPrice>").Replace(string(isdocInvoice("FJ-1", "27082440", "Tokio s.r.o.", "false")))
	f := uploaded(t, client, "FJ-1.isdoc", []byte(raw))
	client.Get("/expenses/create?inbox_file_id="+itoa(f.ID)).AssertOK().
		AssertProp("values.currency", "JPY").AssertProp("values.exchange_rate", "0.155").AssertProp("values.isdoc.currency", "JPY").
		AssertProp("values.lines.0.quantity", "3").AssertProp("values.lines.0.unit_price", "1000")
}

func createSuggestedSupplier(t *testing.T, client *laraveltest.Client, path string) int64 {
	t.Helper()
	supplier := client.Get(path).AssertOK().Prop[map[string]any]("values.suggested_supplier")
	client.AssertDatabaseCount("contacts", 0)
	return submit(t, client.From(path), http.MethodPost, "/contacts?inline=true", supplier).
		AssertRedirect(path).Flash[int64]("createdContactId")
}

func TestAnIsdocPrefillCannotCreateContactsForAReader(t *testing.T) {
	client, account := inboxOwner(t)
	f := uploaded(t, client, "supplier.isdoc", isdocInvoice("FV-121", "27082440", "Supplier", "false"))
	reader := joined(client, account, models.RoleRead)
	path := "/expenses/create?inbox_file_id=" + itoa(f.ID)
	supplier := reader.Get(path).AssertOK().AssertProp("values.contact_id", nil).Prop[map[string]any]("values.suggested_supplier")
	assertErrorPage(submit(t, reader.From(path), http.MethodPost, "/contacts?inline=true", supplier), http.StatusForbidden)
	client.AssertDatabaseCount("contacts", 0)
	client.AssertDatabaseMissing("events", db.Values{"name": models.EventContactCreated})
}

func TestIsdocExpenseKeepsItemizedVatDespiteTheDocumentFlag(t *testing.T) {
	client, _ := inboxOwner(t)
	raw, err := os.ReadFile("testdata/expense.isdoc")
	if err != nil {
		t.Fatal(err)
	}
	f := uploaded(t, client, "expense.isdoc", raw)
	prefill := client.Get("/expenses/create?inbox_file_id="+itoa(f.ID)).AssertOK().
		AssertProp("values.lines.0.vat_rate", "21").AssertProp("values.lines.1.vat_rate", "12").
		Prop[struct {
		Lines []models.DocumentLine `json:"lines"`
	}]("values")
	id := createSuggestedSupplier(t, client, "/expenses/create?inbox_file_id="+itoa(f.ID))
	recorded(t, client, expenseForm(id, map[string]any{"inbox_file_id": f.ID, "lines": prefill.Lines})).
		AssertProp("expense.total", "81.17")
}

func TestTheInboxRefusesLargeFilesAndAFullBox(t *testing.T) {
	client, account := inboxOwner(t)

	client.From("/inbox").Upload("/inbox/files", nil, webtest.FakeFile("file", "velky.pdf", 4097)).AssertRedirectBackWithErrors("file")
	client.From("/inbox").Upload("/inbox/files", nil).AssertRedirectBackWithErrors("file")

	client.InsertMany(250, factories.File.For(&account).State(factories.InInbox))
	inboxPage(client).AssertProp("limits.remaining_files", 0)
	upload(client, "posledni.pdf", pdf).AssertRedirectBackWithErrors("file")
	client.AssertDatabaseCount("files", 250)
}

func TestInboxFilesAreNotedArchivedAttachedAndDeleted(t *testing.T) {
	client, _ := inboxOwner(t)
	client.TravelTo(day(t, "2026-12-03"))
	supplier := asseco(t, client)
	e := record(t, client, expenseForm(supplier.ID, map[string]any{"original_number": "NAJ-12", "lines": []any{line("Nájem", "1", "900", "0")}}))
	locked := record(t, client, expenseForm(supplier.ID, map[string]any{"original_number": "NAJ-11"}))
	onExpense(t, client, http.MethodPost, locked.ID, "/lock", nil, "EXPENSE_LOCKED")
	receipt := uploaded(t, client, "uctenka.pdf", pdf)
	twin := uploaded(t, client, "uctenka.pdf", []byte("%PDF-1.4\nduplicate\n"))
	draft := record(t, client, expenseForm(supplier.ID, map[string]any{"draft": true}))

	onInbox(t, client, http.MethodPatch, "/inbox/files/"+itoa(receipt.ID), map[string]any{"note": "  Doplnit IČO  "}, "INBOX_NOTE_SAVED").
		AssertProp("files.1.id", receipt.ID).AssertProp("files.1.note", "Doplnit IČO")
	inboxPage(client).AssertProp("inboxCount", 3).AssertProp("drafts.0.id", draft.ID).AssertPropCount("files", 2)

	archive := client.Get("/inbox/archive").AssertOK().AssertHeader("Content-Type", "application/zip")
	body := []byte(archive.Body)
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, entry := range zr.File {
		names = append(names, entry.Name)
		if entry.Name == "uctenka.pdf" {
			r, _ := entry.Open()
			content, _ := io.ReadAll(r)
			if string(content) != string(pdf) {
				t.Errorf("archived %q", content)
			}
		}
	}
	if want := []string{"uctenka.pdf", itoa(twin.ID) + "-uctenka.pdf"}; !slices.Equal(names, want) {
		t.Errorf("archived %v, want %v", names, want)
	}

	candidates(client, "asseco").AssertProp("candidates.0.id", e.ID).AssertPropCount("candidates", 1)
	candidates(client, "NAJ-1").AssertProp("candidates.0.id", e.ID).AssertPropCount("candidates", 1)
	candidates(client, "%").AssertProp("candidates", []any{})
	candidates(client, "").AssertProp("candidates", []any{})
	attachment := "/inbox/files/" + itoa(receipt.ID) + "/attachment"
	assertFlashedError(submit(t, client.From("/inbox"), http.MethodPost, attachment, map[string]any{"expense_id": locked.ID}), "EXPENSE_LOCKED")
	submit(t, client, http.MethodPost, attachment, map[string]any{"expense_id": e.ID}).
		AssertRedirect("/expenses/"+itoa(e.ID)).AssertFlash("toast.code", "INBOX_FILE_ATTACHED").AssertProp("expense.id", e.ID)
	client.AssertDatabaseHas("files", db.Values{"id": receipt.ID, "expense_id": e.ID})

	path := storedFile(t, client, twin.ID).Path
	onInbox(t, client, http.MethodDelete, "/inbox/files/"+itoa(twin.ID), nil, "INBOX_FILE_DELETED")
	client.Disk("local").AssertMissing(path)
	extra := uploaded(t, client, "dalsi.pdf", pdf)
	extraPath := storedFile(t, client, extra.ID).Path
	onInbox(t, client, http.MethodDelete, "/inbox", nil, "INBOX_EMPTIED").AssertProp("files", []any{})
	client.Disk("local").AssertMissing(extraPath)
	inboxPage(client).AssertProp("inboxCount", 1)
	client.AssertDatabaseHas("files", db.Values{"id": receipt.ID})
}

func TestAnotherAccountsInboxIsHidden(t *testing.T) {
	client, _ := inboxOwner(t)
	supplier := asseco(t, client)
	e := record(t, client, expenseForm(supplier.ID, nil))
	mine := uploaded(t, client, "moje.pdf", pdf)
	foreign := stranger(client)
	alienSupplier := addContact(t, foreign, map[string]any{"name": "Cizí dodavatel"})
	alienExpense := record(t, foreign, expenseForm(alienSupplier.ID, map[string]any{"draft": true}))
	alien := uploaded(t, foreign, "cizi.isdoc", isdocInvoice("CIZI-1", "27082440", "Cizí s.r.o.", "false"))
	path := "/inbox/files/" + itoa(alien.ID)

	inboxPage(client).AssertProp("files.0.id", mine.ID).AssertPropCount("files", 1).AssertProp("drafts", []any{}).AssertProp("inboxCount", 1)
	assertErrorPage(client.Get(path), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodPatch, path, map[string]any{"note": "x"}), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodDelete, path, nil), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodPost, path+"/attachment", map[string]any{"expense_id": e.ID}), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodPost, "/inbox/files/"+itoa(mine.ID)+"/attachment", map[string]any{"expense_id": alienExpense.ID}), http.StatusNotFound)
	assertErrorPage(client.Get("/expenses/create?inbox_file_id="+itoa(alien.ID)), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodPost, "/expenses", expenseForm(supplier.ID, map[string]any{"inbox_file_id": alien.ID})), http.StatusNotFound)
	candidates(client, "cizí").AssertProp("candidates", []any{})
	archive := client.Get("/inbox/archive").AssertOK()
	if strings.Contains(archive.Body, "cizi.isdoc") {
		t.Error("the archive holds another account's file")
	}
	foreignContact := addContact(t, foreign, map[string]any{"name": "Cizí kontakt", "identities": ico("11111111")})
	mineIsdoc := uploaded(t, client, "moje.isdoc", isdocInvoice("FA-1", "11111111", "Můj dodavatel", "false"))
	client.Get("/expenses/create?inbox_file_id="+itoa(mineIsdoc.ID)).AssertOK().
		AssertProp("values.contact_id", nil).AssertProp("values.suggested_supplier.name", "Můj dodavatel")
	client.AssertDatabaseMissing("contacts", db.Values{"name": "Můj dodavatel"})
	foreign.Get("/contacts/"+itoa(foreignContact.ID)).AssertOK().AssertProp("contact.name", "Cizí kontakt")
	onInbox(t, client, http.MethodDelete, "/inbox", nil, "INBOX_EMPTIED")

	inboxPage(foreign).AssertProp("files.0.status", "new").AssertPropCount("files", 1).AssertProp("inboxCount", 2)
}

func TestTheInboxNeedsTheExpensesSection(t *testing.T) {
	client, account := inboxOwner(t)
	f := uploaded(t, client, "faktura.pdf", pdf)

	reader := joined(client, account, models.RoleRead)
	inboxPage(reader).AssertProp("inboxCount", 1)
	assertErrorPage(submit(t, reader, http.MethodDelete, "/inbox/files/"+itoa(f.ID), nil), http.StatusForbidden)
	assertErrorPage(upload(reader, "dalsi.pdf", pdf), http.StatusForbidden)
	client.AssertDatabaseCount("files", 1)

	user := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(user, models.RoleWrite)).State(onlySections(models.SectionInvoices)))
	writer := client.ActingAs(&user)
	assertErrorPage(writer.Get("/inbox"), http.StatusForbidden)
	invoiceList(writer, "").AssertProp("inboxCount", nil)
}

func TestIsdocExpensePreviewComparesTheSuppliersVatAndGrossWithTheLines(t *testing.T) {
	client, _ := inboxOwner(t)
	raw, err := os.ReadFile("testdata/expense.isdoc")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, vat, total, payable string
		mismatch                  bool
	}{
		{"original", "11.11", "81.17", "81.17", false},
		{"vat", "11.12", "81.17", "81.18", true},
		{"gross", "11.11", "81.18", "81.18", true},
		{"advance", "11.11", "81.17", "70.00", false},
	} {
		data := strings.NewReplacer("<TaxAmount>11.11</TaxAmount>", "<TaxAmount>"+tc.vat+"</TaxAmount>", "<TaxInclusiveAmount>81.17</TaxInclusiveAmount>", "<TaxInclusiveAmount>"+tc.total+"</TaxInclusiveAmount>", "<PayableAmount>81.17</PayableAmount>", "<PayableAmount>"+tc.payable+"</PayableAmount>").Replace(string(raw))
		f := uploaded(t, client, tc.name+".isdoc", []byte(data))
		prefill := client.Get("/expenses/create?inbox_file_id="+itoa(f.ID)).AssertOK().
			AssertProp("values.isdoc.vat_total", tc.vat).AssertProp("values.isdoc.total", tc.total).
			Prop[struct {
			Lines []any          `json:"lines"`
			Isdoc map[string]any `json:"isdoc"`
		}]("values")
		lookUpOnForm(client, "/expenses/create", "preview", map[string]any{"issued_on": "2026-11-02", "lines": prefill.Lines, "currency": "CZK", "isdoc": prefill.Isdoc}).
			AssertProp("preview.vat_total", "11.11").AssertProp("preview.total", "81.17").AssertProp("preview.isdoc_mismatch", tc.mismatch)
	}
}

func TestAnIsdocCreditNoteIsPrefilledAsANegativeExpense(t *testing.T) {
	client, _ := inboxOwner(t)
	raw := strings.Replace(string(isdocInvoice("D-7", "27082440", "Konzultant s.r.o.", "false")), "<DocumentType>1</DocumentType>", "<DocumentType>2</DocumentType>", 1)
	f := uploaded(t, client, "D-7.isdoc", []byte(raw))
	prefill := client.Get("/expenses/create?inbox_file_id="+itoa(f.ID)).AssertOK().
		AssertProp("values.original_number", "D-7").AssertProp("values.isdoc.total", "-1350").
		AssertProp("values.lines.0.quantity", "-3").AssertProp("values.lines.0.unit_price", "450").
		Prop[struct {
		Lines []any          `json:"lines"`
		Isdoc map[string]any `json:"isdoc"`
	}]("values")
	lookUpOnForm(client, "/expenses/create", "preview", map[string]any{"issued_on": "2026-11-20", "lines": prefill.Lines, "currency": "CZK", "isdoc": prefill.Isdoc}).
		AssertProp("preview.total", "-1350.00").AssertProp("preview.isdoc_mismatch", false)
}

func TestInboxAttachmentsRespectTheDocumentLimits(t *testing.T) {
	client, _ := inboxOwner(t)
	supplier := asseco(t, client)
	receipt := uploaded(t, client, "extra.pdf", pdf)
	ids := []int64{}
	for range 5 {
		ids = append(ids, uploadFile(t, client, "/expenses/create", "receipt.pdf", pdf).ID)
	}
	form := expenseForm(supplier.ID, map[string]any{"attachment_ids": ids, "inbox_file_id": receipt.ID})
	assertFlashedError(submit(t, client.From("/expenses/create"), http.MethodPost, "/expenses", form), "ATTACHMENTS_TOO_MANY")
	client.AssertDatabaseCount("expenses", 0)

	e := record(t, client, expenseForm(supplier.ID, map[string]any{"attachment_ids": ids}))
	add := func() *webtest.Response {
		return submit(t, client.From("/inbox"), http.MethodPost, "/inbox/files/"+itoa(receipt.ID)+"/attachment", map[string]any{"expense_id": e.ID})
	}
	assertFlashedError(add(), "ATTACHMENTS_TOO_MANY")
	if _, err := db.Table("files").WhereEq("id", ids[0]).Update(client.Context(), db.Values{"expense_id": nil}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("files").WhereEq("id", ids[1]).Update(client.Context(), db.Values{"size": (25 << 20) - 3*len(pdf)}); err != nil {
		t.Fatal(err)
	}
	assertFlashedError(add(), "ATTACHMENTS_TOO_LARGE")
	inboxPage(client).AssertProp("files.0.id", receipt.ID)
}

func TestInboxArchiveRejectsMissingFiles(t *testing.T) {
	client, account := inboxOwner(t)
	receipt := uploaded(t, client, "missing.pdf", pdf)
	if err := storage.Delete(client.Context(), storedFile(t, client, receipt.ID).Path); err != nil {
		t.Fatal(err)
	}
	if err := actions.WriteInboxArchive(client.Context(), account.ID, io.Discard); err == nil {
		t.Fatal("incomplete archive reported success")
	}
}

func TestInboxArchiveKeepsFilesNamedLikeGeneratedDuplicates(t *testing.T) {
	client, _ := inboxOwner(t)
	first := uploaded(t, client, "first.pdf", []byte("%PDF-first"))
	uploaded(t, client, "receipt.pdf", []byte("%PDF-second"))
	last := uploaded(t, client, "receipt.pdf", []byte("%PDF-third"))
	name := itoa(last.ID) + "-RECEIPT.PDF"
	if _, err := db.Table("files").WhereEq("id", first.ID).Update(client.Context(), db.Values{"name": name}); err != nil {
		t.Fatal(err)
	}
	files := zipped(t, client.Get("/inbox/archive").AssertOK().Body)
	if len(files) != 3 || files[name] != "%PDF-first" || files["receipt.pdf"] != "%PDF-second" || files[itoa(last.ID)+"-receipt-2.pdf"] != "%PDF-third" {
		t.Fatalf("unexpected archive %q", files)
	}
}

func TestExpensePreservesAnOutsideVATLineAlongsideTaxedGoods(t *testing.T) {
	client, _ := inboxOwner(t)
	raw := string(isdocInvoice("MIXED", "27082440", "Seller", "true"))
	raw = strings.Replace(raw, "</InvoiceLines>", `<InvoiceLine><ID>2</ID><InvoicedQuantity>1</InvoicedQuantity><UnitPrice>90</UnitPrice><ClassifiedTaxCategory><Percent>0</Percent><VATApplicable>false</VATApplicable></ClassifiedTaxCategory><Item><Description>Deposit</Description></Item></InvoiceLine></InvoiceLines>`, 1)
	f := uploaded(t, client, "mixed.isdoc", []byte(raw))
	path := "/expenses/create?inbox_file_id=" + itoa(f.ID)
	prefill := client.Get(path).AssertOK().AssertProp("values.lines.1.outside_vat", true).Prop[struct {
		Lines []models.DocumentLine `json:"lines"`
	}]("values")
	id := createSuggestedSupplier(t, client, path)
	e := recorded(t, client, expenseForm(id, map[string]any{"inbox_file_id": f.ID, "lines": prefill.Lines})).AssertProp("expense.total", "1723.50").Prop[expenseView]("expense")
	xml := client.Get("/expenses/" + itoa(e.ID) + "/isdoc").AssertOK().Body
	assertContains(t, string(xml), "<VATApplicable>true</VATApplicable>", "<VATApplicable>false</VATApplicable>", "<TaxAmount>283.50</TaxAmount>")
}
