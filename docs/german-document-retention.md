# German invoice records and recovery

Use this Verfahrensdokumentation template for a German company. Record the company, effective date, responsible people and deputies, application and database versions, processing locations, access roles, backup schedule, recovery objectives and approval history. Preserve superseded versions. A German accounting professional must review the completed procedure and evidence before any compliance claim.

## Responsibilities

- The company owner inventories all intake channels and record classes, reviews exceptions and reconciles each period. The owner and adviser decide on retention, holds, public-sector routing and disposal. Document the legal basis for processing, storage locations, transfers and access by service providers.
- In a hosted installation the service operator manages database privileges, upgrades, capacity, backups, restore drills and approved retention operations. The owner requests these through an authenticated channel and records the result. In a self-hosted installation the customer names an administrator to perform the same work.
- Use separate migration, application and named operator roles. Give the application SELECT and INSERT on the archive and required sequence access. Grant SELECT on document_retention for the owner export. Use owner-visible case references in the reason field and named database roles suitable for disclosure. Keep confidential case notes separately. Reserve retention decisions and archive DELETE for the operator. Restrict DDL, trigger management, replication and backup access. Audit privileged activity outside this database. Database owners can bypass triggers. Encrypt transfers and storage, keep independently protected backup copies and monitor disk and WAL growth.

## Capture and reconciliation

1. Pause scheduled work, drain the previous workers and stop old application instances before enabling structured sends. Reconcile scheduled mail across all companies, including manual mail without a recorded sender. Apply migrations 000024 through 000027 and 000031 and deploy matching web, scheduler and worker builds together. An old consumer interprets the attachment flag as ordinary PDF. Before migration, inventory existing invoices, original mail, inbox files, expense attachments and external storage. The migration captures the current state of existing issued German invoices as a baseline. Keep earlier versions, original files and transport logs separately with a cross-reference until verified. A baseline cannot recreate historical bytes.
2. On receipt, compare the inbound register with the archive. Recognised structured inbox invoices and files attached to expenses retain the original bytes. Preserve unsupported, oversized, unreadable and unattached ordinary files in the controlled intake system until attached or separately archived. Keep any message or supplementary attachment with independent accounting significance.
3. Issuance records a data snapshot. Rendering retains the generated file. Check [format and validation limits](german-invoice-validation.md) and buyer instructions. A queued send reuses the prepared attachment only while its rendering inputs match. Review cancelled messages before requesting a fresh send. A sent record means transport acceptance. Preserve separate delivery, bounce or portal evidence. Reconcile ambiguous transport failures before retrying.
4. For corrections, keep the original, record the reason and issue the appropriate linked adjustment. Preserve evidence of cancellation and any replacement. Review [correction direction](calculations/countries/de/einvoicing/DE-26-german-correction-direction.md). Match invoice snapshots with events by invoice and transaction, checking timestamps and actor information. Investigate gaps against operator logs. Working-copy changes and trash operations leave archive history intact. Account closure is blocked while evidence remains.
5. At period close, the owner downloads the ZIP from Exports. It includes all retained periods. Restrict access accordingly. Check ZIP integrity, match each original to its folder's record.json and recompute SHA-256. Select by business dates and include linked corrections, events and prepared messages across period boundaries. Reconcile invoice numbers, counts, currencies, VAT, payments and received documents to independent registers. Keep a signed inventory and discrepancy log outside the application. Provide the auditor with the agreed selection, schema, retention decisions and required machine-readable accounting data from each system.

## Owner inventory

Use Python 3.9 or later from the repository root. Start a new restricted evidence directory for each drill. Pause writes, including retention decisions, through the source export and backup. Record the company ID, cutoff, application revision, PostgreSQL version and session time zone.

```sh
umask 077
python3 scripts/check-document-archive.py source.zip > before.json
psql -XqAt -v account_id="$COMPANY_ID" -d "$SOURCE_DB" -f scripts/document-archive-recovery.psql > before.rows
```

Check both exit codes, the company ID, counts and nonempty expected results. The [offline checker](../scripts/check-document-archive.py) reads the ZIP without extracting files. It checks paths, duplicate entries, record ownership, ordered decisions, CRCs and the digest of each original. It inventories the exact uncompressed bytes of every member, including metadata and retention history. The [database inventory](../scripts/document-archive-recovery.psql) hashes complete rows, including source hashes. Match IDs and counts across both inventories. Sign and protect the inventories separately before recovery. The ZIP alone cannot reveal an omitted record or a replacement with a recomputed digest.

