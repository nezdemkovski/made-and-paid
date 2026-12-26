package feature_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/models"
)

func TestGermanArchiveKeepsIssuedAndIncomingOriginalsBeyondTrash(t *testing.T) {
	client, account := inboxOwner(t)
	buyer := germanCompany(t, client, account)
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "order_number": "DE-ARCHIVE-4711", "lines": []any{line("Beratung", "10", "180", "0")}}))
	path := "/invoices/" + itoa(inv.ID)
	xml := client.Get(path + "/exports/xrechnung").AssertOK().Body
	if again := client.Get(path + "/exports/xrechnung").AssertOK().Body; again != xml {
		t.Fatal("repeated export changed the issued XML")
	}
	file := uploaded(t, client, "rechnung.xml", []byte(xml))
	onInbox(t, client, http.MethodDelete, "/inbox/files/"+itoa(file.ID), nil, "INBOX_FILE_DELETED")
	submit(t, client, http.MethodDelete, path, nil).AssertRedirect("/invoices")
	submit(t, client.From("/trashed-invoices"), http.MethodDelete, "/trashed-invoices/"+itoa(inv.ID), nil).AssertRedirect("/trashed-invoices")
	const endpoint = "/settings/document-archive"
	archive := endpoint + "?account_id=" + itoa(account.ID)
	if _, err := db.Exec(client.Context(), "insert into document_retention(account_id,decision,reason) values(?,'hold','audit 33'),(?,'release','audit closed')", account.ID, account.ID); err != nil {
		t.Fatal(err)
	}
	records := zipped(t, client.Get(archive).AssertOK().Body)
	var log struct {
		AccountID int64 `json:"account_id"`
		Decisions []struct {
			Decision, Reason string
			Operator         string `json:"operator_name"`
			RecordedAt       string `json:"recorded_at"`
			Transaction      int64  `json:"transaction_id"`
		}
	}
	if err := json.Unmarshal([]byte(records["retention.json"]), &log); err != nil {
		t.Fatal(err)
	}
	if log.AccountID != account.ID || len(log.Decisions) != 2 || log.Decisions[0].Decision != "hold" || log.Decisions[0].Reason != "audit 33" || log.Decisions[0].Operator == "" || log.Decisions[0].RecordedAt == "" || log.Decisions[0].Transaction == 0 || log.Decisions[1].Decision != "release" {
		t.Fatalf("unexpected retention history %v", log)
	}
	client.AssertDatabaseHas("document_archive", db.Values{"invoice_id": inv.ID, "kind": "issued"})
	originals := 0
	var history strings.Builder
	for name, data := range records {
		if strings.HasSuffix(name, ".json") {
			history.WriteString(data)
		}
		if data == xml {
			originals++
		}
	}
	if originals != 2 || strings.Count(history.String(), fmt.Sprintf("%x", sha256.Sum256([]byte(xml)))) != 2 || !strings.Contains(history.String(), "DE-ARCHIVE-4711") || strings.Contains(history.String(), inv.Token) || !strings.Contains(history.String(), "removed") {
		t.Fatalf("originals %d, archive entries %d", originals, len(records))
	}
	joined(client, account, models.RoleRead).Get(archive).AssertForbidden()
	confirmPassword(t, client)
	assertFlashedError(submit(t, client.From("/settings/accounts"), http.MethodDelete, "/settings/current-account", nil), "DOCUMENT_ARCHIVE_PROTECTED")
	client.AssertDatabaseHas("accounts", db.Values{"id": account.ID})
	if len(zipped(t, client.Get(archive).AssertOK().Body)) != len(records) {
		t.Fatal("failed closure altered retained documents")
	}
	other, another := strangerWithAccount(client.NewBrowser())
	assertErrorPage(other.Get(archive), http.StatusUnprocessableEntity)
	companyIn(t, other, another, "DE")
	for _, stale := range []string{archive, endpoint} {
		other.Get(stale).AssertStatus(http.StatusConflict).AssertJSONPath("code", "ACCOUNT_CHANGED").AssertHeaderMissing("Content-Disposition")
	}
	foreign := zipped(t, other.Get(endpoint+"?account_id="+itoa(another.ID)).AssertOK().Body)
	if err := json.Unmarshal([]byte(foreign["retention.json"]), &log); err != nil {
		t.Fatal(err)
	}
	if len(foreign) != 1 || log.AccountID != another.ID || len(log.Decisions) != 0 {
		t.Fatal("foreign archive data")
	}
}

