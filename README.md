<h1 align="center">
  <a href="https://madeandpaid.app"><img src=".github/assets/made-and-paid.svg" width="100%" alt="Made &amp; Paid"></a>
</h1>

<p align="center">
  <strong>AI-first invoicing and bookkeeping for freelancers and small teams.</strong><br>
  Run your business from anywhere. Work in the app or connect your own AI assistant via MCP.
</p>

<p align="center">
  <a href="https://madeandpaid.app"><strong>Open Made &amp; Paid ↗</strong></a> &nbsp; · &nbsp;
  <a href="#ai-assistants">AI assistants</a> &nbsp; · &nbsp;
  <a href="#run-it-locally">Run locally</a> &nbsp; · &nbsp;
  <a href="#self-hosting">Self-host</a> &nbsp; · &nbsp;
  <a href="CONTRIBUTING.md">Contribute</a>
</p>

<p align="center">
  <strong>Languages</strong> &nbsp; · &nbsp; <a href="README.cs.md" lang="cs">Čeština</a> &nbsp; · &nbsp; <a href="README.de.md" lang="de">Deutsch</a>
</p>

![Dashboard showing overdue payments, cash to collect, monthly totals and recent invoices for a demo company](public/dashboard.png)

## AI assistants

Connect ChatGPT, Claude Code, Cursor or another [MCP](mcpserver) assistant in **Settings → AI assistants**.

## From estimate to payday

Turn an accepted estimate into an invoice and send your client a PDF or a private link.
For a monthly retainer, set up a recurring invoice once. When a client pays in two
instalments, record the first payment and keep the balance visible until the second arrives.

| When you need to… | Open… |
| --- | --- |
| Find out what’s late | **Dashboard** · Put overdue invoices, balances and a 30-day cash flow forecast side by side. Each teammate gets their own layout per company. |
| Reconcile a statement | **Bank and cash** · Import a CSV and match incoming and outgoing payments to invoices and expenses. |
| Get receipts off your desk | **Inbox** · Upload receipts and turn them into expenses with the originals attached. |
| Track what’s on the shelf | **Inventory** · Follow stock movements as you receive purchases and issue invoices. |
| See how the month went | **Reports** · Compare what you invoiced with what you actually received. |

## Country support

Create a company in **any country**. Estimates, invoices, recurring billing, expenses, payment
matching, inventory and financial reports work across countries. The company country sets its
accounting currency. Choose the invoice currency and document language independently of the
English, Czech or German interface, which comes in variants for Germany and Austria.

**Czechia is the first country with a [local tax module](support/tax/countries/cz).**

- VAT returns, control statements and recapitulative statements in EPO XML, plus VAT threshold tracking.
- Income tax and social and health insurance estimates for self-employed people (OSVČ).
- ARES company lookup, ČNB exchange rates, payment QR codes, variable symbols and ISDOC invoices.
- EET 2.0 sales reporting with certificate setup and per-invoice status.

Other countries have the shared bookkeeping tools. Choosing a currency or a customer address
doesn’t enable local tax filing.

## Run it locally

You’ll need **Go**, **Node.js**, **pnpm** and **Docker Compose**. See [go.mod](go.mod) for the
Go requirement and [package.json](package.json) for the supported Node.js versions and pnpm release.

Compose starts PostgreSQL, Gotenberg for PDFs and Mailpit for test email. The app runs on your host.
Run these commands from the root of a fresh clone.

If you already run development services, run `docker compose down` with the old file before updating. Keep the database volume. The development stack now uses the project name `made-and-paid-dev`.

```sh
cp .env.example .env
docker compose -f compose.dev.yaml up -d --wait
pnpm install --frozen-lockfile
go run . key:generate
go run . migrate
pnpm run dev
```

