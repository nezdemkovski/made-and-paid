package feature_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/queuetest"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/jobs/cleanup"
	"app/models"
	"app/tests"
	"app/tests/inboxtest"
)

type fileRef struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	MimeType string `json:"mime_type"`
	Size     int64  `json:"size"`
}

func pngImage(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func attach(client *laraveltest.Client, path, name string, content []byte) *webtest.Response {
	page := strings.TrimSuffix(path, "/attachments")
	return client.From(page).Upload(path, nil, webtest.File{Field: "file", Name: name, Content: content})
}

func uploadFile(t *testing.T, client *laraveltest.Client, from, name string, content []byte) fileRef {
	t.Helper()
	return client.From(from).Upload("/files", nil, webtest.File{Field: "file", Name: name, Content: content}).
		AssertRedirect(from).Flash[fileRef]("uploadedFile")
}

func attachmentsOf(client *laraveltest.Client, path, prop string) []fileRef {
	return client.Get(path).AssertOK().Prop[[]fileRef](prop + ".attachments")
}

func TestAFileAttachedOnAnInvoicesPageIsListedAndDownloaded(t *testing.T) {
	client, _ := inboxOwner(t)
	inv := issue(t, client, invoiceForm(asseco(t, client).ID, nil))
	path := "/invoices/" + itoa(inv.ID)

	attach(client, path+"/attachments", "smlouva.pdf", pdf).AssertRedirect(path).AssertInertia("Invoices/Show").
		AssertFlash("toast.code", "ATTACHMENT_ADDED").AssertFlash("toast.params.name", "smlouva.pdf").
		AssertProp("invoice.attachments.0.name", "smlouva.pdf").AssertProp("invoice.attachments.0.mime_type", "application/pdf")
	f := attachmentsOf(client, path, "invoice")[0]
	client.Disk("local").AssertContents(storedFile(t, client, f.ID).Path, string(pdf))

	client.Get("/files/"+itoa(f.ID)).AssertOK().AssertHeader("Content-Type", "application/pdf").
		AssertHeader("Content-Disposition", `inline; filename=smlouva.pdf`).AssertHeader("X-Content-Type-Options", "nosniff")
	const payload = "a,b\n1,2\n"
	attach(client, path+"/attachments", "data.csv", []byte(payload)).AssertRedirect(path)
	attach(client, path+"/attachments", "příloha.csv", []byte(payload)).AssertRedirect(path)
	files := attachmentsOf(client, path, "invoice")
	client.Get("/files/"+itoa(files[1].ID)).AssertOK().
		AssertHeader("Content-Disposition", `attachment; filename="data.csv"`)
	download := "/files/" + itoa(files[2].ID)
	response := client.Get(download).AssertOK().AssertDownload("příloha.csv").
		AssertHeader("Content-Disposition", `attachment; filename="p__loha.csv"; filename*=UTF-8''p%C5%99%C3%ADloha.csv`).
		AssertHeader("Content-Type", "text/csv").
		AssertHeader("Cache-Control", "private, max-age=3600").
		AssertHeader("X-Content-Type-Options", "nosniff")
	if response.Body != payload {
		t.Fatalf("downloaded %q, want %q", response.Body, payload)
	}
	if err := storage.Delete(client.Context(), storedFile(t, client, files[2].ID).Path); err != nil {
		t.Fatal(err)
	}
	client.Get(download).AssertNotFound()

	stored := storedFile(t, client, f.ID).Path
	submit(t, client, http.MethodDelete, path+"/attachments/"+itoa(f.ID), nil).AssertRedirect(path).
		AssertFlash("toast.code", "ATTACHMENT_REMOVED").AssertProp("invoice.attachments.0.name", "data.csv")
	client.Disk("local").AssertMissing(stored)
	client.AssertDatabaseMissing("files", db.Values{"id": f.ID})
}

func TestAFileUploadedOnTheNewExpenseFormIsAttachedWhenTheExpenseIsSaved(t *testing.T) {
	client, _ := inboxOwner(t)
	supplier := asseco(t, client)

	f := uploadFile(t, client, "/expenses/create", "uctenka.pdf", pdf)
	client.AssertDatabaseHas("files", db.Values{"id": f.ID, "expense_id": nil, "inbox_status": nil})
	e := record(t, client, expenseForm(supplier.ID, map[string]any{"attachment_ids": []int64{f.ID}}))

	expensePage(client, e.ID).AssertProp("expense.attachments.0.id", f.ID).AssertProp("expense.attachments.0.name", "uctenka.pdf")
	second := uploadFile(t, client, "/expenses/"+itoa(e.ID)+"/edit", "druha.pdf", pdf)
	submit(t, client, http.MethodPut, "/expenses/"+itoa(e.ID), expenseForm(supplier.ID, map[string]any{"attachment_ids": []int64{second.ID}})).
		AssertRedirect("/expenses/" + itoa(e.ID))
	if got := attachmentsOf(client, "/expenses/"+itoa(e.ID), "expense"); len(got) != 1 || got[0].ID != second.ID {
		t.Fatalf("the expense keeps %+v", got)
	}
	client.AssertDatabaseHas("files", db.Values{"id": f.ID, "expense_id": nil})
}

func TestAnInboxFileTakenByAnExpenseIsAmongItsAttachments(t *testing.T) {
	client, _ := inboxOwner(t)
	f := uploaded(t, client, "faktura.pdf", pdf)
	e := record(t, client, expenseForm(asseco(t, client).ID, map[string]any{"inbox_file_id": f.ID}))

	expensePage(client, e.ID).AssertProp("expense.attachments.0.id", f.ID)
}

func TestTheWebInvoiceOffersItsAttachmentsForDownload(t *testing.T) {
	guest := tests.New(t, laraveltest.FakeDisk())
	user := guest.Create(factories.User)
	memberOf(guest, user, models.RoleOwner, "Moje firma")
	client := guest.ActingAs(&user)
	inv := issue(t, client, invoiceForm(asseco(t, client).ID, nil))
	other := issue(t, client, invoiceForm(asseco(t, client).ID, nil))
	attach(client, "/invoices/"+itoa(inv.ID)+"/attachments", "podklady.pdf", pdf)
	attach(client, "/invoices/"+itoa(other.ID)+"/attachments", "cizi.pdf", pdf)
	f := attachmentsOf(client, "/invoices/"+itoa(inv.ID), "invoice")[0]
	foreign := attachmentsOf(client, "/invoices/"+itoa(other.ID), "invoice")[0]
	token := tokenOf(t, client, inv.ID)

	publicInvoice(guest, token).AssertProp("attachments.0.name", "podklady.pdf").AssertProp("attachments.0.id", f.ID)
	guest.Get("/public/invoices/"+token+"/files/"+itoa(f.ID)).AssertOK().AssertHeader("Content-Type", "application/pdf")
	guest.Get("/public/invoices/" + token + "/files/" + itoa(foreign.ID)).AssertNotFound()
	guest.Get("/files/" + itoa(f.ID)).AssertRedirect("/login")
}

func TestTheWebEstimateOffersItsAttachmentsForDownload(t *testing.T) {
	client, _ := inboxOwner(t)
	est := offer(t, client, estimateForm(asseco(t, client).ID, nil))
	path := "/estimates/" + itoa(est.ID)

	attach(client, path+"/attachments", "nabidka.pdf", pdf).AssertRedirect(path).AssertProp("estimate.attachments.0.name", "nabidka.pdf")
	f := attachmentsOf(client, path, "estimate")[0]
	token := estimatePage(client, est.ID).Prop[string]("estimate.token")

	publicEstimate(client, token).AssertProp("attachments.0.id", f.ID)
	download := "/public/estimates/" + token + "/files/" + itoa(f.ID)
	guest := client.NewBrowser()
	guest.Get(download).AssertOK().AssertHeader("Content-Type", "application/pdf")

	stored := storedFile(t, client, f.ID).Path
	submit(t, client, http.MethodDelete, path+"/attachments/"+itoa(f.ID), nil).
		AssertRedirect(path).AssertFlash("toast.code", "ATTACHMENT_REMOVED")
	client.AssertDatabaseMissing("files", db.Values{"id": f.ID})
	client.Disk("local").AssertMissing(stored)
	guest.Get(download).AssertNotFound()
}

func TestADocumentTakesAtMostFiveFilesOfAllowedTypes(t *testing.T) {
	client, _ := inboxOwner(t)
	inv := issue(t, client, invoiceForm(asseco(t, client).ID, nil))
	path := "/invoices/" + itoa(inv.ID)

	attach(client, path+"/attachments", "program.exe", []byte("MZ")).AssertRedirectBackWithErrors("file")
	client.From("/files").Upload("/files", nil, webtest.File{Field: "file", Name: "skript.sh", Content: []byte("#!/bin/sh")}).AssertRedirectBackWithErrors("file")
	for i := range 5 {
		attach(client, path+"/attachments", "soubor-"+itoa(int64(i))+".pdf", pdf).AssertRedirect(path)
	}
	attach(client, path+"/attachments", "sesty.pdf", pdf).AssertRedirectBackWithErrors("file")
	if got := attachmentsOf(client, path, "invoice"); len(got) != 5 {
		t.Fatalf("the invoice has %d attachments", len(got))
	}

	ids := []int64{}
	for i := range 6 {
		ids = append(ids, uploadFile(t, client, "/invoices/create", "novy-"+itoa(int64(i))+".pdf", pdf).ID)
	}
	submit(t, client.From("/invoices/create"), http.MethodPost, "/invoices", invoiceForm(asseco(t, client).ID, map[string]any{"attachment_ids": ids})).
		AssertRedirectBackWithErrors("attachment_ids")
	client.AssertDatabaseCount("invoices", 1)
}

func TestALockedInvoicesAttachmentsAreReadOnly(t *testing.T) {
	client, _ := inboxOwner(t)
	inv := issue(t, client, invoiceForm(asseco(t, client).ID, nil))
	path := "/invoices/" + itoa(inv.ID)
	attach(client, path+"/attachments", "zamceno.pdf", pdf)
	f := attachmentsOf(client, path, "invoice")[0]
	onInvoice(t, client, http.MethodPost, inv.ID, "/lock", nil)

	assertFlashedError(attach(client, path+"/attachments", "dalsi.pdf", pdf).AssertRedirect(path), "INVOICE_LOCKED")
	assertFlashedError(submit(t, client.From(path), http.MethodDelete, path+"/attachments/"+itoa(f.ID), nil), "INVOICE_LOCKED")
	invoicePage(client, inv.ID).AssertProp("invoice.attachments.0.name", "zamceno.pdf")
}

func TestOnlyAnUnattachedUploadCanBeDeleted(t *testing.T) {
	client, _ := inboxOwner(t)
	inv := issue(t, client, invoiceForm(asseco(t, client).ID, nil))
	attach(client, "/invoices/"+itoa(inv.ID)+"/attachments", "faktura.pdf", pdf)
	attached := attachmentsOf(client, "/invoices/"+itoa(inv.ID), "invoice")[0]
	loose := uploadFile(t, client, "/invoices/create", "volny.pdf", pdf)
	inbox := uploaded(t, client, "inbox.pdf", pdf)

	assertFlashedError(submit(t, client.From("/invoices/create"), http.MethodDelete, "/files/"+itoa(attached.ID), nil), "FILE_ATTACHED")
	assertFlashedError(submit(t, client.From("/inbox"), http.MethodDelete, "/files/"+itoa(inbox.ID), nil), "FILE_ATTACHED")
	path := storedFile(t, client, loose.ID).Path
	submit(t, client.From("/invoices/create"), http.MethodDelete, "/files/"+itoa(loose.ID), nil).
		AssertRedirect("/invoices/create").AssertFlash("toast.code", "FILE_DELETED")
	client.AssertDatabaseMissing("files", db.Values{"id": loose.ID})
	client.Disk("local").AssertMissing(path)
}

func TestEmptyingTheInboxRetriesOnlyFailedDeletesAndContinuesWithOtherFiles(t *testing.T) {
	client, _ := inboxOwner(t)
	ctx := client.Context()
	queued := queuetest.New(client)
	first := storedFile(t, client, uploaded(t, client, "first.pdf", pdf).ID)
	second := storedFile(t, client, uploaded(t, client, "second.pdf", pdf).ID)
	for _, file := range []models.File{first, second} {
		if err := storage.Put(ctx, file.Path+".upload/data", pdf); err != nil {
			t.Fatal(err)
		}
	}
	if err := storage.Delete(ctx, first.Path); err != nil {
		t.Fatal(err)
	}
	if err := storage.MakeDirectory(ctx, first.Path); err != nil {
		t.Fatal(err)
	}

	onInbox(t, client, http.MethodDelete, "/inbox", nil, "INBOX_EMPTIED")
	client.AssertDatabaseCount("files", 0)
	client.Disk("local").AssertMissing(second.Path).AssertMissing(second.Path+".upload/data").AssertContents(first.Path+".upload/data", string(pdf))
	client.AssertDatabaseCount("storage_deletions", 1)
	client.AssertDatabaseHas("storage_deletions", db.Values{"path": first.Path})
	retries := queued.Pushed[cleanup.Delete]()
	if len(retries) != 1 || retries[0].Job.Path != first.Path {
		t.Fatalf("unexpected file retries: %+v", retries)
	}
	job := retries[0].Job
	client.Attempt(job).AssertFailed()
	if err := storage.DeleteDirectory(ctx, first.Path); err != nil {
		t.Fatal(err)
	}
	if err := storage.Put(ctx, first.Path, pdf); err != nil {
		t.Fatal(err)
	}
	client.Attempt(job, queuetest.Number(2)).AssertSucceeded()
	client.Disk("local").AssertMissing(first.Path).AssertMissing(first.Path + ".upload/data")
	client.AssertDatabaseCount("storage_deletions", 0)
	client.Attempt(job, queuetest.Number(3)).AssertSucceeded()
}

func TestRollingBackAnInboxDeletionKeepsTheFile(t *testing.T) {
	client, account := inboxOwner(t)
	queued := queuetest.New(client)
	file := storedFile(t, client, uploaded(t, client, "keep.pdf", pdf).ID)
	rollback := errors.New("rolled back")
	err := db.Transaction(client.Context(), func(ctx context.Context) error {
		if err := actions.EmptyInbox(ctx, account.ID); err != nil {
			return err
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("files", db.Values{"id": file.ID})
	client.Disk("local").AssertContents(file.Path, string(pdf))
	queued.AssertNotPushed[cleanup.Delete]()
	client.AssertDatabaseCount("storage_deletions", 0)
}

func TestDeletingADocumentForGoodDeletesItsFiles(t *testing.T) {
	client, _ := inboxOwner(t)
	inv := issue(t, client, invoiceForm(asseco(t, client).ID, nil))
	attach(client, "/invoices/"+itoa(inv.ID)+"/attachments", "faktura.pdf", pdf)
	f := attachmentsOf(client, "/invoices/"+itoa(inv.ID), "invoice")[0]
	path := storedFile(t, client, f.ID).Path

	submit(t, client, http.MethodDelete, "/invoices/"+itoa(inv.ID), nil).AssertRedirect("/invoices")
	client.Disk("local").AssertExists(path)
	submit(t, client, http.MethodDelete, "/trashed-invoices/"+itoa(inv.ID), nil).AssertRedirect("/trashed-invoices")

	client.AssertDatabaseMissing("files", db.Values{"id": f.ID})
	client.Disk("local").AssertMissing(path)
}

func TestAFileClaimedByAnInvoiceSurvivesASecondClaimAndCleanup(t *testing.T) {
	client, _ := inboxOwner(t)
	buyer := asseco(t, client)
	f := uploadFile(t, client, "/invoices/create", "receipt.pdf", pdf)
	file := storedFile(t, client, f.ID)
	form := invoiceForm(buyer.ID, map[string]any{"attachment_ids": []int64{f.ID}})
	inv := issue(t, client, form)
	submit(t, client.From("/invoices/create"), http.MethodPost, "/invoices", form).AssertRedirectBackWithErrors("attachment_ids")
	client.AssertDatabaseCount("invoices", 1)
	client.TravelTo(file.CreatedAt.Add(48 * time.Hour))
	client.Attempt(jobs.PurgeOrphanFiles{}).AssertSucceeded()
	client.AssertDatabaseHas("files", db.Values{"id": f.ID, "invoice_id": inv.ID})
	client.Disk("local").AssertContents(file.Path, string(pdf))
}

func TestUploadsLeftWithoutADocumentArePurgedAfterADay(t *testing.T) {
	client, _ := inboxOwner(t)
	client.TravelTo(day(t, "2026-12-01"))
	old := uploadFile(t, client, "/invoices/create", "stary.pdf", pdf)
	inbox := uploaded(t, client, "inbox.pdf", pdf)
	client.From("/settings/appearance").Upload("/settings/appearance/logo", nil, webtest.File{Field: "file", Name: "logo.png", Content: pngImage(t)}).AssertRedirect("/settings/appearance")
	logo := client.Get("/settings/appearance").Prop[fileRef]("logo")
	client.TravelTo(day(t, "2026-12-02").Add(12 * time.Hour))
	recent := uploadFile(t, client, "/invoices/create", "novy.pdf", pdf)
	path := storedFile(t, client, old.ID).Path

	client.Attempt(jobs.PurgeOrphanFiles{}).AssertSucceeded()
	client.AssertDatabaseCount("files", 3)
	client.AssertDatabaseMissing("files", db.Values{"id": old.ID})
	client.Disk("local").AssertMissing(path)
	for _, id := range []int64{inbox.ID, logo.ID, recent.ID} {
		client.AssertDatabaseHas("files", db.Values{"id": id})
	}
}

func TestTheLogoAndSignatureArePrintedOnDocuments(t *testing.T) {
	client, _ := inboxOwner(t)
	image := pngImage(t)
	client.From("/settings/appearance").Upload("/settings/appearance/logo", nil, webtest.File{Field: "file", Name: "logo.png", Content: image}).
		AssertRedirect("/settings/appearance").AssertInertia("Appearance/Show").AssertFlash("toast.code", "LOGO_SAVED").
		AssertProp("logo.name", "logo.png").AssertProp("logo.mime_type", "image/png").AssertProp("signature", nil)
	client.From("/settings/appearance").Upload("/settings/appearance/signature", nil, webtest.File{Field: "file", Name: "podpis.png", Content: image}).
		AssertRedirect("/settings/appearance").AssertFlash("toast.code", "SIGNATURE_SAVED").AssertProp("signature.name", "podpis.png")
	client.From("/settings/appearance").Upload("/settings/appearance/logo", nil, webtest.File{Field: "file", Name: "logo.pdf", Content: pdf}).AssertRedirectBackWithErrors("file")

	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, nil))
	html := htmlOf(client, inv.ID)
	if strings.Count(html, "data:image/png;base64,") != 2 || !strings.Contains(html, `class="logo"`) || !strings.Contains(html, `class="signature"`) {
		t.Fatal("the invoice prints no logo and signature")
	}
	onInvoice(t, client, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2026-11-02", "amount": "1", "bank_account_id": cashRegister(t, client).ID})
	if stamp := invoicePage(client, inv.ID).ReloadOnly("cashReceipt").Prop[string]("cashReceipt.stamp"); !strings.HasPrefix(stamp, "data:image/png;base64,") {
		t.Fatalf("the cash receipt's stamp %.40q", stamp)
	}
	est := offer(t, client, estimateForm(buyer.ID, nil))
	if html := string(client.Get("/estimates/" + itoa(est.ID) + "/html").AssertOK().Body); !strings.Contains(html, `class="logo"`) {
		t.Fatal("the estimate prints no logo")
	}

	first := client.Get("/settings/appearance").Prop[fileRef]("logo")
	path := storedFile(t, client, first.ID).Path
	client.From("/settings/appearance").Upload("/settings/appearance/logo", nil, webtest.File{Field: "file", Name: "nove-logo.png", Content: image}).AssertProp("logo.name", "nove-logo.png")
	client.AssertDatabaseHas("files", db.Values{"id": first.ID})
	client.Disk("local").AssertExists(path)

	submit(t, client, http.MethodDelete, "/settings/appearance/logo", nil).AssertRedirect("/settings/appearance").AssertFlash("toast.code", "LOGO_REMOVED").AssertProp("logo", nil)
	submit(t, client, http.MethodDelete, "/settings/appearance/signature", nil).AssertRedirect("/settings/appearance")
	client.TravelTo(day(t, "2028-01-03"))
	client.Attempt(jobs.PurgeOrphanFiles{}).AssertSucceeded()
	client.Disk("local").AssertExists(path)
	for _, printed := range []string{htmlOf(client, inv.ID), string(client.Get("/public/invoices/" + inv.Token + "/html").AssertOK().Body)} {
		if !strings.Contains(printed, `class="logo"`) || !strings.Contains(printed, `class="signature"`) {
			t.Fatal("the issued invoice lost its original images")
		}
	}
	fresh := issue(t, client, invoiceForm(buyer.ID, nil))
	if printed := htmlOf(client, fresh.ID); strings.Contains(printed, `class="logo"`) || strings.Contains(printed, `class="signature"`) {
		t.Fatal("new invoice printed removed images")
	}
}

func TestAnotherAccountsFilesStayOutOfReach(t *testing.T) {
	client, _ := inboxOwner(t)
	inv := issue(t, client, invoiceForm(asseco(t, client).ID, nil))
	path := "/invoices/" + itoa(inv.ID)
	attach(client, path+"/attachments", "tajne.csv", []byte("a,b\n1,2\n")).AssertRedirect(path)
	f := attachmentsOf(client, "/invoices/"+itoa(inv.ID), "invoice")[0]
	loose := uploadFile(t, client, "/invoices/create", "volny.pdf", pdf)

	other := stranger(client)
	assertErrorPage(other.Get("/files/"+itoa(f.ID)), http.StatusNotFound)
	assertErrorPage(submit(t, other, http.MethodDelete, "/files/"+itoa(loose.ID), nil), http.StatusNotFound)
	assertErrorPage(attach(other, "/invoices/"+itoa(inv.ID)+"/attachments", "cizi.pdf", pdf), http.StatusNotFound)
	assertErrorPage(submit(t, other, http.MethodDelete, "/invoices/"+itoa(inv.ID)+"/attachments/"+itoa(f.ID), nil), http.StatusNotFound)
	buyer := addContact(t, other, map[string]any{"name": "Cizí odběratel"})
	submit(t, other.From("/invoices/create"), http.MethodPost, "/invoices", invoiceForm(buyer.ID, map[string]any{"attachment_ids": []int64{loose.ID}})).
		AssertRedirectBackWithErrors("attachment_ids")
	client.AssertDatabaseCount("invoices", 1)

	client.AssertDatabaseHas("files", db.Values{"id": f.ID, "invoice_id": inv.ID})
	client.AssertDatabaseHas("files", db.Values{"id": loose.ID, "invoice_id": nil})
	if got := attachmentsOf(client, "/invoices/"+itoa(inv.ID), "invoice"); len(got) != 1 {
		t.Fatalf("the invoice has %d attachments", len(got))
	}
}

func TestADocumentsAttachmentIsDownloadedOnlyByMembersWhoSeeItsSection(t *testing.T) {
	client, account := inboxOwner(t)
	supplier := asseco(t, client)
	inv := issue(t, client, invoiceForm(supplier.ID, nil))
	attach(client, "/invoices/"+itoa(inv.ID)+"/attachments", "smlouva.pdf", pdf)
	invoiceFile := attachmentsOf(client, "/invoices/"+itoa(inv.ID), "invoice")[0]
	e := record(t, client, expenseForm(supplier.ID, nil))
	attach(client, "/expenses/"+itoa(e.ID)+"/attachments", "uctenka.pdf", pdf)
	expenseFile := attachmentsOf(client, "/expenses/"+itoa(e.ID), "expense")[0]
	inboxFile := uploaded(t, client, "faktura.pdf", pdf)
	loose := uploadFile(t, client, "/invoices/create", "volny.pdf", pdf)

	user := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(user, models.RoleWrite)).State(onlySections(models.SectionExpenses)))
	writer := client.ActingAs(&user)
	assertErrorPage(writer.Get("/files/"+itoa(invoiceFile.ID)), http.StatusForbidden)
	writer.Get("/files/" + itoa(expenseFile.ID)).AssertOK()
	writer.Get("/files/" + itoa(inboxFile.ID)).AssertOK()
	writer.Get("/files/" + itoa(loose.ID)).AssertOK()

	invoicesOnly := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(invoicesOnly, models.RoleWrite)).State(onlySections(models.SectionInvoices)))
	other := client.ActingAs(&invoicesOnly)
	other.Get("/files/" + itoa(invoiceFile.ID)).AssertOK()
	assertErrorPage(other.Get("/files/"+itoa(expenseFile.ID)), http.StatusForbidden)
	assertErrorPage(other.Get("/files/"+itoa(inboxFile.ID)), http.StatusForbidden)
}

