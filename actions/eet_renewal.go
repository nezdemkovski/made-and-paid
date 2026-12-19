package actions

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/mails"
	"app/models"
	"app/services"
	"app/support/caeet"
	"app/support/eet"
	"app/support/feeds"
)

const (
	eetRenewalLeadDays    = 30
	eetRenewalWarningDays = 20
	eetRenewalRetry       = 24 * time.Hour
)

type EetCertificateWarning struct {
	ExpiresAt time.Time `json:"expires_at"`
	Reason    *string   `json:"reason"`
}

func EetCertificateWarningOf(ctx context.Context, accountID int64) (*EetCertificateWarning, error) {
	s, err := EetSettingsOf(ctx, accountID)
	if err != nil || s == nil || s.RenewalWarnedAt == nil {
		return nil, err
	}
	return &EetCertificateWarning{ExpiresAt: s.CertificateExpiresAt, Reason: s.RenewalError}, nil
}

func RenewEetCertificates(ctx context.Context) (int, error) {
	due := date.Now(ctx).AddDate(0, 0, eetRenewalLeadDays)
	ids, err := model.Query[models.EetSettings]().WhereEq("playground", false).
		WhereRaw("(renewal_request_id is not null or renewal_ack_id is not null or certificate_expires_at < ?)", due).OrderBy("account_id").Pluck[int64](ctx, "account_id")
	if err != nil {
		return 0, err
	}
	return eachAccount(ctx, ids, func(id int64) (int64, string) { return id, fmt.Sprintf("eet certificate of account %d", id) },
		func(ctx context.Context, id int64) (int, error) { return renewEetCertificate(ctx, id) })
}

func renewEetCertificate(ctx context.Context, accountID int64) (int, error) {
	if CurrentCapabilities(ctx).Fiscalization != FiscalizationEET {
		return 0, nil
	}
	s, err := EetSettingsOf(ctx, accountID)
	if err != nil || s == nil || s.Playground {
		return 0, err
	}
	now := date.Now(ctx)
	if s.RenewalPollAt != nil && s.RenewalPollAt.After(now) {
		return 0, nil
	}
	renewed, err := advanceEetRenewal(ctx, *s, now)
	switch {
	case s.RenewalAckID != nil:
		return 0, err
	case errors.Is(err, caeet.ErrRefused), errors.Is(err, caeet.ErrCertificate):
		if _, err := model.Query[models.EetSettings]().WhereEq("id", s.ID).Update(ctx, db.Values{
			"renewal_request_id": nil, "renewal_poll_at": nil, "renewal_error": err.Error(), "renewal_failed_at": now,
		}); err != nil {
			return 0, err
		}
	case err != nil:
		return 0, err
	case renewed:
		return 1, nil
	}
	return 0, warnAboutEetCertificate(ctx, accountID, now)
}

func advanceEetRenewal(ctx context.Context, s models.EetSettings, now time.Time) (bool, error) {
	ca := services.From(ctx).CaEet
	password := ""
	if s.CertificatePassword != nil {
		password = s.CertificatePassword.Value
	}
	creds := caeet.Credentials{Certificate: s.Certificate.Value, Password: password, Production: !s.Playground, At: now}
	if s.RenewalAckID != nil {
		id := *s.RenewalAckID
		status, err := ca.Status(ctx, creds, id)
		if err != nil {
			return false, err
		}
		switch status.State {
		case caeet.Finished:
			return false, clearEetAcknowledgement(ctx, s.ID, id)
		case caeet.Delivering:
			return false, acknowledgeEetCertificate(ctx, s, creds, id)
		default:
			return false, fmt.Errorf("unexpected CA EET state %q after download", status.State)
		}
	}
	id := ValueOr(s.RenewalRequestID, "")
	if id == "" {
		if s.RenewalFailedAt != nil && now.Sub(*s.RenewalFailedAt) < eetRenewalRetry {
			return false, nil
		}
		if !s.CertificateExpiresAt.After(now) {
			return false, fmt.Errorf("%w: it expired on %s", caeet.ErrCertificate, s.CertificateExpiresAt.Format(time.DateOnly))
		}
		open, err := ca.NotFinished(ctx, creds)
		if err != nil {
			return false, err
		}
		if len(open) > 0 {
			id = open[0]
		} else if id, err = ca.Renew(ctx, creds); err != nil {
			return false, err
		}
		if _, err := model.Query[models.EetSettings]().WhereEq("id", s.ID).Update(ctx, db.Values{"renewal_request_id": id, "renewal_poll_at": nil}); err != nil {
			return false, err
		}
	}
	status, err := ca.Status(ctx, creds, id)
	if err != nil {
		return false, err
	}
	switch status.State {
	case caeet.Issued, caeet.Delivering:
		return true, claimEetCertificate(ctx, s, creds, id)
	case caeet.Rejected:
		return false, fmt.Errorf("%w: %s", caeet.ErrRefused, status.RejectedReason)
	case caeet.Finished:
		_, err := model.Query[models.EetSettings]().WhereEq("id", s.ID).Update(ctx, db.Values{"renewal_request_id": nil, "renewal_poll_at": nil})
		return false, err
	}
	_, err = model.Query[models.EetSettings]().WhereEq("id", s.ID).Update(ctx, db.Values{"renewal_poll_at": now.Add(status.PollAfter)})
	return false, err
}

