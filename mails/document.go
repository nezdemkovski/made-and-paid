package mails

import (
	"context"

	"go.laravel.com/mail"

	"app/models"
)

type Document struct {
	Sender
	Kind    models.EmailKind
	Subject string
	Text    string
	Files   []mail.Attachment
}

func (m Document) Build(_ context.Context) mail.Message {
	return m.message(mail.Message{Subject: m.Subject, Text: m.Text, Attachments: m.Files})
}
