# TAX-53 · EET renewal window

[Register](../../../README.md) · [Czechia / eet](../../../tax.md)

**Verification status** Verified

**Last verified** 23 December 2026, within the scope below

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Select certificates for renewal and schedule subsequent attempts.

## Legal basis

**Scope** EET 2.0, published for 2027

[CA EET v2, pp. 5–7](https://eet.gov.cz/assets/cs/cmsmedia/pro-vyvojare/CAEET_postupy_zadost_certifikat_v2.pdf#page=5) requires renewal before expiry, recommends two to three weeks ahead and specifies polling by server interval.

[RenewEetCertificates](../../../../../actions/eet_renewal.go#L41) selects production certificates with less than 30 calendar days left or a pending request or acknowledgement. [advanceEetRenewal](../../../../../actions/eet_renewal.go#L104) blocks expired new requests, waits 24 hours after recorded failures and uses PollAfter. The earlier start is a product choice. Verify provider acceptance and recovery near expiry.

For the selection and polling arithmetic, exactly 30 days remaining does not trigger a fresh request, 29 days does, and expiry itself blocks one. A server interval of 45 seconds delays the next poll by 45 seconds. The 24-hour failure retry is unrelated to that interval. This verifies the pre-expiry gate and normal polling path only. It cannot guarantee completion before expiry.

## Current implementation

[RenewEetCertificates](../../../../../actions/eet_renewal.go#L41)

## Formula and rounding

Select production certificates expiring in less than 30 calendar days and any pending production requests or acknowledgements. Wait at least 24 hours after a recorded refusal or certificate error before starting a new request. For an in-progress request add the provider’s polling interval to the current time.

## Expected calculation and worked example

On 1 June at noon a production certificate expiring on 30 June at noon is inside the 30-day window.

## Edge cases

Check exact equality at 30 days because the expiry query uses a strict comparison.

## Tests

[Scenario review](../../../combination-audit.md#eet-for-2027) · 24 December 2026

Related scenarios: [test](../../../../../tests/feature/eet_test.go#L552).
