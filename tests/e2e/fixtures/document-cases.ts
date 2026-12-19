import { expect, test } from "./test";

import { createAccount } from "./accounts";
import type { Account } from "./accounts";
import { app } from "./app";
import { contactOf, otherIdentity, registrationIdentity } from "./contacts";
import documentCases from "../../../support/documents/testdata/document-cases.json" with { type: "json" };
import { estimateOf } from "./estimates";
import { expenseOf } from "./expenses";
import { invoiceOf } from "./invoices";

export const money = (n: number) => n.toFixed(2);
const rate = (n: number) => String(n);
const netPrice = (n: number) => n.toFixed(Math.max(4, (String(n).split(".")[1] ?? "").length));

export type Line = {
  name: string;
  quantity: number;
  unitName: string;
  unitPrice: number;
  vatRate: number;
};
export type VatRow = { rate: number; base: number; vat: number; vatLocal: number };
type AppVatRow = { rate: string; base: string; vat: string; vat_local: string };
export type Doc = {
  id: number;
  number: string;
  status: string;
  subtotal: string;
  total: string;
  total_local: string;
  rounding: string;
  vat_rows: AppVatRow[];
  vat_rows_after_advances: { rate: string; base: string; vat: string }[] | null;
  line_summaries: { base: string; net_unit_price: string }[];
  paid_amount: string;
  remaining: string;
  overpayment: string;
  advances_total: string;
  payable: string;
  taxable_fulfillment_due: string | null;
  payments?: { tax_document_id: number | null }[];
  related?: { id: number; document_type: string }[];
  correction_summary?: Record<"original" | "correction" | "after", AppTotals> | null;
};
export type Totals = { base: number; vat: number; total: number };
type AppTotals = { base: string; vat: string; total: string };
export const wantTotals = (t: Totals) => ({
  base: money(t.base),
  vat: money(t.vat),
  total: money(t.total),
});
export const gotTotals = (t: AppTotals) => ({ base: t.base, vat: t.vat, total: t.total });
export const taxRows = (list: { rate: unknown; base: unknown; vat: unknown }[] | null) =>
  list?.map((row) => ({ rate: row.rate, base: row.base, vat: row.vat }));
export const wantTaxRows = (list: VatRow[]) =>
  list.map((row) => ({ rate: rate(row.rate), base: money(row.base), vat: money(row.vat) }));
export const column = (months: Record<string, [number, number]>, col: 0 | 1) =>
  Object.fromEntries(Object.entries(months).map(([m, cells]) => [m, money(cells[col])]));
const followupOf = (paid: Doc) => paid.related?.find((r) => r.document_type === "invoice")?.id;
type Payment = { paidOn: string; amount: number; amountLocal?: number; markAsPaid?: boolean };
type Party = Record<string, string>;
export type Expected = {
  lineTotals?: number[];
  netUnitPrices?: number[];
  vatRows?: Partial<VatRow>[];
  subtotal?: number;
  rounding?: number;
  total?: number;
  totalLocal?: number;
  status?: string;
  paidAmount?: number;
  remaining?: number;
  overpayment?: number;
  discountLines?: { unitPrice: number; vatRate: number }[];
  finalInvoice?: {
    total: number;
    advancesTotal: number;
    payable: number;
    status: string;
    lineTotals?: number[];
  };
};
type Input = {
  issuedOn: string;
  lines: Line[];
  vatPriceMode?: string;
  roundTotal?: boolean;
  currency?: string;
  exchangeRate?: number;
  transferredTaxLiability?: boolean;
  supplyCode?: string;
};
export type Case<I = Input> = {
  key: string;
  title: string;
  input: I;
  observed: Expected;
  ours?: Expected & Accepted;
};
type InvoiceInput = Input & {
  client: string;
  documentType?: string;
  proformaFollowup?: string;
  discountPercent?: number;
  discountOf?: Line[];
  tags?: string[];
  payments?: Payment[];
  finalInvoice?: { issuedOn: string; lines: Line[] };
};
type ExpenseInput = Input & {
  supplier: string;
  dueOn: string;
  originalNumber?: string;
  taxDeductible?: boolean;
  payments?: Payment[];
};
type Months = { months: Record<string, [number, number]>; totals: [number, number, number] };
type Ranked = { name: string; amount: number; count: number };
export type RankingKind = "customers" | "debtors" | "suppliers" | "creditors";

