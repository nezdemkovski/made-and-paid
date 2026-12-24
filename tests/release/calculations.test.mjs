import assert from "node:assert/strict";
import { execFileSync, spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import test from "node:test";

const script = resolve("scripts/calculations.mjs");
const rule = `# DOC-01 · Line amount

**Verification status** Product

**Last verified** Not applicable

## Purpose
Calculate the line amount.

## Legal basis
Internal

## Current implementation
[amount](../../../../support/money/amount.go#L1)

## Formula and rounding
Round to cents

## Expected calculation and worked example
One unit at 10 gives 10.

## Edge cases
Half cents

## Tests
[Line total](../../../../support/money/amount_test.go)
`;
const index = "| [DOC-01](shared/money/DOC-01-line.md) | Line amount | Product |";
const review = "| DOC-01 | 2026-12-23 | product | Round once after summing lines |";

function fixture(t, assessment) {
  const cwd = mkdtempSync(join(tmpdir(), "calculation-review-"));
  t.after(() => rmSync(cwd, { force: true, recursive: true }));
  const git = (...args) => execFileSync("git", args, { cwd });
  const put = (path, text) => writeFileSync(join(cwd, path), text + "\n");
  const docs = (text) => put("docs/calculations/shared/money/DOC-01-line.md", text);
  const reviews = (text) => put("docs/calculations/reviews.md", text);
  const check = () => spawnSync(process.execPath, [script], { cwd, encoding: "utf8" });
  git("init", "--quiet");
  mkdirSync(join(cwd, "docs/calculations/shared/money"), { recursive: true });
  mkdirSync(join(cwd, "support/money"), { recursive: true });
  put("support/money/amount.go", "return round(price) * quantity");
  put("support/money/amount_test.go", "check the line total");
  const indexes = (status) => {
    const row = index.replace("Product", status);
    put("docs/calculations/README.md", row);
    put("docs/calculations/documents.md", row);
  };
  indexes("Product");
  docs(assessment ? rule.replace("Internal", assessment) : rule);
  reviews("");
  git("add", ".");
  git(
    "-c",
    "user.name=Test",
    "-c",
    "user.email=test@example.com",
    "-c",
    "commit.gpgsign=false",
    "commit",
    "-qm",
    "base",
  );
  return { put, docs, reviews, indexes, check };
}

test("a changed calculation needs both a linked rule update and a fresh review", (t) => {
  const { put, docs, reviews, check } = fixture(t);
  put("support/money/amount.go", "return round(price * quantity)");
  assert.match(check().stderr, /amount.go: update a linked rule/);
  docs(rule.replace("cents", "cents after multiplication"));
  assert.match(check().stderr, /DOC-01: missing result/);
  reviews(review.replace("product", "verified"));
  assert.match(check().stderr, /DOC-01 needs a source/);
  reviews(review);
  assert.equal(check().status, 0);
});

test("a review of an unrelated file cannot cover a new calculation", (t) => {
  const { put, reviews, check } = fixture(t);
  put("support/money/new.go", "return sum(items)");
  reviews(review.replace("product", "unchanged"));
  assert.match(check().stderr, /new.go: update a linked rule/);
});

test("a refactor can record unchanged behavior and tests need no review", (t) => {
  const { put, reviews, check } = fixture(t);
  put("support/money/amount_test.go", "test");
  assert.equal(check().status, 0);
  put("support/money/amount.go", "return round(price) * units");
  reviews(review.replace("product", "unchanged"));
  assert.equal(check().status, 0);
});

test("duplicate identifiers and broken line links fail without a code change", (t) => {
  const { put, check } = fixture(t);
  put("docs/calculations/shared/money/DOC-01-copy.md", rule.replace("#L1", "#L5"));
  const result = check();
  assert.match(result.stderr, /Duplicate rule DOC-01/);
  assert.match(result.stderr, /invalid line/);
});

test("an existing country assessment must be revisited for the same rule", (t) => {
  const { put, docs, reviews, check } = fixture(t, "https://example.org/rules");
  put("support/money/amount.go", "return round(price * quantity)");
  const revised = rule.replace("cents", "cents after multiplication");
  docs(revised.replace("Internal", "https://example.org/rules"));
  reviews(review);
  assert.match(check().stderr, /DOC-01: reassess this rule/);
  docs(revised.replace("Internal", "https://example.org/rules section 2"));
  assert.equal(check().status, 0);
});

test("a new source outside the money packages must be classified even before staging", (t) => {
  const { put, check } = fixture(t);
  put("endpoint.go", "return document");
  assert.match(check().stderr, /endpoint.go: link a rule/);
  put("docs/calculations/exclusions.tsv", "endpoint.go\tPasses through the stored document");
  assert.equal(check().status, 0);
  put("docs/calculations/exclusions.tsv", "support/money/amount.go\tAlready linked");
  assert.match(check().stderr, /remove the obsolete exclusion/);
});

test("an exclusion cannot refer to an unknown rule or a removed file", (t) => {
  const { put, check } = fixture(t);
  put("consumer.go", "return document");
  put("docs/calculations/exclusions.tsv", "consumer.go\tDisplays DOC-99");
  assert.match(check().stderr, /unknown rule DOC-99/);
  put("docs/calculations/exclusions.tsv", "consumer.go\tDisplays DOC-01\nremoved.go\tOld path");
  assert.match(check().stderr, /Invalid exclusion: removed.go/);
  put("docs/calculations/exclusions.tsv", "consumer.go\tDisplays DOC-01");
  assert.equal(check().status, 0);
});

test("a rule in the register must also appear in a topic index", (t) => {
  const { put, check } = fixture(t);
  put("docs/calculations/documents.md", "");
  assert.match(check().stderr, /DOC-01: missing from topic indexes/);
});

test("an index cannot misstate the status of an individual rule", (t) => {
  const { put, check } = fixture(t);
  put("docs/calculations/README.md", index.replace("Product", "Verified"));
  assert.match(check().stderr, /inconsistent register entry/);
});

test("each rule must have a concrete worked example and a test section", (t) => {
  const { docs, check } = fixture(t);
  docs(rule.split("## Expected calculation")[0]);
  const result = check();
  assert.match(result.stderr, /missing Expected calculation/);
  assert.match(result.stderr, /missing Tests/);
});

test("legal conclusions require sources and verification needs a date", (t) => {
  const { docs, indexes, check } = fixture(t);
  for (const status of ["Partial", "Mismatch", "Verified"]) {
    indexes(status);
    docs(rule.replace("Product", status));
    assert.match(check().stderr, /DOC-01 needs a source/);
  }
  const sourced = rule
    .replace("Product", "Verified")
    .replace("Internal", "https://example.org/law");
  docs(sourced);
  assert.match(check().stderr, /needs a verification date/);
  docs(sourced.replace("Not applicable", "23 December 2026"));
  assert.equal(check().status, 0);
});

test("a tests heading without a link cannot imply test coverage", (t) => {
  const { docs, check } = fixture(t);
  docs(rule.split("## Tests")[0] + "## Tests\nCovered");
  assert.match(check().stderr, /needs a test link/);
});

test("moving an implementation link preserves the review only for an unchanged formula", (t) => {
  const { put, docs, reviews, check } = fixture(t);
  put("support/money/amount.go", "return calculate(price, quantity)");
  put("support/money/line.go", "return round(price) * quantity");
  const moved = rule
    .replace("[amount]", "[caller](../../../../support/money/amount.go#L1), [amount]")
    .replace("amount.go#L1)\n", "line.go#L1)\n");
  docs(moved);
  reviews(review.replace("product", "unchanged"));
  assert.equal(check().status, 0);
  docs(moved.replace("Round to cents", "Round after multiplying"));
  assert.match(check().stderr, /DOC-01: missing result/);
});
