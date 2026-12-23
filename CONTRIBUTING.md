# Contributing to Made & Paid

## Where to start

- **Found a bug?** Search existing issues first. Include the commit or image tag, installation
  method, steps to reproduce, and expected and actual results. For a calculation, include the
  company country, currency, dates, rates and amounts in a small example with invented data.
- **Planning a feature?** Discuss the workflow and who needs it in an issue before starting
  a large change. Small fixes and documentation improvements can go straight to a pull request.
- **Found a security issue?** [Report it privately](SECURITY.md). Keep credentials, private
  documents and real customer data out of issues, logs, screenshots and test fixtures.

## Before your first pull request

Read the [contributor agreement](CLA.md). You retain copyright and allow the project to offer
your contributions under both [AGPL-3.0-only](LICENSE) and [commercial terms](COMMERCIAL.md).
Each contributor must accept the agreement once per version. Follow the instructions in the
agreement. A Git sign-off alone does not record acceptance.

## Sending a change

Follow [Run it locally](README.md#run-it-locally) in your fork. Create a branch from
`main` and keep each pull request focused on one problem.

- Use [Conventional Commits](https://www.conventionalcommits.org/) for commit subjects.
  Describe the change in plain English, for example `fix(invoices): keep the due date when editing a note`.
- Explain the problem, link the relevant issue and list the checks you ran.
- Include before and after screenshots for visual changes.
- Include a regression test for fixes. Keep money calculations in GOBL and translations in language resources.
- List third-party sources and licenses. Never submit production data, private documents or credentials.

## Dependency changes

Public pull requests use [GitHub Dependency Review](.github/workflows/dependency-review.yml)
to check new dependencies and upgrades. Review licenses outside the allowlist before merging.
Check the source of packages with missing metadata. Consider both AGPL distribution and commercial
licensing, including attribution, notices and any source distribution requirements.

Install `go-licenses` using the command in the [Dockerfile](Dockerfile), then inspect both dependency trees.

```sh
pnpm licenses list
go-licenses report --ignore app --include_tests ./...
```

The production image includes Go notices and applicable dependency sources in `/app/LICENSES/go`.
Vite writes browser bundle notices to `public/build/third-party-licenses.md`.

## Local checks

During development, before the first push and on follow-ups, choose checks for what changed.
Reuse passing results while their inputs are unchanged. A push, PR update or unrelated edit
alone never calls for a full run.

| Change | Local checks |
| --- | --- |
| Documentation or agent instructions | Review `git diff` and changed links or examples. Skip application checks. |
| Copy, translations or CSS | Inspect the affected locale or rendered state, including hover or focus where relevant. Check contrast for colour changes. |
| Frontend behaviour | Check touched files and exercise the interaction. Run a focused Playwright spec when useful. |
| Go logic or endpoints | Format touched files with `gofmt -w` and run affected packages or feature cases with their dependencies. For report calculations, start with `go test ./support/tax/reports`. |
| Shared calculations, permissions, migrations or other cross-cutting changes | Trace affected callers and explain why you need broader coverage. Check downstream totals, access boundaries or upgrades as applicable. |

Go tests validate Czech filing and ISDOC exports against the official schemas in `testdata`
with `xmllint` (`libxml2-utils` on Debian and Ubuntu, preinstalled on macOS).

**Browser tests recreate their database** (default `laravel_e2e`). Install their browser with
`pnpm exec playwright install chromium-headless-shell` and use a disposable database. Never
point the suite at your development or production data. Runs with `--headed`, `--ui` or
`--debug` need the full browser from `pnpm exec playwright install chromium`.
The suite runs one worker per core, at most 12; `--workers=N` overrides the count.
For a focused run alongside another suite, choose a separate port and database.

```sh
E2E_APP_PORT=8101 E2E_DB_NAME=laravel_e2e_mine pnpm run e2e --workers=1 home.spec.ts
```

For release workflows or chart changes, install Helm and [Mike Farah’s yq](https://github.com/mikefarah/yq)
with `eval-all` support and run `pnpm run test:release`.

### Optional full checks

Use the full list on request, for release verification or when a specific risk spans the
application. [CI](.github/workflows/ci.yml) checks Go formatting, vet and tests, frontend types
and checks, releases and the [Docker build](Dockerfile), which runs `pnpm run build`.
CI skips Playwright. Run `pnpm run e2e` on demand on a development machine with Chrome and
a disposable database before a release or when a change affects many browser workflows.

The script runs the feature tests in six processes; `FEATURE_WORKERS` overrides the count.
On Linux, Docker's userland proxy relays every query to Postgres. CI and Amp orbs turn it off
with `"userland-proxy": false` in `/etc/docker/daemon.json`.

```sh
gofmt -l .
go vet ./...
go test -count=1 -exec "$PWD/scripts/parallel-feature-tests.sh" ./...
pnpm run types:check
pnpm run check
pnpm run build
pnpm run e2e
```

## Before merging

Check acceptance for every contributor, including co-authors. Verify the signer against the
author and the agreement version in the base branch. Save the original statement, agreement
revision, signer account ID, date and pull request link in a private record. For repeat
contributors, verify the existing record. Check employer permissions and third-party licenses
separately. Leave the pull request open if any required grant is missing.
