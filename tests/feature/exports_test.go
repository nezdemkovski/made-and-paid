package feature_test

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/storage"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/services"
	"app/support/gotenberg"
)

const gotenbergMerge = "/forms/pdf/merge"

type exportView struct {
	ID       int64  `json:"id"`
	Kind     string `json:"kind"`
	Format   string `json:"format"`
	Count    int    `json:"count"`
	FileName string `json:"file_name"`
	Locked   bool   `json:"locked"`
	Author   string `json:"author"`
}

func exportsOwner(t *testing.T) (*laraveltest.Client, models.Account) {
	t.Helper()
	client, account := inboxOwner(t)
	client.TravelTo(day(t, "2026-12-03"))
	saveCompany(t, client, map[string]any{"identities": ico("87654326"), "vat_no": "CZ87654326", "street": "Dlouhá 12", "city": "Praha", "zip": "110 00"})
	return client, account
}

func twoExportedInvoices(t *testing.T, client *laraveltest.Client) (contact, []invoiceView) {
	t.Helper()
	buyer := addContact(t, client, map[string]any{
		"name": "Exportovaný klient", "street": "Exportní 12", "city": "Brno", "zip": "602 00", "identities": ico("11112222"),
	})
	form := invoiceForm(buyer.ID, map[string]any{"lines": []any{line("Export služby", "2", "750", "0")}})
	return buyer, []invoiceView{issue(t, client, form), issue(t, client, form)}
}

func exported(t *testing.T, client *laraveltest.Client, form map[string]any) exportView {
	t.Helper()
	res := submit(t, client.From("/exports/create"), http.MethodPost, "/exports", form).
		AssertRedirect("/exports").AssertInertia("Exports/Index").AssertFlash("toast.code", "EXPORT_CREATED")
	return res.Flash[exportView]("createdExport")
}

func downloaded(client *laraveltest.Client, e exportView) string {
	return client.Get("/exports/" + itoa(e.ID)).AssertOK().
		AssertDownload(e.FileName).Body
}

func zipped(t *testing.T, data string) map[string]string {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader([]byte(data)), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, entry := range zr.File {
		if _, exists := out[entry.Name]; exists {
			t.Fatalf("duplicate archive entry %q", entry.Name)
		}
		r, err := entry.Open()
		if err != nil {
			t.Fatal(err)
		}
		content, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			t.Fatalf("read %q: %v", entry.Name, err)
		}
		out[entry.Name] = string(content)
	}
	return out
}

func exportFileID(t *testing.T, client *laraveltest.Client, id int64) int64 {
	t.Helper()
	e, err := model.Find[models.Export](client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	if e.FileID == nil {
		t.Fatal("export has no file")
	}
	return *e.FileID
}

func idsOf(invoices []invoiceView) []int64 {
	out := []int64{}
	for _, i := range invoices {
		out = append(out, i.ID)
	}
	return out
}

func TestSelectedInvoicesAreExportedAsCsvXlsxIsdocAndXml(t *testing.T) {
	client, _ := exportsOwner(t)
	preferCzechNotices(t, client)
	_, invoices := twoExportedInvoices(t, client)
	onInvoice(t, client, http.MethodPut, invoices[0].ID, "/tags", map[string]any{"tags": []string{"Brno", "Zlín"}})
	onInvoice(t, client, http.MethodPut, invoices[0].ID, "/tags", map[string]any{"tags": []string{"Zlín", "Brno"}})
	ids := idsOf(invoices)
	make := func(format string) exportView {
		return exported(t, client, map[string]any{"kind": "invoices", "format": format, "ids": ids})
	}

	csv := make("csv")
	if csv.FileName != "faktury-2026-12-03.csv" || csv.Count != 2 || csv.Locked {
		t.Fatalf("export %+v", csv)
	}
	body := client.Get("/exports/"+itoa(csv.ID)).AssertOK().
		AssertHeader("Content-Disposition", `attachment; filename="faktury-2026-12-03.csv"`).
		AssertHeader("Content-Type", "text/csv; charset=utf-8").Body
	if !strings.HasPrefix(body, "\ufeffČíslo;Typ;Odběratel;IČO") || !strings.Contains(body, *invoices[0].Number+";invoice;Exportovaný klient;11112222") ||
		!strings.Contains(body, "1500,00") || !strings.Contains(body, *invoices[1].Number) || !strings.Contains(body, ";Zlín, Brno") {
		t.Fatalf("csv %q", body)
	}
	xlsx := zipped(t, downloaded(client, make("xlsx")))
	assertContains(t, xlsx["xl/workbook.xml"], `name="Faktury"`)
	assertContains(t, xlsx["xl/worksheets/sheet1.xml"], *invoices[0].Number, *invoices[1].Number, "<v>1500.00</v>", "Zlín, Brno")

	isdoc := zipped(t, downloaded(client, make("isdoc.zip")))
	doc := isdoc[*invoices[0].Number+".isdoc"]
	for _, want := range []string{
		`<Invoice xmlns="http://isdoc.cz/namespace/2013" version="6.0.2">`, "<ID>" + *invoices[0].Number + "</ID>",
		"<StreetName>Exportní</StreetName>", "<BuildingNumber>12</BuildingNumber>", "<ID>11112222</ID>",
		"<PayableAmount>1500.00</PayableAmount>",
	} {
		if !strings.Contains(doc, want) {
			t.Fatalf("the ISDOC lacks %s:\n%s", want, doc)
		}
	}
	if len(isdoc) != 2 {
		t.Fatalf("isdoc zip has %d files", len(isdoc))
	}
	ubl := zipped(t, downloaded(client, make("ubl.zip")))[*invoices[0].Number+"-ubl.xml"]
	if !strings.Contains(ubl, "urn:fdc:peppol.eu:2017:poacc:billing:3.0") || !strings.Contains(ubl, `<cbc:PayableAmount currencyID="CZK">1500.00</cbc:PayableAmount>`) {
		t.Fatalf("ubl %s", ubl)
	}
	xml := downloaded(client, make("xml"))
	if !strings.Contains(xml, "<number>"+*invoices[1].Number+"</number>") || !strings.Contains(xml, "<lines>\n      <line>\n        <name>Export služby</name>") {
		t.Fatalf("xml %s", xml)
	}

	history := client.Get("/exports").AssertOK().AssertInertia("Exports/Index").Prop[[]exportView]("exports")
	if len(history) != 5 || history[0].Format != "xml" || history[4].Format != "csv" || history[4].Author == "" {
		t.Fatalf("history %+v", history)
	}
}

func TestInvoicesArePrintedIntoOnePdfOrAZipOfPdfs(t *testing.T) {
	client, _ := exportsOwner(t)
	_, invoices := twoExportedInvoices(t, client)
	pdfs := httpclienttest.New(client).
		Respond(gotenbergConvert, httpclienttest.Text("%PDF-1.7 one")).
		Respond(gotenbergMerge, httpclienttest.Text("%PDF-1.7 both")).PreventStrayRequests()
	queued := queuetest.New(client)

	pdf := requestedExport(t, client, map[string]any{"kind": "invoices", "format": "pdf", "ids": idsOf(invoices)})
	client.Get("/exports/" + itoa(pdf.ID)).AssertNotFound()
	client.Get("/exports").AssertOK().AssertInertia("Exports/Index").AssertProp("exports.0.status", "pending")
	pdfs.AssertNothingSent()
	pdfJob := queuedExportJob(t, queued, pdf.ID)
	client.Attempt(pdfJob).AssertSucceeded()
	client.Attempt(pdfJob).AssertSucceeded()
	pdfs.AssertSentCount(3)
	client.AssertDatabaseCount("exports", 1)
	client.Get("/exports").AssertOK().AssertInertia("Exports/Index").AssertProp("exports.0.status", "ready")
	if body := downloaded(client, pdf); body != "%PDF-1.7 both" {
		t.Fatalf("pdf %q", body)
	}
	pdfs.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.HasSuffix(req.URL, "/forms/pdf/merge") && req.HasFile("files", "00000.pdf") && req.HasFile("files", "00001.pdf")
	})

	zippedPDFs := requestedExport(t, client, map[string]any{"kind": "invoices", "format": "zip", "ids": idsOf(invoices)})
	client.Attempt(queuedExportJob(t, queued, zippedPDFs.ID)).AssertSucceeded()
	archive := zipped(t, downloaded(client, zippedPDFs))
	if archive[*invoices[1].Number+".pdf"] != "%PDF-1.7 one" || len(archive) != 2 {
		t.Fatalf("zip %v", archive)
	}
}

