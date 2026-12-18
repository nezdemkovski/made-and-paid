import { useState } from "react";
import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";

import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";

import { CashReceipt } from "@/features/printouts/components/cash-receipt";
import { DeliveryNote } from "@/features/printouts/components/delivery-note";
import { PrintPage } from "@/features/printouts/components/print-page";
import { DOC, docLanguage } from "@/features/printouts/lib/doc";
import { date, money } from "@/lib/format";
import { useReload } from "@/lib/lookups";
import { DocumentLanguage } from "@/types/documents";
import type { CashVoucher } from "@/types/documents";
import type { ExpenseDetail } from "@/types/expenses";
import type { InvoiceDetail } from "@/types/invoices";

const Printout = {
  Delivery: "delivery",
  Receipt: "receipt",
} as const;
type Printout = (typeof Printout)[keyof typeof Printout];

function PrintLink({ label, onOpen }: { label: string; onOpen: () => void }) {
  return (
    <li>
      <Button type="button" variant="link" size="inline" onClick={onOpen}>
        {label}
      </Button>
    </li>
  );
}

function StampPrintPage({
  locale,
  stamp,
  onClose,
  children,
}: {
  locale: string;
  stamp: string | null;
  onClose: () => void;
  children: (stamp: string | null) => ReactNode;
}) {
  const { t } = useTranslation("printouts");
  const [shown, setShown] = useState(false);
  return (
    <PrintPage
      locale={locale}
      onClose={onClose}
      controls={
        <Label>
          <Switch checked={shown} onCheckedChange={setShown} aria-label={t("stamp")} />
          {t("stamp")}
        </Label>
      }
    >
      {children(shown ? stamp : null)}
    </PrintPage>
  );
}

function useLoadThen() {
  const { reload } = useReload();
  return (prop: "cashReceipt" | "cashVoucher", loaded: boolean, open: () => void) =>
    loaded ? open() : reload(prop, undefined, { onSuccess: open });
}

export function InvoicePrintoutLinks({
  invoice,
  cashReceipt,
}: {
  invoice: InvoiceDetail;
  cashReceipt?: CashVoucher;
}) {
  const { t } = useTranslation("invoices");
  const [open, setOpen] = useState<Printout | null>(null);
  const loadThen = useLoadThen();
  const close = () => setOpen(null);
  const lang = docLanguage(cashReceipt?.language ?? invoice.language);
  const d = DOC[lang];
  return (
    <>
      <PrintLink label={t("detail.deliveryNote")} onOpen={() => setOpen(Printout.Delivery)} />
      <PrintLink
        label={t("detail.cashReceipt")}
        onOpen={() => loadThen("cashReceipt", !!cashReceipt, () => setOpen(Printout.Receipt))}
      />
      {open === Printout.Delivery && <DeliveryNote invoice={invoice} onClose={close} />}
      {open === Printout.Receipt && cashReceipt && (
        <StampPrintPage locale={d.locale} stamp={cashReceipt.stamp} onClose={close}>
          {(stamp) => (
            <CashReceipt
              title={d.incomeReceipt(invoice.number ?? "")}
              lang={lang}
              issuer={cashReceipt.issuer}
              counterparty={invoice.client}
              incoming
              date={date(cashReceipt.date, d.locale)}
              amountText={money(cashReceipt.amount, cashReceipt.currency, { locale: d.locale })}
              amountInWords={cashReceipt.amount_in_words}
              purpose={d.purposeInvoice(invoice.number ?? "")}
              stamp={stamp}
            />
          )}
        </StampPrintPage>
      )}
    </>
  );
}

export function ExpensePrintoutLinks({
  expense: e,
  cashVoucher,
}: {
  expense: ExpenseDetail;
  cashVoucher?: CashVoucher;
}) {
  const { t } = useTranslation("expenses");
  const [open, setOpen] = useState(false);
  const loadThen = useLoadThen();
  const lang = docLanguage(cashVoucher?.language ?? DocumentLanguage.En);
  const d = DOC[lang];
  const none = {
    country: null,
    street: null,
    city: null,
    zip: null,
    registration_no: null,
    vat_no: null,
  };
  return (
    <>
      <PrintLink
        label={t("detail.voucher")}
        onOpen={() => loadThen("cashVoucher", !!cashVoucher, () => setOpen(true))}
      />
      {open && cashVoucher && (
        <StampPrintPage locale={d.locale} stamp={cashVoucher.stamp} onClose={() => setOpen(false)}>
          {(stamp) => (
            <CashReceipt
              title={d.expenseVoucher(e.number ?? "")}
              lang={lang}
              issuer={cashVoucher.issuer}
              counterparty={e.supplier ?? { name: e.supplier_name, ...none }}
              incoming={false}
              date={date(cashVoucher.date, d.locale)}
              amountText={money(cashVoucher.amount, cashVoucher.currency, { locale: d.locale })}
              amountInWords={cashVoucher.amount_in_words}
              purpose={d.purposeExpense(e.number ?? "")}
              stamp={stamp}
            />
          )}
        </StampPrintPage>
      )}
    </>
  );
}
