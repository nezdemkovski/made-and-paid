package mcpoauth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"time"

	"authelia.com/provider/oauth2"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/mcpoauth/clients"
	"app/models"
)

type store struct {
	clients  clients.Registry
	resource string
	cfg      *oauth2.Config
}

func digest(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func (s store) GetClient(ctx context.Context, id string) (oauth2.Client, error) {
	return s.clients.Lookup(ctx, id, s.resource)
}

func (store) ClientAssertionJWTValid(context.Context, string, string) error {
	return oauth2.ErrInvalidClient
}

func (store) SetClientAssertionJWT(context.Context, string, string, time.Time) error {
	return oauth2.ErrInvalidClient
}

func (store) SetPKCEChallengeUsed(ctx context.Context, id, challenge string, expires time.Time) error {
	n, err := db.Table("mcp_challenges").InsertOrIgnore(ctx, db.Values{"digest": digest(id + "\x00" + challenge), "expires_at": expires})
	if err == nil && n == 0 {
		return oauth2.ErrPKCEChallengeReused
	}
	return err
}

func sessions(k models.MCPSessionKind, key string) *db.Query {
	return db.Table("mcp_sessions").WhereEq("kind", k).WhereEq("digest", digest(key))
}

func seal(ctx context.Context, r oauth2.Requester) (string, error) {
	raw, err := json.Marshal(r)
	if err != nil {
		return "", err
	}
	return crypt.EncryptString(ctx, string(raw))
}

func save(ctx context.Context, k models.MCPSessionKind, key string, r oauth2.Requester) error {
	payload, err := seal(ctx, r)
	if err != nil {
		return err
	}
	return db.Table("mcp_sessions").Insert(ctx, db.Values{"grant_id": r.GetID(), "kind": k, "digest": digest(key), "payload": payload})
}

func (s store) load(ctx context.Context, k models.MCPSessionKind, key string) (oauth2.Requester, error) {
	grant, err := db.Table("mcp_grants").WhereRaw("id = (select grant_id from mcp_sessions where kind = ? and digest = ?)", k, digest(key)).
		WhereGt("expires_at", date.Now(ctx)).
		LockForUpdate().Select("id", "client_id").
		SelectRaw(`(select coalesce(jsonb_agg(distinct permission), '[]'::jsonb) from mcp_grant_companies c
 join memberships m on m.id=c.membership_id join accounts a on a.id=m.account_id
 cross join lateral jsonb_array_elements_text(c.scopes) as permissions(permission)
 where c.grant_id=mcp_grants.id and c.expires_at>? and m.user_id=mcp_grants.user_id and m.accepted_at is not null and not a.mcp_disabled) as scopes`, date.Now(ctx)).First[struct {
		ID       string
		ClientID string
		Scopes   db.JSON[[]string]
	}](ctx)
	if db.IsNotFound(err) {
		return nil, oauth2.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	client, err := oauth2.GetClient(ctx, s.cfg, s, grant.ClientID)
	if err != nil {
		return nil, err
	}
	row, err := sessions(k, key).WhereEq("grant_id", grant.ID).First[struct {
		Payload string
		Active  bool
	}](ctx)
	if db.IsNotFound(err) {
		return nil, oauth2.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	plain, err := crypt.DecryptString(ctx, row.Payload)
	if err != nil {
		return nil, err
	}
	req := &oauth2.Request{Session: &oauth2.DefaultSession{}, Client: client}
	if err = json.Unmarshal([]byte(plain), req); err != nil {
		return nil, err
	}
	if req.GetID() != grant.ID {
		return nil, oauth2.ErrNotFound
	}
	req.GrantedScope = slices.DeleteFunc(req.GrantedScope, func(scope string) bool { return !slices.Contains(grant.Scopes.V, scope) })
	if len(req.GrantedScope) == 0 || k == models.MCPSessionRefresh && !req.GrantedScope.Has(Offline) {
		return nil, oauth2.ErrNotFound
	}
	for _, scope := range req.GetGrantedScopes() {
		if !slices.Contains(client.GetScopes(), scope) {
			return nil, oauth2.ErrNotFound
		}
	}
	if redirect := req.GetRequestForm().Get("redirect_uri"); redirect != "" && !slices.Contains(client.GetRedirectURIs(), redirect) {
		return nil, oauth2.ErrNotFound
	}
	if !row.Active {
		if k == models.MCPSessionCode {
			return req, oauth2.ErrInvalidatedAuthorizeCode
		}
		return req, oauth2.ErrInactiveToken
	}
	return req, nil
}

func deactivate(ctx context.Context, k models.MCPSessionKind, key string, used error) error {
	n, err := sessions(k, key).WhereEq("active", true).Update(ctx, db.Values{"active": false})
	if err == nil && n == 0 {
		return used
	}
	return err
}

func revoke(ctx context.Context, k models.MCPSessionKind, grant string) error {
	_, err := db.Table("mcp_sessions").WhereEq("grant_id", grant).WhereEq("kind", k).Update(ctx, db.Values{"active": false})
	return err
}

func (store) CreateAuthorizeCodeSession(ctx context.Context, key string, r oauth2.Requester) error {
	return save(ctx, models.MCPSessionCode, key, r)
}

func (s store) GetAuthorizeCodeSession(ctx context.Context, key string, _ oauth2.Session) (oauth2.Requester, error) {
	return s.load(ctx, models.MCPSessionCode, key)
}

func (store) CreatePKCERequestSession(ctx context.Context, key string, r oauth2.Requester) error {
	return save(ctx, models.MCPSessionPKCE, key, r)
}

func (s store) GetPKCERequestSession(ctx context.Context, key string, _ oauth2.Session) (oauth2.Requester, error) {
	return s.load(ctx, models.MCPSessionPKCE, key)
}

func (store) DeletePKCERequestSession(ctx context.Context, key string) error {
	_, err := sessions(models.MCPSessionPKCE, key).Delete(ctx)
	return err
}

func (store) CreateAccessTokenSession(ctx context.Context, key string, r oauth2.Requester) error {
	return save(ctx, models.MCPSessionAccess, key, r)
}

func (s store) GetAccessTokenSession(ctx context.Context, key string, _ oauth2.Session) (oauth2.Requester, error) {
	return s.load(ctx, models.MCPSessionAccess, key)
}

func (store) DeleteAccessTokenSession(ctx context.Context, key string) error {
	_, err := sessions(models.MCPSessionAccess, key).Delete(ctx)
	return err
}

func (store) CreateRefreshTokenSession(ctx context.Context, key string, _ string, r oauth2.Requester) error {
	return save(ctx, models.MCPSessionRefresh, key, r)
}

func (s store) GetRefreshTokenSession(ctx context.Context, key string, _ oauth2.Session) (oauth2.Requester, error) {
	return s.load(ctx, models.MCPSessionRefresh, key)
}

func (store) DeleteRefreshTokenSession(ctx context.Context, key string) error {
	_, err := sessions(models.MCPSessionRefresh, key).Delete(ctx)
	return err
}

func (store) InvalidateAuthorizeCodeSession(ctx context.Context, key string) error {
	return deactivate(ctx, models.MCPSessionCode, key, oauth2.ErrInvalidatedAuthorizeCode)
}

func (store) RevokeAccessToken(ctx context.Context, id string) error {
	return revoke(ctx, models.MCPSessionAccess, id)
}

func (store) RevokeRefreshToken(ctx context.Context, id string) error {
	return revoke(ctx, models.MCPSessionRefresh, id)
}

func (store) UpdateRefreshTokenSession(ctx context.Context, key string, r oauth2.Requester) error {
	payload, err := seal(ctx, r)
	if err != nil {
		return err
	}
	_, err = sessions(models.MCPSessionRefresh, key).WhereEq("grant_id", r.GetID()).Update(ctx, db.Values{"payload": payload})
	return err
}

func (store) RotateRefreshToken(ctx context.Context, id, key string) error {
	if err := deactivate(ctx, models.MCPSessionRefresh, key, oauth2.ErrInactiveToken); err != nil {
		return err
	}
	return revoke(ctx, models.MCPSessionAccess, id)
}

func (store) CreateClient(context.Context, oauth2.Client) error { return oauth2.ErrUnauthorizedClient }

func (store) UpdateClient(context.Context, string, oauth2.Client) error {
	return oauth2.ErrUnauthorizedClient
}

func (store) DeleteClient(context.Context, string) error { return oauth2.ErrUnauthorizedClient }

var _ oauth2.Storage = store{}
