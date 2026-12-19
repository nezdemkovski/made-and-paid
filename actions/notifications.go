package actions

import (
	"context"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/mails"
	"app/models"
	"app/services"
	"app/support/feeds"
	"app/support/notifications"
)

const digestHour = 7

type NotificationGroupSetting struct {
	Group models.NotificationGroup `json:"group"`
	Email bool                     `json:"email"`
}

type NotificationCategorySettings struct {
	Category models.NotificationCategory `json:"category"`
	Groups   []NotificationGroupSetting  `json:"groups"`
}

type NotificationSettingsView struct {
	Email      string                         `json:"email"`
	Categories []NotificationCategorySettings `json:"categories"`
}

type NotificationSettingForm struct {
	Group   models.NotificationGroup   `json:"group,omitempty"`
	Email   bool                       `json:"email,omitempty"`
	Changes []NotificationGroupSetting `json:"changes,omitempty"`
}

func (f *NotificationGroupSetting) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Group, rule.Required, rule.In(models.NotificationGroups...)))
}

func (f *NotificationSettingForm) Rules() validation.Rules {
	if f.Changes != nil {
		return validation.For(f, rule.Field(&f.Changes, rule.Min(1), rule.Max(len(models.NotificationGroups))))
	}
	return validation.For(f, rule.Field(&f.Group, rule.Required, rule.In(models.NotificationGroups...)))
}

func notificationSettingOf(ctx context.Context, m models.Membership) (models.NotificationSetting, error) {
	s, err := model.Query[models.NotificationSetting]().WhereEq("membership_id", m.ID).First(ctx)
	if db.IsNotFound(err) {
		return models.NotificationSetting{AccountID: m.AccountID, MembershipID: m.ID, EmailGroups: db.NewJSON([]models.NotificationGroup{})}, nil
	}
	return s, err
}

func NotificationSettingsOf(ctx context.Context, m models.Membership, email string) (NotificationSettingsView, error) {
	s, err := notificationSettingOf(ctx, m)
	if err != nil {
		return NotificationSettingsView{}, err
	}
	out := NotificationSettingsView{Email: email, Categories: []NotificationCategorySettings{}}
	for _, c := range models.NotificationCategoryGroups {
		groups := make([]NotificationGroupSetting, 0, len(c.Groups))
		for _, g := range c.Groups {
			if g == models.NotifyVatTurnover && !CurrentCapabilities(ctx).VATThreshold {
				continue
			}
			groups = append(groups, NotificationGroupSetting{Group: g, Email: slices.Contains(s.EmailGroups.V, g)})
		}
		out.Categories = append(out.Categories, NotificationCategorySettings{Category: c.Category, Groups: groups})
	}
	return out, nil
}

func SetNotificationGroups(ctx context.Context, m models.Membership, f NotificationSettingForm) error {
	s, err := notificationSettingOf(ctx, m)
	if err != nil {
		return err
	}
	enabled := make(map[models.NotificationGroup]bool)
	for _, g := range s.EmailGroups.V {
		enabled[g] = true
	}
	if f.Changes == nil {
		enabled[f.Group] = f.Email
	}
	for _, change := range f.Changes {
		enabled[change.Group] = change.Email
	}
	if enabled[models.NotifyVatTurnover] && !CurrentCapabilities(ctx).VATThreshold {
		return ErrCountryUnsupported
	}
	groups := []models.NotificationGroup{}
	for _, g := range models.NotificationGroups {
		if enabled[g] {
			groups = append(groups, g)
		}
	}
	s.EmailGroups = db.NewJSON(groups)
	if s.ID == 0 {
		return model.Create(ctx, &s)
	}
	return model.Save(ctx, &s)
}

type digestRecipient struct {
	SettingID    int64      `db:"id"`
	AccountID    int64      `db:"account_id"`
	LastDigestOn *date.Date `db:"last_digest_on"`
}

func SendNotificationDigests(ctx context.Context, on *date.Date) (int, error) {
	recipients, err := db.Select[digestRecipient](ctx, `select s.id, s.account_id, s.last_digest_on
		from notification_settings s join memberships m on m.id = s.membership_id
		where m.accepted_at is not null and jsonb_array_length(s.email_groups) > 0 order by s.id`)
	if err != nil {
		return 0, err
	}
	scans := map[int64]error{}
	return eachAccount(ctx, recipients, func(r digestRecipient) (int64, string) {
		return r.AccountID, fmt.Sprintf("notification digest %d", r.SettingID)
	},
		func(ctx context.Context, r digestRecipient) (int, error) {
			today := dayOf(ctx, on)
			early := on == nil && date.Now(ctx).In(models.AccountLocation(ctx)).Hour() < digestHour
			if early || r.LastDigestOn != nil && !r.LastDigestOn.Before(today) {
				return 0, nil
			}
			if _, done := scans[r.AccountID]; !done {
				scans[r.AccountID] = ScanTodos(ctx, r.AccountID, today)
			}
			if err := scans[r.AccountID]; err != nil {
				return 0, err
			}
			return sendSummary(ctx, fmt.Sprintf("notification-digest:%d", r.SettingID), func(ctx context.Context) (bool, error) {
				return sendPendingDigest(ctx, r, today)
			})
		})
}

