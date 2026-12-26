import { router } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import {
  CalendarIcon,
  CircleAlertIcon,
  CoinsIcon,
  ContactRoundIcon,
  FileTextIcon,
  HashIcon,
  LandmarkIcon,
  MailIcon,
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
  SUPPLIER_CONTACT_REQUIRED: { icon: ContactRoundIcon, group: Group.Company },
  SUPPLIER_TAX_NUMBER_REQUIRED: { icon: StampIcon, group: Group.Company },
  SUPPLIER_TAX_NUMBER_INVALID: { icon: StampIcon, group: Group.Company },
  SUPPLIER_VAT_ID_INVALID: { icon: StampIcon, group: Group.Company },
  CONTACT_ADDRESS_REQUIRED: { icon: MapPinIcon, group: Group.Contact },
  CONTACT_EMAIL_REQUIRED: { icon: MailIcon, group: Group.Contact },
  CONTACT_VAT_ID_INVALID: { icon: StampIcon, group: Group.Contact },
  DOCUMENT_BUYER_REFERENCE_REQUIRED: { icon: HashIcon, group: Group.Invoice },
  DOCUMENT_DUE_DATE_REQUIRED: { icon: CalendarIcon, group: Group.Invoice },
  BANK_ACCOUNT_INVALID: { icon: LandmarkIcon, group: Group.Invoice },
  DE_FEDERAL_LEITWEG_ID: { icon: HashIcon, group: Group.Invoice },
  DE_FEDERAL_REFERENCES: { icon: ContactRoundIcon, group: Group.Contact },
  DE_FEDERAL_FORMAT: { icon: FileTextIcon, group: Group.Invoice },
  DE_FEDERAL_PAYMENT: { icon: LandmarkIcon, group: Group.Invoice },
  DE_FEDERAL_EMAIL: { icon: MailIcon, group: Group.Company },
  DOCUMENT_SPLIT_EXPORT_REQUIRED: { icon: FileTextIcon, group: Group.Invoice },
  DOCUMENT_LINES_INVALID: { icon: FileTextIcon, group: Group.Invoice },
  EXCHANGE_RATE_INVALID: { icon: CoinsIcon, group: Group.Invoice },
} as const satisfies Record<string, { icon: IconComponent; group: FixGroup }>;
type Missing = keyof typeof missing;

const isMissing = (code: string): code is Missing => code in missing;

export function InvoiceAttachmentErrors({ codes }: { codes: string }) {
  const { t } = useTranslation("invoices");
  return (
    <>
      {codes
        .split(",")
        .map((code) =>
          isMissing(code)
            ? t(`eInvoice.missing.${code}.title`) + ". " + t(`eInvoice.missing.${code}.hint`)
            : t("eInvoice.otherHint"),
        )
        .join(" ")}
    </>
  );
}

const VatFault = {
  Supplier: "SUPPLIER_VAT_ID_INVALID",
  Contact: "CONTACT_VAT_ID_INVALID",
} as const satisfies Record<string, Missing>;

type Invoice = {
  id: number;
  contact_id: number | null;
  issued_on: string;
  locked_at: string | null;
  actions: { edit: boolean; unlock: boolean; correct: boolean; correct_after_unlock: boolean };
};

type Fix = { label: string; href?: string; onClick?: () => void };
type Remedy = { fixes: Fix[]; notes: string[] };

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
  const contactVatFollowUp = (): Remedy => {
    const correctable = can.correct || can.correct_after_unlock;
    if (!writes(Section.Invoices)) {
      return {
        fixes: [],
        notes: [correctable ? t("eInvoice.askCorrect") : t("eInvoice.vatFuture")],
      };
    }
    if (can.correct) return { fixes: [correct], notes: [t("eInvoice.vatCorrect")] };
    if (can.correct_after_unlock && can.unlock) {
      return { fixes: [unlock], notes: [t("eInvoice.lockedCorrect")] };
    }
    return { fixes: [], notes: [t("eInvoice.vatFuture")] };
  };
  const sourceRemedy = (allowed: boolean, label: string, href: string): Remedy =>
    allowed ? { fixes: [{ label, href }], notes: [] } : { fixes: [], notes: [t("eInvoice.ask")] };
  const companyRemedy = (codes: string[]): Remedy => {
    const remedy = sourceRemedy(
      writes(Section.Settings),
      t("eInvoice.fix.company"),
      "/settings/company",
    );
    if (!codes.includes(VatFault.Supplier) || remedy.fixes.length === 0) return remedy;
    return {
      fixes: [
        ...remedy.fixes,
        {
          label: t("eInvoice.fix.propagate"),
          href: `/settings/company/documents/edit?since=${invoice.issued_on}`,
        },
      ],
      notes: remedy.notes,
    };
  };
  const contactRemedy = (codes: string[]): Remedy => {
    const remedy = sourceRemedy(
      writes(Section.Contacts),
      t("eInvoice.fix.contact"),
      `/contacts/${invoice.contact_id}/edit`,
    );
    if (!codes.includes(VatFault.Contact)) return remedy;
    const next = contactVatFollowUp();
    return { fixes: [...remedy.fixes, ...next.fixes], notes: [...remedy.notes, ...next.notes] };
  };
  const remedies: Record<FixGroup, (codes: string[]) => Remedy> = {
    [Group.Company]: companyRemedy,
    [Group.Contact]: contactRemedy,
    [Group.Invoice]: invoiceRemedy,
  };
  const groups = Object.values(Group)
    .map((group) => ({ group, codes: refusal.codes.filter((code) => groupOf(code) === group) }))
    .filter(({ codes }) => codes.length > 0);
  const hint = (code: string) =>
    isMissing(code)
      ? t(`eInvoice.missing.${code}.hint`, { context: refusal.context })
      : t("eInvoice.otherHint");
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
              group === Group.Other ? { fixes: [], notes: [] } : remedies[group](codes);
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
                              ? t(`eInvoice.missing.${code}.title`, { context: refusal.context })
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
