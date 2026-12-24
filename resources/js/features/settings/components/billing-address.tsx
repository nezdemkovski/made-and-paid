import { vatIdLabel, vatModeLabel } from "@/lib/labels";
import { useAccess } from "@/features/navigation/lib/shell-props";
import { CountryFeature } from "@/types/shared";
import { identityLabel } from "@/lib/identities";
import type { ReactNode } from "react";
import { CopyIcon, GlobeIcon, MailIcon, PhoneIcon, UserRoundIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { PageHeader } from "@/components/layout/page";
import { Button } from "@/components/ui/button";
import { countryName } from "@/lib/format";
import { notify, notifyWarning } from "@/lib/notify";
import { copyText } from "@/lib/copy-text";
import type { PartySnapshot } from "@/types/documents";
import { VatMode } from "@/types/documents";
import type { CompanyProfile } from "@/types/settings";

export type BillingCard =
  | Omit<CompanyProfile, "vat_payer" | "local_currency">
  | (Omit<PartySnapshot, "vat_mode"> & { vat_mode: VatMode });

function Shop() {
  return (
    <svg
      aria-hidden="true"
      viewBox="0 0 124 90"
      className="w-24 shrink-0 text-ink md:w-30"
      fill="none"
      stroke="currentColor"
      strokeWidth="2.8"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <path d="M12 80h102m-90-6h80" />
      <path fill="var(--color-paper)" d="M25 29h73v51H25z" />
      <path fill="var(--color-mint)" d="M34 47h22v33H34zm30 0h25v21H64z" />
      <path d="M51 63v3m10 3h31M27 8h69l9 23H17z" fill="var(--color-vermilion)" />
      <path fill="var(--color-paper)" d="M41 8h13l-1 23H35zm27 0h14l6 23H70z" />
      <path
        fill="var(--color-vermilion)"
        d="M17 31h88c0 12-17 13-17 0 0 12-18 12-18 0 0 12-17 12-17 0 0 12-18 12-18 0 0 12-18 12-18 0Z"
      />
      <path fill="var(--color-paper)" d="M35 31h18c0 12-18 12-18 0Zm35 0h18c0 12-18 12-18 0Z" />
      <path d="m99 66 8-11m-2 12 10-2m-11-3-3-10" />
      <path fill="var(--color-lilac)" d="M95 66h18l-3 14H98z" />
      <path stroke="var(--color-paper)" d="m69 56 4-4m-2 10 10-10" />
      <path d="M9 49v10m-5-5h10m94-42 4-4m0 12h6" />
    </svg>
  );
}

const contactFields = [
  ["full_name", UserRoundIcon],
  ["email", MailIcon],
  ["phone", PhoneIcon],
  ["web", GlobeIcon],
] as const;

export function BillingWorkspace({
  company,
  editing = false,
  children,
}: {
  company: BillingCard;
  editing?: boolean;
  children: ReactNode;
}) {
  const { t } = useTranslation("settings");
  const { supports } = useAccess();
  const smallBusiness = supports(CountryFeature.SmallBusinessExemption);
  const address = [
    company.street,
    [company.zip, company.city].filter(Boolean).join(" "),
    company.country && countryName(company.country),
  ].filter(Boolean);
  const vat = !smallBusiness && company.vat_mode === VatMode.NonVatPayer ? null : company.vat_no;
  const ids: (readonly [string, string | null])[] = [
    ...(company.identities ?? []).map(({ type, code }) => [identityLabel(type), code] as const),
    [vatIdLabel(company.country), vat],
  ];
  const note = "registration_note" in company && company.registration_note;
  const contacts = contactFields.filter(([key]) => company[key]);
  const copy = async () => {
    const lines = [
      company.name,
      ...address,
      ...ids.map(([key, value]) => value && `${key} ${value}`),
      ...contacts.map(([key]) => company[key]),
    ];
    try {
      await copyText(lines.filter(Boolean).join("\n"));
      notify(t("billing.copied"));
    } catch {
      notifyWarning(t("billing.copyManually"));
    }
  };
  return (
    <>
      <PageHeader title={t("billing.title")} />
      <div className="billing-desk" data-editing={editing}>
        <section className="billing-proof" aria-label={t("billing.title")}>
          <div className="my-auto w-full max-w-96">
            <div className="flex items-center justify-between gap-2">
              <span className="pb-2 font-heading text-lg font-extrabold tracking-tight">
                {t(editing ? "billing.preview" : "billing.supplier")}
              </span>
              <Shop />
            </div>
            <div className="flex flex-col gap-4 pt-5 wrap-anywhere select-text">
              <div>
                <h2 className="text-title font-extrabold tracking-tight">
                  {company.name || t("billing.name")}
                </h2>
                <address className="mt-2 text-sm leading-relaxed not-italic">
                  {address.map((part, index) => (
                    <div key={index}>{part}</div>
                  ))}
                </address>
              </div>
              <div className="pt-2 text-sm">
                <div className="font-bold">
                  {vatModeLabel(company.vat_mode, company.country, smallBusiness)}
                </div>
                <dl>
                  {ids.map(
                    ([label, value]) =>
                      value && (
                        <div key={label} className="mt-1 flex justify-between gap-3">
                          <dt>{label}</dt>
                          <dd className="font-semibold tabular-nums">{value}</dd>
                        </div>
                      ),
                  )}
                </dl>
                {note && <p className="mt-2 text-sm text-muted-foreground">{note}</p>}
              </div>
              {contacts.length > 0 && (
                <ul className="flex flex-col gap-2 pt-2 text-sm">
                  {contacts.map(([key, Icon]) => (
                    <li key={key} className="flex items-start gap-2">
                      <Icon className="mt-0.5 size-4 shrink-0" />
                      <span className="sr-only">
                        {t(key === "full_name" ? "billing.fullName" : `billing.${key}`)}
                      </span>
                      {company[key]}
                    </li>
                  ))}
                </ul>
              )}
            </div>
            {!editing && (
              <div className="mt-4 flex justify-center">
                <Button variant="outline" type="button" onClick={copy} size="sm">
                  <CopyIcon data-icon="inline-start" />
                  {t("billing.copy")}
                </Button>
              </div>
            )}
          </div>
        </section>
        <div className="@container/billing flex min-h-0 min-w-0 flex-col px-gutter py-panel md:overflow-y-auto md:overscroll-contain">
          {children}
        </div>
      </div>
    </>
  );
}
