package clients

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"authelia.com/provider/oauth2"
	"golang.org/x/crypto/bcrypt"

	"app/mcpscope"
)

const (
	ResourcePath      = "/mcp"
	AccessLifetime    = 15 * time.Minute
	ClaudeID          = "claude-code"
	ClaudeCallback    = "http://localhost:39877/callback"
	InspectorID       = "made-and-paid-inspector"
	InspectorCallback = "http://localhost:6274/oauth/callback"
	Offline           = "offline_access"
	publicAuth        = "none"
	basicAuth         = "client_secret_basic"
)

type registration struct {
	ID           string     `json:"client_id"`
	Name         string     `json:"name"`
	RedirectURIs []string   `json:"redirect_uris"`
	Scopes       []string   `json:"scopes"`
	SecretHash   secretHash `json:"secret_hash"`
}

type Registry struct {
	automatic bool
	entries   map[string]registration
}

var validID = regexp.MustCompile(`^[a-zA-Z0-9._~-]{1,128}$`)
var validHash = regexp.MustCompile(`^\$2[aby]\$[0-9]{2}\$[a-zA-Z0-9./]{53}$`)

func Parse(raw string) (Registry, error) {
	var entries []registration
	if raw == "" {
		scopes := append(mcpscope.All(), Offline)
		entries = []registration{
			{ID: InspectorID, Name: "MCP Inspector", RedirectURIs: []string{InspectorCallback}, Scopes: scopes},
			{ID: ClaudeID, Name: "Claude Code", RedirectURIs: []string{ClaudeCallback}, Scopes: scopes},
		}
	} else {
		dec := json.NewDecoder(strings.NewReader(raw))
		dec.DisallowUnknownFields()
		if dec.Decode(&entries) != nil || dec.Decode(new(any)) != io.EOF || len(entries) == 0 {
			return Registry{}, errors.New("MCP_CLIENTS must be a non-empty JSON array of registered clients")
		}
	}
	registry := Registry{automatic: raw == "", entries: make(map[string]registration, len(entries))}
	allowed := append(mcpscope.All(), Offline)
	for i, c := range entries {
		if err := c.validate(allowed); err != nil {
			return Registry{}, fmt.Errorf("MCP_CLIENTS[%d]: %w", i, err)
		}
		if _, duplicate := registry.entries[c.ID]; duplicate {
			return Registry{}, fmt.Errorf("MCP_CLIENTS[%d]: duplicate client_id", i)
		}
		registry.entries[c.ID] = c
	}
	return registry, nil
}

func (c registration) validate(allowed []string) error {
	if !validID.MatchString(c.ID) {
		return errors.New("invalid client_id")
	}
	if strings.TrimSpace(c.Name) == "" || len(c.Name) > 128 || strings.IndexFunc(c.Name, unicode.IsControl) >= 0 {
		return errors.New("invalid name")
	}
	if err := validateRedirects(c.RedirectURIs, c.SecretHash == ""); err != nil {
		return err
	}
	if len(c.Scopes) == 0 || len(c.Scopes) == 1 && c.Scopes[0] == Offline {
		return errors.New("at least one MCP scope is required")
	}
	for i, s := range c.Scopes {
		if !slices.Contains(allowed, s) || slices.Contains(c.Scopes[:i], s) {
			return errors.New("unknown or duplicate scope")
		}
	}
	return nil
}

func validateRedirects(uris []string, public bool) error {
	if len(uris) == 0 {
		return errors.New("redirect_uris are required")
	}
	for _, raw := range uris {
		u, err := url.Parse(raw)
		if err != nil || u.Hostname() == "" || u.User != nil || strings.ContainsAny(raw, "*#?\\") || u.String() != raw {
			return errors.New("invalid redirect URI")
		}
		if port := u.Port(); port != "" {
			if n, err := strconv.ParseUint(port, 10, 16); err != nil || n == 0 {
				return errors.New("invalid redirect port")
			}
		}
		loopback := u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1"
		if u.Scheme != "https" && !(u.Scheme == "http" && loopback && u.Port() != "" && public) {
			return errors.New("redirect URI requires HTTPS or an explicit public loopback port")
		}
	}
	return nil
}

type secretHash string

func (h *secretHash) UnmarshalJSON(data []byte) error {
	var hash string
	if err := json.Unmarshal(data, &hash); err != nil {
		return err
	}
	cost, err := bcrypt.Cost([]byte(hash))
	if err != nil || !validHash.MatchString(hash) || cost < bcrypt.DefaultCost || cost > 14 {
		return errors.New("secret_hash must be a bcrypt digest with cost 10 to 14")
	}
	*h = secretHash(hash)
	return nil
}

func (r Registry) Automatic() bool { return r.automatic }

func (r Registry) Len() int              { return len(r.entries) }
func (r Registry) Name(id string) string { return r.entries[id].Name }

func (r Registry) Scopes() []string {
	var scopes []string
	for _, c := range r.entries {
		scopes = append(scopes, c.Scopes...)
	}
	slices.Sort(scopes)
	return slices.Compact(scopes)
}

func (r Registry) ResourceScopes() []string {
	return slices.DeleteFunc(r.Scopes(), func(s string) bool { return s == Offline })
}

func (c registration) method() string {
	if c.SecretHash != "" {
		return basicAuth
	}
	return publicAuth
}

func (r Registry) AuthMethods() []string {
	var methods []string
	for _, c := range r.entries {
		if !slices.Contains(methods, c.method()) {
			methods = append(methods, c.method())
		}
	}
	slices.Sort(methods)
	return methods
}

func (r Registry) Client(id, resource string) (oauth2.Client, error) {
	c, ok := r.entries[id]
	if !ok {
		return nil, oauth2.ErrNotFound
	}
	return c.client(resource), nil
}

func (c registration) client(resource string) *oauth2.DefaultJARClient {
	client := &oauth2.DefaultClient{
		ID: c.ID, Public: c.SecretHash == "",
		GrantTypes: []string{"authorization_code"}, ResponseTypes: []string{"code"},
		Scopes: slices.Clone(c.Scopes), Resource: []string{resource}, RedirectURIs: slices.Clone(c.RedirectURIs),
	}
	if slices.Contains(c.Scopes, Offline) {
		client.GrantTypes = append(client.GrantTypes, "refresh_token")
	}
	if !client.Public {
		client.ClientSecret = oauth2.NewBCryptClientSecret(string(c.SecretHash))
	}
	return &oauth2.DefaultJARClient{DefaultClient: client, TokenEndpointAuthMethod: c.method(), RevocationEndpointAuthMethod: c.method()}
}

func (r Registry) GrantTypes() []string {
	types := []string{"authorization_code"}
	if slices.Contains(r.Scopes(), Offline) {
		types = append(types, "refresh_token")
	}
	return types
}

func (r Registry) SupportsClaudeCommand() bool {
	c, ok := r.entries[ClaudeID]
	return ok && c.SecretHash == "" && slices.Contains(c.RedirectURIs, ClaudeCallback)
}
