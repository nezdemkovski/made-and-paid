package eet

import (
	"context"

	"crypto/x509"

	"encoding/pem"
	"errors"
	"fmt"

	"time"

	"github.com/invopop/gobl"
	gobleet "github.com/invopop/gobl.cz.eet"
	"github.com/invopop/xmldsig"

	_ "github.com/invopop/gobl.cz.eet/addon"
)

var (
	ErrCertificate = errors.New("the EET certificate cannot be used")
	ErrRefused     = errors.New("EET refused the sale")
	ErrUnavailable = errors.New("EET did not confirm the sale")
)

type Credentials struct {
	Certificate []byte
	Password    string
}

type Certificate struct {
	TaxID     string
	Subject   string
	ExpiresAt time.Time
}

type Message struct {
	Credentials
	Production bool
	Envelope   *gobl.Envelope
	Verify     bool
	Resend     bool
	At         time.Time
	SoldAt     time.Time
}

type Warning struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type Request struct {
	Header *gobleet.Header `json:"header"`
	Data   *gobleet.Data   `json:"data"`
}

type Reply struct {
	Request       *Request                `json:"-"`
	TransactionID string                  `json:"-"`
	Header        *gobleet.ResponseHeader `json:"header,omitempty"`
	POK           string                  `json:"pok,omitempty"`
	Warnings      []Warning               `json:"warnings,omitempty"`
	Rejection     *gobleet.ResponseError  `json:"rejection,omitempty"`
}

func ErrorCode(err error) string {
	var failure *gobleet.Error
	if errors.As(err, &failure) {
		if code := failure.Code(); code != "" {
			return code
		}
		return failure.Key()
	}
	switch {
	case errors.Is(err, ErrCertificate):
		return "certificate"
	case errors.Is(err, ErrUnavailable):
		return "unavailable"
	case err != nil:
		return "refused"
	}
	return ""
}

type Client interface {
	Inspect(c Credentials) (Certificate, error)
	Send(ctx context.Context, m Message) (Reply, error)
}

type Service struct{}

func (Service) Inspect(c Credentials) (Certificate, error) {
	_, info, err := load(c)
	return info, err
}

func (Service) Send(ctx context.Context, m Message) (Reply, error) {
	cert, info, err := load(m.Credentials)
	if err != nil {
		return Reply{}, err
	}
	if info.ExpiresAt.Before(m.At) {
		return Reply{}, fmt.Errorf("%w: it expired on %s", ErrCertificate, info.ExpiresAt.Format(time.DateOnly))
	}
	env := gobleet.InPlayground()
	if m.Production {
		env = gobleet.InProduction()
	}
	client, err := gobleet.New(gobleet.WithCertificate(cert), env)
	if err != nil {
		return Reply{}, fmt.Errorf("%w: %w", ErrCertificate, err)
	}
	sale, err := m.NewSale(client)
	if err != nil {
		return Reply{}, outcome(err)
	}
	res, err := client.Send(ctx, sale)
	reply := Reply{Request: &Request{Header: sale.Header, Data: sale.Data}}
	if res != nil {
		reply.TransactionID, reply.Header, reply.Rejection = res.TransactionID, res.Header, res.Error
		if res.Confirmation != nil {
			reply.POK = res.Confirmation.POK
		}
		for _, w := range res.Warnings {
			reply.Warnings = append(reply.Warnings, Warning{Code: int(w.Code), Message: w.Message})
		}
	}
	if err != nil {
		return reply, outcome(err)
	}
	return reply, nil
}

func (m Message) NewSale(client *gobleet.Client) (*gobleet.Sale, error) {
	var opts []gobleet.GenerateOption
	if m.Verify {
		opts = append(opts, gobleet.WithVerification())
	}
	if m.Resend {
		opts = append(opts, gobleet.WithResend())
	}
	sale, err := client.NewSale(m.Envelope, opts...)
	if err != nil || m.SoldAt.IsZero() {
		return sale, err
	}
	zone, err := time.LoadLocation("Europe/Prague")
	if err != nil {
		return nil, err
	}
	sale.Data.SoldAt = m.SoldAt.In(zone).Format(time.RFC3339)
	return sale, nil
}

func outcome(err error) error {
	switch {
	case errors.Is(err, gobleet.ErrConnection), errors.Is(err, gobleet.ErrServer),
		errors.Is(err, gobleet.ErrUntrusted), errors.Is(err, gobleet.ErrEnvironment):
		return fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	return fmt.Errorf("%w: %w", ErrRefused, err)
}

func load(c Credentials) (*xmldsig.Certificate, Certificate, error) {
	cert, err := xmldsig.LoadCertificateFromBytes(c.Certificate, c.Password)
	if err != nil {
		return nil, Certificate{}, fmt.Errorf("%w: %w", ErrCertificate, err)
	}
	block, _ := pem.Decode(cert.PEM())
	if block == nil {
		return nil, Certificate{}, fmt.Errorf("%w: no certificate in the file", ErrCertificate)
	}
	parsed, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, Certificate{}, fmt.Errorf("%w: %w", ErrCertificate, err)
	}
	return cert, Certificate{TaxID: parsed.Subject.CommonName, Subject: parsed.Subject.String(), ExpiresAt: parsed.NotAfter}, nil
}