func TestAPdfExportStaysPendingUntilTheLastAttemptFails(t *testing.T) {
	client, _ := exportsOwner(t)
	_, invoices := twoExportedInvoices(t, client)
	httpclienttest.New(client).
		Respond(gotenbergConvert, httpclienttest.Text("renderer unavailable").WithStatus(http.StatusServiceUnavailable)).
		PreventStrayRequests()
	queued := queuetest.New(client)

	e := requestedExport(t, client, map[string]any{"kind": "invoices", "format": "pdf", "ids": idsOf(invoices)})
	job := queuedExportJob(t, queued, e.ID)
	client.Attempt(job).AssertFailed()
	client.Get("/exports").AssertOK().AssertProp("exports.0.status", "pending")
	if err := job.Failed(client.Context(), client.Attempt(job, queuetest.Number(3)).AssertFailed().Err); err != nil {
		t.Fatal(err)
	}
	client.Get("/exports").AssertOK().AssertProp("exports.0.status", "failed")
	client.Get("/exports/" + itoa(e.ID)).AssertNotFound()
}

func TestInterruptedExportsDoNotPublishPartialFiles(t *testing.T) {
	for _, format := range []string{"zip", "pdf"} {
		t.Run(format, func(t *testing.T) {
			temp := t.TempDir()
			t.Setenv("TMPDIR", temp)
			client, _ := exportsOwner(t)
			_, invoices := twoExportedInvoices(t, client)
			fake := httpclienttest.New(client).PreventStrayRequests()
			if format == "zip" {
				fake.Respond(gotenbergConvert, httpclienttest.NewSequence(
					httpclienttest.Text("%PDF-1.7 first invoice"),
					httpclienttest.Status(http.StatusServiceUnavailable),
				))
			} else {
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path != gotenbergMerge {
						http.NotFound(w, r)
						return
					}
					_, _ = io.Copy(io.Discard, r.Body)
					w.Header().Set("Content-Length", "1000")
					_, _ = io.WriteString(w, "%PDF-1.7 truncated")
				}))
				t.Cleanup(server.Close)
				services.From(client.Context()).Pdf = gotenberg.New(gotenberg.Options{URL: server.URL})
				fake.Respond(gotenbergConvert, httpclienttest.Text("%PDF-1.7 invoice")).
					AllowStrayRequests(server.URL + gotenbergMerge)
			}
			queued := queuetest.New(client)
			e := requestedExport(t, client, map[string]any{
				"kind": "invoices", "format": format, "ids": idsOf(invoices), "lock_exported": true,
			})
			job := queuedExportJob(t, queued, e.ID)
			failure := client.Attempt(job, queuetest.Number(3)).AssertFailed().Err
			if failure == nil {
				t.Fatal("expected export failure")
			}
			if format == "pdf" && !strings.Contains(failure.Error(), "unexpected EOF") {
				t.Fatalf("want truncated merge response, got %v", failure)
			}
			client.Get("/exports").AssertOK().AssertProp("exports.0.status", "pending")
			client.Get("/exports/" + itoa(e.ID)).AssertNotFound()
			if err := job.Failed(client.Context(), failure); err != nil {
				t.Fatal(err)
			}
			client.Get("/exports").AssertOK().AssertProp("exports.0.status", "failed")
			client.Get("/exports/" + itoa(e.ID)).AssertNotFound()
			client.AssertDatabaseHas("exports", db.Values{"id": e.ID, "file_id": nil, "locked": false})
			client.AssertDatabaseCount("files", 0)
			for _, invoice := range invoices {
				client.AssertDatabaseHas("invoices", db.Values{"id": invoice.ID, "locked_at": nil})
			}
			matches, err := filepath.Glob(filepath.Join(temp, "made-and-paid-export-*"))
			if err != nil || len(matches) != 0 {
				t.Fatalf("temporary export leaked: %v (%v)", matches, err)
			}
		})
	}
}