func claimEetCertificate(ctx context.Context, s models.EetSettings, creds caeet.Credentials, id string) error {
	issued, err := services.From(ctx).CaEet.Claim(ctx, creds, id)
	if err != nil {
		return err
	}
	cert, err := services.From(ctx).Eet.Inspect(eet.Credentials{Certificate: issued.PKCS12, Password: issued.Password})
	if err != nil {
		return fmt.Errorf("%w: the issued certificate does not open: %w", caeet.ErrRefused, err)
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		stored, err := model.Query[models.EetSettings]().WhereEq("id", s.ID).WhereEq("renewal_request_id", id).
			WhereEq("playground", false).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if err := model.Update(ctx, &stored, db.Values{
			"renewal_ack_id": id,
			"certificate":    issued.PKCS12, "certificate_password": issued.Password, "certificate_subject": cert.Subject,
			"certificate_expires_at": cert.ExpiresAt, "renewal_request_id": nil, "renewal_poll_at": nil, "renewal_error": nil,
			"renewal_failed_at": nil, "renewal_warned_at": nil,
		}); err != nil {
			return err
		}
		expires := cert.ExpiresAt.Format(time.DateOnly)
		if err := LogEvent(ctx, s.AccountID, models.EventEetCertificateRenewed, EventRefs{Detail: &expires}); err != nil {
			return err
		}
		return queueWaitingEetSales(ctx, s.AccountID)
	})
	if err != nil {
		return err
	}
	return acknowledgeEetCertificate(ctx, s, creds, id)
}

func acknowledgeEetCertificate(ctx context.Context, s models.EetSettings, creds caeet.Credentials, id string) error {
	if err := services.From(ctx).CaEet.Ack(ctx, creds, id); err != nil {
		return fmt.Errorf("acknowledge the renewed eet certificate of account %d: %v", s.AccountID, err)
	}
	return clearEetAcknowledgement(ctx, s.ID, id)
}

func clearEetAcknowledgement(ctx context.Context, settingsID int64, id string) error {
	_, err := model.Query[models.EetSettings]().WhereEq("id", settingsID).WhereEq("renewal_ack_id", id).Update(ctx, db.Values{"renewal_ack_id": nil})
	return err
}

func warnAboutEetCertificate(ctx context.Context, accountID int64, now time.Time) error {
	s, err := EetSettingsOf(ctx, accountID)
	if err != nil || s == nil || s.RenewalWarnedAt != nil {
		return err
	}
	if s.RenewalFailedAt == nil && s.CertificateExpiresAt.After(now.AddDate(0, 0, eetRenewalWarningDays)) {
		return nil
	}
	key := "eet-certificate:" + strconv.FormatInt(s.CertificateExpiresAt.Unix(), 10)
	if err := raiseTodo(ctx, accountID, models.TodoEetCertificate, key, todoRefs{detail: s.RenewalError}); err != nil {
		return err
	}
	if _, err := model.Query[models.EetSettings]().WhereEq("id", s.ID).Update(ctx, db.Values{"renewal_warned_at": now}); err != nil {
		return err
	}
	return mailEetCertificateWarning(ctx, *s)
}

func mailEetCertificateWarning(ctx context.Context, s models.EetSettings) error {
	type recipient struct {
		Account  string
		Email    string
		Language *models.Language
	}
	owner, err := db.SelectOne[recipient](ctx, `select a.name as account, u.email, p.language
		from memberships m join accounts a on a.id = m.account_id join users u on u.id = m.user_id
		left join user_preferences p on p.user_id = u.id
		where m.account_id = ? and m.role = ? order by m.id limit 1`, s.AccountID, models.RoleOwner)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	language := readerLanguage(ValueOr(owner.Language, models.LanguageEnglish))
	return notifyByMail(ctx, owner.Email, mails.EetCertificateWarning{
		Locale: language, Account: owner.Account,
		ExpiresOn: feeds.Date(language, date.Of(s.CertificateExpiresAt.In(models.AccountLocation(ctx)))),
		Reason:    ValueOr(s.RenewalError, ""),
	})
}
