package clients

import (
	"context"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const (
	maxMetadataURLBytes = 255
	metadataTimeout     = 3 * time.Second
	maxMetadataBytes    = 32 << 10
	maxMetadataHeaders  = 16 << 10
)

var (
	errMetadata     = errors.New("invalid OAuth client metadata response")
	errMetadataURL  = errors.New("invalid OAuth client metadata URL")
	metadataHost    = regexp.MustCompile(`(?i)^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]([a-z0-9-]{0,61}[a-z0-9])?$`)
	publicIPv6      = netip.MustParsePrefix("2000::/3")
	specialNetworks = []netip.Prefix{
		netip.MustParsePrefix("0.0.0.0/8"),
		netip.MustParsePrefix("100.64.0.0/10"),
		netip.MustParsePrefix("168.63.129.16/32"),
		netip.MustParsePrefix("192.0.0.0/24"),
		netip.MustParsePrefix("192.0.2.0/24"),
		netip.MustParsePrefix("192.31.196.0/24"),
		netip.MustParsePrefix("192.52.193.0/24"),
		netip.MustParsePrefix("192.88.99.0/24"),
		netip.MustParsePrefix("192.175.48.0/24"),
		netip.MustParsePrefix("198.18.0.0/15"),
		netip.MustParsePrefix("198.51.100.0/24"),
		netip.MustParsePrefix("203.0.113.0/24"),
		netip.MustParsePrefix("240.0.0.0/4"),
		netip.MustParsePrefix("2001::/23"),
		netip.MustParsePrefix("2001:db8::/32"),
		netip.MustParsePrefix("2002::/16"),
		netip.MustParsePrefix("2620:4f:8000::/48"),
		netip.MustParsePrefix("3fff::/20"),
	}
)

func ValidMetadataURL(id string) bool {
	if len(id) > maxMetadataURLBytes || !strings.HasPrefix(id, "https://") || strings.ContainsAny(id, "?#") {
		return false
	}
	u, err := url.Parse(id)
	if err != nil || u.User != nil || u.String() != id {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if !metadataHost.MatchString(host) || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".internal") {
		return false
	}
	if u.Host != u.Hostname() && u.Host != u.Hostname()+":443" {
		return false
	}
	if strings.Trim(u.Path, "/") == "" || strings.ContainsAny(u.Path, "\\%") || strings.ContainsFunc(u.Path, func(c rune) bool { return c < 0x20 || c == 0x7f }) {
		return false
	}
	for part := range strings.SplitSeq(u.Path, "/") {
		if part == "." || part == ".." {
			return false
		}
	}
	return true
}

func publicMetadataAddress(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.Zone() != "" || ip.Is6() && !publicIPv6.Contains(ip) {
		return false
	}
	for _, block := range specialNetworks {
		if block.Contains(ip) {
			return false
		}
	}
	return true
}

func FetchMetadata(ctx context.Context, id string) ([]byte, error) {
	if !ValidMetadataURL(id) {
		return nil, errMetadataURL
	}
	ctx, cancel := context.WithTimeout(ctx, metadataTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, id, nil)
	if err != nil {
		return nil, errMetadataURL
	}
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", req.URL.Hostname()+".")
	if err != nil {
		return nil, err
	}
	transport, err := metadataTransport(ctx, ips, (&net.Dialer{}).DialContext)
	if err != nil {
		return nil, err
	}
	return readMetadata(req, transport)
}

func metadataTransport(ctx context.Context, ips []netip.Addr, dial func(context.Context, string, string) (net.Conn, error)) (*http.Transport, error) {
	if len(ips) == 0 {
		return nil, errMetadataURL
	}
	for _, ip := range ips {
		if !publicMetadataAddress(ip) {
			return nil, errMetadataURL
		}
	}
	return &http.Transport{
		DisableCompression:     true,
		DisableKeepAlives:      true,
		TLSHandshakeTimeout:    metadataTimeout,
		MaxResponseHeaderBytes: maxMetadataHeaders,
		DialContext: func(context.Context, string, string) (net.Conn, error) {
			var err error
			for _, ip := range ips {
				var conn net.Conn
				conn, err = dial(ctx, "tcp", netip.AddrPortFrom(ip.Unmap(), 443).String())
				if err == nil {
					return conn, nil
				}
			}
			return nil, err
		},
	}, nil
}

func readMetadata(req *http.Request, transport http.RoundTripper) ([]byte, error) {
	req.Header.Set("Accept", "application/json")
	resp, err := transport.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.ContentLength > maxMetadataBytes || len(resp.Header.Values("Content-Type")) != 1 || resp.Header.Get("Content-Encoding") != "" {
		return nil, errMetadata
	}
	kind, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	suffixJSON := strings.HasPrefix(kind, "application/") && strings.HasSuffix(kind, "+json") && len(kind) > len("application/+json")
	if err != nil || kind != "application/json" && !suffixJSON {
		return nil, errMetadata
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxMetadataBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || len(data) > maxMetadataBytes {
		return nil, errMetadata
	}
	return data, nil
}
