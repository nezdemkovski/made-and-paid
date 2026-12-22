package feature_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

type notificationSettings struct {
	Email      string `json:"email"`
	Categories []struct {
		Category string `json:"category"`
		Groups   []struct {
			Group string `json:"group"`
			Email bool   `json:"email"`
		} `json:"groups"`
	} `json:"categories"`
}

func (s notificationSettings) enabled() []string {
	out := []string{}
	for _, c := range s.Categories {
		for _, g := range c.Groups {
			if g.Email {
				out = append(out, g.Group)
			}
		}
	}
	return out
}

func notificationSettingsOf(client *laraveltest.Client) notificationSettings {
	return client.Get("/settings/notifications").AssertOK().AssertInertia("NotificationSettings/Show").Prop[notificationSettings]("settings")
}

func notify(t *testing.T, client *laraveltest.Client, group string, email bool) {
	t.Helper()
	submit(t, client, http.MethodPut, "/settings/notifications", map[string]any{"group": group, "email": email}).
		AssertRedirect("/settings/notifications").AssertFlash("toast.code", "NOTIFICATION_SETTINGS_SAVED")
}

func digests(emails *mailtest.Fake) []mailtest.Email[mails.NotificationDigest] {
	return emails.Sent[mails.NotificationDigest]()
}

func monthlySummaries(emails *mailtest.Fake) []mailtest.Email[mails.MonthlySummary] {
	return emails.Sent[mails.MonthlySummary]()
}

func userOf(t *testing.T, client *laraveltest.Client) models.User {
	t.Helper()
	user := client.Get("/settings/notifications").AssertOK().Prop[struct {
		ID    int64  `json:"id"`
		Email string `json:"email"`
	}]("auth.user")
	return models.User{ID: user.ID, Email: user.Email}
}

func TestEachMemberChoosesTheNotificationGroupsOfTheMorningSummary(t *testing.T) {
	client, account := ownerClient(t)
	settings := notificationSettingsOf(client)
	if settings.Email != userOf(t, client).Email || len(settings.enabled()) != 0 {
		t.Fatalf("settings %+v", settings)
	}
	categories := make(map[string]string)
	for _, category := range settings.Categories {
		for _, group := range category.Groups {
			categories[group.Group] = category.Category
		}
	}
	if categories["unpaired_payments_incoming"] != "unpaired_payments" || categories["expense_due_date_reminder"] != "reminders" {
		t.Fatalf("notification categories %v", categories)
	}

	notify(t, client, "expense_due_date_reminder", true)
	notify(t, client, "unpaired_payments_incoming", true)
	notify(t, client, "inbox", false)
	if got := notificationSettingsOf(client).enabled(); strings.Join(got, ",") != "unpaired_payments_incoming,expense_due_date_reminder" {
		t.Fatalf("enabled %v", got)
	}
	notify(t, client, "unpaired_payments_incoming", false)

	submit(t, client.From("/settings/notifications").WithoutRedirects(), http.MethodPut, "/settings/notifications", map[string]any{"group": "unknown", "email": true}).
		AssertRedirectBackWithErrors("group")

	reader := joined(client, account, models.RoleRead)
	notify(t, reader, "inbox", true)
	if got := notificationSettingsOf(reader).enabled(); strings.Join(got, ",") != "inbox" {
		t.Fatalf("reader's %v", got)
	}
	other := stranger(client)
	notify(t, other, "emails", true)
	if got := notificationSettingsOf(client).enabled(); strings.Join(got, ",") != "expense_due_date_reminder" {
		t.Fatalf("the owner's settings changed to %v", got)
	}
}

