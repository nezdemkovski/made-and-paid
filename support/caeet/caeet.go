package caeet

import (
	"context"
	"crypto"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/invopop/xmldsig"
	"go.laravel.com/httpclient"
)

const (
	TrialURL      = "https://ca.zkus.caeet.gov.cz/api"
	ProductionURL = "https://ca.caeet.gov.cz/api"
	tokenLifetime = 5 * time.Minute
	timeout       = 30 * time.Second
	maxReply      = 1 << 20
)

type State string

const (
	InProcess  State = "INPROCESS"
	Issued     State = "ISSUED"
	Delivering State = "DELIVERING"
	Finished   State = "FINISHED"
	Rejected   State = "REJECTED"
)

var (
	ErrCertificate = errors.New("the certificate to renew cannot sign the request")
	ErrUnavailable = errors.New("the CA EET did not answer")
	ErrRefused     = errors.New("the CA EET refused the request")

	caHTTP = httpclient.AcceptJSON().CheckRedirect(func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	})
)

type Credentials struct {
	Certificate []byte
	Password    string
	Production  bool
	At          time.Time
}

type Status struct {
	State          State
	PollAfter      time.Duration
	RejectedReason string
}

type Certificate struct {
	PKCS12   []byte
	Password string
}

type Client interface {
	Renew(ctx context.Context, c Credentials) (string, error)
	NotFinished(ctx context.Context, c Credentials) ([]string, error)
	Status(ctx context.Context, c Credentials, requestID string) (Status, error)
	Claim(ctx context.Context, c Credentials, requestID string) (Certificate, error)
	Ack(ctx context.Context, c Credentials, requestID string) error
}

type Service struct {
	TrialURL      string
	ProductionURL string
}

func New() Service {
	return Service{TrialURL: TrialURL, ProductionURL: ProductionURL}
}

func (s Service) Renew(ctx context.Context, c Credentials) (string, error) {
	var res struct {
		ReqID string `json:"reqId"`
	}
	return res.ReqID, s.call(ctx, c, http.MethodPost, "/request/renew", &res)
}

func (s Service) NotFinished(ctx context.Context, c Credentials) ([]string, error) {
	var res struct {
		Data []string `json:"data"`
	}
	return res.Data, s.call(ctx, c, http.MethodGet, "/request/not-finished", &res)
}

func (s Service) Status(ctx context.Context, c Credentials, requestID string) (Status, error) {
	var res struct {
		State            State  `json:"state"`
		PollAfterSeconds int    `json:"pollAfterSeconds"`
		RejectedReason   string `json:"rejectedReason"`
	}
	if err := s.call(ctx, c, http.MethodGet, "/request/"+requestID+"/status", &res); err != nil {
		return Status{}, err
	}
	return Status{State: res.State, PollAfter: time.Duration(res.PollAfterSeconds) * time.Second, RejectedReason: res.RejectedReason}, nil
}

func (s Service) Claim(ctx context.Context, c Credentials, requestID string) (Certificate, error) {
	var res struct {
		PKCS12   []byte `json:"pkcs12"`
		Password string `json:"password"`
	}
	if err := s.call(ctx, c, http.MethodPost, "/request/"+requestID+"/claim-download", &res); err != nil {
		return Certificate{}, err
	}
	return Certificate{PKCS12: res.PKCS12, Password: res.Password}, nil
}

func (s Service) Ack(ctx context.Context, c Credentials, requestID string) error {
	return s.call(ctx, c, http.MethodPost, "/request/"+requestID+"/ack-download", nil)
}

func (s Service) call(ctx context.Context, c Credentials, method, path string, out any) error {
	token, err := Token(c, c.At)
	if err != nil {
		return err
	}
	base := s.TrialURL
	if c.Production {
		base = s.ProductionURL
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	res, err := caHTTP.Token(token).Stream(ctx, method, base+path)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, maxReply+1))
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	switch {
	case res.StatusCode == http.StatusTooManyRequests || res.StatusCode >= http.StatusInternalServerError:
		return fmt.Errorf("%w: %s", ErrUnavailable, problem(res.StatusCode, body))
	case res.StatusCode >= http.StatusBadRequest:
		return fmt.Errorf("%w: %s", ErrRefused, problem(res.StatusCode, body))
	case res.StatusCode >= http.StatusMultipleChoices:
		return fmt.Errorf("%w: HTTP %d", ErrUnavailable, res.StatusCode)
	case len(body) > maxReply:
		return fmt.Errorf("%w: response exceeds %d bytes", ErrUnavailable, maxReply)
	case out == nil || res.StatusCode == http.StatusNoContent:
		return nil
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	return nil
}

func problem(status int, body []byte) string {
	var e struct {
		Code           int    `json:"code"`
		Message        string `json:"message"`
		AdditionalInfo string `json:"additionalInfo"`
	}
	if len(body) > maxReply || json.Unmarshal(body, &e) != nil || e.Message == "" {
		return "HTTP " + strconv.Itoa(status)
	}
	if e.AdditionalInfo != "" {
		return e.Message + " " + e.AdditionalInfo
	}
	return e.Message
}

func Token(c Credentials, now time.Time) (string, error) {
	cert, err := xmldsig.LoadCertificateFromBytes(c.Certificate, c.Password)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrCertificate, err)
	}
	block, _ := pem.Decode(cert.PEM())
	if block == nil {
		return "", fmt.Errorf("%w: no certificate in the file", ErrCertificate)
	}
	thumbprint := sha256.Sum256(block.Bytes)
	header, err := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT", "x5t#S256": base64.RawURLEncoding.EncodeToString(thumbprint[:])})
	if err != nil {
		return "", err
	}
	claims, err := json.Marshal(map[string]int64{"iat": now.Unix(), "exp": now.Add(tokenLifetime).Unix()})
	if err != nil {
		return "", err
	}
	signed := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(claims)
	signature, err := cert.Sign(signed, crypto.SHA256, false)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrCertificate, err)
	}
	raw, err := base64.StdEncoding.DecodeString(signature)
	if err != nil {
		return "", err
	}
	return signed + "." + base64.RawURLEncoding.EncodeToString(raw), nil
}

type Fake struct {
	Statuses []Status
	Issued   Certificate
	Open     []string
	Errors   map[string]error

	mu    sync.Mutex
	calls []string
}

func (f *Fake) Renew(_ context.Context, _ Credentials) (string, error) {
	return "request-1", f.record("renew")
}

func (f *Fake) NotFinished(_ context.Context, _ Credentials) ([]string, error) {
	return f.Open, f.record("not-finished")
}

func (f *Fake) Status(_ context.Context, _ Credentials, requestID string) (Status, error) {
	if err := f.record("status " + requestID); err != nil {
		return Status{}, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.Statuses) == 0 {
		return Status{State: Finished}, nil
	}
	s := f.Statuses[0]
	if len(f.Statuses) > 1 {
		f.Statuses = f.Statuses[1:]
	}
	return s, nil
}

func (f *Fake) Claim(_ context.Context, _ Credentials, requestID string) (Certificate, error) {
	return f.Issued, f.record("claim " + requestID)
}

func (f *Fake) Ack(_ context.Context, _ Credentials, requestID string) error {
	return f.record("ack " + requestID)
}

func (f *Fake) Calls() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.calls...)
}

func (f *Fake) record(call string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, call)
	name, _, _ := strings.Cut(call, " ")
	return f.Errors[name]
}