export const cases = documentCases as unknown as {
  parties: Record<string, Party>;
  invoices: Case<InvoiceInput>[];
  estimates: Case[];
  expenses: Case<ExpenseInput>[];
  reports2025: {
    byIssue: Months;
    byTaxable: Months;
    byIssueQuarters: { quarters: Record<string, [number, number]> };
    byPaid: Months;
    cashflow: Months;
    tags: Record<string, { income: number; expenses: number; result: number }>;
    rankings: Record<RankingKind, Ranked[]>;
    ours: Accepted & { suppliers: number; creditors: number };
  };
  inventory: {
    input: {
      name: string;
      unitName: string;
      quantity: number;
      purchasePrice: number;
      retailPrice: number;
      moves: { direction: string; movedOn: string; quantity: number; price: number }[];
    };
    observed: Record<string, number | string>;
  };
  vatPayer: {
    parties: Record<string, Party>;
    invoices: Case<InvoiceInput>[];
    proforma: Case<InvoiceInput & { finalInvoice: { issuedOn: string } }> & {
      observed: {
        taxDocuments: { taxableOn: string; total: number; vatRows: VatRow[] }[];
        finalInvoice: { vatRowsAfterAdvances: VatRow[]; payable: number };
      };
    };
    correction: Case<{ corrects: string; issuedOn: string; note: string; lines: Line[] }> & {
      observed: { summary: Record<"original" | "correction" | "after", Totals> };
    };
    expenses: Case<ExpenseInput>[];
    reports2024: {
      october: Record<"issued" | "taxable" | "paid" | "cashflow", [number, number]>;
      rankings: Record<RankingKind, Ranked[]>;
      ours: Accepted & { octoberIncome: number; customersAsseco: number; debtorsAsseco: number };
      oursCreditors: Accepted & { extra: Ranked[] };
    };
    vatStatementOctober2024: {
      period: string;
      vatReturn: { outputVat: number; deduction: number; excessDeduction: number };
      controlStatement: Record<"A.1" | "A.2" | "B.1" | "B.2", { base: number; vat?: number }[]> & {
        "B.3": { base21: number; vat21: number; base12: number; vat12: number };
      };
      recapitulative: {
        country: string;
        vatNo: string;
        code: string;
        count: number;
        amount: number;
      }[];
    };
  };
};

const known = {
  grossPerLine:
    "accepted: GOBL takes VAT out of the gross sum per rate; the reference rounds each line's net amount",
  reverseChargeRate:
    "accepted: GOBL reports a reverse-charge row as 0 %; the reference keeps the line's rate",
  discountPerRate:
    "accepted: ours splits a document discount per VAT rate; the reference puts it on one line at 21 %",
  creditorsForeign:
    "accepted: ours lists the unpaid expense from the German supplier among creditors; the reference leaves it out",
};
type Accepted = { reason: keyof typeof known };

export const accept = (reason: keyof typeof known) =>
  test.info().annotations.push({ type: "accepted difference", description: known[reason] });

export const expectedOf = (c: Case) => {
  if (!c.ours) return c.observed;
  const { reason, ...ours } = c.ours;
  accept(reason);
  return { ...c.observed, ...ours };
};

export const expectDocument = (doc: Doc, expected: Expected) => {
  const ours: Record<string, unknown> = {};
  const wanted: Record<string, unknown> = {};
  const compare = (key: string, value: unknown, want: unknown) => {
    if (want === undefined) return;
    ours[key] = value;
    wanted[key] = want;
  };
  compare(
    "lineTotals",
    doc.line_summaries.map((l) => l.base),
    expected.lineTotals?.map(money),
  );
  compare(
    "netUnitPrices",
    doc.line_summaries.map((l) => l.net_unit_price),
    expected.netUnitPrices?.map(netPrice),
  );
  if (expected.vatRows) {
    const keys = Object.keys(expected.vatRows[0]!) as (keyof VatRow)[];
    compare("vatRows", doc.vat_rows.map(appVatRow(keys)), expected.vatRows.map(wantVatRow(keys)));
  }
  compare("subtotal", doc.subtotal, optional(money, expected.subtotal));
  compare("rounding", doc.rounding, optional(money, expected.rounding));
  compare("total", doc.total, optional(money, expected.total));
  compare("totalLocal", doc.total_local, optional(money, expected.totalLocal));
  compare("status", doc.status, expected.status);
  compare("paidAmount", doc.paid_amount, optional(money, expected.paidAmount));
  compare("remaining", doc.remaining, optional(money, expected.remaining));
  expect(ours).toEqual(wanted);
};

const optional = <T>(format: (n: number) => T, n: number | undefined) =>
  n === undefined ? undefined : format(n);

const VAT_ROW_FIELDS = { rate: "rate", base: "base", vat: "vat", vatLocal: "vat_local" } as const;
const appVatRow = (keys: (keyof VatRow)[]) => (row: AppVatRow) =>
  Object.fromEntries(keys.map((k) => [k, row[VAT_ROW_FIELDS[k]]]));
