package actions

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/storage"

	"app/models"
	"app/support/apierr"
)

type archiveKind string

const (
	archivePrepared archiveKind = "prepared"
	archiveSent     archiveKind = "sent"
	archiveRendered archiveKind = "rendered"
	archiveReceived archiveKind = "received"
)

func archivedInvoiceEmail(ctx context.Context, m models.EmailMessage) (*ExportedDocument, error) {
	if m.InvoiceID == nil {
		return nil, nil
	}
	file, err := db.SelectOne[ExportedDocument](ctx, `select payload as data, filename as name, content_type from document_archive where account_id=? and invoice_id=? and message_id=? and kind=?`, m.AccountID, *m.InvoiceID, m.ID, archivePrepared)
	if db.IsNotFound(err) {
		return nil, nil
	}
	return &file, err
}

func (s documentSource) fingerprint() string {
	h := sha256.New()
	fmt.Fprintf(h, "%q%q%x%x", s.name, s.contentType, sha256.Sum256(s.data), sha256.Sum256(s.html))
	return fmt.Sprintf("%x", h.Sum(nil))
}

func archiveInvoiceEmail(ctx context.Context, m models.EmailMessage, i models.Invoice, file ExportedDocument, source documentSource) error {
	if i.Draft || !CapabilitiesFor(ValueOr(i.Supplier.V.Country, "")).DocumentArchive {
		return nil
	}
	if m.AccountID != i.AccountID || ValueOr(m.InvoiceID, 0) != i.ID {
		return errInvoiceRefused
	}
	evidence := db.Values{"source_digest": source.fingerprint()}
	if m.OZGRe {
		evidence["channel"] = ozgReChannel
	}
	if m.AttachmentFormat == mailPDF && i.DocumentType != models.DocumentTypeProforma {
		evidence["pdf_basis"] = m.PDFBasis
		evidence["pdf_consent"] = m.PDFConsent
	}
	_, err := db.Table("document_archive").InsertOrIgnore(ctx, db.Values{
		"account_id": m.AccountID, "invoice_id": i.ID, "message_id": m.ID, "kind": archivePrepared,
		"filename": file.Name, "content_type": file.ContentType, "payload": file.Data,
		"metadata": db.Raw("jsonb_build_object('issued_on',?::date,'recipient',?::text,'cc',?::text,'actor',?::jsonb) || ?::jsonb",
			i.IssuedOn, m.To, m.Cc, db.NewJSON(eventActor(ctx, i.AccountID)), db.NewJSON(evidence)),
	})
	return err
}

