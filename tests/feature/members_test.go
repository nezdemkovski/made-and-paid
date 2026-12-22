package feature_test

import (
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheOwnerInvitesAMemberWhoSignsUpWithTheToken(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	account := memberOf(client, owner, models.RoleOwner, "Moje firma")

	invited := submit(t, client.ActingAs(&owner), http.MethodPost, "/settings/members", map[string]any{"email": "Petr@Example.cz", "role": "read", "sections": []string{"invoices"}}).
		AssertRedirect("/settings/members").AssertInertia("Members/Index").AssertProp("members.1.email", "petr@example.cz")
	invited.AssertFlash("createdSettingId", invited.Prop[int64]("members.1.id"))
	token := invited.Flash[string]("invitation.token")
	if link := invited.Flash[string]("invitation.url"); !strings.HasPrefix(link, "http") || !strings.HasSuffix(link, "/invitations/"+token) {
		t.Fatalf("invitation URL %q", link)
	}

	client.AssertDatabaseHas("memberships", db.Values{"account_id": account.ID, "email": "petr@example.cz", "role": "read", "user_id": nil})
	submit(t, client.NewBrowser(), http.MethodPost, "/register", invitedSignUp("petr@example.cz", token)).AssertRedirect("/dashboard").AssertAuthenticated()
	client.AssertDatabaseHas("memberships", db.Values{"email": "petr@example.cz", "invite_token_hash": nil})
}

func TestInvitationsAreValidated(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	memberOf(client, owner, models.RoleOwner, "Moje firma")
	as := client.ActingAs(&owner)

	submit(t, as, http.MethodPost, "/settings/members", map[string]any{"email": "x", "role": "owner"}).AssertInvalid("email", "role")
	submit(t, as, http.MethodPost, "/settings/members", map[string]any{"email": owner.Email, "role": "write"}).AssertInvalid("email")
	client.AssertDatabaseCount("memberships", 1)
}

func TestTheOwnerChangesAndRemovesMembers(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	account := memberOf(client, owner, models.RoleOwner, "Moje firma")
	member := client.Create(factories.Invitation.For(&account).State(factories.Member(client.Create(factories.User), models.RoleWrite)))
	as := client.ActingAs(&owner)

	submit(t, as, http.MethodPut, "/settings/members/"+itoa(member.ID), map[string]any{"role": "accountant", "sections": []string{}}).
		AssertRedirect("/settings/members").AssertProp("members.1.role", "accountant")
	as.Delete("/settings/members/"+itoa(member.ID)).AssertRedirect("/settings/members").AssertFlash("toast.code", "MEMBER_REMOVED")

	client.AssertDatabaseMissing("memberships", db.Values{"id": member.ID})
	client.AssertDatabaseMissing("users", db.Values{"id": *member.UserID})
}

func TestARemovedMemberLosesTheLoginUnlessItHasAnotherAccount(t *testing.T) {
	client := tests.New(t, databaseSessions)
	owner := client.Create(factories.User)
	account := memberOf(client, owner, models.RoleOwner, "Moje firma")
	only := client.Create(factories.User)
	onlyMember := client.Create(factories.Invitation.For(&account).State(factories.Member(only, models.RoleWrite)))
	both := client.Create(factories.User)
	bothMember := client.Create(factories.Invitation.For(&account).State(factories.Member(both, models.RoleRead)))
	other := memberOf(client, both, models.RoleOwner, "Vlastní firma")
	otherContact := client.Create(factories.Contact.For(&other))
	onlyBrowser, bothBrowser := client.NewBrowser(), client.NewBrowser()
	logIn(t, onlyBrowser, only.Email)
	client.AssertDatabaseHas("sessions", db.Values{"user_id": only.ID})
	logIn(t, bothBrowser, both.Email)
	as := client.ActingAs(&owner)

	as.Delete("/settings/members/"+itoa(onlyMember.ID)).AssertRedirect("/settings/members").AssertFlash("toast.code", "MEMBER_REMOVED")
	as.Delete("/settings/members/"+itoa(bothMember.ID)).AssertRedirect("/settings/members").AssertFlash("toast.code", "MEMBER_REMOVED")

	client.AssertDatabaseMissing("users", db.Values{"id": only.ID})
	client.AssertDatabaseMissing("sessions", db.Values{"user_id": only.ID})
	onlyBrowser.Get("/invoices").AssertRedirect("/login")
	submit(t, client.NewBrowser().From("/login"), http.MethodPost, "/login", credentials(only.Email)).AssertInvalid("email")

	client.AssertDatabaseHas("users", db.Values{"id": both.ID})
	client.AssertDatabaseHas("sessions", db.Values{"user_id": both.ID})
	client.AssertDatabaseHas("memberships", db.Values{"account_id": other.ID, "user_id": both.ID, "role": "owner"})
	client.AssertDatabaseHas("contacts", db.Values{"id": otherContact.ID})
	bothBrowser.Get("/contacts/" + itoa(otherContact.ID)).AssertOK()
	client.AssertDatabaseHas("users", db.Values{"id": owner.ID})
}

func TestTheOwnerCannotBeChangedOrRemoved(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	account := memberOf(client, owner, models.RoleOwner, "Moje firma")
	own, err := model.Query[models.Membership]().WhereEq("account_id", account.ID).WhereEq("user_id", owner.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	assertErrorPage(submit(t, client.ActingAs(&owner), http.MethodPut, "/settings/members/"+itoa(own.ID), map[string]any{"role": "read"}), http.StatusNotFound)
	assertErrorPage(client.ActingAs(&owner).Delete("/settings/members/"+itoa(own.ID)), http.StatusNotFound)
	client.AssertDatabaseHas("memberships", db.Values{"id": own.ID, "role": "owner"})
}

func TestMembersOfAnotherAccountAreNotFound(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	memberOf(client, owner, models.RoleOwner, "Moje firma")
	foreign := client.Create(factories.Account)
	stranger := client.Create(factories.Invitation.For(&foreign))

	assertErrorPage(client.ActingAs(&owner).Delete("/settings/members/"+itoa(stranger.ID)), http.StatusNotFound)
	client.AssertDatabaseHas("memberships", db.Values{"id": stranger.ID})
	client.ActingAs(&owner).Get("/settings/members").AssertOK().AssertPropCount("members", 1)
}

func TestOnlyTheOwnerManagesMembers(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	account := memberOf(client, owner, models.RoleOwner, "Moje firma")
	writer := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(writer, models.RoleWrite)))

	assertErrorPage(client.ActingAs(&writer).Get("/settings/members"), http.StatusForbidden)
	assertErrorPage(submit(t, client.ActingAs(&writer), http.MethodPost, "/settings/members", map[string]any{"email": "x@example.cz", "role": "read"}), http.StatusForbidden)
	client.AssertDatabaseMissing("memberships", db.Values{"email": "x@example.cz"})
}

