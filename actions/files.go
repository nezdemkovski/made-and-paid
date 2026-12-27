package actions

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"mime"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/jobs/cleanup"
	"app/models"
	"app/support/apierr"
)

const (
	MaxAttachments           = 5
	AttachmentMaxKilobytes   = 25 << 10
	AppearanceImageKilobytes = 512
	attachmentsMaxBytes      = AttachmentMaxKilobytes << 10
	orphanBatchSize          = 100
	orphanAge                = 24 * time.Hour
)

var AttachmentExtensions = []string{
	"pdf", "png", "jpg", "jpeg", "gif", "webp", "heic", "txt", "csv", "xml", "isdoc", "isdocx", "zip",
	"doc", "docx", "xls", "xlsx", "odt", "ods",
}

var (
	ErrFileNotFound        = apierr.NotFound("FILE_NOT_FOUND", "File not found")
	errFileAttached        = apierr.BadRequest("FILE_ATTACHED", "The file belongs to a document")
	errFileUnavailable     = apierr.BadRequest("FILE_NOT_FOUND", "File not found").On("attachment_ids")
	errTooManyAttachments  = apierr.BadRequest("ATTACHMENTS_TOO_MANY", "A document takes at most 5 files")
	errAttachmentsTooLarge = apierr.BadRequest("ATTACHMENTS_TOO_LARGE", "A document's files may take 25 MB together")
)

var inlineTypes = []string{"application/pdf", "image/png", "image/jpeg", "image/gif", "image/webp"}

type FileUpload struct {
	File *web.Upload `json:"file"`
}

func (f *FileUpload) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.File, rule.Required, rule.File, rule.Extensions(AttachmentExtensions...), rule.Max(AttachmentMaxKilobytes)))
}

type fileOwnerColumn string

const (
	invoiceColumn  fileOwnerColumn = "invoice_id"
	estimateColumn fileOwnerColumn = "estimate_id"
	expenseColumn  fileOwnerColumn = "expense_id"
)

type FileOwner struct {
	key fileOwnerColumn
	id  int64
}

func (o FileOwner) column() string { return string(o.key) }

func InvoiceFiles(id int64) FileOwner  { return FileOwner{invoiceColumn, id} }
func EstimateFiles(id int64) FileOwner { return FileOwner{estimateColumn, id} }
func ExpenseFiles(id int64) FileOwner  { return FileOwner{expenseColumn, id} }

func AttachmentFromRoute(r model.Request, owner FileOwner) (models.File, error) {
	return ChildFromRoute[models.File](r, owner.column(), owner.id, "file")
}

func AttachmentsOf(ctx context.Context, owner FileOwner) ([]models.FileRef, error) {
	files, err := model.Query[models.File]().WhereEq(owner.column(), owner.id).Oldest().OrderBy("id").Get(ctx)
	refs := make([]models.FileRef, 0, len(files))
	for _, f := range files {
		refs = append(refs, f.Ref())
	}
	return refs, err
}

func StoreFile(ctx context.Context, accountID int64, upload *web.Upload) (models.File, error) {
	var f models.File
	err := withUpload(ctx, accountID, upload.Extension(), func(ctx context.Context, path string) error {
		var err error
		f, err = storeFile(ctx, accountID, upload, path, nil)
		return err
	})
	return f, err
}

func DeleteFile(ctx context.Context, accountID, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		f, err := findForUpdate[models.File](ctx, accountID, id)
		if err != nil {
			return err
		}
		held, err := heldElsewhere(ctx, f.ID)
		if err != nil {
			return err
		}
		if f.Attached() || held {
			return errFileAttached
		}
		return deleteFiles(ctx, []models.File{f})
	})
}

func deleteFiles(ctx context.Context, files []models.File) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		jobs := make([]cleanup.Delete, len(files))
		for i, file := range files {
			if file.ExpenseID != nil || file.InboxStatus != nil {
				if err := retainIncoming(ctx, file, file.ExpenseID); err != nil {
					return err
				}
			}
			if err := model.Delete(ctx, &file); err != nil {
				return err
			}
			jobs[i] = cleanup.Delete{Path: file.Path}
		}
		return cleanup.Schedule(ctx, jobs...)
	})
}

func AttachToInvoice(ctx context.Context, accountID, id int64, upload *web.Upload) error {
	return attachUpload(ctx, accountID, upload, invoiceOwner(accountID, id))
}

