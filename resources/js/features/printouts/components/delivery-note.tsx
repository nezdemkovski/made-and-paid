import { useState } from "react";
import { useTranslation } from "react-i18next";

import { Segmented } from "@/components/common/segmented";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { PrintPage } from "@/features/printouts/components/print-page";
import { DOC, docLanguage } from "@/features/printouts/lib/doc";
import { date, money, number } from "@/lib/format";
import { PrintAddress } from "@/features/printouts/components/print-address";
import type { InvoiceDetail } from "@/types/invoices";

const headText = "text-xs text-muted-foreground uppercase";

const NoteKind = {
  Delivery: "delivery",
  Order: "order",
} as const;
type NoteKind = (typeof NoteKind)[keyof typeof NoteKind];

export function DeliveryNote({
  invoice: inv,
  onClose,
}: {
  invoice: InvoiceDetail;
  onClose: () => void;
}) {
  const { t } = useTranslation("printouts");
  const [kind, setKind] = useState<NoteKind>(NoteKind.Delivery);
  const [prices, setPrices] = useState(true);
  const lang = docLanguage(inv.language);
  const d = DOC[lang];
  return (
    <PrintPage
      locale={d.locale}
      onClose={onClose}
      controls={
        <>
          <Segmented
            value={kind}
            onChange={setKind}
            options={[
              { value: NoteKind.Delivery, label: t("deliveryNote") },
              { value: NoteKind.Order, label: t("order") },
            ]}
          />
          <Label>
            <Switch checked={prices} onCheckedChange={setPrices} aria-label={t("showPrices")} />
            {t("showPrices")}
          </Label>
        </>
      }
    >
      <h1 className="mb-6 border-t-2 border-black pt-2 text-2xl font-bold">
        {kind === NoteKind.Delivery ? d.deliveryNote : d.orderConfirmation} {inv.number}
      </h1>
      <div className="mb-6 grid grid-cols-2 gap-8">
        <PrintAddress
          lang={lang}
          title={d.supplier}
          p={inv.supplier}
          otherCountry={inv.client.country}
        />
        <PrintAddress
          lang={lang}
          title={d.customer}
          p={inv.client}
          otherCountry={inv.supplier.country}
        />
      </div>
      <div className="mb-6 grid grid-cols-2 gap-8">
        <div>
          {d.deliveryDate}: {date(inv.taxable_fulfillment_due ?? inv.issued_on, d.locale)}
        </div>
        <div>
          {d.issuedOn}: {date(inv.issued_on, d.locale)}
        </div>
      </div>
      <Table variant="print" className="mb-6 w-full border-collapse">
        <TableHeader>
          <TableRow className="text-left">
            <TableHead>
              <span className={headText}>{d.quantity}</span>
            </TableHead>
            <TableHead>
              <span className={headText}>{d.item}</span>
            </TableHead>
            {prices && (
              <TableHead className="text-right">
                <span className={headText}>{d.unitPrice}</span>
              </TableHead>
            )}
            {prices && (
              <TableHead className="text-right">
                <span className={headText}>{d.total}</span>
              </TableHead>
            )}
          </TableRow>
        </TableHeader>
        <TableBody>
          {inv.lines.map((l, i) => (
            <TableRow key={i} className="align-top">
              <TableCell className="whitespace-nowrap">
                {number(l.quantity, 3, d.locale)} {l.unit_name}
              </TableCell>
              <TableCell className="whitespace-pre-wrap">{l.name}</TableCell>
              {prices && (
                <TableCell className="text-right whitespace-nowrap">
                  {money(l.unit_price, inv.currency, {
                    locale: d.locale,
                    maximumFractionDigits: 5,
                  })}
                </TableCell>
              )}
              {prices && (
                <TableCell className="text-right whitespace-nowrap">
                  {inv.line_summaries[i]
                    ? money(inv.line_summaries[i].amount, inv.currency, { locale: d.locale })
                    : ""}
                </TableCell>
              )}
            </TableRow>
          ))}
        </TableBody>
      </Table>
      {prices && (
        <div className="mb-12 text-right text-lg">
          {d.summary}: <strong>{money(inv.total, inv.currency, { locale: d.locale })}</strong>
        </div>
      )}
      <div className="grid grid-cols-2 gap-8">
        <div className="border-t border-dotted pt-1">
          {d.forSupplier} <span className="ml-8">{d.on}</span>
        </div>
        <div className="border-t border-dotted pt-1">
          {d.forCustomer} <span className="ml-8">{d.on}</span>
        </div>
      </div>
    </PrintPage>
  );
}
