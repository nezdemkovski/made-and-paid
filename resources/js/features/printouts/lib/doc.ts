import { Locale } from "@/i18n";
import { CountryCode } from "@/types/countries";
import { DocumentLanguage } from "@/types/documents";

export type DocLanguage = typeof DocumentLanguage.Cz | typeof DocumentLanguage.En;

export const docLanguage = (lang: DocumentLanguage): DocLanguage =>
  lang === DocumentLanguage.Cz || lang === DocumentLanguage.Sk
    ? DocumentLanguage.Cz
    : DocumentLanguage.En;

export const DOC = {
  [DocumentLanguage.Cz]: {
    locale: Locale.Czech,
    deliveryNote: "Dodací list",
    orderConfirmation: "Potvrzení objednávky",
    supplier: "Dodavatel",
    customer: "Odběratel",
    deliveryDate: "Datum dodání",
    issuedOn: "Datum vystavení",
    regNo: (country: string | null) =>
      country === CountryCode.Czechia ? "IČO" : "Registrační číslo",
    vatNo: (country: string | null) => (country === CountryCode.Czechia ? "DIČ" : "ID pro DPH"),
    localTaxId: (country: string | null) =>
      country === CountryCode.Slovakia ? "SK DIČ" : "Místní daňové číslo",
    quantity: "Počet",
    item: "Položka",
    unitPrice: "Cena za MJ",
    total: "Celkem",
    summary: "Sumář",
    forSupplier: "Za dodavatele:",
    forCustomer: "Za odběratele:",
    on: "Dne:",
    incomeReceipt: (no: string) => `Příjmový pokladní doklad k faktuře č. ${no}`,
    expenseVoucher: (no: string) => `Výdajový pokladní doklad k nákladu č. ${no}`,
    receiptNo: "Číslo dokladu",
    date: "Datum",
    receivedFrom: "Přijato od",
    paidTo: "Vyplaceno",
    amount: "Celkem",
    inWords: "Slovy",
    purpose: "Účel platby",
    purposeInvoice: (no: string) => `Úhrada faktury č. ${no}`,
    purposeExpense: (no: string) => `Úhrada nákladu č. ${no}`,
    received: "Přijal",
    paid: "Zaplatil",
    copySupplier: "Pro dodavatele",
    copyCustomer: "Pro odběratele",
  },
  [DocumentLanguage.En]: {
    locale: Locale.English,
    deliveryNote: "Delivery note",
    orderConfirmation: "Order confirmation",
    supplier: "Supplier",
    customer: "Customer",
    deliveryDate: "Delivery date",
    issuedOn: "Issue date",
    regNo: () => "Registration number",
    vatNo: () => "VAT ID",
    localTaxId: () => "Local tax ID",
    quantity: "Qty",
    item: "Item",
    unitPrice: "Unit price",
    total: "Total",
    summary: "Summary",
    forSupplier: "For the supplier:",
    forCustomer: "For the customer:",
    on: "Date:",
    incomeReceipt: (no: string) => `Cash receipt for invoice No. ${no}`,
    expenseVoucher: (no: string) => `Cash payment voucher for expense No. ${no}`,
    receiptNo: "Receipt No.",
    date: "Date",
    receivedFrom: "Received from",
    paidTo: "Paid to",
    amount: "Total",
    inWords: "In words",
    purpose: "Purpose",
    purposeInvoice: (no: string) => `Payment of invoice No. ${no}`,
    purposeExpense: (no: string) => `Payment of expense No. ${no}`,
    received: "Received by",
    paid: "Paid by",
    copySupplier: "Supplier's copy",
    copyCustomer: "Customer's copy",
  },
};
