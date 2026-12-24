# SUP-42 · EET timing boundaries

[Register](../../../README.md) · [Czechia / eet](../../../support.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Calculate certificate service polling and token expiry times.

## Legal basis

**Scope** EET 2.0 certificate API v2, token and polling arithmetic for 2027

[CA EET v2, pp. 5–7](https://eet.gov.cz/assets/cs/cmsmedia/pro-vyvojare/CAEET_postupy_zadost_certifikat_v2.pdf#page=5) requires expiry later than issue and at most five minutes later. The 300-second difference meets the inclusive upper bound. The service supplies the delay in seconds through `pollAfterSeconds` and `Retry-After`. Using the body value gives the specified delay. This check covers well-formed responses and token timing only. Certificate validity at an exact expiry instant is separate.

See [TAX-53](TAX-53-eet-renewal-window.md).

## Current implementation

[caeet.go](../../../../../support/caeet/caeet.go#L104), [caeet.go](../../../../../support/caeet/caeet.go#L191), [eet.go](../../../../../support/eet/eet.go#L103)

## Formula and rounding

Convert provider polling seconds to a duration. CA request tokens expire five minutes after issue in Unix seconds. EET sending rejects expiry strictly before send time. Renewal refuses a new request at or after expiry under [TAX-53](TAX-53-eet-renewal-window.md).

## Expected calculation and worked example

A token issued at 10:00 expires at 10:05. A 45-second polling instruction at 10:00 schedules 10:00:45.

## Edge cases

Check exact certificate expiry, where sending and starting a renewal use different comparisons.

## Tests

[Scenario review](../../../combination-audit.md#eet-for-2027) · 24 December 2026

Related scenarios: [test](../../../../../support/caeet/caeet_test.go#L102).
