package mails

import (
	"context"
	"strings"

	"go.laravel.com/lang"
	"go.laravel.com/mail"

	"app/support/notifications"
)

type NotificationDigest struct {
	Account  string
	Day      string
	Sections []notifications.Section
}

func (m NotificationDigest) Build(ctx context.Context) mail.Message {
	return mail.Message{Subject: lang.Get(ctx, "mails.digest.subject", "account", m.Account), TextView: "mails.notification-digest", Data: m}
}

type AccountMonth struct {
	Name     string
	Income   string
	Expenses string
	Result   string
}

type MonthlySummary struct {
	Period   string
	Accounts []AccountMonth
}

func (m MonthlySummary) Build(ctx context.Context) mail.Message {
	return mail.Message{Subject: lang.Get(ctx, "mails.monthlySummary.subject", "period", m.Period), TextView: "mails.monthly-summary", Data: m}
}

type Invitation struct {
	Account string
	URL     string
}

func (m Invitation) Build(ctx context.Context) mail.Message {
	return mail.Message{Subject: strings.TrimSpace(lang.Get(ctx, "mails.invitation.subject", "account", m.Account)), TextView: "mails.invitation", Data: m}
}

type OwnershipRequest struct {
	Account  string
	NewOwner string
	URL      string
}

func (m OwnershipRequest) Build(ctx context.Context) mail.Message {
	return mail.Message{Subject: lang.Get(ctx, "mails.ownershipRequest.subject", "account", m.Account), TextView: "mails.ownership-request", Data: m}
}

type OwnershipOffer struct {
	From    string
	Account string
	URL     string
}

func (m OwnershipOffer) Build(ctx context.Context) mail.Message {
	return mail.Message{Subject: lang.Get(ctx, "mails.ownershipOffer.subject", "account", m.Account), TextView: "mails.ownership-offer", Data: m}
}

type EetCertificateWarning struct {
	Account   string
	ExpiresOn string
	Reason    string
}

func (m EetCertificateWarning) Build(ctx context.Context) mail.Message {
	return mail.Message{Subject: lang.Get(ctx, "mails.eetCertificate.subject", "account", m.Account), TextView: "mails.eet-certificate-warning", Data: m}
}