func requestedExport(t *testing.T, client *laraveltest.Client, form map[string]any) exportView {
	t.Helper()
	return submit(t, client.From("/exports/create"), http.MethodPost, "/exports", form).
		AssertRedirect("/exports").AssertInertia("Exports/Index").AssertFlash("toast.code", "EXPORT_QUEUED").
		Flash[exportView]("createdExport")
}

func queuedExportJob(t *testing.T, queued *queuetest.Fake, id int64) jobs.GenerateExport {
	t.Helper()
	for _, release := range queued.Pushed[jobs.GenerateExport]() {
		if release.Job.ExportID == id {
			return release.Job
		}
	}
	t.Fatalf("no job for export %d", id)
	return jobs.GenerateExport{}
}

func TestInvoicesAreFilteredByClientPeriodAndStatusAndLockedOnExport(t *testing.T) {
	client, _ := exportsOwner(t)
	buyer, invoices := twoExportedInvoices(t, client)
	other := issue(t, client, invoiceForm(asseco(t, client).ID, nil))
	december := issue(t, client, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-12-01"}))
	onInvoice(t, client, http.MethodPost, invoices[1].ID, "/paid", nil)

	e := exported(t, client, map[string]any{"kind": "invoices", "format": "csv", "contact_id": buyer.ID, "lock_exported": true})
	if e.Count != 2 || !e.Locked {
		t.Fatalf("export %+v", e)
	}
	for _, i := range invoices {
		if invoicePage(client, i.ID).Prop[*string]("invoice.locked_at") == nil {
			t.Fatalf("invoice %d is not locked", i.ID)
		}
		client.AssertDatabaseHas("events", db.Values{"invoice_id": i.ID, "name": "invoice_locked"})
	}
	invoicePage(client, other.ID).AssertProp("invoice.locked_at", nil)
	invoicePage(client, december.ID).AssertProp("invoice.locked_at", nil)

	year := exported(t, client, map[string]any{"kind": "invoices", "format": "csv", "period": "1y", "year": 2026})
	paid := exported(t, client, map[string]any{"kind": "invoices", "format": "csv", "period": "4q", "statuses": []string{"paid"}})
	custom := exported(t, client, map[string]any{"kind": "invoices", "format": "csv", "period": "custom", "date_from": "2026-12-01"})
	if year.Count != 4 || paid.Count != 1 || custom.Count != 1 {
		t.Fatalf("counts %d %d %d", year.Count, paid.Count, custom.Count)
	}
	if body := downloaded(client, paid); !strings.Contains(body, *invoices[1].Number) || strings.Contains(body, *invoices[0].Number) {
		t.Fatalf("paid %q", body)
	}
}

func TestExpenseArchivePreservesAttachmentsWithConflictingNames(t *testing.T) {
	client, _ := exportsOwner(t)
	e := record(t, client, expenseForm(asseco(t, client).ID, nil))
	page := "/expenses/" + itoa(e.ID)
	attach(client, page+"/attachments", "receipt.pdf", []byte("%PDF-1.4\nfirst")).AssertRedirect(page)
	attach(client, page+"/attachments", "receipt-2.pdf", []byte("%PDF-1.4\nsecond")).AssertRedirect(page)
	attach(client, page+"/attachments", "receipt.pdf", []byte("%PDF-1.4\nthird")).AssertRedirect(page)

	queued := queuetest.New(client)
	export := requestedExport(t, client, map[string]any{"kind": "expenses", "format": "zip", "ids": []int64{e.ID}})
	client.Attempt(queuedExportJob(t, queued, export.ID)).AssertSucceeded()
	files := zipped(t, downloaded(client, export))
	dir := *e.Number + "/"
	want := map[string]string{
		dir + "receipt.pdf":   "%PDF-1.4\nfirst",
		dir + "receipt-2.pdf": "%PDF-1.4\nsecond",
		dir + "receipt-3.pdf": "%PDF-1.4\nthird",
	}
	if !maps.Equal(files, want) {
		t.Fatalf("archived attachments: %q", files)
	}
}

func TestExpensesAndRecurringInvoicesAreExported(t *testing.T) {
	client, _ := exportsOwner(t)
	preferCzechNotices(t, client)
	supplier := asseco(t, client)
	e := record(t, client, expenseForm(supplier.ID, map[string]any{"description": "Exportovaný náklad", "original_number": "FV-77"}))
	largeReceipt := make([]byte, 9<<20)
	rand.Read(largeReceipt[copy(largeReceipt, pdf):])
	attach(client, "/expenses/"+itoa(e.ID)+"/attachments", "uctenka.pdf", largeReceipt)
	saveGenerator(t, client, recurringForm(supplier.ID, map[string]any{"name": "Měsíční hosting", "start_on": "2026-12-10"}))

	csv := exported(t, client, map[string]any{"kind": "expenses", "format": "csv", "ids": []int64{e.ID}})
	if body := downloaded(client, csv); !strings.Contains(body, "Exportovaný náklad") || !strings.Contains(body, "FV-77") || csv.FileName != "naklady-2026-12-03.csv" {
		t.Fatalf("csv %q", body)
	}
	xml := exported(t, client, map[string]any{"kind": "expenses", "format": "xml", "ids": []int64{e.ID}})
	assertContains(t, downloaded(client, xml), "<expenses>", "<number>"+*e.Number+"</number>", "<original_number>FV-77</original_number>", "<name>Nájem</name>", "<total>1000.00</total>")

	queued := queuetest.New(client)
	attachments := requestedExport(t, client, map[string]any{"kind": "expenses", "format": "zip", "ids": []int64{e.ID}})
	client.Attempt(queuedExportJob(t, queued, attachments.ID)).AssertSucceeded()
	archive := downloaded(client, attachments)
	if len(archive) < len(largeReceipt) {
		t.Fatal("expected an incompressible archive")
	}
	files := zipped(t, archive)
	if got := files[*e.Number+"/uctenka.pdf"]; sha256.Sum256([]byte(got)) != sha256.Sum256(largeReceipt) {
		t.Fatalf("ZIP receipt differs, got %d bytes, want %d", len(got), len(largeReceipt))
	}
	isdoc := zipped(t, downloaded(client, exported(t, client, map[string]any{"kind": "expenses", "format": "isdoc.zip", "ids": []int64{e.ID}})))
	if doc := isdoc[*e.Number+".isdoc"]; !strings.Contains(doc, "<ID>FV-77</ID>") || !strings.Contains(doc, "Asseco Central Europe") {
		t.Fatalf("isdoc %v", isdoc)
	}
	for _, days := range []int{1, 3, 10} {
		saveGenerator(t, client, recurringForm(supplier.ID, map[string]any{"name": "Hosting " + itoa(int64(days)), "period_unit": "day", "period_count": days, "start_on": "2026-12-10"}))
	}
	recurring := exported(t, client, map[string]any{"kind": "recurring", "format": "xlsx"})
	sheet := zipped(t, downloaded(client, recurring))["xl/worksheets/sheet1.xml"]
	assertContains(t, sheet, "Měsíční hosting", ">1 měsíc<", ">1 den<", ">3 dny<", ">10 dní<")
	if recurring.Count != 4 || recurring.FileName != "pravidelne-faktury-2026-12-03.xlsx" {
		t.Fatalf("recurring %+v %s", recurring, sheet)
	}
}

func TestAnExportRefusesAFormatItsKindLacksAndAnEmptySelection(t *testing.T) {
	client, _ := exportsOwner(t)
	submit(t, client.From("/exports/create"), http.MethodPost, "/exports", map[string]any{"kind": "recurring", "format": "pdf"}).
		AssertRedirectBackWithErrors("format")
	submit(t, client.From("/exports/create"), http.MethodPost, "/exports", map[string]any{"kind": "invoices", "format": "csv", "period": "13m"}).
		AssertRedirectBackWithErrors("period")
	assertFlashedError(submit(t, client.From("/exports/create"), http.MethodPost, "/exports", map[string]any{"kind": "invoices", "format": "csv"}), "EXPORT_EMPTY")
	client.AssertDatabaseCount("exports", 0)
}

func TestAnExportFormCannotAskForAnInvoiceBundle(t *testing.T) {
	client, _ := exportsOwner(t)
	_, invoices := twoExportedInvoices(t, client)
	submit(t, client.From("/exports/create"), http.MethodPost, "/exports", map[string]any{
		"kind": "invoices", "format": "pdf", "ids": idsOf(invoices), "invoice_bundle": true,
	}).AssertRedirectBackWithErrors("invoice_bundle")
	client.AssertDatabaseCount("exports", 0)
}

func TestTheExportFormOffersTheKindsFormatsAndTheLastMonth(t *testing.T) {
	client, _ := exportsOwner(t)
	buyer := asseco(t, client)
	client.Get("/exports/create?kind=invoices&contact_id="+itoa(buyer.ID)).AssertOK().AssertProp("options.contact_id", buyer.ID)
	stranger(client).Get("/exports/create?kind=invoices&contact_id="+itoa(buyer.ID)).AssertOK().AssertProp("options.contact_id", nil)
	client.Get("/exports/create?kind=expenses&ids=4,x,9").AssertOK().AssertInertia("Exports/Create").AssertProp("options.contact_id", nil).
		AssertProp("options.kind", "expenses").AssertProp("options.formats", []any{"zip", "isdoc.zip", "xlsx", "csv", "xml"}).
		AssertProp("options.statuses", []any{"open", "overdue", "paid"}).AssertProp("options.period", "11m").
		AssertProp("options.year", 2026).AssertProp("options.years.0", 2026).AssertProp("ids", []any{4, 9}).
		AssertProp("contacts.0.name", "Asseco Central Europe, a.s.")
	client.Get("/exports/create?kind=other").AssertOK().AssertProp("options.kind", "invoices").
		AssertProp("options.statuses", []any{"open", "sent", "overdue", "paid", "cancelled", "uncollectible"})
}

func TestExportsAreKeptForNinetyDays(t *testing.T) {
	client, _ := exportsOwner(t)
	_, invoices := twoExportedInvoices(t, client)
	e := exported(t, client, map[string]any{"kind": "invoices", "format": "csv", "ids": idsOf(invoices)})
	fileID := exportFileID(t, client, e.ID)
	path := storedFile(t, client, fileID).Path
	submit(t, client, http.MethodDelete, "/files/"+itoa(fileID), nil)
	client.AssertDatabaseHas("files", db.Values{"id": fileID})

	client.TravelTo(day(t, "2027-02-28"))
	client.Attempt(jobs.PurgeOrphanFiles{}).AssertSucceeded()
	client.AssertDatabaseHas("files", db.Values{"id": fileID})
	client.Get("/exports").AssertProp("exports.0.id", e.ID)

	client.TravelTo(day(t, "2027-03-04"))
	client.Get("/exports").AssertProp("exports", []any{})
	client.Attempt(jobs.PurgeExports{}).AssertSucceeded()
	client.AssertDatabaseMissing("exports", db.Values{"id": e.ID})
	client.AssertDatabaseMissing("files", db.Values{"id": fileID})
	client.Disk("local").AssertMissing(path)
}

func TestExportsBelongToTheReportsSection(t *testing.T) {
	client, account := exportsOwner(t)
	_, invoices := twoExportedInvoices(t, client)
	e := exported(t, client, map[string]any{"kind": "invoices", "format": "csv", "ids": idsOf(invoices)})
	fileID := exportFileID(t, client, e.ID)

	user := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(user, models.RoleWrite)).State(onlySections(models.SectionInvoices)))
	writer := client.ActingAs(&user)
	assertErrorPage(writer.Get("/exports"), http.StatusForbidden)
	assertErrorPage(writer.Get("/exports/"+itoa(e.ID)), http.StatusForbidden)
	assertErrorPage(writer.Get("/files/"+itoa(fileID)), http.StatusForbidden)
	assertErrorPage(submit(t, writer, http.MethodPost, "/exports", map[string]any{"kind": "invoices", "format": "csv", "ids": idsOf(invoices)}), http.StatusForbidden)
	client.AssertDatabaseCount("exports", 1)

	accountant := joined(client, account, models.RoleAccountant)
	locked := exported(t, accountant, map[string]any{"kind": "invoices", "format": "xml", "ids": idsOf(invoices), "lock_exported": true})
	if !locked.Locked {
		t.Fatal("the accountant's export locked nothing")
	}
	reader := joined(client, account, models.RoleRead)
	assertErrorPage(submit(t, reader, http.MethodPost, "/exports", map[string]any{"kind": "invoices", "format": "csv", "ids": idsOf(invoices)}), http.StatusForbidden)
	client.AssertDatabaseCount("exports", 2)
	downloaded(reader, e)
}

