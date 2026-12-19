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
import { DocumentType } from "@/types/invoices";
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
  document_type: DocumentType;
  supplier: { vat_payer: boolean };
  actions: { edit: boolean; unlock: boolean; correct: boolean };
};

type Fix = { label: string; href?: string; onClick?: () => void };
type Remedy = { fixes: Fix[]; notes: string[] };

const VatFault = {
  [Group.Company]: "SUPPLIER_VAT_ID_INVALID",
  [Group.Contact]: "CONTACT_VAT_ID_INVALID",
} as const satisfies Partial<Record<FixGroup, Missing>>;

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
  const can = invoice.actions;
  const unlock: Fix = {
    label: t("eInvoice.fix.unlock"),
    onClick: () => router.delete(`${path}/lock`, { preserveScroll: true }),
  };
  const correct: Fix = {
    label: t("eInvoice.fix.correct"),
    href: `/invoices/create?correction_of=${invoice.id}`,
  };
  const invoiceRemedy = (): Remedy => {
    if (!writes(Section.Invoices)) return { fixes: [], notes: [t("eInvoice.ask")] };
    if (can.edit)
      return { fixes: [{ label: t("eInvoice.fix.invoice"), href: `${path}/edit` }], notes: [] };
    if (invoice.locked_at) {
      return { fixes: can.unlock ? [unlock] : [], notes: [t("eInvoice.locked")] };
    }
    if (!can.correct) return { fixes: [], notes: [t("eInvoice.settled")] };
    return { fixes: [correct], notes: [t("eInvoice.settledCorrect")] };
  };
  const vatFollowUp = (group: keyof typeof VatFault): Remedy => {
    const correctable =
      invoice.supplier.vat_payer && invoice.document_type === DocumentType.Invoice;
    const unlockable = !!invoice.locked_at && can.unlock && correctable;
    const remedy: Remedy = { fixes: [], notes: [] };
    if (writes(Section.Invoices) && can.correct) {
      remedy.fixes.push(correct);
      remedy.notes.push(t("eInvoice.vatCorrect"));
    } else if (writes(Section.Invoices) && unlockable) {
      remedy.fixes.push(unlock);
      remedy.notes.push(t("eInvoice.lockedCorrect"));
    }
    if (group === Group.Company && writes(Section.Settings)) {
      remedy.fixes.push({
        label: t("eInvoice.fix.propagate"),
        href: "/settings/company/documents/edit",
      });
    }
    if (remedy.fixes.length === 0) {
      remedy.notes.push(can.correct || unlockable ? t("eInvoice.ask") : t("eInvoice.vatFuture"));
    }
    return remedy;
  };
  const sourceRemedy = (allowed: boolean, label: string, href: string): Remedy =>
    allowed ? { fixes: [{ label, href }], notes: [] } : { fixes: [], notes: [t("eInvoice.ask")] };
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
  const remedyOf = (group: FixGroup, codes: string[]): Remedy => {
    const remedy = remedies[group]();
    if (group === Group.Invoice || !codes.includes(VatFault[group])) return remedy;
    const next = vatFollowUp(group);
    return {
      fixes: [...remedy.fixes, ...next.fixes],
      notes: [...new Set([...remedy.notes, ...next.notes])],
    };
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
            const { fixes, notes } =
              group === Group.Other ? { fixes: [], notes: [] } : remedyOf(group, codes);
            return (
              <section key={group} className="flex flex-col gap-control py-panel">
                <div className="flex flex-wrap items-center justify-between gap-control">
                  <h3 className="text-caption font-medium text-muted-foreground">
                    {t(`eInvoice.group.${group}`)}
                  </h3>
                  {fixes.length > 0 && (
                    <div className="flex flex-wrap gap-control">
                      {fixes.map((fix) =>
                        fix.href ? (
                          <ButtonLink key={fix.label} variant="outline" size="sm" href={fix.href}>
                            {fix.label}
                          </ButtonLink>
                        ) : (
                          <Button key={fix.label} variant="outline" size="sm" onClick={fix.onClick}>
                            {fix.label}
                          </Button>
                        ),
                      )}
                    </div>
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
                {notes.map((note) => (
                  <p key={note} className="text-sm text-muted-foreground">
                    {note}
                  </p>
                ))}
              </section>
            );
          })}
        </div>
      </DialogContent>
    </Dialog>
  );
}
