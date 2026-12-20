package mcpoauth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"authelia.com/provider/oauth2"
	"authelia.com/provider/oauth2/compose"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/actions"
	"app/identity"
	"app/mcpoauth/clients"
	"app/models"
)

const (
	ClientID = clients.InspectorID
	Callback = clients.InspectorCallback

	Offline        = clients.Offline
	accessLifetime = clients.AccessLifetime
	lifetime       = 30 * 24 * time.Hour
)

type Server struct {
	provider oauth2.Provider
	clients  clients.Registry
	issuer   string
	resource string
}

func New(app config.App, registry clients.Registry) *Server {
	issuer := strings.TrimSuffix(app.URL, "/")
	resource := issuer + ResourcePath
	mac := hmac.New(sha256.New, []byte(app.Key))
	mac.Write([]byte("made-and-paid/mcp/oauth/" + issuer))
	cfg := &oauth2.Config{
		Issuer:                issuer,
		GlobalSecret:          mac.Sum(nil),
		AuthorizeCodeLifespan: 2 * time.Minute,
		AccessTokenLifespan:   accessLifetime,
		RefreshTokenLifespan:  lifetime,
		RefreshTokenScopes:    []string{Offline},
		ScopeStrategy:         oauth2.ExactScopeStrategy,
		ResourceStrategy:      oauth2.ExactResourceStrategy,
	}
	storage := store{registry, resource, cfg}
	if registry.Automatic() {
		cfg.ClientIDMetadataDocumentResolver = storage
		cfg.ClientIDMetadataDocumentReservedIdentifiers = []string{resource}
	}
	compose.ApplyOAuth21Profile(cfg)
	p := compose.Compose(cfg, storage, compose.NewOAuth2HMACStrategy(cfg),
		compose.OAuth2AuthorizeExplicitFactory,
		compose.OAuth2PKCEFactory,
		compose.OAuth2RefreshTokenGrantFactory,
		compose.OAuth2TokenIntrospectionFactory,
		compose.OAuth2TokenRevocationFactory,
	)
	if err := compose.ValidateOAuth21Profile(context.Background(), cfg); err != nil {
		panic(err)
	}
	return &Server{provider: p, clients: registry, issuer: issuer, resource: resource}
}

func (s *Server) authorization(ctx context.Context, query string) (oauth2.AuthorizeRequester, error) {
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, s.issuer+"/oauth/authorize?"+query, nil)
	if err != nil {
		return nil, err
	}
	q, err := url.ParseQuery(query)
	if err != nil {
		return nil, oauth2.ErrInvalidRequest
	}
	for k, values := range q {
		switch k {
		case "response_type", "client_id", "redirect_uri", "code_challenge", "code_challenge_method", "state", "scope", "resource", "response_mode", "prompt":
		default:
			return nil, oauth2.ErrInvalidRequest
		}
		if len(values) != 1 {
			return nil, oauth2.ErrInvalidRequest
		}
	}
	if q.Get("redirect_uri") == "" || q.Get("resource") != s.resource || q.Get("response_type") != "code" {
		return nil, oauth2.ErrInvalidRequest
	}
	if q.Has("prompt") && q.Get("prompt") != "consent" {
		return nil, oauth2.ErrInvalidRequest
	}
	if mode := q.Get("response_mode"); mode != "" && mode != "query" {
		return nil, oauth2.ErrInvalidRequest
	}
	req, err := s.provider.NewAuthorizeRequest(ctx, r)
	if err != nil {
		return nil, err
	}
	if !slices.Contains(req.GetClient().GetRedirectURIs(), q.Get("redirect_uri")) {
		return nil, oauth2.ErrInvalidRequest
	}
	scopes := req.GetRequestedScopes()
	if len(scopes) == 0 || len(scopes) == 1 && scopes.Has(Offline) {
		return nil, oauth2.ErrInvalidScope
	}
	for i, scope := range scopes {
		if !slices.Contains(req.GetClient().GetScopes(), scope) || slices.Contains(scopes[:i], scope) {
			return nil, oauth2.ErrInvalidScope
		}
	}
	return req, nil
}

type Consent struct {
	ClientID   string
	Unverified bool
	ClientName string
	Callback   string
	Scopes     []string
}

func (s *Server) Check(ctx context.Context, query string) (Consent, error) {
	req, err := s.authorization(context.WithValue(ctx, checkDocument{}, true), query)
	if err != nil {
		return Consent{}, err
	}
	id := req.GetClient().GetID()
	return Consent{ClientID: id, Unverified: s.clients.Name(id) == "", ClientName: s.clients.DisplayName(req.GetClient()), Callback: req.GetRedirectURI().String(), Scopes: req.GetRequestedScopes()}, nil
}