const wantVatRow = (keys: (keyof VatRow)[]) => (row: Partial<VatRow>) =>
  Object.fromEntries(keys.map((k) => [k, k === "rate" ? rate(row[k]!) : money(row[k]!)]));

const lineBody = (l: Line) => ({
  name: l.name,
  quantity: String(l.quantity),
  unit_name: l.unitName,
  unit_price: String(l.unitPrice),
  vat_rate: String(l.vatRate),
});

const documentBody = (input: Input) => ({
  issued_on: input.issuedOn,
  taxable_fulfillment_due: input.issuedOn,
  lines: input.lines.map(lineBody),
  round_total: input.roundTotal ?? false,
  ...(input.vatPriceMode ? { vat_price_mode: input.vatPriceMode } : {}),
  ...(input.transferredTaxLiability ? { transferred_tax_liability: true } : {}),
  ...(input.supplyCode != null ? { reverse_charge_code: input.supplyCode } : {}),
  ...(input.currency
    ? { currency: input.currency, exchange_rate: String(input.exchangeRate) }
    : {}),
});

export type LineBody = ReturnType<typeof lineBody>;

export const discountOf = async (acc: Account, lines: Line[], percent: number) => {
  const { discount } = await app(acc.request).partial("/invoices/create", ["discount"], {
    discount_percent: String(percent),
    lines: lines.map(lineBody),
  });
  return discount as LineBody[];
};

export const discountFigures = (lines: LineBody[]) =>
  lines.map((d) => ({ unitPrice: d.unit_price, vatRate: d.vat_rate }));
export const expectedDiscount = (lines: { unitPrice: number; vatRate: number }[]) =>
  lines.map((d) => ({ unitPrice: money(d.unitPrice), vatRate: rate(d.vatRate) }));

const paymentBody = (p: Payment) => ({
  paid_on: p.paidOn,
  amount: String(p.amount),
  ...(p.amountLocal === undefined ? {} : { local_amount: String(p.amountLocal) }),
  ...(p.markAsPaid === undefined ? {} : { mark_as_paid: p.markAsPaid }),
});

const PARTY_FIELDS: Record<string, string> = {
  vatNo: "vat_no",
  fullName: "full_name",
};

const createContacts = async (acc: Account, parties: Record<string, Party>) => {
  const ids: Record<string, number> = {};
  for (const [
    key,
    { ourVatNo, note: _note, registrationNo, localTaxId, ...party },
  ] of Object.entries(parties)) {
    const fields: Record<string, unknown> = Object.fromEntries(
      Object.entries(party).map(([k, v]) => [PARTY_FIELDS[k] ?? k, v]),
    );
    const country = party.country ?? "CZ";
    if (registrationNo || localTaxId)
      fields.identities = [
        ...(registrationNo ? [registrationIdentity(country, registrationNo)] : []),
        ...(localTaxId ? [otherIdentity(country, localTaxId)] : []),
      ];
    const sent = await app(acc.request).expectOk("POST", "/contacts", {
      type: "customer",
      ...fields,
      ...(ourVatNo ? { vat_no: ourVatNo } : {}),
    });
    ids[key] = (await contactOf(acc.request, sent.id!)).id;
  }
  return ids;
};

const post = async (acc: Account, path: string, body: unknown) =>
  (await app(acc.request).expectOk("POST", path, body)).id!;

const invoiceDoc = async (acc: Account, id: number) =>
  (await invoiceOf(acc.request, id)) as unknown as Doc;

const prefill = async (acc: Account, query: string) =>
  (await app(acc.request).props(`/invoices/create?${query}`)).values as Record<string, unknown>;

export type Books = Account & { contacts: Record<string, number> };

export const nonPayerBooks = async (): Promise<Books> => {
  const acc = await createAccount("Neplátce 2025");
  return { ...acc, contacts: await createContacts(acc, cases.parties) };
};

export const vatPayerBooks = async (): Promise<Books> => {
  const acc = await createAccount("Plátce 2024", {
    street: "U Testa 1",
    city: "Praha",
    zip: "132 00",
    identities: [{ type: "cz-ico", code: "87654326" }],
    vat_no: "CZ87654326",
    vat_mode: "vat_payer",
  });
  await app(acc.request).send("PUT", "/settings/vat-filing-profile", { tax_office: "451" });
  return {
    ...acc,
    contacts: await createContacts(acc, { ...cases.parties, ...cases.vatPayer.parties }),
  };
};

