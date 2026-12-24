import { expect, test } from "../fixtures/test";

import { cases, money, vatPayerOctober2024 } from "../fixtures/document-cases";
import type { Books } from "../fixtures/document-cases";
import { vatYearOf } from "../fixtures/vat";

test.describe.configure({ mode: "default" });

const v = cases.vatPayer;
const s = v.vatStatementOctober2024;
let books: Books;

test.beforeAll(async () => {
  test.setTimeout(120_000);
  books = await vatPayerOctober2024();
});

test.afterAll(async () => {
  await books?.request.dispose();
});

const file = async (path: string) => (await books.request.get(path)).text();

for (const period of ["10m", "4q"]) {
  test(`VAT return for ${period} 2024`, async () => {
    const r = s.vatReturn;
    const year = await vatYearOf(books.request, 2024);
    const ours = year.periods.find((p) => p.code === period)!;
    expect({ outputVat: ours.output_vat, deduction: ours.deduction }).toEqual({
      outputVat: money(r.outputVat),
      deduction: money(r.deduction),
    });
    expect(
      await file(`/vat-statements/2024/vat-return?period=${period}&quarterly_confirmed=true`),
    ).toContain(
      `dan_zocelk="${r.outputVat}" odp_zocelk="${r.deduction}" dano_no="${r.excessDeduction}"`,
    );
  });
}

test("control statement for October 2024", async () => {
  const k = s.controlStatement;
  const xml = await file("/vat-statements/2024/control-statement?period=10m");
  expect(xml).toMatch(new RegExp(`<VetaA1 [^>]*zakl_dane1="${money(k["A.1"][0]!.base)}"`));
  for (const [veta, row] of [
    ["VetaA2", k["A.2"][0]!],
    ["VetaB1", k["B.1"][0]!],
    ["VetaB2", k["B.2"][0]!],
  ] as const) {
    expect(xml, veta).toMatch(
      new RegExp(`<${veta} [^>]*zakl_dane1="${money(row.base)}" dan1="${money(row.vat!)}"`),
    );
  }
  expect(xml).toContain(
    `<VetaB3 zakl_dane1="${money(k["B.3"].base21)}" dan1="${money(k["B.3"].vat21)}" zakl_dane2="${money(k["B.3"].base12)}" dan2="${money(k["B.3"].vat12)}"/>`,
  );
});

test("recapitulative statement for October 2024", async () => {
  const xml = await file(`/vat-statements/2024/recapitulative-statement?period=${s.period}`);
  const ourVatNo = v.parties.deCustomer!.ourVatNo!.slice(2);
  for (const [i, row] of s.recapitulative.entries()) {
    expect(xml).toContain(
      `<VetaR c_rad="${i + 1}" k_stat="${row.country}" c_vat="${ourVatNo}" k_pln_eu="${row.code}" pln_pocet="${row.count}" pln_hodnota="${row.amount}"/>`,
    );
  }
});