func sendSummary(ctx context.Context, key string, send func(context.Context) (bool, error)) (int, error) {
	sent := 0
	_, err := cache.Use("database").Lock(key, 5*time.Minute).Run(ctx, func(ctx context.Context) error {
		ok, err := send(ctx)
		if ok && err == nil {
			sent++
		}
		return err
	})
	return sent, err
}

func sendPendingDigest(ctx context.Context, r digestRecipient, today date.Date) (bool, error) {
	type delivery struct {
		Language    *models.Language                    `db:"language"`
		Role        models.Role                         `db:"role"`
		Sections    db.JSON[[]models.Section]           `db:"sections"`
		EmailGroups db.JSON[[]models.NotificationGroup] `db:"email_groups"`
		Email       string                              `db:"email"`
	}
	d, err := db.SelectOne[delivery](ctx, `select m.role,m.sections,s.email_groups, u.email, p.language
		from notification_settings s join memberships m on m.id = s.membership_id join users u on u.id = m.user_id
		left join user_preferences p on p.user_id = u.id
		where s.id = ? and m.accepted_at is not null and jsonb_array_length(s.email_groups) > 0
		and (s.last_digest_on is null or s.last_digest_on < ?)`, r.SettingID, today)
	if db.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	ctx = models.WithMembership(ctx, models.Membership{AccountID: r.AccountID, Role: d.Role, Sections: d.Sections})
	locale := notificationLocale(ValueOr(d.Language, models.LanguageEnglish))
	sections, err := digestSections(ctx, r.AccountID, d.EmailGroups.V, today, locale)
	if err != nil {
		return false, err
	}
	record := func(ctx context.Context, _ time.Time) error {
		_, err := model.Query[models.NotificationSetting]().WhereEq("id", r.SettingID).Update(ctx, db.Values{"last_digest_on": today})
		return err
	}
	if len(sections) == 0 {
		return false, record(ctx, time.Time{})
	}
	account, err := model.Find[models.Account](ctx, r.AccountID)
	if err != nil {
		return false, err
	}
	return true, deliverOnce(ctx, db.Values{"notification_setting_id": r.SettingID, "period": today.String()}, func() error {
		return notifyByMail(ctx, d.Email, mails.NotificationDigest{Locale: locale.Tag(), Account: account.Name, Day: locale.Date(today.AddDays(-1)), Sections: sections})
	}, record)
}

func digestSections(ctx context.Context, accountID int64, groups []models.NotificationGroup, today date.Date, locale feeds.Locale) ([]notifications.Section, error) {
	location := models.AccountLocation(ctx)
	from := today.AddDays(-1).In(location)
	before, beforeID := today.In(location), int64(0)
	lines := map[models.NotificationGroup][]string{}
	for {
		query := todoQuery(ctx, accountID).WhereNull("t.resolved_at").WhereGe("t.created_at", from).
			WhereRaw("(t.created_at, t.id) < (?, ?)", before, beforeID)
		todos, err := todoViews(ctx, accountID, query)
		if err != nil {
			return nil, err
		}
		for _, todo := range todos {
			t := feedTodo(todo)
			if g, ok := notifications.GroupOf(t); ok && slices.Contains(groups, g) {
				lines[g] = append(lines[g], notifications.Describe(locale, t))
			}
		}
		if len(todos) < todosShown {
			break
		}
		last := todos[len(todos)-1]
		before, beforeID = last.CreatedAt, last.ID
	}
	for _, group := range lines {
		slices.Reverse(group)
	}
	if slices.Contains(groups, models.NotifyDealNextStepsDueToday) {
		type step struct {
			Deal string `db:"deal"`
			Name string `db:"name"`
		}
		steps, err := db.Select[step](ctx, `select d.name as deal, s.name from deal_next_steps s join deals d on d.id = s.deal_id
			where d.account_id = ? and d.status = ? and s.due_on = ? and s.completed_on is null order by s.id`, accountID, models.DealOpen, today)
		if err != nil {
			return nil, err
		}
		for _, s := range steps {
			lines[models.NotifyDealNextStepsDueToday] = append(lines[models.NotifyDealNextStepsDueToday], s.Deal+": "+s.Name)
		}
	}
	return notifications.Sections(locale, groups, lines), nil
}

type summaryRecipient struct {
	UserID    int64 `db:"user_id"`
	AccountID int64 `db:"account_id"`
}