func TestCommittedDeletionSurvivesSkippedAfterCommitCallbacks(t *testing.T) {
	client, account := inboxOwner(t)
	ctx := client.Context()
	file := storedFile(t, client, uploaded(t, client, "interrupted.pdf", pdf).ID)
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := db.AfterCommit(ctx, func(context.Context) error { return errors.New("stop remaining callbacks") }); err != nil {
			return err
		}
		return actions.EmptyInbox(ctx, account.ID)
	})
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseMissing("files", db.Values{"id": file.ID})
	client.Disk("local").AssertContents(file.Path, string(pdf))
	client.AssertDatabaseHas("storage_deletions", db.Values{"path": file.Path, "directory": false})
	client.Travel(6 * time.Minute)
	client.Attempt(cleanup.Sweep{}).AssertSucceeded()
	client.Disk("local").AssertMissing(file.Path)
	client.AssertDatabaseCount("storage_deletions", 0)
}

func TestRolledBackUploadLeavesCleanupWork(t *testing.T) {
	client, user := committedClient(t)
	account := memberOf(client, user, models.RoleOwner, "Upload")
	removeCommittedRow(t, client, "accounts", account.ID)
	ctx := client.Context()
	rollback := errors.New("cancel upload")
	var path string
	err := db.Transaction(ctx, func(ctx context.Context) error {
		id, err := inboxtest.Store(ctx, account.ID, "rejected.pdf", pdf)
		if err != nil {
			return err
		}
		path, err = db.Table("files").WhereEq("id", id).Value[string](ctx, "path")
		if err != nil {
			return err
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatal(err)
	}
	client.AssertDatabaseMissing("files", db.Values{"path": path})
	client.Disk("local").AssertContents(path, string(pdf))
	client.AssertDatabaseHas("storage_deletions", db.Values{"path": path, "directory": false})
	client.Travel(6 * time.Minute)
	client.Attempt(cleanup.Sweep{}).AssertSucceeded()
	client.Disk("local").AssertMissing(path)
	client.AssertDatabaseMissing("storage_deletions", db.Values{"path": path})
}

func TestCleanupSurvivesUnavailableStorageAndQueue(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk(), laraveltest.Env(map[string]string{"QUEUE_CONNECTION": "database", "DB_QUEUE_CONNECTION": "", "DB_QUEUE_TABLE": "jobs"}))
	user := client.Create(factories.User)
	account := memberOf(client, user, models.RoleOwner, "Cleanup")
	client = client.ActingAs(&user)
	ctx := client.Context()
	file := storedFile(t, client, uploaded(t, client, "retry.pdf", pdf).ID)
	keep := storedFile(t, client, uploadFile(t, client, "/invoices/create", "keep.pdf", pdf).ID)
	if err := storage.Delete(ctx, file.Path); err != nil {
		t.Fatal(err)
	}
	if err := storage.MakeDirectory(ctx, file.Path); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "alter table jobs add constraint refuse_cleanup check (payload not like '%cleanup.Delete%')"); err != nil {
		t.Fatal(err)
	}
	if err := actions.EmptyInbox(ctx, account.ID); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseMissing("files", db.Values{"id": file.ID})
	client.AssertDatabaseCount("jobs", 0)
	client.AssertDatabaseHas("storage_deletions", db.Values{"path": file.Path})
	client.Travel(6 * time.Minute)
	client.Attempt(cleanup.Sweep{}).AssertSucceeded()
	client.AssertDatabaseHas("storage_deletions", db.Values{"path": file.Path})
	if err := storage.DeleteDirectory(ctx, file.Path); err != nil {
		t.Fatal(err)
	}
	if err := storage.Put(ctx, file.Path, pdf); err != nil {
		t.Fatal(err)
	}
	client.Travel(6 * time.Minute)
	client.Attempt(cleanup.Sweep{}).AssertSucceeded()
	client.Attempt(cleanup.Sweep{}).AssertSucceeded()
	client.Disk("local").AssertMissing(file.Path)
	client.Disk("local").AssertContents(keep.Path, string(pdf))
	client.AssertDatabaseCount("storage_deletions", 0)
}

