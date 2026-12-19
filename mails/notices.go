package mails

import (
	"strings"

	"go.laravel.com/mail"

	"app/support/feeds"
	"app/support/notifications"
)

type NotificationDigest struct {
	Locale   feeds.Locale
	Account  string
	Day      string
	Sections []notifications.Section
}

func (m NotificationDigest) Build() mail.Message {
	return mail.Message{Subject: m.Locale.Text("Souhrn upozornění – ", "Notifications – ", "Benachrichtigungen – ") + m.Account, TextView: "mails.notification-digest", Data: m}
}

type AccountMonth struct {
	Name     string
	Income   string
	Expenses string
	Result   string
}

type MonthlySummary struct {
	Locale   feeds.Locale
	Period   string
	Accounts []AccountMonth
}

func (m MonthlySummary) Build() mail.Message {
	return mail.Message{Subject: m.Locale.Text("Měsíční souhrn za ", "Monthly summary for ", "Monatsübersicht für ") + m.Period, TextView: "mails.monthly-summary", Data: m}
}

type Invitation struct {
	Locale  feeds.Locale
	Account string
	Token   string
}

func (m Invitation) Build() mail.Message {
	return mail.Message{Subject: strings.TrimSpace(m.Locale.Text("Pozvánka do fakturace ", "Invitation to ", "Einladung zu ") + m.Account), TextView: "mails.invitation", Data: m}
}

type OwnershipRequest struct {
	Locale   feeds.Locale
	Account  string
	NewOwner string
	URL      string
}

func (m OwnershipRequest) Build() mail.Message {
	return mail.Message{Subject: m.Locale.Text("Potvrďte předání účtu ", "Confirm ownership transfer for ", "Inhaberwechsel bestätigen: ") + m.Account, TextView: "mails.ownership-request", Data: m}
}

type OwnershipOffer struct {
	Locale  feeds.Locale
	From    string
	Account string
	URL     string
}

func (m OwnershipOffer) Build() mail.Message {
	return mail.Message{Subject: m.Locale.Text("Převzetí účtu ", "Accept ownership of ", "Inhaberschaft übernehmen: ") + m.Account, TextView: "mails.ownership-offer", Data: m}
}

type EetCertificateWarning struct {
	Locale    feeds.Locale
	Account   string
	ExpiresOn string
	Reason    string
}

func (m EetCertificateWarning) Build() mail.Message {
	return mail.Message{Subject: m.Locale.Text("Certifikát pro EET se nepodařilo obnovit – ", "EET certificate renewal failed – ", "EET-Zertifikat konnte nicht erneuert werden – ") + m.Account, TextView: "mails.eet-certificate-warning", Data: m}
}
