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
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"app/support/caeet"
	"app/support/eet/eettest"
)

type fakeCA struct {
	t     *testing.T
	cert  *x509.Certificate
	issue []byte
	mu    sync.Mutex
	calls []string
	polls int
}

func (ca *fakeCA) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ca.checkToken(r.Header.Get("Authorization"))
	ca.mu.Lock()
	ca.calls = append(ca.calls, r.Method+" "+r.URL.Path)
	ca.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	switch r.Method + " " + r.URL.Path {
	case "POST /request/renew":
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"reqId":"3fa85f64-5717-4562-b3fc-2c963f66afa6"}`))
	case "GET /request/3fa85f64-5717-4562-b3fc-2c963f66afa6/status":
		ca.polls++
		if ca.polls == 1 {
			w.Header().Set("Retry-After", "2")
			_, _ = w.Write([]byte(`{"reqId":"3fa85f64-5717-4562-b3fc-2c963f66afa6","state":"INPROCESS","pollAfterSeconds":2}`))
			return
		}
		_, _ = w.Write([]byte(`{"reqId":"3fa85f64-5717-4562-b3fc-2c963f66afa6","state":"ISSUED"}`))
	case "POST /request/3fa85f64-5717-4562-b3fc-2c963f66afa6/claim-download":
		body, _ := json.Marshal(map[string]any{"pkcs12": ca.issue, "password": eettest.Password,
			"certificate": map[string]any{"sn": "1", "validFrom": "2027-01-04T11:13:33Z", "validTo": "2030-01-04T11:13:33Z", "state": "VALID"}})
		_, _ = w.Write(body)
	case "POST /request/3fa85f64-5717-4562-b3fc-2c963f66afa6/ack-download":
		w.WriteHeader(http.StatusNoContent)
	case "GET /request/not-finished":
		_, _ = w.Write([]byte(`{"count":0,"data":[]}`))
	default:
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"code":5,"message":"Conflict.","additionalInfo":"Wrong state."}`))
	}
}

func (ca *fakeCA) checkToken(header string) {
	token, ok := strings.CutPrefix(header, "Bearer ")
	parts := strings.Split(token, ".")
	if !ok || len(parts) != 3 {
		ca.t.Errorf("authorization = %q", header)
		return
	}
	var jose map[string]string
	var claims map[string]int64
	decode(ca.t, parts[0], &jose)
	decode(ca.t, parts[1], &claims)
	thumbprint := sha256.Sum256(ca.cert.Raw)
	if jose["alg"] != "RS256" || jose["typ"] != "JWT" || jose["x5t#S256"] != base64.RawURLEncoding.EncodeToString(thumbprint[:]) || jose["x5c"] != "" {
		ca.t.Errorf("header = %v", jose)
	}
	if lifetime := claims["exp"] - claims["iat"]; lifetime <= 0 || lifetime > 300 {
		ca.t.Errorf("claims = %v", claims)
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		ca.t.Fatal(err)
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err := rsa.VerifyPKCS1v15(ca.cert.PublicKey.(*rsa.PublicKey), crypto.SHA256, digest[:], signature); err != nil {
		ca.t.Errorf("signature: %v", err)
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

func TestACertificateIsRenewedThroughTheCA(t *testing.T) {
	cert, p12 := eettest.Certificate(t, "CZ25596641", time.Now().AddDate(0, 0, 25))
	_, renewed := eettest.Certificate(t, "CZ25596641", time.Now().AddDate(3, 0, 0))
	ca := &fakeCA{t: t, cert: cert, issue: renewed}
	server := httptest.NewServer(ca)
	defer server.Close()
	client := caeet.Service{TrialURL: server.URL, ProductionURL: "http://127.0.0.1:1"}
	creds := caeet.Credentials{Certificate: p12, Password: eettest.Password, At: time.Now()}
	ctx := context.Background()

	open, err := client.NotFinished(ctx, creds)
	if err != nil || len(open) != 0 {
		t.Fatalf("not finished = %v, %v", open, err)
	}
	id, err := client.Renew(ctx, creds)
	if err != nil {
		t.Fatal(err)
	}
	status, err := client.Status(ctx, creds, id)
	if err != nil || status.State != caeet.InProcess || status.PollAfter != 2*time.Second {
		t.Fatalf("status = %+v, %v", status, err)
	}
	if status, err = client.Status(ctx, creds, id); err != nil || status.State != caeet.Issued {
		t.Fatalf("status = %+v, %v", status, err)
	}
	issued, err := client.Claim(ctx, creds, id)
	if err != nil || string(issued.PKCS12) != string(renewed) || issued.Password != eettest.Password {
		t.Fatalf("claimed %d bytes, %v", len(issued.PKCS12), err)
	}
	if err := client.Ack(ctx, creds, id); err != nil {
		t.Fatal(err)
	}
	if err := client.Ack(ctx, creds, id+"x"); !errors.Is(err, caeet.ErrRefused) || !strings.Contains(err.Error(), "Wrong state.") {
		t.Errorf("ack of an unknown request = %v", err)
	}
}

func TestAWrongPasswordCannotSignTheToken(t *testing.T) {
	t.Parallel()
	_, p12 := eettest.Certificate(t, "CZ25596641", time.Now().AddDate(1, 0, 0))

	if _, err := caeet.Token(caeet.Credentials{Certificate: p12, Password: "wrong"}, time.Now()); !errors.Is(err, caeet.ErrCertificate) {
		t.Fatalf("err = %v, want ErrCertificate", err)
	}
}
