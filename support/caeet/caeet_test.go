package caeet_test

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclient"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/support/caeet"
	"app/support/eet/eettest"
)

func checkToken(t *testing.T, cert *x509.Certificate, header string) {
	token, ok := strings.CutPrefix(header, "Bearer ")
	parts := strings.Split(token, ".")
	if !ok || len(parts) != 3 {
		t.Errorf("authorization = %q", header)
		return
	}
	var jose map[string]string
	var claims map[string]int64
	decode(t, parts[0], &jose)
	decode(t, parts[1], &claims)
	thumbprint := sha256.Sum256(cert.Raw)
	if jose["alg"] != "RS256" || jose["typ"] != "JWT" || jose["x5t#S256"] != base64.RawURLEncoding.EncodeToString(thumbprint[:]) || jose["x5c"] != "" {
		t.Errorf("header = %v", jose)
	}
	if lifetime := claims["exp"] - claims["iat"]; lifetime <= 0 || lifetime > 300 {
		t.Errorf("claims = %v", claims)
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err := rsa.VerifyPKCS1v15(cert.PublicKey.(*rsa.PublicKey), crypto.SHA256, digest[:], signature); err != nil {
		t.Errorf("signature: %v", err)
	}
}

func decode(t *testing.T, part string, into any) {
	raw, err := base64.RawURLEncoding.DecodeString(part)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, into); err != nil {
		t.Fatal(err)
	}
}

func newTestApp(t *testing.T, options laravel.Options) *laraveltest.Client {
	t.Helper()
	options.Env = config.NewEnv(map[string]string{"APP_ENV": string(config.Testing)})
	return laraveltest.New(t, options)
}

func TestACertificateIsRenewedThroughTheCA(t *testing.T) {
	cert, p12 := eettest.Certificate(t, "CZ25596641", time.Now().AddDate(0, 0, 25))
	_, renewed := eettest.Certificate(t, "CZ25596641", time.Now().AddDate(3, 0, 0))
	const requestID = "3fa85f64-5717-4562-b3fc-2c963f66afa6"
	ctx := newTestApp(t, laravel.Options{})
	client := caeet.New()
	path := caeet.TrialURL + "/request/"
	ca := httpclienttest.New(ctx).PreventStrayRequests().
		Respond(path+"not-finished", httpclienttest.JSON(map[string]any{"data": []string{requestID}})).
		Respond(path+"renew", httpclienttest.JSON(map[string]string{"reqId": requestID}).WithStatus(http.StatusCreated)).
		Respond(path+requestID+"/status", httpclienttest.NewSequence(
			httpclienttest.Text(`{"state":"INPROCESS","pollAfterSeconds":2}`),
			httpclienttest.Text(`{"state":"ISSUED"}`),
		)).
		Respond(path+requestID+"/claim-download", httpclienttest.JSON(map[string]string{
			"pkcs12": base64.StdEncoding.EncodeToString(renewed), "password": eettest.Password,
		})).
		Respond(path+requestID+"/ack-download", httpclienttest.Status(http.StatusNoContent)).
		Respond(caeet.ProductionURL+"/request/"+requestID+"/ack-download", httpclienttest.Status(http.StatusNoContent))
	creds := caeet.Credentials{Certificate: p12, Password: eettest.Password, At: time.Now()}

	open, err := client.NotFinished(ctx.Context(), creds)
	if err != nil || len(open) != 1 || open[0] != requestID {
		t.Fatalf("not finished = %v, %v", open, err)
	}
	id, err := client.Renew(ctx.Context(), creds)
	if err != nil || id != requestID {
		t.Fatalf("renew id = %q, %v", id, err)
	}
	status, err := client.Status(ctx.Context(), creds, id)
	if err != nil || status.State != caeet.InProcess || status.PollAfter != 2*time.Second {
		t.Fatalf("status = %+v, %v", status, err)
	}
	if status, err = client.Status(ctx.Context(), creds, id); err != nil || status.State != caeet.Issued {
		t.Fatalf("status = %+v, %v", status, err)
	}
	issued, err := client.Claim(ctx.Context(), creds, id)
	if err != nil || string(issued.PKCS12) != string(renewed) || issued.Password != eettest.Password {
		t.Fatalf("claimed %d bytes, %v", len(issued.PKCS12), err)
	}
	if err := client.Ack(ctx.Context(), creds, id); err != nil {
		t.Fatal(err)
	}
	creds.Production = true
	if err := client.Ack(ctx.Context(), creds, id); err != nil {
		t.Fatal(err)
	}

	ca.AssertSentCount(7)
	for _, request := range []struct{ method, url string }{
		{http.MethodGet, path + "not-finished"},
		{http.MethodPost, path + "renew"},
		{http.MethodGet, path + id + "/status"},
		{http.MethodPost, path + id + "/claim-download"},
		{http.MethodPost, path + id + "/ack-download"},
		{http.MethodPost, caeet.ProductionURL + "/request/" + id + "/ack-download"},
	} {
		ca.AssertSent(func(req *httpclienttest.Request) bool {
			if req.Method != request.method || req.URL != request.url {
				return false
			}
			checkToken(t, cert, req.Header.Get("Authorization"))
			return req.HasHeader("Accept", "application/json") && len(req.Body) == 0
		})
	}
}