func SendMonthlySummaries(ctx context.Context, on *date.Date) (int, error) {
	latest := date.Now(ctx).UTC().AddDate(0, 0, 1).Format("2006-01")
	if on != nil {
		latest = on.Format("2006-01")
	}
	recipients, err := db.Select[summaryRecipient](ctx, `select u.id as user_id, (select m.account_id from memberships m
			where m.user_id = u.id and m.accepted_at is not null order by m.id limit 1) as account_id
		from users u left join user_preferences p on p.user_id = u.id
		where coalesce(p.monthly_summary, true) and (p.last_monthly_summary is null or p.last_monthly_summary < ?)
		and exists (select 1 from memberships m where m.user_id = u.id and m.accepted_at is not null)
		order by u.id`, latest)
	if err != nil {
		return 0, err
	}
	return eachAccount(ctx, recipients, func(r summaryRecipient) (int64, string) {
		return r.AccountID, fmt.Sprintf("monthly summary of user %d", r.UserID)
	}, func(ctx context.Context, r summaryRecipient) (int, error) {
		return sendSummary(ctx, fmt.Sprintf("monthly-summary:%d", r.UserID), func(ctx context.Context) (bool, error) {
			return sendMonthlySummary(ctx, r.UserID, on)
		})
	})
}

func sendMonthlySummary(ctx context.Context, userID int64, on *date.Date) (bool, error) {
	u, err := model.Find[models.User](ctx, userID)
	if err != nil {
		return false, err
	}
	today := dayOf(ctx, on)
	month := today.Format("2006-01")
	start := time.Date(today.Year, today.Month, 1, 0, 0, 0, 0, models.AccountLocation(ctx))
	if !u.CreatedAt.Before(start) {
		return false, nil
	}
	p, err := PreferencesOf(ctx, u.ID)
	if err != nil || !p.MonthlySummary || p.LastMonthlySummary != nil && *p.LastMonthlySummary >= month {
		return false, err
	}
	memberships, err := model.Query[models.Membership]().With("account").Scope(models.AcceptedMemberships(u.ID)).OrderBy("id").Get(ctx)
	if err != nil || len(memberships) == 0 {
		return false, err
	}
	previous := start.AddDate(0, -1, 0)
	locale := notificationLocale(p.Language)
	accounts := []mails.AccountMonth{}
	for _, m := range memberships {
		accountCtx, err := EnterAccount(ctx, m)
		if err != nil {
			return false, err
		}
		seesReports, err := auth.Allows(accountCtx, &u, models.ViewSection(models.SectionReports))
		if err != nil {
			return false, err
		}
		if !seesReports {
			continue
		}
		if on == nil && models.Today(accountCtx).Format("2006-01") < month {
			return false, nil
		}
		currency := CountryCurrency(currentCountry(accountCtx))
		r, err := PeriodReportOf(accountCtx, m.AccountID, previous.Year(), models.PeriodMonths, int(previous.Month()),
			ReportOptions{Basis: models.ReportIssued, Vat: models.ReportWithoutVat})
		if err != nil {
			return false, err
		}
		accounts = append(accounts, mails.AccountMonth{
			Name: m.Account.Name, Income: locale.Money(r.Totals.Income, currency), Expenses: locale.Money(r.Totals.Expenses, currency),
			Result: locale.Money(r.Totals.Result, currency),
		})
	}
	record := func(ctx context.Context, _ time.Time) error {
		return model.Update(ctx, &p, db.Values{"last_monthly_summary": month})
	}
	if len(accounts) == 0 {
		return false, record(ctx, time.Time{})
	}
	period := locale.Text(fmt.Sprintf("%s %d", months[previous.Month()-1], previous.Year()), previous.Format("January 2006"), fmt.Sprintf("%s %d", germanMonths[previous.Month()-1], previous.Year()))
	return true, deliverOnce(ctx, db.Values{"user_id": u.ID, "period": month}, func() error {
		return notifyByMail(ctx, u.Email, mails.MonthlySummary{Locale: locale.Tag(), Period: period, Accounts: accounts})
	}, record)
}

func SendInvitationEmail(ctx context.Context, accountID int64, to, token string) error {
	account, err := model.Find[models.Account](ctx, accountID)
	if err != nil {
		return err
	}
	locale, err := recipientLocale(ctx, to)
	if err != nil {
		return err
	}
	return notifyByMail(ctx, to, mails.Invitation{Locale: locale.Tag(), Account: account.Name, Token: token})
}

func recipientLocale(ctx context.Context, email string) (feeds.Locale, error) {
	language, err := db.SelectOne[models.Language](ctx, `select p.language from users u
		join user_preferences p on p.user_id = u.id where u.email = ?`, email)
	if db.IsNotFound(err) {
		return feeds.English, nil
	}
	return notificationLocale(language), err
}

var months = []string{"leden", "únor", "březen", "duben", "květen", "červen", "červenec", "srpen", "září", "říjen", "listopad", "prosinec"}

var germanMonths = []string{"Januar", "Februar", "März", "April", "Mai", "Juni", "Juli", "August", "September", "Oktober", "November", "Dezember"}

func notifyByMail(ctx context.Context, to string, m mail.Mailable) error {
	if config.From(ctx).Mail.Mailer == SmtpMailer && services.From(ctx).Smtp == nil {
		return errSmtpNotConfigured
	}
	return mail.To(mail.Addr(to)).Send(ctx, m)
}
