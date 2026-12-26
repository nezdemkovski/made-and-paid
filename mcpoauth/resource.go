package mcpoauth

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"

	"authelia.com/provider/oauth2"
	mcpauth "github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/oauthex"
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/actions"
	"app/mcpoauth/clients"
	"app/mcpscope"
	"app/models"
)

const ResourcePath = clients.ResourcePath
const MetadataPath = "/.well-known/oauth-protected-resource" + ResourcePath

func (s *Server) Metadata(*web.Request) *web.Response {
	metadata := map[string]any{
		"issuer":                                         s.issuer,
		"authorization_endpoint":                         s.issuer + "/oauth/authorize",
		"token_endpoint":                                 s.resource + "/token",
		"revocation_endpoint":                            s.resource + "/revoke",
		"grant_types_supported":                          s.clients.GrantTypes(),
		"response_types_supported":                       []string{"code"},
		"scopes_supported":                               s.clients.Scopes(),
		"token_endpoint_auth_methods_supported":          s.clients.AuthMethods(),
		"revocation_endpoint_auth_methods_supported":     s.clients.AuthMethods(),
		"code_challenge_methods_supported":               []string{"S256"},
		"authorization_response_iss_parameter_supported": true,
	}
	if s.clients.Automatic() {
		metadata["registration_endpoint"] = s.resource + "/register"
		metadata["client_id_metadata_document_supported"] = true
	}
	return web.JSON(metadata)
}

func (s *Server) AutomaticRegistration() bool { return s.clients.Automatic() }

func (s *Server) ResourceMetadata() http.Handler {
	return mcpauth.ProtectedResourceMetadataHandler(&oauthex.ProtectedResourceMetadata{Resource: s.resource, AuthorizationServers: []string{s.issuer}, ScopesSupported: s.clients.ResourceScopes()})
}

func (s *Server) verify(ctx context.Context, token string, r *http.Request) (*mcpauth.TokenInfo, error) {
	if r.URL.RawQuery != "" {
		return nil, mcpauth.ErrInvalidToken
	}
	use, req, err := s.provider.IntrospectToken(ctx, token, oauth2.AccessToken, &oauth2.DefaultSession{})
	if err != nil || use != oauth2.AccessToken || !req.GetGrantedResource().Has(s.resource) {
		return nil, mcpauth.ErrInvalidToken
	}
	session := req.GetSession()
	return &mcpauth.TokenInfo{Scopes: req.GetGrantedScopes(), Expiration: session.GetExpiresAt(oauth2.AccessToken), UserID: session.GetSubject(), Extra: map[string]any{"grant": req.GetID(), "client": req.GetClient().GetID()}}, nil
}

const clientRequestsPerMinute = 120

func (s *Server) Protect(next http.Handler) http.Handler {
	guard := mcpauth.RequireBearerToken(s.verify, &mcpauth.RequireBearerTokenOptions{ResourceMetadataURL: s.issuer + MetadataPath})
	protected := guard(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		info := mcpauth.TokenInfoFromContext(ctx)
		id, err := strconv.ParseInt(info.UserID, 10, 64)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		grant := info.Extra["grant"].(string)
		rows, err := db.Table("mcp_grant_companies").
			Join("mcp_grants", "mcp_grants.id", "=", "mcp_grant_companies.grant_id").
			Join("memberships", "memberships.id", "=", "mcp_grant_companies.membership_id").
			Join("accounts", "accounts.id", "=", "memberships.account_id").
			Join("companies", "companies.account_id", "=", "accounts.id").
			WhereEq("mcp_grants.id", grant).WhereEq("mcp_grants.user_id", id).WhereEq("memberships.user_id", id).
			WhereNotNull("memberships.accepted_at").WhereEq("accounts.mcp_disabled", false).
			WhereGt("mcp_grant_companies.expires_at", date.Now(ctx)).
			Select("mcp_grants.multiple", "memberships.id", "memberships.account_id", "memberships.role", "memberships.sections", "accounts.name", "companies.country", "mcp_grant_companies.direct_writes", "mcp_grant_companies.scopes").
			OrderBy("memberships.id").Get[struct {
			DirectWrites bool
			Multiple     bool
			ID           int64
			AccountID    int64
			Role         models.Role
			Sections     db.JSON[[]models.Section]
			Name         string
			Country      string
			Scopes       db.JSON[[]string]
		}](ctx)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		var companies []mcpscope.Company
		for _, row := range rows {
			scopes := slices.DeleteFunc(mcpscope.ConsentedScopes(row.Scopes.V, row.DirectWrites), func(scope string) bool { return !slices.Contains(info.Scopes, scope) })
			if len(scopes) == 0 || len(scopes) == 1 && scopes[0] == Offline {
				continue
			}
			companies = append(companies, mcpscope.Company{Name: row.Name, Country: row.Country, Scopes: scopes, Membership: models.Membership{ID: row.ID, AccountID: row.AccountID, UserID: &id, Role: row.Role, Sections: row.Sections}})
		}
		if len(companies) == 0 {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		multiple := rows[0].Multiple
		key := "mcp:" + info.Extra["client"].(string) + ":"
		if multiple {
			key += "user:" + info.UserID
		} else {
			key += strconv.FormatInt(companies[0].Membership.ID, 10)
		}
		if _, err := rate.Attempt(ctx, key, rate.PerMinute(clientRequestsPerMinute)); err != nil {
			if limited, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
				for header, values := range limited.Header() {
					w.Header()[header] = values
				}
				w.WriteHeader(http.StatusTooManyRequests)
			} else {
				w.WriteHeader(http.StatusServiceUnavailable)
			}
			return
		}
		u, err := model.Find[models.User](ctx, id)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		ctx = auth.WithUser(ctx, &u)
		if multiple {
			ctx = mcpscope.WithCompanies(ctx, companies)
		} else {
			company := companies[0]
			n, err := db.Table("mcp_grant_companies").WhereEq("grant_id", grant).WhereEq("membership_id", company.Membership.ID).WhereGt("expires_at", date.Now(ctx)).Update(ctx, db.Values{"last_used_at": date.Now(ctx)})
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			if n == 0 {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			ctx, err = actions.EnterAccountAs(mcpscope.WithScopes(ctx, company.Scopes), company.Membership, &u)
			if err != nil || actions.CountAPIRequest(ctx, company.Membership.AccountID) != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			if mcpscope.Writes(company.Scopes) {
				ctx = actions.WithMCPWriteGrant(ctx, grant)
			}
		}
		next.ServeHTTP(w, r.WithContext(ctx))
	}))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		origins := r.Header.Values("Origin")
		if len(origins) > 1 || len(origins) == 1 && origins[0] != s.issuer {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		protected.ServeHTTP(w, r)
	})
}
