package clients

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"authelia.com/provider/oauth2"
	"go.laravel.com/date"
	"go.laravel.com/db"
)

var (
	errIdentityMismatch = errors.New("client document identity changed")
	ErrInvalidMetadata  = errors.New("invalid client metadata")
	ErrInvalidRedirect  = errors.New("invalid redirect URI")
)

const dynamicPrefix = "dcr_"

type registeredClient struct {
	ID           string
	Name         string
	RedirectURIs db.JSON[[]string] `db:"redirect_uris"`
	Scopes       db.JSON[[]string]
}

func metadata(data []byte, id string, allowed []string) (registration, error) {
	var empty registration
	var m oauth2.ClientRegistrationMetadata
	if !utf8.Valid(data) || len(data) > 32<<10 || json.Unmarshal(data, &m) != nil {
		return empty, ErrInvalidMetadata
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(data, &fields) != nil || fields == nil {
		return empty, ErrInvalidMetadata
	}
	for _, key := range []string{"client_secret", "client_secret_expires_at", "registration_access_token", "software_statement"} {
		if fields[key] != nil {
			return empty, ErrInvalidMetadata
		}
	}
	for _, key := range []string{"client_id", "client_name", "scope", "grant_types", "response_types", "token_endpoint_auth_method", "token_endpoint_auth_methods_supported"} {
		if bytes.Equal(fields[key], []byte("null")) {
			return empty, ErrInvalidMetadata
		}
	}
	document := !strings.HasPrefix(id, dynamicPrefix)
	if document {
		var self string
		if json.Unmarshal(fields["client_id"], &self) != nil {
			return empty, ErrInvalidMetadata
		}
		if self != id {
			return empty, errIdentityMismatch
		}
		if m.ClientName == "" {
			return empty, ErrInvalidMetadata
		}
	} else if fields["client_id"] != nil {
		return empty, ErrInvalidMetadata
	}
	if methods := fields["token_endpoint_auth_methods_supported"]; document && methods != nil {
		var list []string
		if json.Unmarshal(methods, &list) != nil || !slices.Contains(list, publicAuth) {
			return empty, ErrInvalidMetadata
		}
	} else if m.TokenEndpointAuthMethod != "" && m.TokenEndpointAuthMethod != publicAuth {
		return empty, ErrInvalidMetadata
	}
	if m.GrantTypes == nil {
		m.GrantTypes = []string{"authorization_code"}
	}
	if m.ResponseTypes == nil {
		m.ResponseTypes = []string{"code"}
	}
	if !slices.Contains(m.GrantTypes, "authorization_code") || !slices.Contains(m.ResponseTypes, "code") {
		return empty, ErrInvalidMetadata
	}
	if !document {
		for _, grant := range m.GrantTypes {
			if grant != "authorization_code" && grant != "refresh_token" {
				return empty, ErrInvalidMetadata
			}
		}
		if !slices.Equal(m.ResponseTypes, []string{"code"}) {
			return empty, ErrInvalidMetadata
		}
	}
	if len(m.RedirectURIs) > 10 || validateRedirects(m.RedirectURIs, true) != nil {
		return empty, ErrInvalidRedirect
	}
	for i, uri := range m.RedirectURIs {
		if len(uri) > 2048 || slices.Contains(m.RedirectURIs[:i], uri) {
			return empty, ErrInvalidRedirect
		}
	}
	if m.ClientName == "" {
		u, _ := url.Parse(m.RedirectURIs[0])
		m.ClientName = u.Hostname()
	}
	if strings.TrimSpace(m.ClientName) == "" || len(m.ClientName) > 128 || strings.IndexFunc(m.ClientName, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }) >= 0 {
		return empty, ErrInvalidMetadata
	}
	scopes := slices.Clone(allowed)
	if fields["scope"] != nil {
		scopes = strings.Fields(m.Scope)
		for i, scope := range scopes {
			if !slices.Contains(allowed, scope) || slices.Contains(scopes[:i], scope) {
				return empty, ErrInvalidMetadata
			}
		}
	}
	if !slices.Contains(m.GrantTypes, "refresh_token") {
		scopes = slices.DeleteFunc(scopes, func(s string) bool { return s == Offline })
	}
	if len(scopes) == 0 || len(scopes) == 1 && scopes[0] == Offline {
		return empty, ErrInvalidMetadata
	}
	return registration{ID: id, Name: m.ClientName, RedirectURIs: m.RedirectURIs, Scopes: scopes}, nil
}

