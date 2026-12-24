# SUP-60 · RSS character ranges

[Register](../../README.md)

**Verification status** Verified

**Last verified** 24 December 2026 against the published file format

**Code reviewed** 24 December 2026 against `8e85d69`

## Purpose

Keep unsupported control characters out of exported activity and payment descriptions.

## Legal basis

[XML 1.0 §2.2, production 2](https://www.w3.org/TR/xml/#charsets) defines the permitted character ranges. This check covers the characters only.

## Current implementation

[rss.go](../../../../support/feeds/rss.go)

## Formula and rounding

Keep tab, line feed, carriage return and code points in U+0020–U+D7FF, U+E000–U+FFFD or U+10000–U+10FFFF inclusive. Drop other values before XML escaping.

## Expected calculation and worked example

A title containing the word Faktura, a NUL, a vertical tab and the text “ 1” becomes “Faktura 1”.

## Edge cases

An ampersand passes this filter and is escaped later. The same range check covers links and item identifiers.

## Tests

[rss_test.go](../../../../support/feeds/rss_test.go) · [labels_test.go](../../../../support/feeds/labels_test.go) · [feeds_test.go](../../../../tests/feature/feeds_test.go)

TestTheFeedLeavesOutCharactersXMLCannotHold checks removal and parses the result. The label test checks escaping.
