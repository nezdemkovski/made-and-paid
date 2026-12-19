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
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { useAccess } from "@/features/navigation/lib/shell-props";
import { problemMessage } from "@/lib/lookups";
import { translateValidation } from "@/lib/validation";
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

type Invoice = { id: number; contact_id: number | null; actions: { edit: boolean } };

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
  const fixes: Record<FixGroup, { href: string; allowed: boolean }> = {
    [Group.Company]: { href: "/settings/company", allowed: writes(Section.Settings) },
    [Group.Contact]: {
      href: `/contacts/${invoice.contact_id}/edit`,
      allowed: writes(Section.Contacts),
    },
    [Group.Invoice]: { href: `/invoices/${invoice.id}/edit`, allowed: invoice.actions.edit },
  };
  const groups = Object.values(Group)
    .map((group) => ({ group, codes: refusal.codes.filter((code) => groupOf(code) === group) }))
    .filter(({ codes }) => codes.length > 0);
  const hint = (code: string) => {
    if (isMissing(code)) return t(`eInvoice.missing.${code}.hint`);
    if (code === "DOCUMENT_INVALID") return translateValidation(refusal.message);
    return problemMessage({ code, message: refusal.message });
  };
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
            const fix = group === Group.Other ? null : fixes[group];
            return (
              <section key={group} className="flex flex-col gap-control py-panel">
                <div className="flex items-center justify-between gap-control">
                  <h3 className="text-caption font-medium text-muted-foreground">
                    {t(`eInvoice.group.${group}`)}
                  </h3>
                  {group !== Group.Other && fix?.allowed && (
                    <ButtonLink variant="outline" size="sm" href={fix.href}>
                      {t(`eInvoice.fix.${group}`)}
                    </ButtonLink>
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
                {fix && !fix.allowed && (
                  <p className="text-sm text-muted-foreground">{t("eInvoice.ask")}</p>
                )}
              </section>
            );
          })}
        </div>
      </DialogContent>
    </Dialog>
  );
}
