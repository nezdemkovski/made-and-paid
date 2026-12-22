package mails

import (
	"context"
	"strings"

	"go.laravel.com/mail"

	"app/lang"
	"app/support/notifications"
)

type NotificationDigest struct {
	Locale   lang.Tag
	Account  string
	Day      string
	Sections []notifications.Section
}

func (m NotificationDigest) Build(_ context.Context) mail.Message {
	return mail.Message{Subject: m.Locale.T("mails.digest.subject", "account", m.Account), TextView: "mails.notification-digest", Data: m}
}

type AccountMonth struct {
	Name     string
	Income   string
	Expenses string
	Result   string
}

type MonthlySummary struct {
	Locale   lang.Tag
	Period   string
	Accounts []AccountMonth
}

func (m MonthlySummary) Build(_ context.Context) mail.Message {
	return mail.Message{Subject: m.Locale.T("mails.monthlySummary.subject", "period", m.Period), TextView: "mails.monthly-summary", Data: m}
}

type Invitation struct {
	Locale  lang.Tag
	Account string
	URL     string
}

func (m Invitation) Build(_ context.Context) mail.Message {
	return mail.Message{Subject: strings.TrimSpace(m.Locale.T("mails.invitation.subject", "account", m.Account)), TextView: "mails.invitation", Data: m}
}

type OwnershipRequest struct {
	Locale   lang.Tag
	Account  string
	NewOwner string
	URL      string
}

func (m OwnershipRequest) Build(_ context.Context) mail.Message {
	return mail.Message{Subject: m.Locale.T("mails.ownershipRequest.subject", "account", m.Account), TextView: "mails.ownership-request", Data: m}
}

type OwnershipOffer struct {
	Locale  lang.Tag
	From    string
	Account string
	URL     string
}

func (m OwnershipOffer) Build(_ context.Context) mail.Message {
	return mail.Message{Subject: m.Locale.T("mails.ownershipOffer.subject", "account", m.Account), TextView: "mails.ownership-offer", Data: m}
}

type EetCertificateWarning struct {
	Locale    lang.Tag
	Account   string
	ExpiresOn string
	Reason    string
}

func (m EetCertificateWarning) Build(_ context.Context) mail.Message {
	return mail.Message{Subject: m.Locale.T("mails.eetCertificate.subject", "account", m.Account), TextView: "mails.eet-certificate-warning", Data: m}
}
