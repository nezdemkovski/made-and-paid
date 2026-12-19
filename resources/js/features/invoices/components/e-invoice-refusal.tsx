import { router } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import {
  CalendarIcon,
  CircleAlertIcon,
  CoinsIcon,
  FileTextIcon,
  LandmarkIcon,
  MapPinIcon,
  StampIcon,
  type IconComponent,
} from "@/components/icons";
import { ButtonLink } from "@/components/common/button-link";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { useAccess } from "@/features/navigation/lib/shell-props";
import type { Refusal } from "@/features/invoices/lib/download-export";
import { Section } from "@/types/shared";

const Group = {
  Company: "company",
  Contact: "contact",
  Invoice: "invoice",
  Other: "other",
} as const;
type Group = (typeof Group)[keyof typeof Group];
type FixGroup = Exclude<Group, typeof Group.Other>;

const missing = {
  SUPPLIER_ADDRESS_REQUIRED: { icon: MapPinIcon, group: Group.Company },
  SUPPLIER_VAT_ID_INVALID: { icon: StampIcon, group: Group.Company },
  CONTACT_ADDRESS_REQUIRED: { icon: MapPinIcon, group: Group.Contact },
  CONTACT_VAT_ID_INVALID: { icon: StampIcon, group: Group.Contact },
  DOCUMENT_DUE_DATE_REQUIRED: { icon: CalendarIcon, group: Group.Invoice },
  BANK_ACCOUNT_INVALID: { icon: LandmarkIcon, group: Group.Invoice },
  DOCUMENT_LINES_INVALID: { icon: FileTextIcon, group: Group.Invoice },
  EXCHANGE_RATE_INVALID: { icon: CoinsIcon, group: Group.Invoice },
} as const satisfies Record<string, { icon: IconComponent; group: FixGroup }>;
type Missing = keyof typeof missing;

const isMissing = (code: string): code is Missing => code in missing;

type Invoice = {
  id: number;
  contact_id: number | null;
  locked_at: string | null;
  actions: { edit: boolean; unlock: boolean; correct: boolean };
};

type Fix = { label: string; href?: string; onClick?: () => void };
type Remedy = { fix?: Fix; note?: string };

export function EInvoiceRefusal({
  refusal,
  invoice,
  onClose,
}: {
  refusal: Refusal;
  invoice: Invoice;
  onClose: () => void;
}) {
  const { t } = useTranslation("invoices");
  const { writes } = useAccess();
  const groupOf = (code: string): Group => {
    if (!isMissing(code)) return Group.Other;
    const group = missing[code].group;
    return group === Group.Contact && !invoice.contact_id ? Group.Invoice : group;
  };
  const path = `/invoices/${invoice.id}`;
  const invoiceRemedy = (): Remedy => {
    const can = invoice.actions;
    if (!writes(Section.Invoices)) return { note: t("eInvoice.ask") };
    if (can.edit) return { fix: { label: t("eInvoice.fix.invoice"), href: `${path}/edit` } };
    if (invoice.locked_at) {
      return {
        note: t("eInvoice.locked"),
        fix: can.unlock
          ? {
              label: t("eInvoice.fix.unlock"),
              onClick: () => router.delete(`${path}/lock`, { preserveScroll: true }),
            }
          : undefined,
      };
    }
    if (!can.correct) return { note: t("eInvoice.settled") };
    return {
      note: t("eInvoice.settledCorrect"),
      fix: {
        label: t("eInvoice.fix.correct"),
        href: `/invoices/create?correction_of=${invoice.id}`,
      },
    };
  };
  const sourceRemedy = (allowed: boolean, label: string, href: string): Remedy =>
    allowed ? { fix: { label, href } } : { note: t("eInvoice.ask") };
  const remedies: Record<FixGroup, () => Remedy> = {
    [Group.Company]: () =>
      sourceRemedy(writes(Section.Settings), t("eInvoice.fix.company"), "/settings/company"),
    [Group.Contact]: () =>
      sourceRemedy(
        writes(Section.Contacts),
        t("eInvoice.fix.contact"),
        `/contacts/${invoice.contact_id}/edit`,
      ),
    [Group.Invoice]: invoiceRemedy,
  };
  const groups = Object.values(Group)
    .map((group) => ({ group, codes: refusal.codes.filter((code) => groupOf(code) === group) }))
    .filter(({ codes }) => codes.length > 0);
  const hint = (code: string) =>
    isMissing(code) ? t(`eInvoice.missing.${code}.hint`) : t("eInvoice.otherHint");
  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>{t("eInvoice.title", { format: refusal.format })}</DialogTitle>
          <DialogDescription>
            {t("eInvoice.description", { format: refusal.format })}
          </DialogDescription>
        </DialogHeader>
        <div className="divide-y border-t">
          {groups.map(({ group, codes }) => {
            const { fix, note } = group === Group.Other ? {} : remedies[group]();
            return (
              <section key={group} className="flex flex-col gap-control py-panel">
                <div className="flex items-center justify-between gap-control">
                  <h3 className="text-caption font-medium text-muted-foreground">
                    {t(`eInvoice.group.${group}`)}
                  </h3>
                  {fix?.href && (
                    <ButtonLink variant="outline" size="sm" href={fix.href}>
                      {fix.label}
                    </ButtonLink>
                  )}
                  {fix?.onClick && (
                    <Button variant="outline" size="sm" onClick={fix.onClick}>
                      {fix.label}
                    </Button>
                  )}
                </div>
                <ul className="flex flex-col gap-control">
                  {codes.map((code) => {
                    const Icon = isMissing(code) ? missing[code].icon : CircleAlertIcon;
                    return (
                      <li key={code} className="flex items-start gap-control">
                        <span className="flex size-9 flex-none items-center justify-center rounded-lg bg-muted text-muted-foreground">
                          <Icon className="size-5" />
                        </span>
                        <div className="min-w-0 flex-1">
                          <p className="font-medium">
                            {isMissing(code)
                              ? t(`eInvoice.missing.${code}.title`)
                              : t("eInvoice.otherTitle")}
                          </p>
                          <p className="text-sm text-muted-foreground">{hint(code)}</p>
                        </div>
                      </li>
                    );
                  })}
                </ul>
                {note && <p className="text-sm text-muted-foreground">{note}</p>}
              </section>
            );
          })}
        </div>
      </DialogContent>
    </Dialog>
  );
}