func (c registration) values(now time.Time) db.Values {
	return db.Values{"id": c.ID, "name": c.Name, "redirect_uris": db.NewJSON(c.RedirectURIs), "scopes": db.NewJSON(c.Scopes), "registered_at": now}
}

func Register(ctx context.Context, data []byte, allowed []string) (map[string]any, error) {
	c, err := metadata(data, dynamicPrefix+rand.Text(), allowed)
	if err != nil {
		return nil, err
	}
	now := date.Now(ctx)
	if err = db.Table("mcp_clients").Insert(ctx, c.values(now)); err != nil {
		return nil, err
	}
	return map[string]any{"client_id": c.ID, "client_id_issued_at": now.Unix(), "client_name": c.Name, "redirect_uris": c.RedirectURIs, "grant_types": c.client("").GetGrantTypes(), "response_types": []string{"code"}, "token_endpoint_auth_method": publicAuth, "scope": strings.Join(c.Scopes, " ")}, nil
}

func lookup(ctx context.Context, id string) (registration, error) {
	row, err := db.Table("mcp_clients").WhereEq("id", id).First[registeredClient](ctx)
	if db.IsNotFound(err) {
		return registration{}, oauth2.ErrNotFound
	}
	if err != nil {
		return registration{}, err
	}
	return registration{ID: id, Name: row.Name, RedirectURIs: row.RedirectURIs.V, Scopes: row.Scopes.V}, nil
}

type publicClient struct {
	*oauth2.DefaultJARClient
	name     string
	document bool
}

func (c *publicClient) IsClientIDMetadataDocumentClient() bool { return c.document }
func (r Registry) Lookup(ctx context.Context, id, resource string) (oauth2.Client, error) {
	if !r.automatic || !strings.HasPrefix(id, dynamicPrefix) || len(id) > 128 {
		return r.Client(id, resource)
	}
	c, err := lookup(ctx, id)
	if err != nil {
		return nil, err
	}
	return &publicClient{c.client(resource), c.Name, false}, nil
}

func (r Registry) AllowsScope(ctx context.Context, id, resource, scope string) (bool, error) {
	c, err := r.Lookup(ctx, id, resource)
	if errors.Is(err, oauth2.ErrNotFound) && ValidMetadataURL(id) {
		c, err = r.Document(ctx, id, resource)
	}
	if errors.Is(err, oauth2.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return slices.Contains(c.GetScopes(), scope), nil
}

func (r Registry) DisplayName(c oauth2.Client) string {
	if client, ok := c.(*publicClient); ok {
		return client.name
	}
	return r.Name(c.GetID())
}

func (r Registry) Discover(ctx context.Context, id, resource string, fetch func(context.Context, string) ([]byte, error)) (oauth2.Client, error) {
	if !r.automatic || !ValidMetadataURL(id) || id == resource {
		return nil, oauth2.ErrNotFound
	}
	data, err := fetch(ctx, id)
	if err != nil {
		return nil, oauth2.ErrNotFound
	}
	c, err := metadata(data, id, r.Scopes())
	if errors.Is(err, errIdentityMismatch) {
		if revokeErr := db.Transaction(ctx, func(ctx context.Context) error {
			if _, err := db.Table("mcp_grants").WhereEq("client_id", id).Delete(ctx); err != nil {
				return err
			}
			_, err := db.Table("mcp_clients").WhereEq("id", id).Delete(ctx)
			return err
		}); revokeErr != nil {
			return nil, revokeErr
		}
	}
	if err != nil {
		return nil, oauth2.ErrNotFound
	}
	_, err = db.Table("mcp_clients").Upsert(ctx, []db.Values{c.values(date.Now(ctx))}, []string{"id"}, []string{"name", "redirect_uris", "scopes", "registered_at"})
	if err != nil {
		return nil, err
	}
	return &publicClient{c.client(resource), c.Name, true}, nil
}

func (r Registry) Document(ctx context.Context, id, resource string) (oauth2.Client, error) {
	if !r.automatic || !ValidMetadataURL(id) || id == resource {
		return nil, oauth2.ErrNotFound
	}
	c, err := lookup(ctx, id)
	if err != nil {
		return nil, err
	}
	return &publicClient{c.client(resource), c.Name, true}, nil
}

func (r Registry) Label(id string, registered *string) string {
	if name := r.Name(id); name != "" || !r.automatic || registered == nil {
		return name
	}
	if u, err := url.Parse(id); err == nil && u.Hostname() != "" {
		return *registered + " · " + u.Hostname()
	}
	return *registered + " · " + id
}
