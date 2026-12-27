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

type EetRenewalTarget struct {
	AccountID  int64 `json:"account_id"`
	SettingsID int64 `db:"id" json:"settings_id"`
}

type EetRenewalAction string

const (
	EetRenewalPoll        EetRenewalAction = "poll"
	EetRenewalWait        EetRenewalAction = "wait"
	EetRenewalAcknowledge EetRenewalAction = "acknowledge"
)

type EetRenewalPlan struct {
	Action EetRenewalAction `json:"action"`
	WakeAt time.Time        `json:"wake_at,omitzero"`
}

func DueEetRenewals(ctx context.Context) ([]EetRenewalTarget, error) {
	due := date.Now(ctx).AddDate(0, 0, eetRenewalLeadDays)
	return db.Table("eet_settings").Select("id", "account_id").WhereEq("playground", false).
		WhereRaw(`(renewal_request_id is not null or renewal_ack_id is not null or
			(certificate_expires_at < ? and (renewal_failed_at is null or
				renewal_failed_at < certificate_expires_at or renewal_warned_at is null)))`, due).
		OrderBy("account_id").Get[EetRenewalTarget](ctx)
}

func (target EetRenewalTarget) withSettings(ctx context.Context, work func(context.Context, *models.EetSettings) error) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		s, err := model.Query[models.EetSettings]().WhereEq("id", target.SettingsID).
			WhereEq("account_id", target.AccountID).WhereEq("playground", false).LockForUpdate().First(ctx)
		if db.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		ctx, err = WithAccountLocation(ctx, target.AccountID)
		if err != nil || CurrentCapabilities(ctx).Fiscalization != FiscalizationEET {
			return err
		}
		return work(ctx, &s)
	})
}

func (target EetRenewalTarget) Prepare(ctx context.Context) (EetRenewalPlan, error) {
	var plan EetRenewalPlan
	err := target.withSettings(ctx, func(ctx context.Context, s *models.EetSettings) error {
		now := date.Now(ctx)
		switch {
		case s.RenewalAckID != nil:
			plan.Action = EetRenewalAcknowledge
		case s.RenewalRequestID != nil:
			plan = EetRenewalPlan{Action: EetRenewalPoll, WakeAt: ValueOr(s.RenewalPollAt, time.Time{})}
		case !s.CertificateExpiresAt.Before(now.AddDate(0, 0, eetRenewalLeadDays)):
			return nil
		case s.RenewalFailedAt != nil && now.Before(s.RenewalFailedAt.Add(eetRenewalRetry)):
			plan = EetRenewalPlan{Action: EetRenewalWait, WakeAt: s.RenewalFailedAt.Add(eetRenewalRetry)}
		case !s.CertificateExpiresAt.After(now):
			if s.RenewalFailedAt != nil && !s.RenewalFailedAt.Before(s.CertificateExpiresAt) {
				return nil
			}
			return recordEetRenewalFailure(ctx, s, now, fmt.Sprintf("%s: it expired on %s", caeet.ErrCertificate, s.CertificateExpiresAt.Format(time.DateOnly)))
		default:
			id, err := openEetRenewal(ctx, eetRenewalCredentials(s, now))
			if err != nil {
				plan = EetRenewalPlan{Action: EetRenewalWait, WakeAt: now.Add(eetRenewalRetry)}
				return recordEetRenewalRefusal(ctx, s, now, err)
			}
			if id == "" {
				return errors.New("CA EET returned an empty renewal request ID")
			}
			plan.Action = EetRenewalPoll
			return model.Update(ctx, s, db.Values{"renewal_request_id": id, "renewal_poll_at": nil})
		}
		return nil
	})
	return plan, err
}

func openEetRenewal(ctx context.Context, creds caeet.Credentials) (string, error) {
	ca := services.From(ctx).CaEet
	open, err := ca.NotFinished(ctx, creds)
	if err != nil {
		return "", err
	}
	if len(open) > 0 {
		return open[0], nil
	}
	return ca.Renew(ctx, creds)
}

func eetRenewalCredentials(s *models.EetSettings, now time.Time) caeet.Credentials {
	password := ""
	if s.CertificatePassword != nil {
		password = s.CertificatePassword.Value
	}
	return caeet.Credentials{Certificate: s.Certificate.Value, Password: password, Production: true, At: now}
}

func recordEetRenewalFailure(ctx context.Context, s *models.EetSettings, now time.Time, reason string) error {
	return model.Update(ctx, s, db.Values{
		"renewal_request_id": nil, "renewal_poll_at": nil, "renewal_error": reason, "renewal_failed_at": now,
	})
}