func TestAnotherAccountsExportsAndDocumentsStayOut(t *testing.T) {
	client, _ := exportsOwner(t)
	_, invoices := twoExportedInvoices(t, client)
	e := exported(t, client, map[string]any{"kind": "invoices", "format": "csv", "ids": idsOf(invoices)})

	other := stranger(client)
	assertErrorPage(other.Get("/exports/"+itoa(e.ID)), http.StatusNotFound)
	if history := other.Get("/exports").Prop[[]exportView]("exports"); len(history) != 0 {
		t.Fatalf("the stranger sees %+v", history)
	}
	assertFlashedError(submit(t, other.From("/exports/create"), http.MethodPost, "/exports",
		map[string]any{"kind": "invoices", "format": "csv", "ids": idsOf(invoices), "lock_exported": true}), "EXPORT_EMPTY")
	for _, i := range invoices {
		invoicePage(client, i.ID).AssertProp("invoice.locked_at", nil)
	}
	client.AssertDatabaseCount("exports", 1)
}

func TestAnExportUsesItsStoredUnicodeDownloadName(t *testing.T) {
	client, _ := exportsOwner(t)
	invoice := issue(t, client, invoiceForm(asseco(t, client).ID, nil))
	e := exported(t, client, map[string]any{"kind": "invoices", "format": "csv", "ids": []int64{invoice.ID}})
	if _, err := db.Exec(client.Context(), "update exports set file_name = ? where id = ?", "výkaz.csv", e.ID); err != nil {
		t.Fatal(err)
	}

	download := "/exports/" + itoa(e.ID)
	client.Get(download).AssertOK().AssertDownload("výkaz.csv").
		AssertHeader("Content-Disposition", `attachment; filename="v_kaz.csv"; filename*=UTF-8''v%C3%BDkaz.csv`)
	file := storedFile(t, client, exportFileID(t, client, e.ID))
	if err := storage.Delete(client.Context(), file.Path); err != nil {
		t.Fatal(err)
	}
	client.Get(download).AssertNotFound()
}