func AttachToEstimate(ctx context.Context, accountID, id int64, upload *web.Upload) error {
	return attachUpload(ctx, accountID, upload, estimateOwner(accountID, id))
}

func AttachToExpense(ctx context.Context, accountID, id int64, upload *web.Upload) error {
	return attachUpload(ctx, accountID, upload, expenseOwner(accountID, id))
}

func DetachFromInvoice(ctx context.Context, accountID, id, fileID int64) error {
	return detach(ctx, fileID, invoiceOwner(accountID, id))
}

func DetachFromEstimate(ctx context.Context, accountID, id, fileID int64) error {
	return detach(ctx, fileID, estimateOwner(accountID, id))
}

func DetachFromExpense(ctx context.Context, accountID, id, fileID int64) error {
	return detach(ctx, fileID, expenseOwner(accountID, id))
}

func (o FileOwner) changed(ctx context.Context) error {
	var table string
	switch o.key {
	case invoiceColumn:
		table = "invoices"
	case expenseColumn:
		table = "expenses"
	case estimateColumn:
		table = "estimates"
	default:
		return fmt.Errorf("unknown file owner %s", o.key)
	}
	_, err := db.Table(table).WhereEq("id", o.id).Update(ctx, db.Values{"edit_version": str.UUID7(), "updated_at": date.Now(ctx)})
	return err
}

type ownerOf func(context.Context) (FileOwner, error)

func invoiceOwner(accountID, id int64) ownerOf {
	return func(ctx context.Context) (FileOwner, error) {
		i, err := findForUpdate[models.Invoice](ctx, accountID, id)
		if err != nil {
			return FileOwner{}, err
		}
		return InvoiceFiles(i.ID), AssertInvoiceUnlocked(i)
	}
}

func estimateOwner(accountID, id int64) ownerOf {
	return func(ctx context.Context) (FileOwner, error) {
		e, err := findForUpdate[models.Estimate](ctx, accountID, id)
		if err != nil {
			return FileOwner{}, err
		}
		if e.DeletedAt != nil {
			return FileOwner{}, ErrEstimateDeleted
		}
		return EstimateFiles(e.ID), nil
	}
}

func expenseOwner(accountID, id int64) ownerOf {
	return func(ctx context.Context) (FileOwner, error) {
		e, err := findForUpdate[models.Expense](ctx, accountID, id)
		if err != nil {
			return FileOwner{}, err
		}
		return ExpenseFiles(e.ID), AssertExpenseUnlocked(e)
	}
}

type PdfQuery struct {
	Download bool `json:"download,omitempty"`
}

func PdfResponse(name string, pdf []byte, download bool) *web.Response {
	res := web.Attachment(name, bytes.NewReader(pdf))
	if download {
		return res
	}
	return res.WithHeader("Content-Disposition", fmt.Sprintf("inline; filename=%q", name))
}

func FileResponse(ctx context.Context, f models.File) *web.Response {
	disk := storage.From(ctx)
	var response *web.Response
	if slices.Contains(inlineTypes, f.MimeType) {
		response = web.DiskFile(disk, f.Path).
			WithHeader("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": f.Name}))
	} else {
		response = web.DiskDownload(disk, f.Path, f.Name)
	}
	return response.
		WithHeader("Content-Type", f.MimeType).
		WithHeader("Cache-Control", "private, max-age=3600")
}

func PurgeOrphanFiles(ctx context.Context) (int, error) {
	cutoff := date.Now(ctx).Add(-orphanAge)
	total := 0
	for {
		var count int
		err := db.Transaction(ctx, func(ctx context.Context) error {
			candidates := unreferencedFiles().
				WhereNull("invoice_id").WhereNull("estimate_id").WhereNull("expense_id").WhereNull("inbox_status").
				WhereLt("created_at", cutoff).Limit(orphanBatchSize)
			files, err := lockUnreferencedFiles(ctx, candidates)
			if err != nil {
				return err
			}
			count = len(files)
			return deleteFiles(ctx, files)
		})
		if err != nil {
			return total, err
		}
		total += count
		if count == 0 {
			return total, nil
		}
	}
}