func preparedVersionMatches(ctx context.Context, m models.EmailMessage, i models.Invoice) (bool, error) {
	if !m.AttachPdf || !CapabilitiesFor(ValueOr(i.Supplier.V.Country, "")).DocumentArchive {
		return true, nil
	}
	saved, err := db.Table("document_archive").WhereEq("account_id", m.AccountID).WhereEq("invoice_id", i.ID).
		WhereEq("message_id", m.ID).WhereEq("kind", archivePrepared).
		SelectRaw("coalesce(metadata->>'source_digest','') as digest").First[struct{ Digest string }](ctx)
	if db.IsNotFound(err) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	current, err := invoiceEmailSource(ctx, m, i)
	if _, refused := errors.AsType[*apierr.Error](err); refused {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return saved.Digest == current.fingerprint(), nil
}

func markInvoiceEmailSent(ctx context.Context, m models.EmailMessage, now time.Time) error {
	if m.InvoiceID == nil {
		return nil
	}
	_, err := db.Exec(ctx, `insert into document_archive(account_id,invoice_id,message_id,kind,metadata)
 select account_id,invoice_id,message_id,?,jsonb_build_object('issued_on',metadata->'issued_on','prepared_id',id,'accepted_at',?::timestamptz)
 from document_archive where account_id=? and invoice_id=? and message_id=? and kind=? on conflict do nothing`, archiveSent, now, m.AccountID, *m.InvoiceID, m.ID, archivePrepared)
	return err
}

func retainRendered(ctx context.Context, i models.Invoice, file ExportedDocument, source []byte) (ExportedDocument, error) {
	if i.Draft || i.ID == 0 || !CapabilitiesFor(ValueOr(i.Supplier.V.Country, "")).DocumentArchive {
		return file, nil
	}
	sum := sha256.Sum256(source)
	_, err := db.Table("document_archive").InsertOrIgnore(ctx, db.Values{
		"account_id": i.AccountID, "invoice_id": i.ID, "kind": archiveRendered,
		"filename": file.Name, "content_type": file.ContentType, "payload": file.Data, "source_hash": sum[:],
		"metadata": db.Raw("jsonb_build_object('issued_on',?::date,'actor',?::jsonb)",
			i.IssuedOn, db.NewJSON(eventActor(ctx, i.AccountID))),
	})
	if err != nil {
		return ExportedDocument{}, err
	}
	return db.SelectOne[ExportedDocument](ctx, `select payload as data,filename as name,content_type from document_archive where account_id=? and invoice_id=? and source_hash=? and filename=? and kind=?`, i.AccountID, i.ID, sum[:], file.Name, archiveRendered)
}

func retainIncoming(ctx context.Context, f models.File, expenseID *int64) error {
	company, err := CompanyOf(ctx, f.AccountID)
	if err != nil || !CapabilitiesFor(company.Country).DocumentArchive {
		return err
	}
	stored, err := db.Table("document_archive").WhereEq("account_id", f.AccountID).WhereEq("file_id", f.ID).WhereEq("kind", archiveReceived).Exists(ctx)
	if err != nil || stored {
		return err
	}
	format, ok := readerOf(company.Country, f)
	if expenseID == nil && (!ok || f.Size > structuredReadLimit) {
		return nil
	}
	data, err := storage.GetWithLimit(ctx, f.Path, attachmentsMaxBytes)
	if err != nil {
		return err
	}
	var issued *string
	if ok && f.Size <= structuredReadLimit {
		doc, recognized := format.Read(data)
		if !recognized && expenseID == nil {
			return nil
		}
		if recognized && doc != nil && doc.IssuedOn != nil && !doc.IssuedOn.IsZero() {
			issued = new(doc.IssuedOn.String())
		}
	}
	_, err = db.Table("document_archive").InsertOrIgnore(ctx, db.Values{
		"account_id": f.AccountID, "file_id": f.ID, "kind": archiveReceived,
		"filename": f.Name, "content_type": f.MimeType, "payload": data,
		"metadata": db.Raw("jsonb_build_object('actor',?::jsonb,'issued_on',?::date,'received_at',?::timestamptz)",
			db.NewJSON(eventActor(ctx, f.AccountID)), issued, f.CreatedAt),
	})
	return err
}

func WriteDocumentArchive(ctx context.Context, accountID int64, w io.Writer) error {
	archive := zip.NewWriter(w)
	index, err := db.SelectOne[struct {
		IDs       db.JSON[[]int64]
		Retention string
	}](ctx, `select
 (select coalesce(json_agg(id order by id),'[]') from document_archive where account_id=?) as ids,
 json_build_object('account_id',?::bigint,'decisions',coalesce(json_agg(d order by d.id),'[]'))::text as retention
 from (select id,decision,reason,through_id,operator_name,transaction_id,recorded_at
 from document_retention where account_id=?) d`, accountID, accountID, accountID)
	if err != nil {
		return err
	}
	if err := writeArchiveEntry(archive, "retention.json", strings.NewReader(index.Retention)); err != nil {
		return err
	}
	for _, id := range index.IDs.V {
		entry, err := db.SelectOne[struct {
			ID       int64
			Manifest string
			Payload  []byte
			Filename string
		}](ctx, `select id, jsonb_build_object('id',id,'account_id',account_id,'kind',kind,'invoice_id',invoice_id,'file_id',file_id,'message_id',message_id,
 'recorded_at',recorded_at,'transaction',transaction_id,'metadata',metadata,'filename',filename,'content_type',content_type,
 'sha256',encode(sha256(payload),'hex'))::text as manifest,
 payload,coalesce(filename,'') as filename from document_archive a where account_id=? and id=?`, accountID, id)
		if err != nil {
			return err
		}
		prefix := fmt.Sprintf("%012d/", entry.ID)
		if err := writeArchiveEntry(archive, prefix+"record.json", strings.NewReader(entry.Manifest)); err != nil {
			return err
		}
		if entry.Payload != nil {
			if err := writeArchiveEntry(archive, prefix+"original-"+SafeFileName(entry.Filename), bytes.NewReader(entry.Payload)); err != nil {
				return err
			}
		}
	}
	return archive.Close()
}