Each numbered folder holds record.json and, for received, rendered and prepared files, original- followed by the sanitised file name. retention.json carries account_id and decisions ordered by ID. Each decision gives the action, reason, operator_name, transaction_id, recorded_at and optional through_id. A dispose entry gives the upper bound of an approval. Use the independent receipt to identify the actual deletions. Export the final log before account closure.

## Holds and disposal

[UStG § 14b](https://www.gesetze-im-internet.de/ustg_1980/__14b.html) generally requires eight years from the end of the year of issue for ordinary invoice copies and received invoices. [AO § 147](https://www.gesetze-im-internet.de/ao_1977/__147.html) distinguishes books, inventories, annual statements and necessary organisational records (generally ten years), booking vouchers (eight) and business correspondence (six). Apply the relevant start event, longest applicable period, sector exceptions and extensions for open tax assessments. Preserve the structured original and traceability under [AO § 146](https://www.gesetze-im-internet.de/ao_1977/__146.html) and the [BMF GoBD amendments](https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Weitere_Steuerthemen/Abgabenordnung/2025-07-14-GoBD-2-aenderung.pdf?__blob=publicationFile&v=2).

The [technical minimum](calculations/countries/de/einvoicing/DE-29-invoice-retention-window.md) covers eight full calendar years after capture and any recorded issue year. There is no automatic disposal. Apply a company-wide hold immediately for disputes, audits, longer classes or uncertain dates. Register every reason externally. Release only after all reasons have been cleared by the owner and adviser.

Use bound values in a named operator session. Serialize each decision with the lock below. For a hold or release use the approved decision and case reference.

```sql
BEGIN;
LOCK TABLE document_retention IN SHARE ROW EXCLUSIVE MODE;
INSERT INTO document_retention(account_id, decision, reason)
VALUES (:account_id, :decision, :case_reference);
COMMIT;
```

For disposal, obtain dual approval of the exact IDs and independent inventory, including dependent records and backups. Verify the company and current holds under the lock. Execute only the reviewed selection. Compare the returned IDs before committing. Roll back on any difference. Keep the decision log and destruction receipt according to their own schedule.

```sql
BEGIN;
LOCK TABLE document_retention IN SHARE ROW EXCLUSIVE MODE;
INSERT INTO document_retention(account_id, decision, reason, through_id)
VALUES (:account_id, 'dispose', :case_reference, :highest_approved_id);
DELETE FROM document_archive
WHERE account_id = :account_id AND id = ANY(:approved_ids)
RETURNING id;
```

## Backup and recovery drill

Back up PostgreSQL including archive data, decisions, sequences, functions and triggers. Coordinate file storage snapshots, application configuration and separately protected keys. Monitor backup jobs and rehearse recovery after material changes and on a documented schedule.

1. Restore a consistent database dump with pg_restore into an isolated empty database. Restore matching object storage and roles. Disable outbound mail, integrations and queue workers.
2. Verify migration versions, privileges, hold history and trigger enforcement. Attempt an update in a rolled-back transaction. Expect SQLSTATE 23514. Reapply subsequent holds and authorised disposals from the independent log before reopening access.
3. Export the same period and repeat the reconciliation above. Compare every digest with the pre-backup inventory, open representative XML and PDF files and trace a correction through to its original. Document differences, elapsed recovery time, lost time window and approver. Keep the production system isolated until the owner accepts the result.

Before replaying later changes, export restored.zip with the same application and database settings at the same cutoff. Use a fresh directory or file names for each attempt.

```sh
psql -XqAt -v account_id="$COMPANY_ID" -d "$RESTORED_DB" -f scripts/document-archive-recovery.psql > after.rows &&
diff -u before.rows after.rows &&
python3 scripts/check-document-archive.py restored.zip --compare before.json > after.json
```

Record command status, source backup identifier, recovery point, start and finish in UTC, row and original counts, test results, exceptions and reviewer signature. A nonzero exit blocks acceptance. Investigate differences before generating a new baseline. Run the inventories again after replay and reconcile the delta to the external log.

The development drill used isolated PostgreSQL databases, 55 synthetic archive records including 22 originals and a separate hold. After pg_dump and pg_restore the full record comparison matched, all 22 SHA-256 digests agreed with the independently saved application downloads and the database rejected a rewrite. Each deployment still needs a complete period drill covering its own storage, access and records.