func unreferencedFiles() *model.Builder[models.File] {
	return model.Query[models.File]().
		WhereNotExists(db.Table("appearances").WhereColumn("logo_file_id", "=", "files.id")).
		WhereNotExists(db.Table("appearances").WhereColumn("signature_file_id", "=", "files.id")).
		WhereNotExists(db.Table("invoices").WhereColumn("logo_file_id", "=", "files.id")).
		WhereNotExists(db.Table("invoices").WhereColumn("signature_file_id", "=", "files.id")).
		WhereNotExists(db.Table("exports").WhereColumn("file_id", "=", "files.id"))
}

func lockUnreferencedFiles(ctx context.Context, candidates *model.Builder[models.File]) ([]models.File, error) {
	ids, err := candidates.OrderBy("id").LockForUpdate().Pluck[int64](ctx, "id")
	if err != nil || len(ids) == 0 {
		return nil, err
	}
	return unreferencedFiles().WhereIn("id", ids).Get(ctx)
}

func setAttachments(ctx context.Context, accountID int64, owner FileOwner, ids *[]int64) error {
	if ids == nil {
		return nil
	}
	wanted := slices.Compact(slices.Sorted(slices.Values(*ids)))
	if len(wanted) > MaxAttachments {
		return errTooManyAttachments.On("attachment_ids")
	}
	if len(wanted) > 0 {
		candidates := model.Query[models.File]().WhereEq("account_id", accountID).WhereIn("id", wanted).
			WhereRaw("("+owner.column()+" = ? or (invoice_id is null and estimate_id is null and expense_id is null and inbox_status is null))", owner.id)
		claimable, err := lockUnreferencedFiles(ctx, candidates)
		if err != nil {
			return err
		}
		if len(claimable) != len(wanted) {
			return errFileUnavailable
		}
		if err := assertAttachmentsFit(claimable, "attachment_ids"); err != nil {
			return err
		}
		if owner.key == expenseColumn {
			for _, file := range claimable {
				if file.ExpenseID == nil {
					if err := retainIncoming(ctx, file, &owner.id); err != nil {
						return err
					}
				}
			}
		}
		if _, err := model.Query[models.File]().WhereIn("id", wanted).Update(ctx, db.Values{owner.column(): owner.id, "inbox_status": nil}); err != nil {
			return err
		}
	}
	dropped := model.Query[models.File]().WhereEq(owner.column(), owner.id)
	if len(wanted) > 0 {
		dropped = dropped.WhereNotIn("id", wanted)
	}
	if owner.key == expenseColumn {
		if CurrentCapabilities(ctx).DocumentArchive {
			legacy, err := dropped.LockForUpdate().Get(ctx)
			if err != nil {
				return err
			}
			for _, file := range legacy {
				if err := retainIncoming(ctx, file, &owner.id); err != nil {
					return err
				}
			}
		}
		n, err := dropped.WhereNotNull("inbox_status").Count(ctx)
		if err != nil {
			return err
		}
		if n > 0 {
			if err := reserveInboxSpace(ctx, accountID, n); err != nil {
				return err
			}
		}
	}
	_, err := dropped.Update(ctx, db.Values{owner.column(): nil})
	return err
}

func attachUpload(ctx context.Context, accountID int64, upload *web.Upload, ownerOf ownerOf) error {
	return withUpload(ctx, accountID, upload.Extension(), func(ctx context.Context, path string) error {
		owner, err := ownerOf(ctx)
		if err != nil {
			return err
		}
		if err := assertCanAttach(ctx, owner, upload.Size, "file"); err != nil {
			return err
		}
		if _, err = storeFile(ctx, accountID, upload, path, db.Values{owner.column(): owner.id}); err != nil {
			return err
		}
		return owner.changed(ctx)
	})
}

func detach(ctx context.Context, fileID int64, ownerOf ownerOf) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		owner, err := ownerOf(ctx)
		if err != nil {
			return err
		}
		f, err := model.Query[models.File]().WhereEq(owner.column(), owner.id).LockForUpdate().Find(ctx, fileID)
		if err != nil {
			return notFound[models.File](err)
		}
		if err := deleteFiles(ctx, []models.File{f}); err != nil {
			return err
		}
		if err := owner.changed(ctx); err != nil {
			return err
		}
		switch {
		case f.InvoiceID != nil:
			return LogEvent(ctx, f.AccountID, models.EventInvoiceUpdated, EventRefs{InvoiceID: f.InvoiceID})
		case f.ExpenseID != nil:
			return LogEvent(ctx, f.AccountID, models.EventExpenseUpdated, EventRefs{ExpenseID: f.ExpenseID})
		}
		return nil
	})
}