func moment(t *testing.T, s string) time.Time {
	t.Helper()
	v, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func digest(client *laraveltest.Client, now time.Time) {
	client.TravelTo(now)
	client.Command("notifications:send-digests").AssertSuccessful()
}

func TestTheMorningSummaryListsYesterdaysNotificationsOfTheEnabledGroups(t *testing.T) {
	client, _ := ownerClient(t)
	preferCzechNotices(t, client)
	emails := mailtest.New(client)
	owner := userOf(t, client)
	notify(t, client, "expense_due_date_reminder", true)
	client.TravelTo(moment(t, "2026-12-02T10:00:00Z"))
	supplier := asseco(t, client)
	expense := record(t, client, expenseForm(supplier.ID, map[string]any{"issued_on": "2026-11-23", "due_on": "2026-12-05"}))
	client.Command("todos:scan").AssertSuccessful()

	digest(client, moment(t, "2026-12-03T05:00:00Z"))
	if len(digests(emails)) != 0 {
		t.Fatal("the summary went out before seven")
	}
	digest(client, moment(t, "2026-12-03T07:00:00Z"))
	sent := digests(emails)
	if len(sent) != 1 {
		t.Fatalf("%d summaries", len(sent))
	}
	text := strings.ReplaceAll(sent[0].Text, " ", " ")
	for _, want := range []string{
		"tady je souhrn upozornění z účtu Moje firma za 02. 12. 2026.\n\nSplatnost nákladu (1)\n- ", "\n\nVšechna upozornění: ",
		"- " + *expense.Number + ", Asseco Central Europe, a.s., ", "splatnost 05. 12. 2026", "/todos", "/settings/notifications",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in\n%s", want, text)
		}
	}
	if sent[0].Subject != "Souhrn upozornění – Moje firma" || !sent[0].HasTo(owner.Email) {
		t.Fatalf("summary %q to %+v", sent[0].Subject, sent[0].To)
	}

	digest(client, moment(t, "2026-12-03T12:00:00Z"))
	digest(client, moment(t, "2026-12-04T07:00:00Z"))
	if got := len(digests(emails)); got != 1 {
		t.Fatalf("%d summaries; the same day twice, or a day without new notifications", got)
	}
}

func TestTheMorningSummaryKeepsRemindersAcrossPagesOfUnrelatedTodos(t *testing.T) {
	client, account := ownerClient(t)
	emails := mailtest.New(client)
	notify(t, client, "expense_due_date_reminder", true)
	now := moment(t, "2026-12-02T10:00:00Z")
	client.TravelTo(now)
	supplier := asseco(t, client)
	reminder := func() string {
		expense := record(t, client, expenseForm(supplier.ID, map[string]any{"issued_on": "2026-11-23", "due_on": "2026-12-05"}))
		client.Command("todos:scan").AssertSuccessful()
		return *expense.Number
	}
	first := reminder()
	rows := make([]db.Values, 300)
	for i := range rows {
		rows[i] = db.Values{
			"account_id": account.ID, "kind": models.TodoRecurringExpense, "category": models.TodosOthers,
			"key": "recurring-expense:" + itoa(int64(i)), "created_at": now, "updated_at": now,
		}
	}
	if err := db.Table("todos").Insert(client.Context(), rows...); err != nil {
		t.Fatal(err)
	}
	last := reminder()

	digest(client, moment(t, "2026-12-03T08:00:00Z"))
	sent := digests(emails)
	if len(sent) != 1 {
		t.Fatalf("%d summaries", len(sent))
	}
	sections := sent[0].Mailable.Sections
	if len(sections) != 1 || sections[0].Group != models.NotifyExpenseDueDateReminder || len(sections[0].Lines) != 2 {
		t.Fatalf("expected only the two reminders, got %+v", sections)
	}
	if !strings.HasPrefix(sections[0].Lines[0], first+",") || !strings.HasPrefix(sections[0].Lines[1], last+",") {
		t.Fatalf("expected both reminders in order, got %v", sections[0].Lines)
	}
}

func TestTheMorningSummarySkipsGroupsTurnedOff(t *testing.T) {
	client, account := ownerClient(t)
	emails := mailtest.New(client)
	notify(t, client, "invoice_overdue", true)
	client.TravelTo(moment(t, "2026-12-02T10:00:00Z"))
	supplier := asseco(t, client)
	record(t, client, expenseForm(supplier.ID, map[string]any{"issued_on": "2026-11-23", "due_on": "2026-12-05"}))
	client.Command("todos:scan").AssertSuccessful()

	digest(client, moment(t, "2026-12-03T08:00:00Z"))
	if got := len(digests(emails)); got != 0 {
		t.Fatalf("%d summaries without an enabled group's notification", got)
	}
	client.AssertDatabaseHas("notification_settings", db.Values{"account_id": account.ID, "last_digest_on": "2026-12-03"})
}

