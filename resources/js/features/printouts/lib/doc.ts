import { chainOf, languages } from "@/i18n";
import type english from "@/i18n/locales/en/printouts.json";
import type { DocumentLanguage } from "@/types/documents";

type Key = keyof typeof english.document;
type Messages = Partial<Record<string, string>>;

const catalogs = import.meta.glob<Messages>("../../../i18n/locales/*/printouts.json", {
  eager: true,
  import: "document",
});

const serverCatalogs = import.meta.glob<Messages>("../../../../../lang/*.json", {
  eager: true,
  import: "default",
});

const catalogOf = (tag: string) => catalogs[`../../../i18n/locales/${tag}/printouts.json`] ?? {};
const identityCatalogOf = (tag: string): Messages =>
  Object.fromEntries(
    Object.entries(serverCatalogs[`../../../../../lang/${tag}.json`] ?? {}).flatMap(
      ([key, message]) =>
        key.startsWith("identities.") ? [[key.slice("identities.".length), message]] : [],
    ),
  );

const fill = (message: string, values: Record<string, string> = {}) =>
  message.replace(/\{\{\s*(\w+)\s*\}\}/g, (match, name: string) => values[name] ?? match);

const labels = (language: DocumentLanguage) => {
  const layers = chainOf(language).map(catalogOf);
  const identityLayers = chainOf(language).map(identityCatalogOf);
  const find = (...keys: string[]) =>
    layers
      .flatMap((layer) => keys.map((key) => layer[key]))
      .find((message) => message !== undefined);
  const text = (key: Key, values?: Record<string, string>) => fill(find(key) ?? key, values);
  const forCountry = (key: Key) => (country: string | null) =>
    fill(find(`${key}_${country ?? languages[language].country}`, key) ?? key);
  return {
    locale: languages[language].intl,
    deliveryNote: text("deliveryNote"),
    orderConfirmation: text("orderConfirmation"),
    supplier: text("supplier"),
    customer: text("customer"),
    deliveryDate: text("deliveryDate"),
    issuedOn: text("issuedOn"),
    vatNo: forCountry("vatNo"),
    identity: (key: string) =>
      identityLayers.map((layer) => layer[key]).find((message) => message !== undefined) ?? key,
    quantity: text("quantity"),
    item: text("item"),
    unitPrice: text("unitPrice"),
    total: text("total"),
    summary: text("summary"),
    forSupplier: text("forSupplier"),
    forCustomer: text("forCustomer"),
    on: text("on"),
    incomeReceipt: (no: string) => text("incomeReceipt", { no }),
    expenseVoucher: (no: string) => text("expenseVoucher", { no }),
    receiptNo: text("receiptNo"),
    date: text("date"),
    receivedFrom: text("receivedFrom"),
    paidTo: text("paidTo"),
    amount: text("amount"),
    inWords: text("inWords"),
    purpose: text("purpose"),
    purposeInvoice: (no: string) => text("purposeInvoice", { no }),
    purposeExpense: (no: string) => text("purposeExpense", { no }),
    received: text("received"),
    paid: text("paid"),
    copySupplier: text("copySupplier"),
    copyCustomer: text("copyCustomer"),
  };
};

const cache = new Map<DocumentLanguage, ReturnType<typeof labels>>();

export const docFor = (language: DocumentLanguage) => {
  let found = cache.get(language);
  if (!found) {
    found = labels(language);
    cache.set(language, found);
  }
  return found;
};