func TestQueuedExportsUseCurrentDocumentsAgainstTheRequestedAccountingDate(t *testing.T) {
	client, _ := exportsOwner(t)
	buyer := asseco(t, client)
	form := func(name string) map[string]any {
		return invoiceForm(buyer.ID, map[string]any{"due_on": "2026-12-03", "lines": []any{line(name, "1", "1200", "0")}})
	}
	edited := issue(t, client, form("OriginalVersion"))
	paid := issue(t, client, form("PaidBeforeRun"))
	queued := queuetest.New(client)
	queue := func(format string, ids ...int64) exportView {
		filters := map[string]any{"kind": "invoices", "format": format, "statuses": []string{"open"}, "period": "11m"}
		if len(ids) > 0 {
			filters["ids"] = ids
		}
		return requestedExport(t, client, filters)
	}
	merged, archive, selected := queue("pdf"), queue("zip"), queue("zip", paid.ID)
	submit(t, client, http.MethodPut, "/invoices/"+itoa(edited.ID), form("UpdatedVersion")).AssertRedirect("/invoices/" + itoa(edited.ID))
	onInvoice(t, client, http.MethodPost, paid.ID, "/paid", nil)
	added := issue(t, client, form("NewBeforeRun"))
	client.TravelTo(day(t, "2026-12-04"))
	httpclienttest.New(client).Respond(gotenbergConvert, httpclienttest.AnswerFunc(func(req *httpclienttest.Request) httpclienttest.Answer {
		html := string(req.Files[0].Contents)
		for name, number := range map[string]string{"UpdatedVersion": *edited.Number, "NewBeforeRun": *added.Number, "PaidBeforeRun": *paid.Number} {
			if strings.Contains(html, name) && strings.Contains(html, number) {
				return httpclienttest.Text("%PDF-" + name)
			}
		}
		return httpclienttest.Status(http.StatusBadRequest)
	})).Respond(gotenbergMerge, httpclienttest.AnswerFunc(func(req *httpclienttest.Request) httpclienttest.Answer {
		var merged []string
		for _, file := range req.Files {
			merged = append(merged, string(file.Contents))
		}
		return httpclienttest.Text(strings.Join(merged, "|"))
	})).PreventStrayRequests()
	for _, e := range []exportView{merged, archive, selected} {
		client.Attempt(queuedExportJob(t, queued, e.ID)).AssertSucceeded()
	}
	if got := downloaded(client, merged); got != "%PDF-UpdatedVersion|%PDF-NewBeforeRun" {
		t.Fatalf("merged %q", got)
	}
	files := zipped(t, downloaded(client, archive))
	if len(files) != 2 || files[*edited.Number+".pdf"] != "%PDF-UpdatedVersion" || files[*added.Number+".pdf"] != "%PDF-NewBeforeRun" {
		t.Fatalf("archive %v", files)
	}
	explicit := zipped(t, downloaded(client, selected))
	if len(explicit) != 1 || explicit[*paid.Number+".pdf"] != "%PDF-PaidBeforeRun" {
		t.Fatalf("selected %v", explicit)
	}
}

