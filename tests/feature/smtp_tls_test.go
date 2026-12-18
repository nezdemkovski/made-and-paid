package feature_test

import (
	"crypto/x509"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"

	"app/support/smtp"
	"app/support/smtp/smtptest"
)

func TestAccountSMTPDeliversInvoicesOverTLS(t *testing.T) {
	if os.Getenv("SMTP_TLS_CHILD") != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestAccountSMTPDeliversInvoicesOverTLS$", "-test.v")
		cmd.Env = append(os.Environ(), "SMTP_TLS_CHILD=1", "GODEBUG=x509usefallbackroots=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		} else {
			t.Log(string(out))
		}
		return
	}
	fixture := httptest.NewTLSServer(http.NotFoundHandler())
	defer fixture.Close()
	roots := x509.NewCertPool()
	roots.AddCert(fixture.Certificate())
	x509.SetFallbackRoots(roots)
	for _, implicit := range []bool{true, false} {
		port := 0
		if os.Getenv("TEST_SMTP_STANDARD_PORTS") == "1" {
			port = smtp.DefaultPort(implicit)
		}
		stub := smtptest.StartSecure(t, "tajne-heslo", port, fixture.TLS.Certificates[0], implicit)
		t.Logf("SMTP port %d, implicit TLS %t", stub.Port, implicit)
		client, _ := ownerClient(t)
		confirmPassword(t, client)
		form := smtpForm(stub, map[string]any{"smtp_secure": implicit, "smtp_password": "wrong"})
		submit(t, client.From("/settings/smtp/edit"), http.MethodPut, "/settings/smtp", form).AssertRedirectBackWithErrors("smtp_password").AssertFlash("error.code", "SMTP_AUTH_FAILED")
		emailSettingsPage(client).AssertProp("settings.own_smtp", false)
		form["smtp_password"] = "tajne-heslo"
		submit(t, client, http.MethodPut, "/settings/smtp", form).AssertRedirect("/settings/emails").AssertFlash("toast.code", "SMTP_ENABLED")
		inv := issue(t, client, invoiceForm(emailedCustomer(t, client).ID, nil))
		emailInvoice(t, client, inv.ID, draftForm(emailDraftOf(client, "/invoices/"+itoa(inv.ID))), "EMAIL_SENT")
		got := stub.Messages()
		if len(got) != 1 || got[0].From != "faktury@seznam.cz" || !strings.Contains(got[0].Data, "/public/invoices/"+inv.Token) || strings.Join(got[0].To, ",") != "klient@example.com,ucetni@example.com" {
			t.Fatal("expected one invoice in the provider inbox")
		}
	}
}
