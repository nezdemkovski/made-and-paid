# SQL-103 · Overdue reminder history

[Register](../../README.md) · [Schedules](../../operations.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 at `8e85d69`

## Purpose

Determine which past reminder messages consume the send allowance and which affect the next eligible date.

## Legal basis

The reminder history policy is a product choice.

## Current implementation

[SendReminders](../../../../actions/email_automation.go#L54) selects [live statuses](../../../../models/email.go#L71) and automatic messages for the company. The [history query](../../../../actions/email_automation.go#L85) groups overdue reminders by invoice. The [automatic email request](../../../../actions/email_automation.go#L198) receives the prior message ID.

## Formula and rounding

Include sent or scheduled overdue reminders plus automatic overdue reminders of any status. Count only sent messages. The pending flag is true if any included row is scheduled. Compute the largest message ID and latest creation timestamp separately across all included rows. A missing group gives zero sent, zero previous ID and no previous date. There is no rounding.

## Expected calculation and worked example

With two sent reminders followed by one cancelled automatic reminder, the allowance used is two out of three. The cancellation leaves the latest message creation time in the [spacing check](DATE-09-repeat-reminder-spacing.md). A scheduled reminder blocks the next send without consuming another sent slot.

## Edge cases

A cancelled manual reminder falls outside the history. Due-date reminders have their own message kind. With repeats disabled, any matching history blocks another overdue reminder. A qualifying scan at the cap rechecks eligibility under the invoice lock before recording exhaustion.

## Tests

[Cancelled automatic reminder](../../../../tests/feature/email_automation_test.go#L356), [repeat limit](../../../../tests/feature/email_automation_test.go#L71) and [single reminder mode](../../../../tests/feature/email_automation_test.go#L140).