func assertCanAttach(ctx context.Context, owner FileOwner, size int64, field string) error {
	current, err := model.Query[models.File]().WhereEq(owner.column(), owner.id).OrderBy("id").LockForUpdate().Get(ctx)
	if err != nil {
		return err
	}
	if len(current) >= MaxAttachments {
		return errTooManyAttachments.On(field)
	}
	return assertAttachmentsFit(append(current, models.File{Size: size}), field)
}

func assertAttachmentsFit(files []models.File, field string) error {
	var total int64
	for _, f := range files {
		total += f.Size
	}
	if total > attachmentsMaxBytes {
		return errAttachmentsTooLarge.On(field)
	}
	return nil
}

func filesDirectory(accountID int64) string {
	return "files/" + strconv.FormatInt(accountID, 10)
}

func withUpload(ctx context.Context, accountID int64, extension string, save func(context.Context, string) error) error {
	path := filesDirectory(accountID) + "/" + str.Random(40)
	if extension != "" {
		path += "." + extension
	}
	return cleanup.ProtectUpload(ctx, path, func(ctx context.Context) error { return save(ctx, path) })
}

func storeFile(ctx context.Context, accountID int64, upload *web.Upload, path string, set db.Values) (models.File, error) {
	src, err := upload.Open()
	if err != nil {
		return models.File{}, fmt.Errorf("open upload: %w", err)
	}
	defer src.Close()
	f := models.File{Name: upload.Name, MimeType: upload.ContentType(), Size: upload.Size, Path: path}
	return storeStream(ctx, accountID, f, src, set)
}

func storeStream(ctx context.Context, accountID int64, f models.File, src io.Reader, set db.Values) (models.File, error) {
	now := date.Now(ctx)
	values := db.Values{"account_id": accountID, "name": f.Name, "mime_type": f.MimeType, "size": f.Size, "path": f.Path, "created_at": now, "updated_at": now}
	for k, v := range set {
		values[k] = v
	}
	id, err := db.Table("files").InsertGetID(ctx, values)
	if err != nil {
		return models.File{}, fmt.Errorf("insert file: %w", err)
	}
	if err := cleanup.WriteUpload(ctx, f.Path, src); err != nil {
		return models.File{}, fmt.Errorf("store file: %w", err)
	}
	stored, err := model.Find[models.File](ctx, id)
	if err == nil && (stored.InboxStatus != nil || stored.ExpenseID != nil) {
		err = retainIncoming(ctx, stored, stored.ExpenseID)
	}
	return stored, err
}

func heldElsewhere(ctx context.Context, fileID int64) (bool, error) {
	byAppearance, err := model.Query[models.Appearance]().WhereRaw("(logo_file_id = ? or signature_file_id = ?)", fileID, fileID).Exists(ctx)
	if err != nil || byAppearance {
		return byAppearance, err
	}
	byInvoice, err := model.Query[models.Invoice]().WhereRaw("(logo_file_id = ? or signature_file_id = ?)", fileID, fileID).Exists(ctx)
	if err != nil || byInvoice {
		return byInvoice, err
	}
	return model.Query[models.Export]().WhereEq("file_id", fileID).Exists(ctx)
}

func FileSection(ctx context.Context, f models.File) (models.Section, bool, error) {
	if section, ok := f.Section(); ok {
		return section, true, nil
	}
	export, err := model.Query[models.Export]().WhereEq("file_id", f.ID).First(ctx)
	if db.IsNotFound(err) {
		return "", false, nil
	}
	return export.Section(), err == nil, err
}

func imageDataURI(ctx context.Context, fileID *int64) (template.URL, error) {
	if fileID == nil {
		return "", nil
	}
	f, err := model.Find[models.File](ctx, *fileID)
	if db.IsNotFound(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	raw, err := storage.GetWithLimit(ctx, f.Path, AppearanceImageKilobytes<<10)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read appearance image %d: %w", f.ID, err)
	}
	return template.URL("data:" + f.MimeType + ";base64," + base64.StdEncoding.EncodeToString(raw)), nil
}