func (target EetRenewalTarget) Poll(ctx context.Context) (bool, error) {
	var again, recovering bool
	var downloadedID string
	var previous caeet.Credentials
	err := target.withSettings(ctx, func(ctx context.Context, s *models.EetSettings) error {
		if s.RenewalAckID != nil {
			recovering = true
			return nil
		}
		if s.RenewalRequestID == nil {
			again = s.RenewalFailedAt != nil && date.Now(ctx).Before(s.RenewalFailedAt.Add(eetRenewalRetry))
			return nil
		}
		now := date.Now(ctx)
		if s.RenewalPollAt != nil && s.RenewalPollAt.After(now) {
			again = true
			return nil
		}
		id := *s.RenewalRequestID
		creds := eetRenewalCredentials(s, now)
		svc := services.From(ctx)
		status, err := svc.CaEet.Status(ctx, creds, id)
		if err != nil {
			again = true
			return recordEetRenewalRefusal(ctx, s, now, err)
		}
		switch status.State {
		case caeet.Issued, caeet.Delivering:
			issued, err := svc.CaEet.Claim(ctx, creds, id)
			if err != nil {
				again = true
				return recordEetRenewalRefusal(ctx, s, now, err)
			}
			cert, err := svc.Eet.Inspect(eet.Credentials{Certificate: issued.PKCS12, Password: issued.Password})
			if err != nil {
				again = true
				return recordEetRenewalFailure(ctx, s, now, fmt.Sprintf("%s: the issued certificate does not open", caeet.ErrRefused))
			}
			downloadedID, previous = id, creds
			return storeRenewedEetCertificate(ctx, s, id, issued, cert)
		case caeet.Rejected:
			again = true
			return recordEetRenewalFailure(ctx, s, now, fmt.Sprintf("%s: %s", caeet.ErrRefused, status.RejectedReason))
		case caeet.Finished:
			return model.Update(ctx, s, db.Values{"renewal_request_id": nil, "renewal_poll_at": nil})
		default:
			wait := status.PollAfter
			if wait <= 0 {
				wait = time.Hour
			}
			again = true
			return model.Update(ctx, s, db.Values{"renewal_poll_at": date.Now(ctx).Add(wait)})
		}
	})
	if err != nil {
		return false, err
	}
	if downloadedID != "" {
		return false, target.acknowledge(ctx, downloadedID, previous)
	}
	if recovering {
		return false, target.RecoverAcknowledgement(ctx)
	}
	return again, nil
}

func recordEetRenewalRefusal(ctx context.Context, s *models.EetSettings, now time.Time, err error) error {
	if errors.Is(err, caeet.ErrRefused) || errors.Is(err, caeet.ErrCertificate) {
		return recordEetRenewalFailure(ctx, s, now, err.Error())
	}
	return caeet.ErrUnavailable
}

func storeRenewedEetCertificate(ctx context.Context, s *models.EetSettings, id string, issued caeet.Certificate, cert eet.Certificate) error {
	if err := model.Update(ctx, s, db.Values{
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
}

func (target EetRenewalTarget) acknowledge(ctx context.Context, id string, previous caeet.Credentials) error {
	return target.withSettings(ctx, func(ctx context.Context, s *models.EetSettings) error {
		if s.RenewalAckID == nil || *s.RenewalAckID != id {
			return nil
		}
		previous.At = date.Now(ctx)
		return acknowledgeEetCertificate(ctx, s, previous, id)
	})
}

func (target EetRenewalTarget) RecoverAcknowledgement(ctx context.Context) error {
	return target.withSettings(ctx, func(ctx context.Context, s *models.EetSettings) error {
		if s.RenewalAckID == nil {
			return nil
		}
		id := *s.RenewalAckID
		creds := eetRenewalCredentials(s, date.Now(ctx))
		status, err := services.From(ctx).CaEet.Status(ctx, creds, id)
		if err != nil {
			return errors.New("could not read CA EET delivery status")
		}
		switch status.State {
		case caeet.Finished:
			return model.Update(ctx, s, db.Values{"renewal_ack_id": nil})
		case caeet.Delivering:
			return acknowledgeEetCertificate(ctx, s, creds, id)
		default:
			return errors.New("unexpected CA EET state after download")
		}
	})
}

func acknowledgeEetCertificate(ctx context.Context, s *models.EetSettings, creds caeet.Credentials, id string) error {
	if err := services.From(ctx).CaEet.Ack(ctx, creds, id); err != nil {
		return errors.New("could not acknowledge the renewed EET certificate")
	}
	return model.Update(ctx, s, db.Values{"renewal_ack_id": nil})
}

func (target EetRenewalTarget) WarnOwner(ctx context.Context) error {
	var warned *models.EetSettings
	var accountLocation *time.Location
	err := target.withSettings(ctx, func(ctx context.Context, s *models.EetSettings) error {
		now := date.Now(ctx)
		if s.RenewalAckID != nil || s.RenewalWarnedAt != nil || (s.RenewalFailedAt == nil && s.CertificateExpiresAt.After(now.AddDate(0, 0, eetRenewalWarningDays))) {
			return nil
		}
		key := "eet-certificate:" + strconv.FormatInt(s.CertificateExpiresAt.Unix(), 10)
		if err := raiseTodo(ctx, s.AccountID, models.TodoEetCertificate, key, todoRefs{detail: s.RenewalError}); err != nil {
			return err
		}
		if err := model.Update(ctx, s, db.Values{"renewal_warned_at": now}); err != nil {
			return err
		}
		warned, accountLocation = s, models.AccountLocation(ctx)
		return nil
	})
	if err != nil || warned == nil {
		return err
	}
	return mailEetCertificateWarning(models.WithAccountLocation(ctx, accountLocation), *warned)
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
	ctx = WithNoticeLanguage(ctx, ValueOr(owner.Language, models.LanguageEnglish))
	return notifyByMail(ctx, owner.Email, mails.EetCertificateWarning{
		Account:   owner.Account,
		ExpiresOn: feeds.Date(ctx, date.Of(s.CertificateExpiresAt.In(models.AccountLocation(ctx)))),
		Reason:    ValueOr(s.RenewalError, ""),
	})
}
