package clients

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"testing"
)

func TestClientMetadataURL(t *testing.T) {
	t.Parallel()
	const prefix = "https://app.example/"
	longest := prefix + strings.Repeat("x", 255-len(prefix))
	for _, id := range []string{longest, "https://chatgpt.com/oauth/client.json", "https://assistant.example:443/oauth/client.json", "https://app.example/.well-known/client"} {
		if !ValidMetadataURL(id) {
			t.Errorf("rejected %s", id)
		}
	}
	for _, id := range []string{
		longest + "x", "HTTPS://app.example/client", "https://app.example/č", "https://app.example/client doc",
		"http://app.example/oauth", "https://app.example", "https://app.example/", "https://app.example//",
		"https://app.example/client?", "https://app.example/client?user=1", "https://app.example/client#", "https://app.example/client#fragment", "https://user@app.example/client",
		"https://app.example:8443/client", "https://app.example:/client", "https://app.example:0443/client",
		"https://app.example/a/./client", "https://app.example/../client", "https://app.example/%2e%2E/client", "https://app.example/a/%2e", "https://app.example/a%2F..%2Fclient",
		"https://app.example/..%5cclient", "https://app.example/%00", "https://app.example/%0a", "https://app.example/%252e/client",
		"https://localhost/client", "https://foo.localhost/client", "https://intranet/client", "https://foo.local/client", "https://db.internal/client",
		"https://127.0.0.1/client", "https://[::1]/client", "https://[::ffff:127.0.0.1]/client", "https://foo..example/client", "https://-foo.example/client",
	} {
		if ValidMetadataURL(id) {
			t.Errorf("accepted %s", id)
		}
	}
}

func TestMetadataDialOnlyUsesCheckedPublicAddresses(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	public := netip.MustParseAddr("2606:4700:4700::1111")
	for _, address := range []string{
		"0.1.2.3", "10.0.1.1", "100.64.0.1", "127.0.0.1", "168.63.129.16", "169.254.169.254",
		"172.16.0.1", "192.0.0.9", "192.0.2.1", "192.31.196.1", "192.52.193.1", "192.88.99.1",
		"192.168.1.1", "192.175.48.1", "198.18.1.1", "198.51.100.1", "203.0.113.1", "224.0.0.1",
		"240.0.0.1", "255.255.255.255", "::", "::1", "::ffff:127.0.0.1", "::ffff:169.254.169.254",
		"64:ff9b::a00:1", "100::1", "2001::1", "2001:2::1", "2001:db8::1", "2002::1",
		"2620:4f:8000::1", "3fff::1", "5f00::1", "fc00::1", "fe80::1%eth0", "ff02::1",
	} {
		if _, err := metadataTransport(ctx, []netip.Addr{public, netip.MustParseAddr(address)}, nil); err == nil {
			t.Errorf("accepted mixed DNS response containing %s", address)
		}
	}
	if _, err := metadataTransport(ctx, nil, nil); err == nil {
		t.Fatal("empty DNS answer")
	}
	for _, ip := range []netip.Addr{public, netip.MustParseAddr("1.1.1.1"), netip.MustParseAddr("::ffff:8.8.8.8")} {
		sentinel := errors.New("dial stopped")
		transport, err := metadataTransport(ctx, []netip.Addr{ip}, func(_ context.Context, network, addr string) (net.Conn, error) {
			if network != "tcp" || addr != net.JoinHostPort(ip.Unmap().String(), "443") {
				t.Fatalf("unexpected dial %s %s", network, addr)
			}
			return nil, sentinel
		})
		if err != nil {
			t.Fatal(err)
		}
		if transport.Proxy != nil || !transport.DisableCompression || transport.MaxResponseHeaderBytes != maxMetadataHeaders {
			t.Fatal("unsafe transport")
		}
		_, err = transport.DialContext(ctx, "tcp", "app.example:443")
		if !errors.Is(err, sentinel) {
			t.Fatalf("missing pinned dial for %v", ip)
		}
	}
}

type metadataRoundTrip func(*http.Request) (*http.Response, error)

func (f metadataRoundTrip) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestMetadataRequiresBoundedJSONResponse(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		kind   string
		status int
		size   int
		accept bool
	}{
		{"application/json", 200, 2, true}, {"application/json; charset=utf-8", 200, maxMetadataBytes, true}, {"application/oauth-client+json", 200, 2, true},
		{"application/json", 200, maxMetadataBytes + 1, false}, {"application/json", 200, 0, false},
		{"text/html", 200, 2, false}, {"", 200, 2, false}, {"text/json", 200, 2, false},
		{"application/+json", 200, 2, false}, {"application/json", 302, 2, false}, {"application/json", 404, 2, false}, {"application/json", 206, 2, false},
	} {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://app.example/client", nil)
		if err != nil {
			t.Fatal(err)
		}
		body := strings.NewReader(strings.Repeat(" ", tc.size))
		data, err := readMetadata(req, metadataRoundTrip(func(r *http.Request) (*http.Response, error) {
			if r.Header.Get("Accept") != "application/json" {
				t.Fatal("missing Accept")
			}
			return &http.Response{StatusCode: tc.status, Header: http.Header{"Content-Type": {tc.kind}, "Location": {"https://target.example/client"}}, ContentLength: -1, Body: io.NopCloser(body)}, nil
		}))
		if (err == nil) != tc.accept || tc.accept && len(data) != tc.size {
			t.Errorf("unexpected result for %+v: %v", tc, err)
		}
		if tc.status != 200 && body.Len() != tc.size {
			t.Error("read failed response")
		}
	}
}
