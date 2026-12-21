package smtp

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"net/textproto"
	"net/url"
	"strconv"
	"time"

	"go.laravel.com/mail"
)

const Mailer = "smtp"

const timeout = 30 * time.Second

var (
	ErrDeliveryUnknown = errors.New("smtp: the server did not confirm delivery")
	ErrNotConfigured   = errors.New("smtp: no server to send through")
	ErrNotQueueable    = errors.New("smtp: an email through the account's own server is sent at once, never queued")
)

type Server struct {
	Host     string
	Port     int
	Secure   bool
	User     string
	Password string
	Domain   string
}

func (Server) TransportOption() string { return "smtp.server" }

func (Server) MarshalJSON() ([]byte, error) { return nil, ErrNotQueueable }

func (s Server) address() string { return net.JoinHostPort(s.Host, strconv.Itoa(s.Port)) }

func DefaultPort(secure bool) int {
	if secure {
		return 465
	}
	return 587
}

func ParseURL(raw string) (*Server, error) {
	if raw == "" {
		return nil, nil
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("smtp: the server URL: %w", err)
	}
	secure := u.Scheme == "smtps"
	s := &Server{Host: u.Hostname(), Secure: secure, Port: DefaultPort(secure)}
	if p := u.Port(); p != "" {
		if s.Port, err = strconv.Atoi(p); err != nil {
			return nil, fmt.Errorf("smtp: the server's port: %w", err)
		}
	}
	if u.User != nil {
		s.User = u.User.Username()
		s.Password, _ = u.User.Password()
	}
	return s, nil
}

type Transport struct {
	Default *Server
}

func (t Transport) Send(ctx context.Context, email *mail.Email) error {
	server, ok, err := email.Option[Server]()
	if err != nil {
		return err
	}
	if !ok {
		if t.Default == nil {
			return ErrNotConfigured
		}
		server = *t.Default
	}
	message, err := email.MIME(ctx)
	if err != nil {
		return err
	}
	client, err := connect(ctx, server)
	if err != nil {
		return err
	}
	defer client.Close()
	if err := client.Mail(email.From.Email); err != nil {
		return err
	}
	for _, list := range [][]mail.Address{email.To, email.CC, email.BCC} {
		for _, a := range list {
			if err := client.Rcpt(a.Email); err != nil {
				return err
			}
		}
	}
	w, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(message); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		if reply, ok := errors.AsType[*textproto.Error](err); ok && reply.Code >= 400 && reply.Code < 600 {
			return err
		}
		return fmt.Errorf("%w: %w", ErrDeliveryUnknown, err)
	}
	_ = client.Quit()
	return nil
}

func Verify(ctx context.Context, server Server) error {
	client, err := connect(ctx, server)
	if err != nil {
		return err
	}
	defer client.Close()
	return client.Quit()
}

func IsAuthFailure(err error) bool {
	var protocol *textproto.Error
	return errors.As(err, &protocol) && (protocol.Code == 535 || protocol.Code == 534)
}

func connect(ctx context.Context, server Server) (*smtp.Client, error) {
	dialer := &net.Dialer{Timeout: timeout}
	var conn net.Conn
	var err error
	if server.Secure {
		conn, err = (&tls.Dialer{NetDialer: dialer, Config: &tls.Config{ServerName: server.Host}}).DialContext(ctx, "tcp", server.address())
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", server.address())
	}
	if err != nil {
		return nil, err
	}
	if err := conn.SetDeadline(time.Now().Add(2 * timeout)); err != nil {
		conn.Close()
		return nil, err
	}
	client, err := smtp.NewClient(conn, server.Host)
	if err != nil {
		conn.Close()
		return nil, err
	}
	if err := handshake(client, server); err != nil {
		client.Close()
		return nil, err
	}
	return client, nil
}

func handshake(client *smtp.Client, server Server) error {
	if server.Domain != "" {
		if err := client.Hello(server.Domain); err != nil {
			return err
		}
	}
	if ok, _ := client.Extension("STARTTLS"); ok && !server.Secure {
		if err := client.StartTLS(&tls.Config{ServerName: server.Host}); err != nil {
			return err
		}
	}
	if server.User == "" {
		return nil
	}
	return client.Auth(smtp.PlainAuth("", server.User, server.Password, server.Host))
}