func TestTheMembersPageNamesEveryoneAndTheirTwoFactor(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	account := memberOf(client, owner, models.RoleOwner, "Moje firma")
	writer := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(writer, models.RoleWrite)))
	client.Create(factories.Invitation.For(&account), func(m *models.Membership) { m.Email = "pozvany@example.cz" })
	_, as := enableTwoFactor(t, client, owner)

	as.Get("/settings/members").AssertOK().AssertInertia("Members/Index").
		AssertProp("members.0.role", "owner").AssertProp("members.0.name", owner.Name).AssertProp("members.0.two_factor_enabled", true).
		AssertProp("members.1.name", writer.Name).AssertProp("members.1.pending", false).AssertProp("members.1.two_factor_enabled", false).
		AssertProp("members.2.email", "pozvany@example.cz").AssertProp("members.2.name", nil).AssertProp("members.2.pending", true).
		AssertProp("sections", []string{"invoices", "expenses", "reports"})
}

func TestMemberSectionsNeedInvoicesOrExpensesAndReportsNeedBoth(t *testing.T) {
	client, account := ownerClient(t)
	invite := func(email, role string, sections []string) *webtest.Response {
		return submit(t, client.From("/settings/members"), http.MethodPost, "/settings/members", map[string]any{"email": email, "role": role, "sections": sections})
	}

	invite("a@example.cz", "write", []string{"invoices", "reports"}).AssertInvalidMessage("sections", "The reports section needs both invoices and expenses")
	invite("a@example.cz", "read", []string{"expenses", "reports"}).AssertInvalid("sections")
	invite("a@example.cz", "read", []string{}).AssertInvalidMessage("sections", "A member needs the invoices or the expenses section")
	invite("a@example.cz", "write", []string{"contacts"}).AssertInvalid("sections.0")
	invite("a@example.cz", "read", []string{"reports", "expenses", "invoices"}).AssertRedirect("/settings/members")
	invite("b@example.cz", "accountant", []string{"invoices"}).AssertRedirect("/settings/members")

	client.AssertDatabaseHas("memberships", db.Values{"account_id": account.ID, "email": "a@example.cz", "sections": db.NewJSON([]string{"invoices", "expenses", "reports"})})
	client.AssertDatabaseHas("memberships", db.Values{"account_id": account.ID, "email": "b@example.cz", "sections": db.NewJSON([]string{})})
	client.AssertDatabaseMissing("memberships", db.Values{"account_id": account.ID, "role": "write"})

	m, err := model.Query[models.Membership]().WhereEq("email", "a@example.cz").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	submit(t, client.From("/settings/members"), http.MethodPut, "/settings/members/"+itoa(m.ID), map[string]any{"role": "write", "sections": []string{"reports", "invoices"}}).AssertInvalid("sections")
	submit(t, client, http.MethodPut, "/settings/members/"+itoa(m.ID), map[string]any{"role": "write", "sections": []string{"invoices"}}).AssertRedirect("/settings/members")
	client.AssertDatabaseHas("memberships", db.Values{"id": m.ID, "role": "write", "sections": db.NewJSON([]string{"invoices"})})
}