func TestInvoiceArchiveDisambiguatesSanitizedNumbers(t *testing.T) {
	client, _ := exportsOwner(t)
	buyer := asseco(t, client)
	ids := []int64{}
	for _, number := range []string{"INV/1", "INV_1"} {
		invoice := issue(t, client, invoiceForm(buyer.ID, map[string]any{"number": number}))
		ids = append(ids, invoice.ID)
	}
	archive := exported(t, client, map[string]any{"kind": "invoices", "format": "isdoc.zip", "ids": ids})
	files := zipped(t, downloaded(client, archive))
	if !strings.Contains(files["INV_1.isdoc"], "<ID>INV/1</ID>") || !strings.Contains(files["INV_1-2.isdoc"], "<ID>INV_1</ID>") {
		t.Fatalf("unexpected archive names %v", slices.Sorted(maps.Keys(files)))
	}
}

func TestLockedExportRetriesIfAnInvoiceChangesDuringRendering(t *testing.T) {
	client, _ := exportsOwner(t)
	_, invoices := twoExportedInvoices(t, client)
	for _, query := range []string{
		"create function refuse_file_delete() returns trigger language plpgsql as $$ begin raise exception 'cannot delete committed files'; end $$",
		"create trigger refuse_file_delete before delete on files for each row execute function refuse_file_delete()",
	} {
		if _, err := db.Exec(client.Context(), query); err != nil {
			t.Fatal(err)
		}
	}
	queued := queuetest.New(client)
	e := requestedExport(t, client, map[string]any{"kind": "invoices", "format": "zip", "ids": idsOf(invoices), "lock_exported": true})
	job := queuedExportJob(t, queued, e.ID)
	edited := false
	httpclienttest.New(client).Respond(gotenbergConvert, httpclienttest.AnswerFunc(func(req *httpclienttest.Request) httpclienttest.Answer {
		if !edited {
			edited = true
			if _, err := db.Table("invoices").WhereEq("id", invoices[1].ID).Update(client.Context(), db.Values{"number": "NEW-2", "updated_at": day(t, "2026-12-04")}); err != nil {
				t.Fatal(err)
			}
		}
		return httpclienttest.Text("%PDF-1.7 invoice")
	})).PreventStrayRequests()
	client.Attempt(job).AssertFailed()
	client.AssertDatabaseHas("exports", db.Values{"id": e.ID, "status": "pending", "file_id": nil})
	client.AssertDatabaseCount("files", 0)
	client.AssertDatabaseCount("storage_deletions", 0)
	for path, err := range storage.AllFiles(client.Context(), "files") {
		t.Fatalf("unexpected file after rollback %q: %v", path, err)
	}
	for _, i := range invoices {
		client.AssertDatabaseHas("invoices", db.Values{"id": i.ID, "locked_at": nil})
	}
	client.Attempt(job, queuetest.Number(2)).AssertSucceeded()
	if zipped(t, downloaded(client, e))["NEW-2.pdf"] != "%PDF-1.7 invoice" {
		t.Fatal("expected updated invoice on retry")
	}
}