func TestCARenewalResponseFailuresAreClassifiedWithoutReplay(t *testing.T) {
	_, p12 := eettest.Certificate(t, "CZ25596641", time.Now().AddDate(0, 0, 25))
	creds := caeet.Credentials{Certificate: p12, Password: eettest.Password, At: time.Now()}
	const path = caeet.TrialURL + "/request/renew"
	const redirected = caeet.TrialURL + "/request/redirected"

	for _, tc := range []struct {
		name   string
		answer httpclienttest.Answer
		want   error
		detail string
	}{
		{"invalid JSON", httpclienttest.Text("{"), caeet.ErrUnavailable, ""},
		{"oversized JSON", httpclienttest.Text(`{"reqId":"request-1"}` + strings.Repeat(" ", 1<<20)), caeet.ErrUnavailable, "response exceeds"},
		{"rate limit", httpclienttest.Status(http.StatusTooManyRequests).WithHeader("Retry-After", "1"), caeet.ErrUnavailable, "HTTP 429"},
		{"conflict", httpclienttest.Text(`{"message":"Conflict.","additionalInfo":"Wrong state."}`).WithStatus(http.StatusConflict), caeet.ErrRefused, "Conflict. Wrong state."},
		{"server error", httpclienttest.Status(http.StatusServiceUnavailable), caeet.ErrUnavailable, "HTTP 503"},
		{"connection failure", httpclienttest.FailedConnection(), caeet.ErrUnavailable, ""},
		{"redirect", httpclienttest.Status(http.StatusTemporaryRedirect).WithHeader("Location", redirected), caeet.ErrUnavailable, "HTTP 307"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := newTestApp(t, laravel.Options{})
			ca := httpclienttest.New(ctx).PreventStrayRequests().
				Respond(path, tc.answer).
				Respond(redirected, httpclienttest.Text(`{"reqId":"replayed"}`))
			id, err := caeet.New().Renew(ctx.Context(), creds)
			if id != "" || !errors.Is(err, tc.want) || !strings.Contains(err.Error(), tc.detail) {
				t.Fatalf("renew = %q, %v, want %v containing %q", id, err, tc.want, tc.detail)
			}
			ca.AssertSentCount(1)
		})
	}
}

func TestCADeadlineAppliesWhileReadingTheBody(t *testing.T) {
	_, p12 := eettest.Certificate(t, "CZ25596641", time.Now().AddDate(0, 0, 25))
	transport := caRoundTripper(func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: &stalledBody{ctx: req.Context()}}, nil
	})
	app := newTestApp(t, laravel.Options{
		HTTP: func(client *httpclient.Client) *httpclient.Client { return client.Transport(transport) },
	})
	ctx, cancel := context.WithTimeout(app.Context(), 250*time.Millisecond)
	defer cancel()

	_, err := caeet.New().Renew(ctx, caeet.Credentials{Certificate: p12, Password: eettest.Password, At: time.Now()})
	if !errors.Is(err, caeet.ErrUnavailable) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("renew = %v, want unavailable with deadline exceeded", err)
	}
}

type caRoundTripper func(*http.Request) (*http.Response, error)

func (f caRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

type stalledBody struct {
	ctx context.Context
}

func (b *stalledBody) Read([]byte) (int, error) {
	<-b.ctx.Done()
	return 0, b.ctx.Err()
}

func (*stalledBody) Close() error {
	return nil
}

func TestAWrongPasswordCannotSignTheToken(t *testing.T) {
	t.Parallel()
	_, p12 := eettest.Certificate(t, "CZ25596641", time.Now().AddDate(1, 0, 0))

	if _, err := caeet.Token(caeet.Credentials{Certificate: p12, Password: "wrong"}, time.Now()); !errors.Is(err, caeet.ErrCertificate) {
		t.Fatalf("err = %v, want ErrCertificate", err)
	}
}
