# ACT-83 · API credential name length

[Register](../../README.md)

**Verification status** Product

**Last verified** Not applicable

**Code reviewed** 24 December 2026 against the working tree

## Purpose

Bound the label used to identify an API credential.

## Legal basis

The application sets these limits for this workflow. No statutory threshold applies to this product choice.

## Current implementation

[api.go](../../../../actions/api.go#L32)

## Formula and rounding

Require a name with at most 100 characters.

## Expected calculation and worked example

A label of 100 ASCII letters passes the length check. A 101st letter fails it.

## Edge cases

An omitted name also fails validation.

## Tests

[api_test.go](../../../../tests/feature/api_test.go)

These tests exercise related workflows. Direct coverage of each boundary has not been established.
