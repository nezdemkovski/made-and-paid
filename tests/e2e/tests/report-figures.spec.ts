import { expect, test } from "../fixtures/test";

import {
  accept,
  cases,
  column,
  money,
  nonPayerYear2025,
  vatPayerOctober2024,
} from "../fixtures/document-cases";
import type { Books } from "../fixtures/document-cases";
import { rankingsOf, reportTagsOf, tagReportOf, yearReportOf } from "../fixtures/reports";
import type { YearReport } from "../fixtures/reports";

test.describe("reports of a non-VAT payer's year", () => {
  test.describe.configure({ mode: "default" });

  const YEAR = 2025;
  const r = cases.reports2025;
  let books: Books;

  test.beforeAll(async () => {
    test.setTimeout(120_000);
    books = await nonPayerYear2025();
  });

  test.afterAll(async () => {
    await books?.request.dispose();
  });

  const monthCells = (report: YearReport, months: Record<string, [number, number]>, col: 0 | 1) =>
    Object.fromEntries(
      Object.keys(months).map((m) => {
        const row = report.rows.find((x) => x.key === `${YEAR}-${m.padStart(2, "0")}`)!;
        return [m, [row.income, row.expenses][col]];
      }),
    );

  const bases = [
    ["issued", "by issue date", r.byIssue],
    ["taxable", "by taxable date", r.byTaxable],
    ["paid", "by payment", r.byPaid],
    ["cashflow", "cash flow", r.cashflow],
  ] as const;
  for (const [basis, label, expected] of bases) {
    test(`income ${label}`, async () => {
      const report = await yearReportOf(books.request, `year=${YEAR}&basis=${basis}`);
      expect(monthCells(report, expected.months, 0)).toEqual(column(expected.months, 0));
      expect(report.totals.income).toBe(money(expected.totals[0]));
    });
    test(`expenses ${label}`, async () => {
      const report = await yearReportOf(books.request, `year=${YEAR}&basis=${basis}`);
      expect(monthCells(report, expected.months, 1)).toEqual(column(expected.months, 1));
      expect(report.totals.expenses).toBe(money(expected.totals[1]));
    });
  }

  test("by quarters", async () => {
    const report = await yearReportOf(books.request, `year=${YEAR}&period=quarters`);
    const quarters = Object.fromEntries(
      Object.keys(r.byIssueQuarters.quarters).map((q) => {
        const row = report.rows.find((x) => x.key === `${YEAR}-Q${q}`)!;
        return [q, [row.income, row.expenses]];
      }),
    );
    expect(quarters).toEqual(
      Object.fromEntries(
        Object.entries(r.byIssueQuarters.quarters).map(([q, cells]) => [q, cells.map(money)]),
      ),
    );
  });

  const tagTotals = async (name: string | null) => {
    if (!name) return (await tagReportOf(books.request, `year=${YEAR}`)).totals;
    const tag = (await reportTagsOf(books.request, YEAR)).find((t) => t.name === name)!;
    return (await tagReportOf(books.request, `year=${YEAR}&tag=${tag.id}`)).totals;
  };
  for (const name of ["untagged", "web", "hosting"]) {
    test(`tag report: ${name}`, async () => {
      const want = r.tags[name]!;
      expect(await tagTotals(name === "untagged" ? null : name)).toEqual({
        income: money(want.income),
        expenses: money(want.expenses),
        result: money(want.result),
      });
    });
  }

  for (const kind of ["customers", "debtors", "suppliers", "creditors"] as const) {
    test(`rankings: ${kind}`, async () => {
      const ours = kind === "suppliers" || kind === "creditors" ? r.ours[kind] : undefined;
      if (ours) accept(r.ours.reason);
      const rankings = await rankingsOf(books.request, YEAR);
      expect(rankings[kind].map(({ name, amount }) => ({ name, amount }))).toEqual(
        r.rankings[kind].map(({ name, amount }, i) => ({
          name,
          amount: money(i === 0 && ours ? ours : amount),
        })),
      );
    });
    test(`rankings: ${kind}, document counts`, async () => {
      const rankings = await rankingsOf(books.request, YEAR);
      expect(rankings[kind].map((x) => x.count)).toEqual(r.rankings[kind].map((x) => x.count));
    });
  }
});

test.describe("reports of a VAT payer's October", () => {
  test.describe.configure({ mode: "default" });

  const r24 = cases.vatPayer.reports2024;
  let books: Books;

  test.beforeAll(async () => {
    test.setTimeout(120_000);
    books = await vatPayerOctober2024();
  });

  test.afterAll(async () => {
    await books?.request.dispose();
  });

  for (const basis of ["issued", "taxable", "paid", "cashflow"] as const) {
    test(`October 2024 ${basis}`, async () => {
      const byDocument = basis === "issued" || basis === "taxable";
      if (byDocument) accept(r24.ours.reason);
      const report = await yearReportOf(books.request, `year=2024&basis=${basis}`);
      const october = report.rows.find((x) => x.key === "2024-10")!;
      const [income, spent] = r24.october[basis];
      expect([october.income, october.expenses]).toEqual([
        money(byDocument ? r24.ours.octoberIncome : income),
        money(spent),
      ]);
    });
  }

  for (const kind of ["customers", "debtors", "suppliers", "creditors"] as const) {
    test(`rankings 2024: ${kind}`, async () => {
      const ours = { customers: r24.ours.customersAsseco, debtors: r24.ours.debtorsAsseco }[
        kind as "customers" | "debtors"
      ];
      if (ours) accept(r24.ours.reason);
      const rankings = await rankingsOf(books.request, 2024);
      const expected = r24.rankings[kind].map((x, i) =>
        i === 0 && ours ? { ...x, amount: ours } : x,
      );
      if (kind === "creditors") {
        accept(r24.oursCreditors.reason);
        expected.push(...r24.oursCreditors.extra);
      }
      expect(rankings[kind].map(({ name, amount, count }) => ({ name, amount, count }))).toEqual(
        expected.map(({ name, amount, count }) => ({ name, amount: money(amount), count })),
      );
    });
  }
});
