package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/support/smtp"
	"app/support/smtp/smtptest"
	"app/tests"
)

func fromTheInstance(email *mail.Email) bool {
	_, own, _ := email.Option[smtp.Server]()
	return !own && email.From.Email == "hello@example.com" && len(email.ReplyTo) == 0
}

func TestServiceEmailsGoThroughTheInstanceAlsoWhenTheAccountHasItsOwnSmtp(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(day(t, "2026-12-10"))
	owner := client.Create(factories.User)
	memberOf(client, owner, models.RoleOwner, "Moje firma")
	client = client.ActingAs(&owner)
	stub := smtptest.Start(t, "tajne-heslo")
	confirmPassword(t, client)
	submit(t, client, http.MethodPut, "/settings/smtp", smtpForm(stub, nil)).AssertRedirect("/settings/emails")
	emails := mailtest.New(client)

	submit(t, client, http.MethodPost, "/settings/members", map[string]any{"email": "jana@example.com", "role": "write"}).AssertFlash("invitation.emailed", true)
	emails.AssertSent(func(_ mails.Invitation, e *mail.Email) bool { return e.HasTo("jana@example.com") && fromTheInstance(e) })

	submit(t, client, http.MethodPost, "/settings/ownership-transfers", map[string]any{"password": factoryPassword, "email": "novy@example.cz"}).
		AssertFlash("ownershipTransferEmailed", true).AssertFlashMissing("ownershipTransferLinks")
	emails.AssertSent(func(_ mails.OwnershipRequest, e *mail.Email) bool { return fromTheInstance(e) })
	emails.AssertSent(func(_ mails.OwnershipOffer, e *mail.Email) bool {
		return e.HasTo("novy@example.cz") && fromTheInstance(e)
	})

	client.TravelTo(moment(t, "2027-01-01T09:00:00Z"))
	client.Command("notifications:send-monthly-summaries").AssertSuccessful()
	emails.AssertSent(func(_ mails.MonthlySummary, e *mail.Email) bool { return fromTheInstance(e) })

	if got := stub.Messages(); len(got) != 0 {
		t.Fatalf("the account's own SMTP received %+v", got)
	}
}

func ownerWithMailProvider(t *testing.T, replies ...httpclienttest.Answer) (*laraveltest.Client, *httpclienttest.Fake) {
	t.Helper()
	client := tests.New(t, laraveltest.Env(map[string]string{"MAIL_MAILER": "resend", "RESEND_API_KEY": "test"}))
	owner := client.Create(factories.User)
	memberOf(client, owner, models.RoleOwner, "Moje firma")
	provider := httpclienttest.New(client).Respond("api.resend.com/emails", httpclienttest.NewSequence(replies...))
	return client.ActingAs(&owner), provider
}

func TestTheOwnerGetsAWorkingInvitationLinkWhenMailFails(t *testing.T) {
	client, provider := ownerWithMailProvider(t, httpclienttest.Status(http.StatusServiceUnavailable))

	invited := submit(t, client, http.MethodPost, "/settings/members", map[string]any{"email": "jana@example.com", "role": "write"}).
		AssertRedirect("/settings/members").AssertFlash("invitation.emailed", false).AssertProp("members.1.pending", true)
	provider.AssertSentCount(1)
	client.NewBrowser().Get(invited.Flash[string]("invitation.url")).AssertOK().AssertInertia("Invitations/Show").
		AssertProp("invitation.email", "jana@example.com").AssertProp("token", invited.Flash[string]("invitation.token"))
	client.Get("/settings/members").AssertFlashMissing("invitation")
}

func TestTheOwnerGetsBothConfirmationLinksWhenEitherTransferEmailFails(t *testing.T) {
	for _, tc := range []struct {
		name            string
		owner, newOwner int
	}{
		{"owner", http.StatusServiceUnavailable, http.StatusOK},
		{"new owner", http.StatusOK, http.StatusServiceUnavailable},
		{"both", http.StatusServiceUnavailable, http.StatusServiceUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, provider := ownerWithMailProvider(t, httpclienttest.Status(tc.owner), httpclienttest.Status(tc.newOwner))

			requested := submit(t, client, http.MethodPost, "/settings/ownership-transfers", map[string]any{"password": factoryPassword, "email": "novy@example.cz"}).
				AssertRedirect("/settings/ownership-transfers/create").AssertFlash("ownershipTransferEmailed", false).AssertProp("transfer.email", "novy@example.cz")
			provider.AssertSentCount(2)
			guest := client.NewBrowser()
			guest.Get(requested.Flash[string]("ownershipTransferLinks.owner_url")).AssertOK().AssertProp("transfer.side", "owner")
			guest.Get(requested.Flash[string]("ownershipTransferLinks.new_owner_url")).AssertOK().AssertProp("transfer.side", "new_owner")
			client.Get("/settings/ownership-transfers/create").AssertFlashMissing("ownershipTransferLinks")
		})
	}
}
