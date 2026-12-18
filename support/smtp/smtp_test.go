package smtp_test

import (
	"context"
	"encoding/json/v2"
	"errors"
	"strings"
	"testing"

	"go.laravel.com/mail"

	"app/support/smtp"
	"app/support/smtp/smtptest"
)

func TestAServerIsReadFromItsURL(t *testing.T) {
	s, err := smtp.ParseURL("smtps://faktury%40firma.cz:tajne@smtp.firma.cz")
	if err != nil || s.Host != "smtp.firma.cz" || s.Port != 465 || !s.Secure || s.User != "faktury@firma.cz" || s.Password != "tajne" {
		t.Errorf("server %+v, %v", s, err)
	}
	s, err = smtp.ParseURL("smtp://mail.local:2525")
	if err != nil || s.Port != 2525 || s.Secure || s.User != "" {
		t.Errorf("server %+v, %v", s, err)
	}
	if s, err := smtp.ParseURL(""); s != nil || err != nil {
		t.Errorf("no URL gives %+v, %v", s, err)
	}
}

func TestVerifyingLogsInAndTellsARejectedPassword(t *testing.T) {
	stub := smtptest.Start(t, "tajne")
	server := smtp.Server{Host: stub.Host, Port: stub.Port, User: "faktury@firma.cz", Password: "tajne"}
	if err := smtp.Verify(context.Background(), server); err != nil {
		t.Fatalf("verify: %v", err)
	}
	server.Password = "spatne"
	if err := smtp.Verify(context.Background(), server); !smtp.IsAuthFailure(err) {
		t.Errorf("a wrong password gives %v", err)
	}
	if err := smtp.Verify(context.Background(), smtp.Server{Host: "127.0.0.1", Port: 1}); err == nil || smtp.IsAuthFailure(err) {
		t.Errorf("no server gives %v", err)
	}
}

func TestAnEmailThroughAnAccountsServerCannotBeQueued(t *testing.T) {
	email := &mail.Email{Subject: "Faktura", Options: []mail.TransportOption{smtp.Server{Host: "smtp.firma.cz", Port: 587, Password: "tajne"}}}
	encoded, err := json.Marshal(email)
	if !errors.Is(err, smtp.ErrNotQueueable) || strings.Contains(string(encoded), "tajne") || strings.Contains(err.Error(), "tajne") {
		t.Errorf("queued as %s, %v", encoded, err)
	}
}