func TestLockedExpenseExportRetriesIfItsAttachmentsChange(t *testing.T) {
	client, _ := exportsOwner(t)
	e := record(t, client, expenseForm(asseco(t, client).ID, nil))
	page := "/expenses/" + itoa(e.ID)
	attach(client, page+"/attachments", "one.pdf", pdf).AssertRedirect(page)
	attach(client, page+"/attachments", "two.pdf", pdf).AssertRedirect(page)
	file := attachmentsOf(client, page, "expense")[0]
	for _, query := range []string{
		"create function detach_receipt() returns trigger language plpgsql as $$ begin update files set expense_id = null where id = " + itoa(file.ID) + "; return new; end $$",
		"create trigger detach_receipt after insert on files for each row execute function detach_receipt()",
	} {
		if _, err := db.Exec(client.Context(), query); err != nil {
			t.Fatal(err)
		}
	}
	queued := queuetest.New(client)
	export := requestedExport(t, client, map[string]any{"kind": "expenses", "format": "zip", "ids": []int64{e.ID}, "lock_exported": true})
	job := queuedExportJob(t, queued, export.ID)
	client.Attempt(job).AssertFailed()
	client.AssertDatabaseHas("exports", db.Values{"id": export.ID, "status": "pending", "file_id": nil})
	client.AssertDatabaseHas("expenses", db.Values{"id": e.ID, "locked_at": nil})
	client.AssertDatabaseHas("files", db.Values{"id": file.ID, "expense_id": e.ID})
	submit(t, client, http.MethodDelete, page+"/attachments/"+itoa(file.ID), nil).AssertRedirect(page)
	client.Attempt(job, queuetest.Number(2)).AssertSucceeded()
	client.AssertDatabaseHas("events", db.Values{"expense_id": e.ID, "name": "expense_locked"})
	if files := zipped(t, downloaded(client, export)); len(files) != 1 || files[*e.Number+"/two.pdf"] != string(pdf) {
		t.Fatalf("unexpected archive %q", files)
	}
}

func TestInternationalExportsUseEnglishHeadingsAndFileNames(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	submit(t, client, http.MethodPost, "/settings/accounts", map[string]any{"country": "US", "name": "Studio"}).AssertRedirect("/dashboard")
	buyer := addContact(t, client, map[string]any{"name": "Buyer", "country": "US"})
	supplier := addContact(t, client, map[string]any{"name": "Supplier", "country": "US", "type": "supplier"})
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "USD"}))
	exp := record(t, client, expenseForm(supplier.ID, map[string]any{"currency": "USD"}))
	saveGenerator(t, client, recurringForm(buyer.ID, map[string]any{"start_on": "2026-12-10"}))
	saveExpenseGenerator(t, client, expenseGeneratorForm(supplier.ID, map[string]any{"draft": true}))
	csv := exported(t, client, map[string]any{"kind": "invoices", "format": "csv", "ids": []int64{inv.ID}})
	assertContains(t, csv.FileName, "invoices-2026-12-03.csv")
	assertContains(t, downloaded(client, csv), "Customer", "VAT ID", "Payment reference", "USD")
	preferCzechNotices(t, client)
	czech := exported(t, client, map[string]any{"kind": "invoices", "format": "csv", "ids": []int64{inv.ID}})
	assertContains(t, czech.FileName, "faktury-2026-12-03.csv")
	assertContains(t, downloaded(client, czech), "USD", "Odběratel", "Registrační číslo", "Reference platby")
	submit(t, client, http.MethodPut, "/settings/interface", map[string]any{"app_theme": "auto", "language": "en"}).AssertOK()
	sheet := zipped(t, downloaded(client, exported(t, client, map[string]any{"kind": "expenses", "format": "xlsx", "ids": []int64{exp.ID}})))
	assertContains(t, sheet["xl/workbook.xml"], "Expenses")
	assertContains(t, sheet["xl/worksheets/sheet1.xml"], "Supplier", "Registration number", "Tax date", "USD")
	recurring := exported(t, client, map[string]any{"kind": "recurring", "format": "csv"})
	assertContains(t, downloaded(client, recurring), "Next issue date", "1 month", "USD")
	costs := zipped(t, client.Get("/expense-generators/export").AssertOK().AssertDownload("recurring-expenses.xlsx").Body)
	assertContains(t, costs["xl/worksheets/sheet1.xml"], "Supplier", "Draft", ">month<", "USD")
	client.Get("/contact-exports/csv").AssertOK().AssertDownload("contacts.csv")
}

func TestCzechExportsUseTheCounterpartiesIdentifiers(t *testing.T) {
	client, _ := exportsOwner(t)
	preferCzechNotices(t, client)
	cz := issue(t, client, invoiceForm(asseco(t, client).ID, nil))
	party := addContact(t, client, map[string]any{"country": "SK", "name": "Studio", "identities": []map[string]any{{"type": "sk-ico", "code": "12345678"}, {"type": "sk-dic", "code": "001238"}}})
	sk := issue(t, client, invoiceForm(party.ID, nil))
	export := func(format string, ids ...int64) string {
		return downloaded(client, exported(t, client, map[string]any{"kind": "invoices", "format": format, "ids": ids}))
	}
	assertContains(t, export("csv", cz.ID), "IČO;DIČ")
	for _, ids := range [][]int64{{sk.ID}, {cz.ID, sk.ID}} {
		assertContains(t, export("csv", ids...), "Registrační číslo;ID pro DPH;Další identifikátory", "Studio;12345678;;SK DIČ 001238;", ";VS;")
	}
	assertContains(t, export("xml", sk.ID), "<registration_no>12345678</registration_no>", `<identities>`, `<identity type="sk-dic">001238</identity>`)

	cost := record(t, client, expenseForm(party.ID, nil))
	expenses := func(format string) string {
		return downloaded(client, exported(t, client, map[string]any{"kind": "expenses", "format": format, "ids": []int64{cost.ID}}))
	}
	assertContains(t, expenses("csv"), "Registrační číslo;Popis;", ";Celkem;Základ (domácí měna);DPH (domácí měna);Celkem (domácí měna);Další identifikátory\r\n", ";1000,00;SK DIČ 001238\r\n")
	assertContains(t, expenses("xml"), "<registration_no>12345678</registration_no>", `<identity type="sk-dic">001238</identity>`)
}

