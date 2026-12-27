package actions

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/apierr"
	"app/support/documents"
	"app/support/tax/country"
)

const (
	InboxMaxFiles         = 250
	InboxMaxFileKilobytes = 4096

	structuredReadLimit = 16 << 20
)

var (
	ErrInboxFileNotFound = apierr.NotFound("INBOX_FILE_NOT_FOUND", "File not found in the inbox")
	errInboxFull         = apierr.BadRequest("INBOX_FULL", "The inbox is full").On("file")
)

type InboxLimits struct {
	MaxFiles       int `json:"max_files"`
	RemainingFiles int `json:"remaining_files"`
	MaxFileBytes   int `json:"max_file_bytes"`
}

type InboxOverview struct {
	Files  []models.InboxFile   `json:"files"`
	Drafts []models.ExpenseView `json:"drafts"`
	Limits InboxLimits          `json:"limits"`
}

type InboxPrefill struct {
	File      models.File
	Invoice   *country.ReceivedInvoice
	ContactID *int64
}

func inboxFiles(accountID int64) *model.Builder[models.File] {
	return model.Query[models.File]().WhereEq("account_id", accountID).WhereNotNull("inbox_status").WhereNull("expense_id")
}

func draftExpenses(accountID int64) *model.Builder[models.Expense] {
	return model.Query[models.Expense]().WhereEq("account_id", accountID).WhereEq("draft", true).WhereNull("deleted_at")
}

func InboxFileFromRoute(r model.Request) (models.File, error) {
	f, err := inboxFiles(models.CurrentAccountID(r)).FromRoute(r)
	if db.IsNotFound(err) {
		return f, ErrInboxFileNotFound
	}
	return f, err
}

func FindInboxFile(ctx context.Context, accountID, id int64) (models.File, error) {
	f, err := inboxFiles(accountID).Find(ctx, id)
	if db.IsNotFound(err) {
		return f, ErrInboxFileNotFound
	}
	return f, err
}

func InboxOverviewOf(ctx context.Context, accountID int64) (InboxOverview, error) {
	files, err := inboxFiles(accountID).Latest().OrderByDesc("id").Get(ctx)
	if err != nil {
		return InboxOverview{}, err
	}
	drafts, err := draftExpenses(accountID).OrderBy("issued_on").OrderBy("id").Get(ctx)
	if err != nil {
		return InboxOverview{}, err
	}
	today := models.Today(ctx)
	o := InboxOverview{
		Files: make([]models.InboxFile, 0, len(files)), Drafts: make([]models.ExpenseView, 0, len(drafts)),
		Limits: InboxLimits{MaxFiles: InboxMaxFiles, RemainingFiles: max(0, InboxMaxFiles-len(files)), MaxFileBytes: InboxMaxFileKilobytes << 10},
	}
	suffix := StructuredSuffix(ctx, accountID)
	for _, f := range files {
		o.Files = append(o.Files, f.Inbox(suffix))
	}
	for _, e := range drafts {
		o.Drafts = append(o.Drafts, e.View(today))
	}
	return o, nil
}

func InboxCount(ctx context.Context, accountID int64) (int, error) {
	files, err := inboxFiles(accountID).Count(ctx)
	if err != nil {
		return 0, err
	}
	drafts, err := draftExpenses(accountID).Count(ctx)
	return files + drafts, err
}

func CurrentInboxCount(ctx context.Context) (*int, error) {
	if !models.Can(ctx, models.ViewSection(models.SectionExpenses)) {
		return nil, nil
	}
	n, err := InboxCount(ctx, models.CurrentAccountID(ctx))
	return &n, err
}

func InboxFilesOf(accountID int64) *model.Builder[models.File] {
	return inboxFiles(accountID).Latest().OrderByDesc("id")
}

func StoreInboxFile(ctx context.Context, accountID int64, upload *web.Upload) (int64, error) {
	return storeInboxFile(ctx, accountID, upload.Extension(), func(ctx context.Context, path string, set db.Values) (models.File, error) {
		return storeFile(ctx, accountID, upload, path, set)
	})
}

func StoreInboxData(ctx context.Context, accountID int64, name string, data []byte) (int64, error) {
	mimeType, _, _ := strings.Cut(http.DetectContentType(data), ";")
	if name == "" {
		name = "attachment" + extensionOf(mimeType)
	}
	return storeInboxFile(ctx, accountID, strings.TrimPrefix(filepath.Ext(name), "."), func(ctx context.Context, path string, set db.Values) (models.File, error) {
		f := models.File{Name: name, MimeType: mimeType, Size: int64(len(data)), Path: path}
		return storeStream(ctx, accountID, f, bytes.NewReader(data), set)
	})
}

func extensionOf(mimeType string) string {
	if ext, ok := preferredExtensions[mimeType]; ok {
		return ext
	}
	if exts, _ := mime.ExtensionsByType(mimeType); len(exts) > 0 {
		return exts[0]
	}
	return ".bin"
}

var preferredExtensions = map[string]string{"application/pdf": ".pdf", "image/jpeg": ".jpg", "image/png": ".png", "image/gif": ".gif", "image/webp": ".webp", "text/xml": ".xml", "text/plain": ".txt"}