func TestCleanupRegistrationFailurePreservesTheOriginalFile(t *testing.T) {
	client, account := inboxOwner(t)
	ctx := client.Context()
	file := storedFile(t, client, uploaded(t, client, "keep.pdf", pdf).ID)
	if _, err := db.Exec(ctx, "alter table storage_deletions add constraint refuse_registration check (false)"); err != nil {
		t.Fatal(err)
	}
	if err := actions.EmptyInbox(ctx, account.ID); err == nil {
		t.Fatal("expected cleanup registration failure")
	}
	client.AssertDatabaseHas("files", db.Values{"id": file.ID})
	client.Disk("local").AssertContents(file.Path, string(pdf))
}

func TestSweepSkipsAnUploadUntilItsTransactionFinishes(t *testing.T) {
	client, user := committedClient(t)
	account := memberOf(client, user, models.RoleOwner, "Upload")
	removeCommittedRow(t, client, "accounts", account.ID)
	ctx := client.Context()
	var path string
	err := db.Transaction(ctx, func(tx context.Context) error {
		id, err := inboxtest.Store(tx, account.ID, "pending.pdf", pdf)
		if err != nil {
			return err
		}
		path, err = db.Table("files").WhereEq("id", id).Value[string](tx, "path")
		if err != nil {
			return err
		}
		client.Travel(6 * time.Minute)
		client.AssertDatabaseHas("storage_deletions", db.Values{"path": path})
		client.Attempt(cleanup.Sweep{}).AssertSucceeded()
		client.Disk("local").AssertContents(path, string(pdf))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseMissing("storage_deletions", db.Values{"path": path})
	client.Attempt(cleanup.Sweep{}).AssertSucceeded()
	client.Disk("local").AssertContents(path, string(pdf))
}

func TestSweepRecoversClosedAccountDirectoryAfterInterruptedCommit(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	owner := client.Create(factories.User)
	account := memberOf(client, owner, models.RoleOwner, "Closing")
	other := foreignOf(client)
	ctx := client.Context()
	dir := "files/" + itoa(account.ID)
	closed := dir + "/nested/file.pdf"
	keep := "files/" + itoa(other.ID) + "/file.pdf"
	for _, path := range []string{closed, keep} {
		if err := storage.Put(ctx, path, pdf); err != nil {
			t.Fatal(err)
		}
	}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := db.AfterCommit(ctx, func(context.Context) error { return errors.New("stop remaining callbacks") }); err != nil {
			return err
		}
		_, err := actions.CloseAccount(ctx, account.ID, owner.ID)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseMissing("accounts", db.Values{"id": account.ID})
	client.AssertDatabaseHas("storage_deletions", db.Values{"path": dir, "directory": true})
	client.Disk("local").AssertContents(closed, string(pdf))
	client.Travel(6 * time.Minute)
	client.Attempt(cleanup.Sweep{}).AssertSucceeded()
	client.Disk("local").AssertMissing(closed)
	client.Disk("local").AssertContents(keep, string(pdf))
	client.AssertDatabaseCount("storage_deletions", 0)
}

func TestAppearanceUploadRejectsOneByteOverTheLimitWithoutReplacingTheImage(t *testing.T) {
	client, _ := inboxOwner(t)
	image := pngImage(t)
	image = append(image, make([]byte, (512<<10)-len(image))...)
	for _, kind := range []string{"logo", "signature"} {
		path := "/settings/appearance/" + kind
		file := webtest.File{Field: "file", Name: kind + ".png", Content: image}
		client.From("/settings/appearance").Upload(path, nil, file).AssertRedirect("/settings/appearance").AssertFlash("toast.code", strings.ToUpper(kind)+"_SAVED")
		before := client.Get("/settings/appearance").Prop[fileRef](kind)
		file.Content = append(image, 0)
		client.From("/settings/appearance").Upload(path, nil, file).AssertRedirectBackWithErrors("file")
		if after := client.Get("/settings/appearance").Prop[fileRef](kind); after.ID != before.ID || before.ID == 0 {
			t.Errorf("%s changed from %d to %d", kind, before.ID, after.ID)
		}
	}
}
