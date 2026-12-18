package mails

import (
	"go.laravel.com/mail"

	"app/support/smtp"
)

type Sender struct {
	From    mail.Address
	ReplyTo *mail.Address
	Smtp    *smtp.Server
}

func (s Sender) message(m mail.Message) mail.Message {
	m.From = s.From
	if s.ReplyTo != nil {
		m.ReplyTo = []mail.Address{*s.ReplyTo}
	}
	if s.Smtp != nil {
		m.Options = []mail.TransportOption{*s.Smtp}
	}
	return m
}
