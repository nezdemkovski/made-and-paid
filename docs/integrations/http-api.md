# HTTP API access

Open **Settings → API access**, confirm your password, and create one token per integration. Select the permissions it needs and copy the token into the integration's secret store. Made & Paid displays the token once. The settings page shows its permissions, expiry and last use.

Send the token in the `Authorization` header over HTTPS on every request.

```sh
curl https://your-domain.example/api/user \
  -H "Authorization: Bearer ${MADE_AND_PAID_API_TOKEN}"
```

| Permission | Scope | Routes |
| --- | --- | --- |
| Read company data | `api:read` | `GET /api/user`, company details, and read endpoints for company data |
| Change company data | `api:write` | Company data mutations, including document actions and task resolutions |
| Manage webhooks | `api:webhooks` | Webhook listing, creation, updates, deletion and delivery retries |

Company endpoints check the token owner's current membership and role. Company owners can manage API webhooks created with the calling token. The settings page lets company owners manage webhooks for their company. See the [API routes](../../routes/api.go) for endpoint groups.

Tokens expire after 90 days. A missing, expired or revoked token returns `401`. A token missing the required scope returns `403` with that scope in the `WWW-Authenticate` header. The API allows up to 400 requests per minute per user, shared by that user's tokens. Revoking a token also deletes its API-created webhooks and their delivery records. Those webhooks stop delivering at expiry and are deleted when Laravel prunes the expired token.

## Upgrading from client credentials

1. Plan a cutover with the operators of any REST integrations. For a self-hosted upgrade, back up the database and stop the app and workers before running the migration. Start them again on the upgraded version.
2. Create new scoped tokens under **Settings → API access**. Replace each client's exchange with a direct `Authorization: Bearer` header. The migration invalidates existing REST credentials and exchanged tokens. `POST /api/oauth/token` is removed.
3. Review the old API-created webhooks under **Settings → Webhooks**. The migration keeps their configuration and delivery history, pauses them, and marks pending deliveries as failed. Resume a webhook there to manage it from Settings, or create a new webhook with the replacement token to manage it through the API. Configure the receiver with the new signing secret when creating a new webhook.

The REST API uses [Laravel personal access tokens](https://github.com/laravel/go-framework/blob/v0.7.0/docs/api-authentication.md). MCP integrations continue to sign in through the delegated OAuth flow.