func reserveInboxSpace(ctx context.Context, accountID int64, incoming int) error {
	if _, err := model.Query[models.Account]().WhereEq("id", accountID).LockForUpdate().First(ctx); err != nil {
		return err
	}
	used, err := inboxFiles(accountID).Count(ctx)
	if err != nil {
		return err
	}
	if used+incoming > InboxMaxFiles {
		return errInboxFull
	}
	return nil
}

func storeInboxFile(ctx context.Context, accountID int64, extension string, put func(context.Context, string, db.Values) (models.File, error)) (int64, error) {
	var id int64
	err := withUpload(ctx, accountID, extension, func(ctx context.Context, path string) error {
		if err := reserveInboxSpace(ctx, accountID, 1); err != nil {
			return err
		}
		file, err := put(ctx, path, db.Values{"inbox_status": models.InboxFileNew})
		if err != nil {
			return err
		}
		id = file.ID
		return inboxWebhook(ctx, accountID, models.WebhookInboxFileCreated, id, nil)
	})
	return id, err
}

type InboxNoteForm struct {
	Note validation.Sometimes[*string] `json:"note,omitzero"`
}

func (f *InboxNoteForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Note, rule.Max(1000)))
}

type InboxAttachmentForm struct {
	ExpenseID int64 `json:"expense_id"`
}

func (f *InboxAttachmentForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.ExpenseID, rule.Required))
}

func lockedInboxFile(ctx context.Context, accountID, id int64) (models.File, error) {
	f, err := inboxFiles(accountID).LockForUpdate().Find(ctx, id)
	if db.IsNotFound(err) {
		return f, ErrInboxFileNotFound
	}
	return f, err
}

func inboxWebhook(ctx context.Context, accountID int64, event models.WebhookEvent, id int64, expenseID *int64) error {
	return queueWebhook(ctx, accountID, event, nil, func() (any, error) {
		f, err := FindInboxFile(ctx, accountID, id)
		if err != nil {
			return nil, err
		}
		suffix := StructuredSuffix(ctx, accountID)
		if expenseID == nil {
			return f.Inbox(suffix), nil
		}
		expense, err := webhookBody(ctx, accountID, EventRefs{ExpenseID: expenseID})
		if err != nil {
			return nil, err
		}
		return struct {
			models.InboxFile
			Expense map[string]any `json:"expense"`
		}{f.Inbox(suffix), expense}, nil
	})
}

func UpdateInboxNote(ctx context.Context, accountID, id int64, note validation.Sometimes[*string]) error {
	if !note.Present {
		return nil
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		f, err := lockedInboxFile(ctx, accountID, id)
		if err != nil {
			return err
		}
		if err := model.Update(ctx, &f, db.Values{"inbox_note": note.Value}); err != nil {
			return err
		}
		return inboxWebhook(ctx, accountID, models.WebhookInboxFileUpdated, id, nil)
	})
}

func DeleteInboxFile(ctx context.Context, accountID, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		f, err := lockedInboxFile(ctx, accountID, id)
		if err != nil {
			return err
		}
		if err := inboxWebhook(ctx, accountID, models.WebhookInboxFileRemoved, id, nil); err != nil {
			return err
		}
		return deleteFiles(ctx, []models.File{f})
	})
}

func EmptyInbox(ctx context.Context, accountID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		files, err := inboxFiles(accountID).OrderBy("id").LockForUpdate().Get(ctx)
		if err != nil || len(files) == 0 {
			return err
		}
		if err := deleteFiles(ctx, files); err != nil {
			return err
		}
		return queueWebhook(ctx, accountID, models.WebhookInboxFileRemovedAll, nil, func() (any, error) { return map[string]int{"count": len(files)}, nil })
	})
}

func AttachInboxFile(ctx context.Context, accountID, fileID, expenseID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		e, err := findForUpdate[models.Expense](ctx, accountID, expenseID)
		if err != nil {
			return err
		}
		if err := AssertExpenseUnlocked(e); err != nil {
			return err
		}
		if err := attachToExpense(ctx, accountID, fileID, expenseID); err != nil {
			return err
		}
		return ExpenseFiles(expenseID).changed(ctx)
	})
}

func InboxCandidates(ctx context.Context, accountID int64, term string) ([]models.ExpenseView, error) {
	views := []models.ExpenseView{}
	if term == "" {
		return views, nil
	}
	p := models.Containing(term)
	list, err := model.Query[models.Expense]().
		WhereEq("account_id", accountID).WhereEq("draft", false).WhereNull("deleted_at").WhereNull("locked_at").
		WhereRaw("(number ilike ? or original_number ilike ? or supplier->>'name' ilike ? or "+models.IdentityCodeLike("supplier->'identities'")+" or supplier->>'vat_no' ilike ? or lines::text ilike ?)", p, p, p, p, p, p).
		OrderByDesc("issued_on").OrderByDesc("id").Limit(20).Get(ctx)
	today := models.Today(ctx)
	for _, e := range list {
		views = append(views, e.View(today))
	}
	return views, err
}

