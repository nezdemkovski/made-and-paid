package feature_test

import (
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

var transferLink = regexp.MustCompile(`/public/ownership-transfers/(\S+)`)

func transferTokens(t *testing.T, emails *mailtest.Fake, owner, newOwner string) (string, string) {
	t.Helper()
	var ownerToken, newToken string
	for _, e := range emails.Sent[mails.OwnershipRequest]() {
		if m := transferLink.FindStringSubmatch(e.Text); m != nil && e.HasTo(owner) && e.Subject == "Confirm ownership transfer for Předávaná s.r.o." {
			ownerToken = m[1]
		}
	}
	for _, e := range emails.Sent[mails.OwnershipOffer]() {
		if m := transferLink.FindStringSubmatch(e.Text); m != nil && e.HasTo(newOwner) && e.Subject == "Accept ownership of Předávaná s.r.o." {
			newToken = m[1]
		}
	}
	if ownerToken == "" || newToken == "" {
		t.Fatalf("transfer emails %+v %+v", emails.Sent[mails.OwnershipRequest](), emails.Sent[mails.OwnershipOffer]())
	}
	return ownerToken, newToken
}

func transferring(t *testing.T) (*laraveltest.Client, models.User, models.Account, *mailtest.Fake) {
	t.Helper()
	client := tests.New(t, databaseSessions)
	owner := client.Create(factories.User)
	account := memberOf(client, owner, models.RoleOwner, "Předávaná s.r.o.")
	return client, owner, account, mailtest.New(client)
}

func requestTransfer(t *testing.T, as *laraveltest.Client, email string) {
	t.Helper()
	submit(t, as, http.MethodPost, "/settings/ownership-transfers", map[string]any{"password": factoryPassword, "email": email}).
		AssertRedirect("/settings/ownership-transfers/create").AssertInertia("OwnershipTransfers/Create").
		AssertFlash("toast.code", "OWNERSHIP_TRANSFER_REQUESTED").AssertFlash("ownershipTransferEmailed", true).
		AssertProp("transfer.email", strings.ToLower(email)).AssertProp("transfer.owner_confirmed", false)
}

func TestTheAccountGoesToANewOwnerOnceBothSidesConfirm(t *testing.T) {
	client, owner, account, emails := transferring(t)
	contact := client.Create(factories.Contact.For(&account))
	as := client.ActingAs(&owner)
	ownerBrowser := client.NewBrowser()
	logIn(t, ownerBrowser, owner.Email)
	client.AssertDatabaseHas("sessions", db.Values{"user_id": owner.ID})

	submit(t, as.From("/settings/ownership-transfers/create"), http.MethodPost, "/settings/ownership-transfers", map[string]any{"password": "not-the-password", "email": "novy@example.cz"}).
		AssertInvalid("password")
	submit(t, as.From("/settings/ownership-transfers/create"), http.MethodPost, "/settings/ownership-transfers", map[string]any{"password": factoryPassword, "email": owner.Email}).
		AssertInvalidMessage("email", "You already own the account")
	as.Get("/settings/ownership-transfers/create").AssertOK().AssertProp("transfer", nil)
	requestTransfer(t, as, "Novy@Example.cz")
	ownerToken, newToken := transferTokens(t, emails, owner.Email, "novy@example.cz")

	guest := client.NewBrowser()
	guest.Get("/public/ownership-transfers/"+ownerToken).AssertOK().AssertInertia("PublicOwnershipTransfers/Show").
		AssertProp("transfer.account_name", "Předávaná s.r.o.").AssertProp("transfer.side", "owner").AssertProp("transfer.needs_login", false)
	submit(t, guest, http.MethodPost, "/public/ownership-transfers/"+ownerToken+"/confirmations", map[string]any{}).
		AssertRedirect("/public/ownership-transfers/"+ownerToken).AssertProp("transfer.owner_confirmed", true).AssertProp("transfer.completed", false)

	guest.Get("/public/ownership-transfers/"+newToken).AssertOK().AssertProp("transfer.side", "new_owner").AssertProp("transfer.needs_login", true)
	submit(t, guest.From("/public/ownership-transfers/"+newToken), http.MethodPost, "/public/ownership-transfers/"+newToken+"/confirmations", map[string]any{}).
		AssertInvalidMessage("password", "Choose a password")
	submit(t, guest, http.MethodPost, "/public/ownership-transfers/"+newToken+"/confirmations", map[string]any{"name": "Nový Majitel", "password": "novy-majitel-heslo"}).
		AssertRedirect("/public/ownership-transfers/"+newToken).AssertProp("transfer.completed", true).AssertAuthenticated()

	newOwner, err := model.Query[models.User]().WhereEq("email", "novy@example.cz").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("memberships", db.Values{"account_id": account.ID, "user_id": newOwner.ID, "role": "owner"})
	client.AssertDatabaseMissing("memberships", db.Values{"account_id": account.ID, "user_id": owner.ID})
	client.AssertDatabaseMissing("users", db.Values{"id": owner.ID})
	client.AssertDatabaseMissing("sessions", db.Values{"user_id": owner.ID})
	client.ActingAs(&newOwner).Get("/contacts/" + itoa(contact.ID)).AssertOK()
	ownerBrowser.Get("/contacts/" + itoa(contact.ID)).AssertRedirect("/login")
	guest.Get("/public/ownership-transfers/"+ownerToken).AssertOK().AssertProp("transfer.completed", true)
}

func TestAnAccountMovesToAnotherLoginOfTheOwnerAndReplacesItsMembership(t *testing.T) {
	client, owner, account, emails := transferring(t)
	other := client.Create(factories.User)
	memberOf(client, other, models.RoleOwner, "Hlavní přihlášení s.r.o.")
	client.Create(factories.Invitation.For(&account).State(factories.Member(other, models.RoleRead)))
	requestTransfer(t, client.ActingAs(&owner), other.Email)
	ownerToken, newToken := transferTokens(t, emails, owner.Email, other.Email)

	guest := client.NewBrowser()
	guest.Get("/public/ownership-transfers/"+newToken).AssertOK().AssertProp("transfer.needs_login", false)
	submit(t, guest, http.MethodPost, "/public/ownership-transfers/"+newToken+"/confirmations", map[string]any{}).AssertProp("transfer.completed", false).AssertGuest()
	submit(t, guest, http.MethodPost, "/public/ownership-transfers/"+ownerToken+"/confirmations", map[string]any{}).AssertProp("transfer.completed", true)

	names := []string{}
	for _, a := range accountsOf(client.ActingAs(&other)) {
		names = append(names, a.Name)
	}
	if len(names) != 2 || names[0] != "Hlavní přihlášení s.r.o." || names[1] != "Předávaná s.r.o." {
		t.Fatalf("accounts %v", names)
	}
	client.AssertDatabaseHas("memberships", db.Values{"account_id": account.ID, "user_id": other.ID, "role": "owner"})
	client.AssertDatabaseMissing("memberships", db.Values{"account_id": account.ID, "role": "read"})
	client.AssertDatabaseMissing("users", db.Values{"id": owner.ID})
	guest.Get("/public/ownership-transfers/"+ownerToken).AssertOK().AssertProp("transfer.completed", true)
}

func TestTheOldOwnerKeepsTheLoginForItsOtherAccounts(t *testing.T) {
	client, owner, account, emails := transferring(t)
	kept := memberOf(client, owner, models.RoleOwner, "Ponechaná s.r.o.")
	keptContact := client.Create(factories.Contact.For(&kept))
	writer := joined(client, account, models.RoleWrite)
	requestTransfer(t, client.ActingAs(&owner), "novy@example.cz")
	ownerToken, newToken := transferTokens(t, emails, owner.Email, "novy@example.cz")

	guest := client.NewBrowser()
	submit(t, guest, http.MethodPost, "/public/ownership-transfers/"+ownerToken+"/confirmations", map[string]any{})
	submit(t, guest, http.MethodPost, "/public/ownership-transfers/"+newToken+"/confirmations", map[string]any{"name": "Nový", "password": "novy-majitel-heslo"}).
		AssertProp("transfer.completed", true)

	client.AssertDatabaseHas("users", db.Values{"id": owner.ID})
	client.AssertDatabaseMissing("memberships", db.Values{"account_id": account.ID, "user_id": owner.ID})
	client.AssertDatabaseHas("memberships", db.Values{"account_id": kept.ID, "user_id": owner.ID, "role": "owner"})
	client.ActingAs(&owner).Get("/contacts/" + itoa(keptContact.ID)).AssertOK()
	writer.Get("/contacts").AssertOK()
}

func TestATransferIsCancelledReplacedOrExpires(t *testing.T) {
	client, owner, account, emails := transferring(t)
	as := client.ActingAs(&owner)
	requestTransfer(t, as, "prvni@example.cz")
	first, _ := transferTokens(t, emails, owner.Email, "prvni@example.cz")
	requestTransfer(t, as, "druhy@example.cz")

	assertErrorPage(client.NewBrowser().Get("/public/ownership-transfers/"+first), http.StatusNotFound)
	pending, err := model.Query[models.OwnershipTransfer]().WhereEq("account_id", account.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	stranger, _ := strangerWithAccount(client)
	assertErrorPage(stranger.Delete("/settings/ownership-transfers/"+itoa(pending.ID)), http.StatusNotFound)
	client.AssertDatabaseHas("ownership_transfers", db.Values{"id": pending.ID})
	as.Delete("/settings/ownership-transfers/"+itoa(pending.ID)).AssertRedirect("/settings/ownership-transfers/create").
		AssertFlash("toast.code", "OWNERSHIP_TRANSFER_CANCELLED").AssertProp("transfer", nil)
	client.AssertDatabaseMissing("ownership_transfers", db.Values{"id": pending.ID})

	requestTransfer(t, as, "treti@example.cz")
	var third string
	for _, e := range emails.Sent[mails.OwnershipOffer]() {
		if m := transferLink.FindStringSubmatch(e.Text); m != nil && e.HasTo("treti@example.cz") {
			third = m[1]
		}
	}
	client.NewBrowser().Get("/public/ownership-transfers/" + third).AssertOK()
	later := client.NewBrowser().Travel(25 * time.Hour)
	assertErrorPage(later.Get("/public/ownership-transfers/"+third), http.StatusNotFound)
	assertErrorPage(submit(t, later, http.MethodPost, "/public/ownership-transfers/"+third+"/confirmations", map[string]any{}), http.StatusNotFound)
	as.Travel(25*time.Hour).Get("/settings/ownership-transfers/create").AssertOK().AssertProp("transfer", nil)
}

func TestOnlyTheOwnerHandsTheAccountOver(t *testing.T) {
	client, _, account, _ := transferring(t)
	writer := joined(client, account, models.RoleWrite)

	assertErrorPage(writer.Get("/settings/ownership-transfers/create"), http.StatusForbidden)
	assertErrorPage(submit(t, writer, http.MethodPost, "/settings/ownership-transfers", map[string]any{"password": factoryPassword, "email": "x@example.cz"}), http.StatusForbidden)
	client.AssertDatabaseCount("ownership_transfers", 0)
}

func TestConfirmingTheNewOwnersSideNeverReplacesSomeoneElsesSession(t *testing.T) {
	client, owner, _, emails := transferring(t)
	requestTransfer(t, client.ActingAs(&owner), "novy@example.cz")
	_, newToken := transferTokens(t, emails, owner.Email, "novy@example.cz")
	page := "/public/ownership-transfers/" + newToken
	someone := client.NewBrowser()
	logIn(t, someone, owner.Email)

	someone.Get(page).AssertOK().AssertProp("transfer.needs_login", true).AssertProp("transfer.sign_out_first", true)
	assertFlashedError(submit(t, someone.From(page), http.MethodPost, page+"/confirmations", map[string]any{"name": "Nový", "password": "novy-majitel-heslo"}),
		"OWNERSHIP_SIGN_OUT_FIRST")
	someone.Get("/settings/user").AssertOK().AssertProp("auth.user.email", owner.Email)
	client.AssertDatabaseMissing("users", db.Values{"email": "novy@example.cz"})
	client.AssertDatabaseHas("ownership_transfers", db.Values{"new_owner_confirmed_at": nil})

	fresh := client.NewBrowser()
	fresh.Get(page).AssertOK().AssertProp("transfer.sign_out_first", false)
	submit(t, fresh, http.MethodPost, page+"/confirmations", map[string]any{"name": "Nový", "password": "novy-majitel-heslo"}).
		AssertRedirect(page).AssertProp("transfer.new_owner_confirmed", true).AssertAuthenticated()
}

func TestOwnershipRequestUsesTheOwnersPreferredLanguage(t *testing.T) {
	client, owner, _, emails := transferring(t)
	as := client.ActingAs(&owner)
	preferCzechNotices(t, as)
	requestTransfer(t, as, "new@example.com")
	requests := emails.Sent[mails.OwnershipRequest]()
	offers := emails.Sent[mails.OwnershipOffer]()
	if len(requests) != 1 || requests[0].Subject != "Potvrďte předání účtu Předávaná s.r.o." || len(offers) != 1 || offers[0].Subject != "Accept ownership of Předávaná s.r.o." {
		t.Fatalf("requests %+v, offers %+v", requests, offers)
	}
}

func TestOwnershipOfferUsesTheRecipientsPreferredLanguage(t *testing.T) {
	client, owner, _, emails := transferring(t)
	other := client.Create(factories.User)
	memberOf(client, other, models.RoleOwner, "Studio")
	preferCzechNotices(t, client.NewBrowser().ActingAs(&other))
	requestTransfer(t, client.ActingAs(&owner), other.Email)
	requests := emails.Sent[mails.OwnershipRequest]()
	offers := emails.Sent[mails.OwnershipOffer]()
	if len(requests) != 1 || requests[0].Subject != "Confirm ownership transfer for Předávaná s.r.o." || len(offers) != 1 || offers[0].Subject != "Převzetí účtu Předávaná s.r.o." {
		t.Fatalf("requests %+v, offers %+v", requests, offers)
	}
}
