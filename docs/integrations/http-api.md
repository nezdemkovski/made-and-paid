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

## Uploading files

Send files as `multipart/form-data` in a field named `file`. Expense attachments and inbox files take the same request.

```sh
curl https://your-domain.example/api/accounts/1/inbox/files \
  -H "Authorization: Bearer ${MADE_AND_PAID_API_TOKEN}" \
  -H "Accept: application/json" \
  -F "file=@receipt.pdf"
```

An inbox file may have up to 4,096 KiB and a name of up to 255 characters. Made & Paid keeps the name from the request and detects the type from the file's content. The response is `201` with the stored file. A file outside the limits returns `422` with the reason under `errors.file`. A request above 26 MiB returns `413`.

### Upgrading from base64 inbox uploads

`POST /api/accounts/{account}/inbox/files` no longer reads the JSON fields `attachment` and `filename`. Send the decoded file in the `file` field instead, and put the old `filename` value in the part's file name: `-F "file=@receipt.pdf;filename=FV-117.isdoc"`. A file name is now required.

## Errors

An error answers with its HTTP status and a JSON body. `message` is English text for people. `code` identifies a rule of Made & Paid, stays stable and is absent when the framework refuses the request, so use the status there. `errors` lists the messages of each rejected field. Some codes add details next to `code`, such as the `item_id` of the stock item that would drop below zero.

```json
{
  "message": "Copies go to at most three addresses",
  "code": "EMAIL_COPY_TOO_MANY",
  "errors": { "email_copy": ["Copies go to at most three addresses"] }
}
```

A rejected form answers `422` with `message` and `errors`. A server failure answers `500` with `{"message": "Server Error"}`.

## Upgrading from the `error` object

Errors used to arrive inside an `error` object. Read `message`, `code` and any details from the top level of the body instead. Codes that only repeated the status are gone, so check the status itself: `BAD_REQUEST` is `400`, `UNAUTHORIZED` is `401`, `FORBIDDEN` is `403`, `NOT_FOUND` is `404`, `METHOD_NOT_ALLOWED` is `405`, `REQUEST_ENTITY_TOO_LARGE` is `413`, `VALIDATION_FAILED` is `422`, `TOO_MANY_REQUESTS` is `429` and `SERVER_ERROR` is `500` or another `5xx`. The `WWW-Authenticate` header of a `401` now names the scope the endpoint needs.

## Upgrading from client credentials

1. Plan a cutover with the operators of any REST integrations. For a self-hosted upgrade, back up the database and stop the app and workers before running the migration. Start them again on the upgraded version.
2. Create new scoped tokens under **Settings → API access**. Replace each client's exchange with a direct `Authorization: Bearer` header. The migration invalidates existing REST credentials and exchanged tokens. `POST /api/oauth/token` is removed.
3. Review the old API-created webhooks under **Settings → Webhooks**. The migration keeps their configuration and delivery history, pauses them, and marks pending deliveries as failed. Resume a webhook there to manage it from Settings, or create a new webhook with the replacement token to manage it through the API. Configure the receiver with the new signing secret when creating a new webhook.

The REST API uses [Laravel personal access tokens](https://github.com/laravel/go-framework/blob/v0.7.0/docs/api-authentication.md). MCP integrations continue to sign in through the delegated OAuth flow.
