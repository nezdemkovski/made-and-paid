# Made & Paid

Keep only decisions that are hard to infer from the code. Put business examples in tests.
Link to existing instructions instead of repeating them.

## Product boundaries

- A company can use the full shared product without a local tax module. Name capabilities by
  purpose. Only the issuer’s permanent country selects local rules. Never infer them from the
  customer, currency, document language or interface language.
- Check membership permissions, country capabilities and OAuth scopes independently. Recheck
  access in the target company when executing queued work or retrying an approved MCP request.
  Approval covers one exact change. Retries must be idempotent. Drafting, issuing and sending require distinct user intent.
  Only customer email queues, enabling or changing automatic invoices, resuming invoice
  schedules and changing active automatic email recipients need browser approval.
  Warn in chat before fiscalised issuance.
- Localize public landing URLs only. Keep application routes identical across languages.
  Exclude account pages, shared documents and downloads from indexing.
- Avoid compatibility paths for superseded pre-release formats. Keep the baseline migration
  intact. Add schema changes in new migrations and preserve existing installations.

## Financial correctness

- When adding a calculation, create its documentation page. When changing a calculation,
  update its page. In both cases, update the [calculation register](docs/calculations/README.md)
  in the same change and follow the [review procedure](CONTRIBUTING.md#calculation-changes).
- Verify Czech accounting and tax changes against authoritative sources for the applicable
  period. Keep estimates within verified years. An empty report cannot establish that a user
  has no filing obligation.
- Use GOBL for financial calculations and exact decimals for database arithmetic. The browser
  may convert amounts to numbers for chart geometry only. Reject unsupported precision.
- **Operand order can change the result.** GOBL’s `a.Add(b)` and `Percentage.Of(a)` can round to
  the precision of `a`. Use the decimal helpers for intermediate results. Round half away from
  zero at the required boundary.
- GOBL mutates documents during calculation. Copy inputs unless the caller explicitly transfers
  ownership through an `Owned` function. Review GOBL upgrades separately from other changes.

## Implementation choices

- Before using a Laravel for Go API, consult the installed framework docs and load the matching
  `laravel/go` skill. Prefer built-in features that cover the required behaviour.
- Write code in English. Omit comments, including doc comments. Keep directives and upstream
  shadcn comments. Omit generated attribution and co-author trailers from commits and PRs.
- Use Conventional Commits (`type(scope): summary`, scope optional) for commit subjects and PR
  titles. Release notes come from commit subjects, including direct pushes to `main`.
  Use `feat`, `fix` or `perf` for user-facing changes. Mark breaking changes with `!` and
  explain the upgrade in the commit body.
- Define closed sets once as typed constants in Go or `as const` objects with derived types in
  TypeScript. Reuse members in comparisons, defaults, lookups and SQL parameters. Leave
  translation keys, URLs, CSS classes and form field names as strings.
- Write original copy for small business owners in every supported language together. Use
  English as the fallback. Preserve explicit translations. Check all supported languages of
  changed documents and emails. Distinguish saved, scheduled, sent and delivered.
- Add a language as data only: an entry in [languages/languages.json](languages/languages.json)
  and its catalogs in `lang/<tag>.json` and `resources/js/i18n/locales/<tag>`. Server text uses
  the framework's `lang.Get` with short namespaced keys, not English text, because identical
  English words translate differently by context. Pass the reader's language in the context
  with `languages.In`. Never branch on a language in
  code. A regional variant holds only the words that differ from its parent. Label a party's
  identifiers by that party's country (the document language's country when it has none).
- Add control variants to shared components. Use semantic colour pairs, type and spacing tokens.
  Keep print colours, user branding and fixed artwork separate from the UI palette.
- Define new colour roles in OKLCH for both themes. Measure contrast after blending against
  the rendered background. Require 4.5:1 for normal text and 3:1 for large text, meaningful
  graphics, control boundaries and focus indicators. Give status a cue beyond colour.
- Preserve the opening wordmark and running cat animation and the closing logo with the
  sleeping cat. Respect reduced motion.

## Tests and verification

- For frontend changes, cover the affected screens and states in the
  [PR screenshot suite](tests/e2e/tests/screenshots.spec.ts) with synthetic data.
  Verify the Frontend screenshots artifact and link it in the PR.
- Name the concrete regression a test would catch. Extend a neighbouring scenario where possible.
  Skip trivial getters, framework internals, source-text checks, test counts and assertions
  about imaginary or removed features.
- Prefer HTTP feature tests with real PostgreSQL. Test pure calculations beside the code and
  browser behaviour in Playwright. Fake external effects and use synthetic data. Keep broad
  simulations, mutation campaigns and load tests outside the normal suite.
- For a rejection, start from a valid request and change one condition. Assert the exact error
  and verify that no forbidden write or queued work occurred. For success, check the visible
  result and relevant side effects, including events and exported values.
- Reproduce bugs before fixing them. For new coverage, temporarily break the behaviour,
  confirm the intended failure and restore it. Derive expected amounts independently and
  exercise rounding boundaries.
- Exercise shared workflows with CZ/CZK, DE/EUR and US/USD. Vary the interface language and
  customer country independently. Check isolation across companies and memberships.
- For palette changes extend the [contrast suite](tests/e2e/tests/theme-contrast.spec.ts)
  and inspect both themes with keyboard focus, hover, selection and errors.
- Follow the [focused local checks](CONTRIBUTING.md#local-checks) during development and on
  follow-ups. Fix failures and report what ran, what you reused and any coverage gaps.
  Browser tests recreate their database. Use a disposable one.

## In an Amp orb

- [.agents/setup](.agents/setup) installs the toolchain and Chromium, starts the Compose services
  and seeds the `laravel` database. Run `amp orb services ensure` for the app and its portal URL.
  Sign in as `demo@made-and-paid.test` with `demo-password-123`. It opens Javor & Lípa s.r.o., a
  Czech VAT payer with two years of documents, payments, statements, stock, deals and tasks from
  the [sample seeder](tests/e2e/server/sample.go). The account switcher also holds Demo s.r.o.,
  the only data browser tests seed. Dates follow the seeding day; to move them to today, run
  `BROADCAST_CONNECTION=discard go run ./tests/e2e/server migrate:fresh --seeder sample`.
- The portal serves built assets because a browser cannot load Vite from a second portal.
  Reload the page after a frontend change. Live updates are off there; test them with
  `pnpm run e2e`, which starts its own Reverb.
- Before the [full Go test command](CONTRIBUTING.md#optional-full-checks) or `pnpm run e2e`,
  stop the portal's `web`, `queue` and `assets` services with `amp orb service stop <name>`:
  they compete for cores and memory.
