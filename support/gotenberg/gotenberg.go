package gotenberg

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/httpclient"

	"app/support/apierr"
)

const (
	timeout     = 30 * time.Second
	convertPath = "/forms/chromium/convert/html"
	mergePath   = "/forms/pdf/merge"
)

var (
	ErrUnavailable   = apierr.New(http.StatusBadGateway, "PDF_UNAVAILABLE", "The PDF could not be created")
	ErrNotConformant = apierr.New(http.StatusUnprocessableEntity, "EINVOICE_NOT_CONFORMANT", "The e-invoice does not pass the Factur-X checks")
)

const (
	facturXName   = "factur-x.xml"
	facturXStages = `[{"op":"remediate","profile":"Factur-X","xml":"` + facturXName + `","level":"EN 16931"}]`
	residual      = "Gotenberg-Remediation-Residual"
	trace         = "Gotenberg-Trace"
)

type Client struct {
	http *httpclient.Client
}

type Options struct {
	URL   string
	User  string
	Token string
}

func New(o Options) Client {
	c := httpclient.BaseURL(strings.TrimRight(o.URL, "/")).Timeout(timeout)
	if o.Token != "" {
		c = c.BasicAuth(o.User, o.Token)
	}
	return Client{http: c}
}

func (c Client) Convert(ctx context.Context, html []byte) ([]byte, error) {
	res, err := c.convert(ctx, html, nil)
	if err != nil {
		return nil, err
	}
	return res.Body, nil
}

func (c Client) ConvertFacturX(ctx context.Context, html, xml []byte) ([]byte, error) {
	res, err := c.convert(ctx, html, xml)
	if err != nil {
		return nil, err
	}
	switch left := res.Header.Get(residual); left {
	case "0":
	case "":
		slog.ErrorContext(ctx, "the PDF service did not remediate the Factur-X invoice", "trace", res.Header.Get(trace))
		return nil, ErrUnavailable
	default:
		slog.WarnContext(ctx, "the Factur-X invoice does not conform", "residual", left, "trace", res.Header.Get(trace))
		return nil, ErrNotConformant
	}
	return res.Body, nil
}

func (c Client) convert(ctx context.Context, html, xml []byte) (*httpclient.Response, error) {
	form := url.Values{
		"printBackground":   {"true"},
		"preferCssPageSize": {"true"},
		"landscape":         {"false"},
		"marginTop":         {"0"},
		"marginBottom":      {"0"},
		"marginLeft":        {"0"},
		"marginRight":       {"0"},
	}
	if xml != nil {
		form.Set("stages", facturXStages)
	}
	req := c.http.Form(form).Attach("files", httpclient.AttachData(html, "index.html").WithMime("text/html"))
	if xml != nil {
		req = req.Attach("files", httpclient.AttachData(xml, facturXName).WithMime("application/xml"))
	}
	res, err := req.Post(ctx, convertPath)
	if err != nil {
		slog.ErrorContext(ctx, "the PDF service is unreachable", "error", err)
		return nil, ErrUnavailable
	}
	if !res.Successful() {
		slog.ErrorContext(ctx, "the PDF service failed", "status", res.Status, "body", res.Text())
		return nil, ErrUnavailable
	}
	return res, nil
}

func (c Client) MergeFiles(ctx context.Context, paths []string, dst io.Writer) error {
	req := c.http
	for _, path := range paths {
		req = req.Attach("files", httpclient.AttachFile(path).WithMime("application/pdf"))
	}
	res, err := req.Stream(ctx, http.MethodPost, mergePath)
	if err != nil {
		slog.ErrorContext(ctx, "the PDF service is unreachable", "error", err)
		return ErrUnavailable
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		slog.ErrorContext(ctx, "the PDF service failed to merge", "status", res.StatusCode)
		return ErrUnavailable
	}
	if _, err := io.Copy(dst, res.Body); err != nil {
		return fmt.Errorf("copy merged PDF: %w", err)
	}
	return nil
}