func TestTheInvitationLinkShowsTheAccountToAGuest(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account, func(a *models.Account) { a.Name = "Majitel s.r.o." })
	client.Create(factories.Invitation.For(&account), func(m *models.Membership) { m.Email = "novy@example.cz" })

	client.Get("/invitations/"+factories.InvitationToken).AssertOK().AssertInertia("Invitations/Show").
		AssertProp("invitation", map[string]any{"email": "novy@example.cz", "account_name": "Majitel s.r.o.", "has_login": false}).
		AssertProp("token", factories.InvitationToken).AssertProp("minPasswordLength", 10)
	assertErrorPage(client.Get("/invitations/forged"), http.StatusNotFound)

	submit(t, client, http.MethodPost, "/register", invitedSignUp("novy@example.cz", factories.InvitationToken)).AssertRedirect("/dashboard")
	assertErrorPage(client.NewBrowser().Get("/invitations/"+factories.InvitationToken), http.StatusNotFound)
}

func TestSomeoneWithALoginAcceptsTheEmailedInvitationAfterLoggingIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	memberOf(client, user, models.RoleOwner, "Moje firma")
	account := client.Create(factories.Account, func(a *models.Account) { a.Name = "Klient účetní" })
	invitation := client.Create(factories.Invitation.For(&account), func(m *models.Membership) { m.Email = user.Email; m.Role = models.RoleAccountant })

	client.Get("/invitations/"+factories.InvitationToken).AssertOK().AssertProp("invitation.has_login", true)
	accept := "/accepted-invitations/create?token=" + factories.InvitationToken
	client.Get(accept).AssertRedirect("/login")
	submit(t, client, http.MethodPost, "/login", credentials(user.Email)).AssertRedirect(accept)
	client.Get(accept).AssertOK().AssertInertia("AcceptedInvitations/Create").
		AssertProp("invitation.account_name", "Klient účetní").AssertProp("emailMatches", true)
	submit(t, client, http.MethodPost, "/accepted-invitations", map[string]any{"token": factories.InvitationToken}).
		AssertRedirect("/settings/accounts").AssertFlash("toast.code", "INVITATION_ACCEPTED")

	client.AssertDatabaseHas("memberships", db.Values{"id": invitation.ID, "user_id": user.ID})
	assertErrorPage(client.Get(accept), http.StatusNotFound)
}

func TestAnInvitationForAnotherEmailIsNotAccepted(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	memberOf(client, user, models.RoleOwner, "Moje firma")
	account := client.Create(factories.Account)
	invitation := client.Create(factories.Invitation.For(&account), func(m *models.Membership) { m.Email = "jiny@example.cz" })
	as := client.ActingAs(&user)

	as.Get("/accepted-invitations/create?token="+factories.InvitationToken).AssertOK().AssertProp("emailMatches", false)
	assertErrorPage(submit(t, as, http.MethodPost, "/accepted-invitations", map[string]any{"token": factories.InvitationToken}), http.StatusNotFound)
	client.AssertDatabaseHas("memberships", db.Values{"id": invitation.ID, "user_id": nil})
}

func TestCheckingAnInvitationEmailDoesNotInviteAMember(t *testing.T) {
	client, account := ownerClient(t)
	check := client.WithPrecognition().WithHeader("Precognition-Validate-Only", "email")
	check.PostJSON("/settings/members", map[string]string{"email": "invalid"}).AssertStatus(422).AssertInvalid("email").AssertValid("role")
	check.PostJSON("/settings/members", map[string]string{"email": "new@example.com", "role": "read"}).AssertSuccessfulPrecognition()
	client.AssertDatabaseMissing("memberships", db.Values{"account_id": account.ID, "email": "new@example.com"})
}