func TestFailedSummariesAreRetriedOnceEvenWhenSweepsOverlap(t *testing.T) {
	for _, command := range []string{"notifications:send-digests", "notifications:send-monthly-summaries"} {
		t.Run(command, func(t *testing.T) {
			client := tests.New(t, laraveltest.Env(map[string]string{"MAIL_MAILER": "resend", "RESEND_API_KEY": "test"}))
			client.TravelTo(moment(t, "2026-12-31T10:00:00Z"))
			user := client.Create(factories.User)
			account := memberOf(client, user, models.RoleOwner, "Moje firma")
			client = client.ActingAs(&user)
			provider := httpclienttest.New(client).Respond("api.resend.com/emails", httpclienttest.NewSequence(
				httpclienttest.Status(http.StatusServiceUnavailable),
				httpclienttest.AnswerFunc(func(*httpclienttest.Request) httpclienttest.Answer {
					client.Command(command).AssertSuccessful()
					return httpclienttest.Status(http.StatusOK)
				}),
			))
			if command == "notifications:send-digests" {
				notify(t, client, "expense_due_date_reminder", true)
				record(t, client, expenseForm(asseco(t, client).ID, map[string]any{"issued_on": "2026-12-31", "due_on": "2027-01-03"}))
				client.Command("todos:scan").AssertSuccessful()
			}

			client.TravelTo(moment(t, "2027-01-01T08:00:00Z"))
			client.Command(command).AssertFailed()
			if command == "notifications:send-digests" {
				client.AssertDatabaseHas("notification_settings", db.Values{"account_id": account.ID, "last_digest_on": nil})
			} else {
				client.AssertDatabaseHas("user_preferences", db.Values{"user_id": user.ID, "last_monthly_summary": nil})
			}
			client.Travel(time.Hour)
			client.Command(command).AssertSuccessful()
			provider.AssertSentCount(2)
			client.Travel(time.Hour)
			client.Command(command).AssertSuccessful()
			provider.AssertSentCount(2)
		})
	}
}

func TestTheMorningSummaryListsTodaysNextStepsOfOpenDeals(t *testing.T) {
	client, account := ownerClient(t)
	preferCzechNotices(t, client)
	emails := mailtest.New(client)
	notify(t, client, "deal_next_steps_due_today", true)
	client.TravelTo(moment(t, "2026-12-02T10:00:00Z"))
	buyer := dealContact(client, account, "Asseco")
	deal := openDeal(t, client, map[string]any{"contact_id": buyer.ID, "name": "Nový web", "deal_flow_id": newDealFlow(t, client, "Typ 1")})
	submit(t, client, http.MethodPost, "/deals/"+itoa(deal.ID)+"/next-steps", map[string]any{"name": "Poslat nabídku", "due_on": "2026-12-03"}).AssertOK()

	digest(client, moment(t, "2026-12-03T08:00:00Z"))
	sent := digests(emails)
	if len(sent) != 1 || !strings.Contains(sent[0].Text, "Další krok obchodního případu (1)\n- Nový web: Poslat nabídku") {
		t.Fatalf("summaries %+v", sent)
	}
}

func TestTheMonthlySummaryReportsLastMonthOfEveryAccountTheUserSeesReportsOf(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(moment(t, "2026-12-01T09:00:00Z"))
	user := client.Create(factories.User)
	account := memberOf(client, user, models.RoleOwner, "Moje firma")
	client = client.ActingAs(&user)
	preferCzechNotices(t, client)
	emails := mailtest.New(client)
	owner := userOf(t, client)
	buyer := asseco(t, client)
	issue(t, client, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-12-10"}))
	clerk := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(clerk, models.RoleWrite)).State(onlySections(models.SectionInvoices)))

	client.TravelTo(moment(t, "2027-01-01T09:00:00Z"))
	client.Command("notifications:send-monthly-summaries").AssertSuccessful()
	client.AssertDatabaseHas("user_preferences", db.Values{"user_id": clerk.ID, "last_monthly_summary": "2027-01"})
	sent := monthlySummaries(emails)
	if len(sent) != 1 || sent[0].Subject != "Měsíční souhrn za prosinec 2026" || !sent[0].HasTo(owner.Email) || sent[0].HasTo(clerk.Email) {
		t.Fatalf("summaries %+v", sent)
	}
	text := strings.ReplaceAll(sent[0].Text, " ", " ")
	for _, want := range []string{"tady je váš přehled za prosinec 2026.\n\nMoje firma\n- Vystaveno: ", "\n\nStatistiky: ", " Kč\n- Náklady: 0,00 Kč\n- Výsledek: ", "/reports", "/settings/user#user-personal"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in\n%s", want, text)
		}
	}

	client.Command("notifications:send-monthly-summaries").AssertSuccessful()
	if got := len(monthlySummaries(emails)); got != 1 {
		t.Fatalf("%d monthly summaries in one month", got)
	}
}

