import { chainOf, languages } from "@/i18n";
import type english from "@/i18n/locales/en/printouts.json";
import { DocumentLanguage } from "@/types/documents";

type Key = keyof typeof english.document;
type Messages = Partial<Record<string, string>>;

const catalogs = import.meta.glob<Messages>("../../../i18n/locales/*/printouts.json", {
  eager: true,
  import: "document",
});

const catalogOf = (tag: string) => catalogs[`../../../i18n/locales/${tag}/printouts.json`] ?? {};

const labels = (language: DocumentLanguage) => {
  const messages: Messages = Object.assign({}, ...chainOf(language).toReversed().map(catalogOf));
  const text = (key: Key, values: Record<string, string> = {}) =>
    (messages[key] ?? key).replace(
      /\{\{\s*(\w+)\s*\}\}/g,
      (match, name: string) => values[name] ?? match,
    );
  const forCountry = (key: Key) => (country: string | null) =>
    messages[`${key}_${country}`] ?? text(key);
  return {
    locale: languages[language].intl,
    deliveryNote: text("deliveryNote"),
    orderConfirmation: text("orderConfirmation"),
    supplier: text("supplier"),
    customer: text("customer"),
    deliveryDate: text("deliveryDate"),
    issuedOn: text("issuedOn"),
    regNo: forCountry("regNo"),
    vatNo: forCountry("vatNo"),
    localTaxId: forCountry("localTaxId"),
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

export type DocLanguage = DocumentLanguage;

export const docLanguage = (language: DocumentLanguage): DocLanguage => language;

export const DOC = Object.fromEntries(
  Object.values(DocumentLanguage).map((language) => [language, labels(language)]),
) as Record<DocLanguage, ReturnType<typeof labels>>;