type CompanyChoice struct {
	Membership models.Membership
	Scopes     []string
}

func (s *Server) Decide(ctx context.Context, query string, userID int64, companies []CompanyChoice) (string, error) {
	req, err := s.authorization(ctx, query)
	if err != nil {
		return "", err
	}
	result := url.Values{"error": {"access_denied"}, "state": {req.GetState()}}
	if len(companies) > 0 {
		for _, c := range companies {
			if err := actions.CheckMCPScopes(c.Scopes, req.GetRequestedScopes()); err != nil {
				return "", err
			}
			for _, scope := range c.Scopes {
				if !req.GetGrantedScopes().Has(scope) {
					req.GrantScope(scope)
				}
			}
		}
		req.GrantResource(s.resource)
		err = db.Transaction(ctx, func(ctx context.Context) error {
			now := date.Now(ctx)
			duration := accessLifetime
			if req.GetGrantedScopes().Has(Offline) {
				duration = lifetime
			}
			if err := db.Table("mcp_grants").Insert(ctx, db.Values{"id": req.GetID(), "client_id": req.GetClient().GetID(), "user_id": userID, "multiple": len(companies) > 1, "created_at": now, "expires_at": now.Add(duration)}); err != nil {
				return err
			}
			for _, c := range companies {
				m := c.Membership
				membershipID, err := db.Table("memberships").Join("accounts", "accounts.id", "=", "memberships.account_id").WhereEq("memberships.id", m.ID).WhereEq("memberships.user_id", userID).WhereEq("memberships.account_id", m.AccountID).WhereEq("role", m.Role).WhereEq("sections", m.Sections).WhereNotNull("accepted_at").WhereEq("mcp_disabled", false).SharedLock().Select("memberships.id").First[int64](ctx)
				if db.IsNotFound(err) {
					return oauth2.ErrAccessDenied
				}
				if err != nil {
					return err
				}
				expires := now.Add(accessLifetime)
				if slices.Contains(c.Scopes, Offline) {
					expires = now.Add(lifetime)
				}
				if err = db.Table("mcp_grant_companies").Insert(ctx, db.Values{"id": rand.Text(), "grant_id": req.GetID(), "membership_id": membershipID, "direct_writes": true, "scopes": db.NewJSON(c.Scopes), "expires_at": expires}); err != nil {
					return err
				}
			}
			res, err := s.provider.NewAuthorizeResponse(ctx, req, &oauth2.DefaultSession{Subject: strconv.FormatInt(userID, 10)})
			if err != nil {
				return err
			}
			result = res.GetParameters()
			return identity.Record(ctx, userID, actions.MCPAppConnected, req.GetClient().GetID())
		})
		if err != nil {
			if problem, ok := oauth2.AsRFC6749Error(err); ok && problem.CodeField == 400 {
				result = url.Values{"error": {problem.ErrorField}, "state": {req.GetState()}}
			} else {
				return "", err
			}
		}
	}
	result.Set("iss", s.issuer)
	return req.GetRedirectURI().String() + "?" + result.Encode(), nil
}

func (s *Server) Token(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	var req oauth2.AccessRequester
	var res oauth2.AccessResponder
	var problem error
	if err := r.ParseForm(); err != nil || r.URL.RawQuery != "" {
		s.provider.WriteAccessError(r.Context(), w, nil, oauth2.ErrInvalidRequest)
		return
	}
	if len(r.PostForm["resource"]) != 1 || r.PostForm.Get("resource") != s.resource {
		s.provider.WriteAccessError(r.Context(), w, nil, oauth2.ErrInvalidTarget)
		return
	}
	err := db.Transaction(r.Context(), func(ctx context.Context) error {
		req, problem = s.provider.NewAccessRequest(ctx, r.WithContext(ctx), &oauth2.DefaultSession{})
		if problem != nil {
			if oauth2.ErrorToRFC6749Error(problem).CodeField >= 500 {
				return problem
			}
			return nil
		}
		res, problem = s.provider.NewAccessResponse(ctx, req)
		return problem
	})
	if err != nil && problem == nil {
		problem = oauth2.ErrServerError
	}
	if problem != nil {
		s.provider.WriteAccessError(r.Context(), w, req, problem)
		return
	}
	s.provider.WriteAccessResponse(r.Context(), w, req, res)
}

func (s *Server) Revoke(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	err := db.Transaction(r.Context(), func(ctx context.Context) error { return s.provider.NewRevocationRequest(ctx, r.WithContext(ctx)) })
	s.provider.WriteRevocationResponse(r.Context(), w, err)
}
