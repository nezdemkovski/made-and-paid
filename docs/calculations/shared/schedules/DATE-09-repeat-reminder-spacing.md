# DATE-09 · Repeat reminder spacing

[Register](../../README.md) · [Shared / schedules](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 23 December 2026 at `c569ad6`

## Purpose

Avoid duplicate messages and escalate repeated nonpayment.

## Legal basis

Not applicable. This entry describes an internal product rule.

## Current implementation

[SendReminders](../../../../actions/email_automation.go#L82), [limit](../../../../actions/email_automation.go#L211)

## Formula and rounding

Repeat only with no scheduled message and the latest record before local midnight six days ago. After three sent reminders, the next eligible scan raises a task once the same waiting period has passed. An existing exhaustion event prevents a second task.

## Expected calculation and worked example

On 10 May the cutoff is local midnight on 4 May. A latest reminder on 3 May at 23:59 qualifies for another if only one was sent and none is pending.

## Edge cases

Check equality at midnight and a history of three sent reminders.

## Tests

See [email automation](../../../../tests/feature/email_automation_test.go) for the related workflow. Coverage of the exact example and boundary above has not been established.