func TestMonthlySummaryWaitsForEveryIncludedCompanyToCloseTheMonth(t *testing.T) {
	for _, tc := range []struct{ first, second string }{
		{"CZ", "US"},
		{"US", "CZ"},
	} {
		t.Run(tc.first+"-"+tc.second, func(t *testing.T) {
			client := tests.New(t)
			client.TravelTo(moment(t, "2026-12-15T12:00:00Z"))
			user := client.Create(factories.User)
			var american models.Account
			for _, country := range []string{tc.first, tc.second} {
				account := memberOf(client, user, models.RoleOwner, country)
				if country == "US" {
					american = account
					companyIn(t, client, account, country)
				}
			}
			emails := mailtest.New(client)
			client.TravelTo(moment(t, "2026-12-31T23:00:00Z"))
			client.Command("notifications:send-monthly-summaries").AssertSuccessful()
			emails.AssertNothingSent()
			client.AssertDatabaseMissing("user_preferences", db.Values{"user_id": user.ID, "last_monthly_summary": "2027-01"})

			client.TravelTo(moment(t, "2027-01-01T05:30:00Z"))
			logIn(t, client, user.Email)
			submit(t, client.From("/settings/accounts"), http.MethodPut, "/settings/current-account", map[string]any{"account_id": american.ID}).
				AssertRedirect("/settings/accounts").AssertProp("account.country", "US").AssertProp("today", "2026-12-31")
			buyer := addContact(t, client, map[string]any{"name": "Buyer", "country": "US"})
			issue(t, client, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-12-31", "currency": "USD", "lines": []any{line("Design", "1", "125.50", "0")}}))

			client.TravelTo(moment(t, "2027-01-01T06:00:00Z"))
			client.Command("notifications:send-monthly-summaries").AssertSuccessful()
			client.Command("notifications:send-monthly-summaries").AssertSuccessful()
			sent := monthlySummaries(emails)
			if len(sent) != 1 || !strings.Contains(sent[0].Text, "US$125.50") {
				t.Fatalf("summaries %+v", sent)
			}
		})
	}
}

func TestTheMonthlySummaryCanBeTurnedOff(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(moment(t, "2026-12-01T09:00:00Z"))
	user := client.Create(factories.User)
	memberOf(client, user, models.RoleOwner, "Moje firma")
	client = client.ActingAs(&user)
	emails := mailtest.New(client)
	submit(t, client, http.MethodPut, "/settings/user/profile", map[string]any{"name": "Jana", "monthly_summary": false}).
		AssertRedirect("/settings/user")

	client.TravelTo(moment(t, "2027-01-01T09:00:00Z"))
	client.Command("notifications:send-monthly-summaries").AssertSuccessful()
	if got := len(monthlySummaries(emails)); got != 0 {
		t.Fatalf("%d monthly summaries after turning them off", got)
	}
}

func TestTheMonthlySummarySweepLeavesAUserWhoJoinedThisMonthUntouched(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(moment(t, "2027-01-15T09:00:00Z"))
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	memberOf(client, user, models.RoleOwner, "Moje firma")

	client.Command("notifications:send-monthly-summaries").AssertSuccessful()
	if got := len(monthlySummaries(emails)); got != 0 {
		t.Fatalf("%d monthly summaries for a user of this month", got)
	}
	client.AssertDatabaseMissing("user_preferences", db.Values{"user_id": user.ID})
}

func TestAnInvitedMemberGetsAnEmailWithTheSignUpLink(t *testing.T) {
	client, _ := ownerClient(t)
	emails := mailtest.New(client)

	res := submit(t, client, http.MethodPost, "/settings/members", map[string]any{"email": "Jana@Example.com", "role": "write"}).
		AssertRedirect("/settings/members").AssertFlash("invitation.emailed", true)
	token := res.Flash[string]("invitation.token")
	emails.AssertSent(func(m mails.Invitation, e *mail.Email) bool {
		return e.HasTo("jana@example.com") && e.Subject == "Invitation to Moje firma" &&
			strings.Contains(e.Text, "You’ve been invited to join Moje firma") && strings.Contains(e.Text, "/invitations/"+token)
	})
}

func TestNotificationChangesSaveTogetherAndPreserveUnchangedGroups(t *testing.T) {
	client, _ := ownerClient(t)
	notify(t, client, "inbox", true)
	notify(t, client, "unpaired_payments_incoming", true)
	path := "/settings/notifications"
	changes := []map[string]any{
		{"group": "inbox", "email": false},
		{"group": "expense_due_date_reminder", "email": true},
	}
	submit(t, client, http.MethodPut, path, map[string]any{"changes": changes}).AssertRedirect(path).AssertFlash("toast.code", "NOTIFICATION_SETTINGS_SAVED")
	if got := strings.Join(notificationSettingsOf(client).enabled(), ","); got != "unpaired_payments_incoming,expense_due_date_reminder" {
		t.Fatalf("enabled %s", got)
	}
	changes[0]["email"] = true
	changes[1]["group"] = "unknown"
	submit(t, client.From(path).WithoutRedirects(), http.MethodPut, path, map[string]any{"changes": changes}).AssertRedirectBackWithErrors("changes.1.group")
	if got := strings.Join(notificationSettingsOf(client).enabled(), ","); got != "unpaired_payments_incoming,expense_due_date_reminder" {
		t.Fatalf("partially saved invalid changes %s", got)
	}
}

func TestAcceptedSummariesResumeRecordingAfterDatabaseFailure(t *testing.T) {
	for _, tc := range []struct{ command, table, column, period string }{
		{"notifications:send-digests", "notification_settings", "last_digest_on", "2027-01-01"},
		{"notifications:send-monthly-summaries", "user_preferences", "last_monthly_summary", "2027-01"},
	} {
		t.Run(tc.command, func(t *testing.T) {
			client := tests.New(t)
			client.TravelTo(moment(t, "2026-12-31T10:00:00Z"))
			user := client.Create(factories.User)
			memberOf(client, user, models.RoleOwner, "Moje firma")
			client = client.ActingAs(&user)
			if tc.command == "notifications:send-digests" {
				notify(t, client, "expense_due_date_reminder", true)
				record(t, client, expenseForm(asseco(t, client).ID, map[string]any{"issued_on": "2026-12-31", "due_on": "2027-01-03"}))
				client.Command("todos:scan").AssertSuccessful()
			}
			emails := mailtest.New(client)
			client.TravelTo(moment(t, "2027-01-01T08:00:00Z"))
			restore := rejectDeliveryUpdate(t, client, tc.table, tc.column)
			client.Command(tc.command).AssertFailed()
			count := func() int { return len(digests(emails)) + len(monthlySummaries(emails)) }
			if count() != 1 {
				t.Fatal("expected an accepted summary before the database error")
			}
			restore()
			client.Travel(time.Hour)
			client.Command(tc.command).AssertSuccessful()
			if count() != 1 {
				t.Fatalf("accepted %d copies", count())
			}
			client.AssertDatabaseHas(tc.table, db.Values{tc.column: tc.period})
		})
	}
}

func TestForeignCompanyUsesEnglishNoticesFeedsAndReportSheets(t *testing.T) {
	guest := tests.New(t)
	guest.TravelTo(moment(t, "2026-12-02T10:00:00Z"))
	user := guest.Create(factories.User)
	account := memberOf(guest, user, models.RoleOwner, "Moje firma")
	client := guest.ActingAs(&user)
	companyIn(t, client, account, "DE")
	emails := mailtest.New(client)
	submit(t, client, http.MethodPost, "/settings/members", map[string]any{"email": "alex@example.com", "role": "write"}).AssertFlash("invitation.emailed", true)
	emails.AssertSent(func(_ mails.Invitation, e *mail.Email) bool {
		return strings.Contains(e.Subject, "Invitation") && strings.Contains(e.Text, "/invitations/")
	})
	notify(t, client, "expense_due_date_reminder", true)
	buyer := addContact(t, client, map[string]any{"name": "Supplier", "type": "supplier"})
	record(t, client, expenseForm(buyer.ID, map[string]any{"issued_on": "2026-12-02", "due_on": "2026-12-05", "currency": "EUR", "lines": []any{line("Design", "1", "120", "0")}}))
	client.Command("todos:scan").AssertSuccessful()
	links := feedsOf(t, client)
	assertContains(t, readFeed(t, guest, links.Events), "<language>en</language>", "Supplier", "€120.00")
	assertContains(t, readFeed(t, guest, links.Todos), "<language>en</language>", "is due", "€120.00")
	sheet := zipped(t, client.Get("/reports/sheet?year=2026").AssertOK().Body)
	assertContains(t, sheet["xl/worksheets/sheet1.xml"], "Revenue", "December 2026", "Total")
	digest(client, moment(t, "2026-12-03T08:00:00Z"))
	emails.AssertSent(func(_ mails.NotificationDigest, e *mail.Email) bool {
		return strings.Contains(e.Subject, "Notifications") && strings.Contains(e.Text, "Expense due") && strings.Contains(e.Text, "€120.00")
	})
	client.TravelTo(moment(t, "2027-01-01T09:00:00Z"))
	client.Command("notifications:send-monthly-summaries").AssertSuccessful()
	emails.AssertSent(func(_ mails.MonthlySummary, e *mail.Email) bool {
		return strings.Contains(e.Subject, "December 2026") && strings.Contains(e.Text, "Expenses") && strings.Contains(e.Text, "€120.00")
	})
}

func preferCzechNotices(t *testing.T, client *laraveltest.Client) {
	t.Helper()
	submit(t, client.From("/settings/interface"), http.MethodPut, "/settings/interface", map[string]any{"app_theme": "auto", "language": "cs"}).AssertRedirect("/settings/interface")
}

func TestEachMemberReadsFeedsAndDigestsInTheirOwnLanguage(t *testing.T) {
	client, guest, account := ownerAndGuest(t)
	companyIn(t, client, account, "DE")
	emails := mailtest.New(client)
	client.TravelTo(moment(t, "2026-12-02T10:00:00Z"))
	reader := joined(client, account, models.RoleAccountant)
	preferCzechNotices(t, reader)
	german := joined(client, account, models.RoleAccountant)
	submit(t, german.From("/settings/interface"), http.MethodPut, "/settings/interface", map[string]any{"language": "de"}).AssertRedirect("/settings/interface")
	notify(t, reader, "expense_due_date_reminder", true)
	notify(t, german, "expense_due_date_reminder", true)
	notify(t, client, "expense_due_date_reminder", true)
	supplier := addContact(t, client, map[string]any{"name": "Supplier", "type": "supplier"})
	record(t, client, expenseForm(supplier.ID, map[string]any{"issued_on": "2026-12-02", "due_on": "2026-12-05", "currency": "EUR", "lines": []any{line("Design", "1", "120", "0")}}))
	client.Command("todos:scan").AssertSuccessful()
	digest(client, moment(t, "2026-12-03T08:00:00Z"))
	for _, tc := range []struct {
		member              *laraveltest.Client
		lang, subject, line string
	}{
		{reader, "cs", "Souhrn upozornění", "Splatnost nákladu"},
		{client, "en", "Notifications", "Expense due"},
		{german, "de", "Benachrichtigungen", ", Supplier, 120,00\u00a0€, fällig am 05.12.2026\n"},
	} {
		links := feedsOf(t, tc.member)
		for _, link := range []string{links.Events, links.Todos} {
			assertContains(t, readFeed(t, guest, link), "<language>"+tc.lang+"</language>", "Supplier")
		}
		email := userOf(t, tc.member).Email
		emails.AssertSent(func(_ mails.NotificationDigest, e *mail.Email) bool {
			return e.HasTo(email) && strings.HasPrefix(e.Subject, tc.subject) && strings.Contains(e.Text, tc.line)
		})
	}
}