export const issueNonPayerInvoice = async (books: Books, c: Case<InvoiceInput>) => {
  let lines = c.input.lines;
  let discount: LineBody[] | undefined;
  if (c.input.discountPercent) {
    discount = await discountOf(books, lines, c.input.discountPercent);
    lines = [
      ...lines,
      ...discount.map((d) => ({
        name: d.name,
        quantity: Number(d.quantity),
        unitName: d.unit_name,
        unitPrice: Number(d.unit_price),
        vatRate: Number(d.vat_rate),
      })),
    ];
  }
  const id = await post(books, "/invoices", {
    ...documentBody({ ...c.input, lines }),
    contact_id: books.contacts[c.input.client],
    ...(c.input.documentType ? { document_type: c.input.documentType } : {}),
    ...(c.input.proformaFollowup ? { proforma_followup: c.input.proformaFollowup } : {}),
    ...(c.input.tags ? { tags: c.input.tags } : {}),
  });
  let final: Doc | undefined;
  for (const p of c.input.payments ?? []) {
    await app(books.request).expectOk("POST", `/invoices/${id}/payments`, paymentBody(p));
    const followupId = followupOf(await invoiceDoc(books, id));
    if (followupId) final = await invoiceDoc(books, followupId);
  }
  if (c.input.finalInvoice) {
    const finalId = await post(books, "/invoices", {
      ...documentBody(c.input.finalInvoice),
      contact_id: books.contacts[c.input.client],
      proforma_id: id,
    });
    final = await invoiceDoc(books, finalId);
  }
  return { invoice: await invoiceDoc(books, id), final, discount };
};

export const issueVatPayerInvoice = async (books: Books, c: Case<InvoiceInput>) =>
  invoiceDoc(
    books,
    await post(books, "/invoices", {
      ...documentBody(c.input),
      contact_id: books.contacts[c.input.client],
    }),
  );

export const offerEstimate = async (books: Books, c: Case) => {
  const id = await post(books, "/estimates", {
    ...documentBody(c.input),
    contact_id: books.contacts.asseco,
  });
  return (await estimateOf(books.request, id)) as unknown as Doc;
};

export const recordExpense = async (books: Books, c: Case<ExpenseInput>) => {
  const id = await post(books, "/expenses", {
    ...documentBody(c.input),
    contact_id: books.contacts[c.input.supplier],
    received_on: c.input.issuedOn,
    due_on: c.input.dueOn,
    ...(c.input.originalNumber ? { original_number: c.input.originalNumber } : {}),
    ...(c.input.taxDeductible === undefined ? {} : { tax_deductible: c.input.taxDeductible }),
  });
  for (const p of c.input.payments ?? []) {
    await app(books.request).expectOk("POST", `/expenses/${id}/payments`, paymentBody(p));
  }
  return (await expenseOf(books.request, id)) as unknown as Doc;
};

export const issueVatPayerProforma = async (books: Books) => {
  const p = cases.vatPayer.proforma.input;
  const proformaId = await post(books, "/invoices", {
    ...documentBody(p),
    contact_id: books.contacts[p.client],
    document_type: "proforma",
    proforma_followup: p.proformaFollowup,
  });
  for (const payment of p.payments ?? []) {
    await app(books.request).expectOk(
      "POST",
      `/invoices/${proformaId}/payments`,
      paymentBody(payment),
    );
  }
  const proforma = await invoiceDoc(books, proformaId);
  const taxDocuments = await Promise.all(
    (proforma.payments ?? [])
      .filter((x) => x.tax_document_id)
      .map((x) => invoiceDoc(books, x.tax_document_id!)),
  );
  const finalId = await post(books, "/invoices", {
    ...(await prefill(books, `proforma_id=${proforma.id}`)),
    issued_on: p.finalInvoice.issuedOn,
    taxable_fulfillment_due: p.finalInvoice.issuedOn,
  });
  return { proforma, taxDocuments, final: await invoiceDoc(books, finalId) };
};

export const issueVatPayerCorrection = async (books: Books, corrected: Doc) => {
  const c = cases.vatPayer.correction.input;
  const correctionId = await post(books, "/invoices", {
    ...(await prefill(books, `correction_of=${corrected.id}`)),
    issued_on: c.issuedOn,
    taxable_fulfillment_due: c.issuedOn,
    note: c.note,
    lines: c.lines.map(lineBody),
  });
  return invoiceDoc(books, correctionId);
};

export const nonPayerYear2025 = async () => {
  const books = await nonPayerBooks();
  for (const c of cases.invoices) await issueNonPayerInvoice(books, c);
  for (const c of cases.expenses) await recordExpense(books, c);
  return books;
};

export const vatPayerOctober2024 = async () => {
  const books = await vatPayerBooks();
  const invoices: Record<string, Doc> = {};
  for (const c of cases.vatPayer.invoices) invoices[c.key] = await issueVatPayerInvoice(books, c);
  await issueVatPayerProforma(books);
  await issueVatPayerCorrection(books, invoices[cases.vatPayer.correction.input.corrects]!);
  for (const c of cases.vatPayer.expenses) await recordExpense(books, c);
  return books;
};