func WriteInboxArchive(ctx context.Context, accountID int64, w io.Writer) error {
	files, err := inboxFiles(accountID).Oldest().OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	archive := zip.NewWriter(w)
	names := archiveNames{}
	for _, f := range files {
		name := f.Name
		if names[strings.ToLower(name)] {
			name = strconv.FormatInt(f.ID, 10) + "-" + name
		}
		if err := copyExportAttachment(ctx, archive, f, names.unique(name)); err != nil {
			return err
		}
	}
	return archive.Close()
}

func PrefillFromInbox(ctx context.Context, accountID, fileID int64) (InboxPrefill, error) {
	var p InboxPrefill
	err := db.Transaction(ctx, func(ctx context.Context) error {
		f, err := lockedInboxFile(ctx, accountID, fileID)
		if err != nil {
			return err
		}
		if f.InboxStatus != nil && *f.InboxStatus == models.InboxFileNew {
			if _, err := model.Query[models.File]().WhereEq("id", f.ID).Update(ctx, db.Values{"inbox_status": models.InboxFileInProgress}); err != nil {
				return err
			}
			if err := inboxWebhook(ctx, accountID, models.WebhookInboxFileUpdated, fileID, nil); err != nil {
				return err
			}
		}
		p, err = readStructured(ctx, accountID, f)
		return err
	})
	return p, err
}

func PrefillFromUpload(ctx context.Context, accountID, fileID int64) (InboxPrefill, error) {
	f, err := Find[models.File](ctx, accountID, fileID)
	if err != nil {
		return InboxPrefill{}, err
	}
	if f.Attached() {
		return InboxPrefill{}, ErrFileNotFound
	}
	return readStructured(ctx, accountID, f)
}

func StructuredSuffix(ctx context.Context, accountID int64) string {
	code := currentCountry(ctx)
	if code == "" {
		company, err := CompanyOf(ctx, accountID)
		if err != nil {
			return ""
		}
		code = company.Country
	}
	format, ok := readableFormat(code)
	if !ok {
		return ""
	}
	return format.Suffix
}

func readableFormat(code string) (country.Format, bool) {
	format, ok := documents.Registry().Format(CapabilitiesFor(code).ReadableFormat)
	return format, ok && format.Read != nil
}

func readerOf(code string, f models.File) (country.Format, bool) {
	for _, format := range documents.Registry().Formats(code) {
		if format.Read != nil && f.MayBeStructured(format.Suffix) {
			return format, true
		}
	}
	return country.Format{}, false
}

func readStructured(ctx context.Context, accountID int64, f models.File) (InboxPrefill, error) {
	p := InboxPrefill{File: f}
	format, ok := readerOf(currentCountry(ctx), f)
	if !ok || f.Size > structuredReadLimit {
		return p, nil
	}
	raw, err := storage.GetWithLimit(ctx, f.Path, structuredReadLimit)
	if err != nil {
		return p, fmt.Errorf("read file %d: %w", f.ID, err)
	}
	doc, ok := format.Read(raw)
	if !ok {
		return p, nil
	}
	p.Invoice = doc
	if doc.Supplier != nil {
		id, err := existingSupplierID(ctx, accountID, *doc.Supplier)
		if err != nil {
			return p, err
		}
		p.ContactID = id
	}
	return p, nil
}

func attachToExpense(ctx context.Context, accountID, fileID, expenseID int64) error {
	file, err := lockedInboxFile(ctx, accountID, fileID)
	if err != nil {
		return err
	}
	if err := assertCanAttach(ctx, ExpenseFiles(expenseID), file.Size, "attachment_ids"); err != nil {
		return err
	}
	if err := retainIncoming(ctx, file, &expenseID); err != nil {
		return err
	}
	if err := inboxWebhook(ctx, accountID, models.WebhookInboxFileRemoved, fileID, &expenseID); err != nil {
		return err
	}
	_, err = model.Query[models.File]().WhereEq("id", fileID).Update(ctx, db.Values{"expense_id": expenseID})
	return err
}

func existingSupplierID(ctx context.Context, accountID int64, s country.ReceivedParty) (*int64, error) {
	for _, match := range []func(*model.Builder[models.Contact]) *model.Builder[models.Contact]{
		func(q *model.Builder[models.Contact]) *model.Builder[models.Contact] {
			ids, ok := registrationMatch(ValueOr(s.Country, currentCountry(ctx)), ValueOr(s.RegistrationNo, ""))
			if !ok {
				return nil
			}
			return q.WhereJSONContains("identities", ids)
		},
		func(q *model.Builder[models.Contact]) *model.Builder[models.Contact] {
			if ValueOr(s.VatNo, "") == "" {
				return nil
			}
			return q.WhereEq("vat_no", *s.VatNo)
		},
	} {
		q := match(model.Query[models.Contact]().WhereEq("account_id", accountID))
		if q == nil {
			continue
		}
		found, err := q.OrderBy("id").First(ctx)
		if err == nil {
			return &found.ID, nil
		}
		if !db.IsNotFound(err) {
			return nil, err
		}
	}
	return nil, nil
}