func TestGermanArchiveRequiresExpiredRetentionReleaseAndSameTransactionApproval(t *testing.T) {
	client, account := ownerClient(t)
	companyIn(t, client, account, "DE")
	ctx := client.Context()
	_, err := db.Exec(ctx, `insert into document_archive(account_id,kind,recorded_at)
 select ?, 'received', (date_trunc('year',current_timestamp at time zone 'Europe/Berlin')-interval '8 years'+delta) at time zone 'Europe/Berlin'
 from (values (interval '-1 second'), (interval '0 seconds')) boundary(delta)`, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "insert into document_retention(account_id,decision,reason,through_id,transaction_id) select ?, 'dispose','previous transaction',max(id),txid_current()-1 from document_archive", account.ID); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		decision string
		blocked  bool
	}{{"", true}, {"hold", true}, {"release", false}} {
		if step.decision != "" {
			if _, err := db.Exec(ctx, `insert into document_retention(account_id,decision,reason) values(?,?,'test case')`, account.ID, step.decision); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(ctx, `insert into document_retention(account_id,decision,reason,through_id) values(?,'dispose','verified archive', (select max(id) from document_archive where account_id=?))`, account.ID, account.ID); err != nil {
				t.Fatal(err)
			}
		}
		_, err = db.Exec(ctx, strings.ReplaceAll(`do $$
 begin
   begin
     update document_archive set kind='rewritten' where account_id=ACCOUNT;
     raise exception 'unexpected rewrite';
   exception when check_violation then null; end;
   begin
     delete from document_archive where account_id=ACCOUNT and id=(select max(id) from document_archive where account_id=ACCOUNT);
     raise exception 'premature disposal';
   exception when check_violation then null; end;
   begin
     delete from document_archive where account_id=ACCOUNT and id=(select min(id) from document_archive where account_id=ACCOUNT);
   exception when check_violation then null; end;
 end $$`, "ACCOUNT", itoa(account.ID)))
		if err != nil {
			t.Fatal(err)
		}
		remaining := 1
		if step.blocked {
			remaining = 2
		}
		client.AssertDatabaseCount("document_archive", remaining)
	}
}

func TestGermanArchiveAllowsClosureAfterApprovedDisposal(t *testing.T) {
	client, account := ownerClient(t)
	buyer := germanCompany(t, client, account)
	ctx := client.Context()
	if _, err := db.Exec(ctx, "alter table document_archive alter column recorded_at set default '2014-01-01'"); err != nil {
		t.Fatal(err)
	}
	issue(t, client, invoiceForm(buyer.ID, map[string]any{"issued_on": "2014-01-01", "currency": "EUR", "lines": []any{line("Design", "1", "180", "0")}}))
	client.AssertDatabaseHas("document_archive", db.Values{"account_id": account.ID, "kind": "issued"})
	if _, err := db.Exec(ctx, "insert into document_retention(account_id,decision,reason,through_id) select ?, 'dispose','closed period',max(id) from document_archive", account.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "delete from document_archive where account_id=?", account.ID); err != nil {
		t.Fatal(err)
	}
	confirmPassword(t, client)
	client.Delete("/settings/current-account").AssertRedirect("/login")
	client.AssertDatabaseMissing("accounts", db.Values{"id": account.ID})
}