func TestSingleInvoiceExportKeepsTheRenderedPDFWithoutMerging(t *testing.T) {
	client, _ := exportsOwner(t)
	invoice := issue(t, client, invoiceForm(asseco(t, client).ID, nil))
	pdfs := httpclienttest.New(client).Respond(gotenbergConvert, httpclienttest.Text("%PDF-1.7 single")).PreventStrayRequests()
	queue := queuetest.New(client)
	export := requestedExport(t, client, map[string]any{"kind": "invoices", "format": "pdf", "ids": []int64{invoice.ID}})
	client.Attempt(queuedExportJob(t, queue, export.ID)).AssertSucceeded()
	pdfs.AssertSentCount(1)
	if body := downloaded(client, export); body != "%PDF-1.7 single" {
		t.Fatalf("unexpected PDF %q", body)
	}
}

func TestQueuedExportStopsWhenTheAuthorLosesWriteAccess(t *testing.T) {
	for _, when := range []string{"before processing", "during rendering"} {
		t.Run(when, func(t *testing.T) {
			owner, account := exportsOwner(t)
			_, invoices := twoExportedInvoices(t, owner)
			staff := joined(owner, account, models.RoleAccountant)
			queued := queuetest.New(owner)
			invoiceID := invoices[0].ID
			e := requestedExport(t, staff, map[string]any{"kind": "invoices", "format": "pdf", "ids": []int64{invoiceID}, "lock_exported": true})
			downgrade := func() {
				n, err := db.Table("memberships").WhereEq("account_id", account.ID).WhereEq("role", models.RoleAccountant).Update(owner.Context(), db.Values{"role": models.RoleRead})
				if err != nil || n != 1 {
					t.Fatalf("role change %v %v", n, err)
				}
			}
			pdfs := httpclienttest.New(owner).PreventStrayRequests()
			if when == "before processing" {
				downgrade()
			} else {
				pdfs.Respond(gotenbergConvert, httpclienttest.AnswerFunc(func(*httpclienttest.Request) httpclienttest.Answer {
					downgrade()
					return httpclienttest.Text("%PDF-1.7 invoice")
				}))
			}
			owner.Attempt(queuedExportJob(t, queued, e.ID)).AssertSucceeded()
			if when == "before processing" {
				pdfs.AssertNothingSent()
			} else {
				pdfs.AssertSentCount(1)
			}
			owner.AssertDatabaseHas("exports", db.Values{"id": e.ID, "status": models.ExportFailed, "file_id": nil})
			owner.AssertDatabaseCount("files", 0)
			owner.AssertDatabaseHas("invoices", db.Values{"id": invoiceID, "locked_at": nil})
		})
	}
}

func TestExportsCarryTheStoredLocalAmountsAndRateOfEachIssuer(t *testing.T) {
	for _, tc := range []struct {
		country, language, customer, currency, rate, tax, gross, netLocal, taxLocal, grossLocal string
		headers                                                                                 []string
	}{
		{"CZ", "cs", "DE", "EUR", "25", "21", "242.00", "5000.00", "1050.00", "6050.00", []string{"Kurz", "Základ (domácí měna)", "DPH (domácí měna)", "Celkem (domácí měna)"}},
		{"DE", "en", "US", "USD", "0.9", "19", "238.00", "180.00", "34.20", "214.20", []string{"Exchange rate", "Subtotal (local currency)", "Tax (local currency)", "Total (local currency)"}},
		{"US", "de", "CZ", "EUR", "1.2", "8.875", "217.75", "240.00", "21.30", "261.30", []string{"Wechselkurs", "Netto (Landeswährung)", "Steuer (Landeswährung)", "Gesamt (Landeswährung)"}},
	} {
		t.Run(tc.country+"-"+tc.currency, func(t *testing.T) {
			client, account := ownerClient(t)
			client.TravelTo(day(t, "2026-12-03"))
			companyIn(t, client, account, tc.country)
			saveCompany(t, client, map[string]any{"country": tc.country, "vat_no": nil, "identities": []any{}})
			submit(t, client.From("/settings/interface"), http.MethodPut, "/settings/interface", map[string]any{"app_theme": "auto", "language": tc.language}).AssertRedirect("/settings/interface")
			party := addContact(t, client, map[string]any{"name": "Partner", "country": tc.customer})
			form := map[string]any{"currency": tc.currency, "exchange_rate": tc.rate, "lines": []any{line("Service", "2", "100", tc.tax)}}
			inv := issue(t, client, invoiceForm(party.ID, form))
			exp := record(t, client, expenseForm(party.ID, form))
			locals := []string{"<subtotal_local>" + tc.netLocal + "</subtotal_local>", "<vat_total_local>" + tc.taxLocal + "</vat_total_local>", "<total_local>" + tc.grossLocal + "</total_local>"}
			for kind, id := range map[string]int64{"invoices": inv.ID, "expenses": exp.ID} {
				xml := downloaded(client, exported(t, client, map[string]any{"kind": kind, "format": "xml", "ids": []int64{id}}))
				assertContains(t, xml, append([]string{"<total>" + tc.gross + "</total>", "<exchange_rate>" + tc.rate}, locals...)...)
				sheet := zipped(t, downloaded(client, exported(t, client, map[string]any{"kind": kind, "format": "xlsx", "ids": []int64{id}})))["xl/worksheets/sheet1.xml"]
				assertContains(t, sheet, append([]string{"<v>" + tc.netLocal + "</v>", "<v>" + tc.taxLocal + "</v>", "<v>" + tc.grossLocal + "</v>"}, tc.headers...)...)
			}
		})
	}
}
