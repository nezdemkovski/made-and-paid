package eettest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"

	gobleet "github.com/invopop/gobl.cz.eet"

	"app/support/eet"
)

type Fake struct {
	Certificate eet.Certificate
	Errors      []error

	mu   sync.Mutex
	sent []eet.Message
}

func (f *Fake) Inspect(c eet.Credentials) (eet.Certificate, error) {
	if len(c.Certificate) == 0 {
		return eet.Certificate{}, fmt.Errorf("%w: the file is empty", eet.ErrCertificate)
	}
	if f.Certificate.Subject == "" {
		return eet.Certificate{Subject: "CN=Fake EET", ExpiresAt: time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)}, nil
	}
	return f.Certificate, nil
}

func (f *Fake) Send(_ context.Context, m eet.Message) (eet.Reply, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, m)
	client, err := gobleet.New()
	if err != nil {
		return eet.Reply{}, err
	}
	sale, err := m.NewSale(client)
	if err != nil {
		return eet.Reply{}, err
	}
	reply := eet.Reply{Request: &eet.Request{Header: sale.Header, Data: sale.Data}}
	if len(f.Errors) > 0 {
		err := f.Errors[0]
		f.Errors = f.Errors[1:]
		if errors.Is(err, eet.ErrCertificate) {
			return eet.Reply{}, err
		}
		if err != nil {
			return reply, err
		}
	}
	if m.Verify {
		return eet.Reply{}, nil
	}
	sum := sha256.Sum256([]byte(sale.Data.SaleKey()))
	h := hex.EncodeToString(sum[:])
	suffix := h[32:34]
	if !m.Production {
		suffix = "ff"
	}
	reply.POK = h[0:8] + "-" + h[8:16] + "-" + h[16:24] + "-" + h[24:32] + "-" + suffix
	reply.Header = &gobleet.ResponseHeader{UUID: sale.Header.UUID}
	return reply, nil
}

func (f *Fake) Sent() []eet.Message {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]eet.Message(nil), f.sent...)
}
