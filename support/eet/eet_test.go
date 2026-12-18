package eet_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"app/support/eet"
	"app/support/eet/eettest"
)

func TestTheCAEETLegacyCertificateOpens(t *testing.T) {
	t.Parallel()
	expires := time.Date(2029, 1, 4, 11, 13, 33, 0, time.UTC)
	_, p12 := eettest.Certificate(t, "CZ25596641", expires)

	cert, err := eet.Service{}.Inspect(eet.Credentials{Certificate: p12, Password: eettest.Password})
	if err != nil {
		t.Fatal(err)
	}
	if cert.TaxID != "CZ25596641" || !cert.ExpiresAt.Equal(expires) {
		t.Errorf("certificate = %+v", cert)
	}
}

func TestAWrongPasswordIsACertificateError(t *testing.T) {
	t.Parallel()
	_, p12 := eettest.Certificate(t, "CZ25596641", time.Now().AddDate(1, 0, 0))

	_, err := eet.Service{}.Inspect(eet.Credentials{Certificate: p12, Password: "wrong"})
	if !errors.Is(err, eet.ErrCertificate) {
		t.Fatalf("err = %v, want ErrCertificate", err)
	}
}

func TestAnExpiredCertificateSendsNothing(t *testing.T) {
	t.Parallel()
	_, p12 := eettest.Certificate(t, "CZ25596641", time.Now().AddDate(0, 0, -1))

	_, err := eet.Service{}.Send(context.Background(), eet.Message{Credentials: eet.Credentials{Certificate: p12, Password: eettest.Password}, At: time.Now()})
	if !errors.Is(err, eet.ErrCertificate) {
		t.Fatalf("err = %v, want ErrCertificate", err)
	}
}