Open [localhost:8000](http://localhost:8000) and create the owner account. Choose the company
country carefully because it is permanent. Press <kbd>N</kbd> on the dashboard
to create an invoice. Send it to a test address and open [Mailpit](http://localhost:8026)
to see what your client would receive.

<details>
<summary><strong>Local services and ports</strong></summary>

| Process | Local address | Started by |
| --- | --- | --- |
| Web app | `localhost:8000` | `pnpm run dev` |
| Queue worker | Database queue | `pnpm run dev` |
| Reverb | `localhost:8080` | `pnpm run dev` |
| Vite | `localhost:5173` | `pnpm run dev` |
| PostgreSQL | `127.0.0.1:5452` | Compose |
| Gotenberg | `127.0.0.1:3041` | Compose |
| Mailpit | SMTP on `1026`, inbox on `8026` | Compose |

To exercise scheduled reminders or recurring invoices, run `go run . schedule:work` in a second terminal.
For later sessions, start Compose and run `pnpm run dev` again. Keep your existing `.env` and app key.

</details>

## Self-hosting

### Docker Compose

Copy `compose.yaml` from the [latest release](https://github.com/nezdemkovski/made-and-paid/releases/latest) source archive into a new empty folder with a unique name.
If you pin an image with `MP_IMAGE`, use the Compose file from the same release.
Use Docker Compose with support for volume subpaths. Run these commands in that folder.

```sh
docker compose up -d
docker compose ps
```

Open http://localhost:8000 and create the owner before allowing others to connect.
Check `/up` and, after a minute, `/api/health/progress`. For startup errors run
`docker compose logs init rustfs bucket migrate`. RustFS stores uploads in the private
`made-and-paid` S3 bucket on the `storage` volume. Compose creates the bucket automatically.
The S3 endpoint is available only inside the Compose network.

In the folder’s `.env`, set `MP_IMAGE` to pin a release (default `ghcr.io/nezdemkovski/made-and-paid:latest`).
For a reverse proxy set `MP_URL` to the external origin including its port and
`MP_TRUSTED_PROXIES` to the proxy address. Change `MP_BIND` only if the proxy cannot
reach `127.0.0.1:8000`. Set `MP_SMTP_URL` and `MP_MAIL_FROM` to enable outgoing mail.
The app answers only on the host in `MP_URL` and its subdomains. List other hostnames or IP addresses,
separated by commas, in `MP_TRUSTED_HOSTS`. Use `*` only behind a proxy that requires its own login.
Otherwise a forged host can end up in password reset links.
Without system email, share invitation links manually. Password reset links require system email.
A company can configure its own SMTP server for invoices and estimates.
If `MP_URL` is a public address, document, invitation and calendar links always use it. Otherwise
customers get the PDF by email instead of a link.

With an HTTPS origin in `MP_URL`, Compose enables MCP automatically. Open **Settings → AI assistants**
to connect an assistant. Plain HTTP leaves MCP off. Set `MCP_ENABLED=false` to disable it on HTTPS.

Use plain HTTP only on a network you trust. Except on localhost, browsers cannot encrypt page history
over HTTP, so on a shared computer the Back button may show earlier pages after you sign out.
Close the tab when you finish.

Before updating, run `docker compose down` without `-v`. Back up all three volumes together
(`config` contains the encryption key, plus `database` and `storage`). Keep the backup private. Run `docker compose pull` then `docker compose up -d`.
Migrations run automatically. To restore, stop the stack and restore the whole set with
the matching image versions before starting it again.

### Other deployments

Use the [Dockerfile](Dockerfile) to build the app or deploy the [Helm chart](charts/made-and-paid).
The [Compose file](compose.dev.yaml) supplies local development services. Its mail stays in Mailpit.

```sh
docker build --build-arg VITE_SOURCE_REVISION="$(git rev-parse HEAD)" -t made-and-paid .
docker run --rm -e APP_ENV=local made-and-paid key:generate --show
```

Build from a clean checkout. The **Source code** link in the account menu opens the exact
revision on GitHub. For a fork, pass `--build-arg VITE_SOURCE_REPOSITORY=https://github.com/OWNER/REPO`
without a trailing slash. The release workflow sets both values automatically.

The one-off generator uses local mode so it can run before the database is configured.
Store the generated `APP_KEY` in your secret manager **once per installation**. Keep it with
your backups. All processes need the same key and access to the same database and files.

- Set `APP_ENV=production`, `APP_DEBUG=false` and `APP_URL` to your public HTTPS origin.
- Set `SESSION_DRIVER=database`, `CACHE_STORE=database` and `QUEUE_CONNECTION=database`.
- Configure `DATABASE_URL`, persistent file storage, `PDF_SERVICE_URL` and outbound mail.
  Use addresses reachable from the containers. See [environment variables](.env.example)
  and [Helm values](charts/made-and-paid/values.yaml).
- Run `migrate --force` before starting the new version. **Keep a fresh installation private until you
  create the first owner.** Anyone who can reach an empty instance can register first.
  Open the app and enter company details, email and a password, or run `owner:create`
  before exposing the service. With `ALLOW_SIGNUP=false`, subsequent users need invitations.
- The marketing site is off by default. To keep serving it when upgrading, explicitly set
  `LANDING_ENABLED=true` or Helm `landingEnabled=true`. Otherwise the root and localized
  landing URLs open setup, sign-in or the dashboard. The public Railway site opts in.
- To count visits with [Plausible](https://plausible.io), set `PLAUSIBLE_URL` to its origin.
  Add a site named after the `APP_URL` host. Without it, no analytics are sent.

| Run the same image as | Container arguments |
| --- | --- |
| Web server | Default command, port `8000` |
| Background worker | `queue:work` |
| Scheduler | `schedule:work` |
| Live updates | `reverb:start` when using Reverb |

> [!IMPORTANT]
> If your development database has only some of the original migrations, back it up and
> run the full migration set from the last build before consolidation. The new build
> skips schema creation when the initial migration is already recorded.

### Kubernetes

Use an external PostgreSQL database with `uuidv7()` support. Before installing, create
the `made-and-paid-env` Secret in the release namespace. The default chart needs
`APP_KEY`, `DATABASE_URL`, `PDF_SERVICE_TOKEN`, `AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY`.
See [values.yaml](charts/made-and-paid/values.yaml) for storage, SMTP and proxy settings.

Set `IMAGE_REPOSITORY` and `IMAGE_TAG` to a published image and replace the example domain and email.

```sh
helm upgrade --install made-and-paid ./charts/made-and-paid \
  --set-string appUrl=https://billing.example.com \
  --set-string config.mailFromAddress=billing@example.com \
  --set-string image.repository="$IMAGE_REPOSITORY" \
  --set-string image.tag="$IMAGE_TAG" --wait
```

Published charts pin the application and migration job to the release version.
The source chart defaults to `latest`. Set `image.tag` to pin a specific build.
Helm runs migrations before install and upgrade and prints
the command to create the first owner. For local HTTP only, set `mcp.enabled=false`.

The [Railway configuration](.railway) uses the hosted service’s domain and email settings.
You can skip it entirely for self-hosting.

## Integrations

**HTTP API** · Create credentials in [Settings → API credentials](http://localhost:8000/settings/user/api-credentials)
on your local instance. Exchange them at `POST /api/oauth/token` and use the bearer token with
`/api/accounts/{account}`. Browse the [API routes](routes/api.go) or subscribe to webhooks.

**MCP** · Point your [AI assistant](#ai-assistants) at `https://your-domain.example/mcp` and sign in via OAuth.

## Inside the project

[Laravel for Go](https://laravel.com/go/docs) serves an [Inertia](https://inertiajs.com/) app
built with React and TypeScript. [GOBL](https://gobl.org/) powers the financial calculations.

Start with the [architecture guide](AGENTS.md), [domain actions](actions) or
[calculation library](support/tax). The [contribution guide](CONTRIBUTING.md) covers local checks
and the [contributor agreement](CLA.md). Please [report security issues privately](SECURITY.md).

## Disclaimer

Made & Paid helps you prepare invoices, keep records and calculate taxes. It does not provide
accounting, tax or legal advice.

- **Before you issue an invoice or file a return**, check the details, tax treatment and totals.
  Review changes proposed by an AI assistant before approving them.
- **When you export a return**, you still need to submit it and confirm that the tax authority
  accepted it. Keep your records for the period required by the rules that apply to your business.
- **If you self-host**, secure access, install updates and back up your database, uploaded files
  and encryption key (`APP_KEY`). Store the key separately and test that you can restore everything.

Under the AGPL, Made & Paid is provided “as is”, without warranty, to the extent permitted by law.
The limits on liability, including for lost or inaccurate data, are set out in
[sections 15–17 of the license](LICENSE#L587-L617). Applicable law or a written agreement may
give you additional rights.

## License

Copyright © 2026 Yuri Nezdemkovski and contributors.

Made & Paid is free software under the [GNU Affero General Public License, version 3 only](LICENSE)
(`AGPL-3.0-only`). You may run it for your own business or offer paid hosting under that license.
If you modify the program, prominently offer everyone who interacts with your modified version over
a network free access to its corresponding source. When distributing builds, follow section 6 as well.

Third-party material retains its own terms. See the [shadcn UI](LICENSES/shadcn.txt),
[DM Sans](LICENSES/dm-sans.txt), [Bricolage Grotesque](LICENSES/bricolage-grotesque.txt),
[Bodoni Moda](LICENSES/bodoni-moda.txt)
and [IBM Plex Sans](resources/fonts/LICENSE) notices.

The Docker image contains Go dependency notices under `/app/LICENSES/go`. The source of
`go-cleanhttp` and `go-retryablehttp` is available under MPL-2.0 in the respective directories
under `/app/LICENSES/go/github.com/hashicorp/`. Browser bundle notices are available at
`/build/third-party-licenses.md` on your installation.

See [commercial licensing](COMMERCIAL.md) for alternative terms and [brand guidelines](TRADEMARK.md)
for use of the name and logo.

<p align="center">
  <img src="resources/js/components/layout/cats/web/rest.svg" width="120" alt="">
</p>
