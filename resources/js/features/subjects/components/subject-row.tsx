import { Initials } from "@/components/common/initials";
import { Link } from "@inertiajs/react";
import { MailIcon, MapPinIcon, TruckIcon, UserIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { inner } from "@/components/layout/page";
import { Button } from "@/components/ui/button";
import { Popover, PopoverContent, PopoverTitle, PopoverTrigger } from "@/components/ui/popover";
import { countryName, mapUrl, zipCode } from "@/lib/format";
import { flag, vatIdLabel } from "@/lib/labels";
import { identityLabel, registrationIdentity, useIdentityTypes } from "@/lib/identities";
import { cn } from "cn";
import { ContactType } from "@/types/contacts";
import type { Contact } from "@/types/contacts";
import { Section } from "@/types/shared";
import { useAccess, useShellProps } from "@/features/navigation/lib/shell-props";
import { ButtonLink } from "@/components/common/button-link";
import { FilePlus2Icon } from "@/components/icons";

function Info({
  label,
  icon,
  className,
  children,
}: {
  label: string;
  icon: React.ReactNode;
  className?: string;
  children: React.ReactNode;
}) {
  return (
    <Popover>
      <PopoverTrigger
        render={
          <Button variant="ghost-muted" size="icon-sm" className={className} aria-label={label} />
        }
      >
        {icon}
      </PopoverTrigger>
      <PopoverContent side="top" className="w-auto min-w-52">
        {children}
      </PopoverContent>
    </Popover>
  );
}

function Address({
  title,
  a,
}: {
  title: string;
  a: {
    name?: string | null;
    street?: string | null;
    city?: string | null;
    zip?: string | null;
    country?: string | null;
  };
}) {
  const { t } = useTranslation("subjects");
  return (
    <>
      <PopoverTitle>{title}</PopoverTitle>
      <address className="not-italic">
        {a.name && <div>{a.name}</div>}
        {a.street && <div>{a.street}</div>}
        <div>{[zipCode(a.zip, a.country), a.city].filter(Boolean).join(" ")}</div>
        {a.country && <div>{countryName(a.country)}</div>}
      </address>
      <a href={mapUrl(a)} target="_blank" rel="noopener" className="text-muted-foreground">
        {t("list.showOnMap")}
      </a>
    </>
  );
}

export function SubjectRow({ s, compact }: { s: Contact; compact?: boolean }) {
  const { t } = useTranslation("subjects");
  const supplier = s.type === ContactType.Supplier;
  const { account } = useShellProps();
  const writable = useAccess().writes(supplier ? Section.Expenses : Section.Invoices);
  const action = supplier ? t("detail.newExpense") : t("detail.newInvoice");
  const hasAddress = !!(s.street || s.city || s.zip);
  const hasDelivery =
    s.has_delivery_address && !!(s.delivery_street || s.delivery_city || s.delivery_name);
  const hasPerson = !!(s.full_name || s.phone);
  const registration = registrationIdentity(useIdentityTypes(), s.identities, s.country);
  return (
    <li
      className={cn(
        inner,
        "record-row relative flex flex-wrap items-center gap-x-3 border-b py-3 last:border-0 hover:bg-surface md:flex-nowrap",
      )}
    >
      <Initials name={s.name} />
      <h3
        className={cn(
          "min-w-0 flex-1 font-sans text-sm tracking-normal",
          !compact && "md:w-52 md:flex-none lg:w-60",
        )}
      >
        <Link href={`/contacts/${s.id}`} title={s.name} className="record-link block truncate">
          {s.name}
        </Link>
      </h3>
      <p
        className={cn(
          "order-last w-full pl-12 text-xs wrap-anywhere text-muted-foreground",
          compact ? "hidden" : "md:order-none md:w-36 md:flex-none md:pl-0 lg:w-44",
        )}
      >
        {registration && (
          <span className="mr-2 inline-block md:mr-0 md:block">
            {identityLabel(registration.type)}:{" "}
            <span className="text-foreground">{registration.code}</span>
          </span>
        )}
        {s.vat_no && (
          <span className="inline-block md:block">
            {vatIdLabel(s.country)}: <span className="text-foreground">{s.vat_no}</span>
          </span>
        )}
      </p>
      <div className={cn("flex flex-none items-center", !compact && "md:flex-1")}>
        <div className="min-w-0 flex-none md:w-8 lg:w-auto lg:flex-1">
          {s.email && (
            <>
              <Info
                label={t("fields.email")}
                icon={<MailIcon />}
                className={cn(!compact && "lg:hidden")}
              >
                <a href={`mailto:${s.email}`}>{s.email}</a>
              </Info>
              <a
                href={`mailto:${s.email}`}
                className={cn(
                  "hidden max-w-full truncate text-muted-foreground",
                  !compact && "lg:inline-block",
                )}
              >
                {s.email}
              </a>
            </>
          )}
        </div>
        <div className="w-8 flex-none empty:hidden">
          {hasAddress && (
            <Info label={t("list.billingAddress")} icon={<MapPinIcon />}>
              <Address title={t("list.billingAddress")} a={s} />
            </Info>
          )}
        </div>
        <div className="hidden w-8 flex-none md:block md:empty:hidden">
          {hasDelivery && (
            <Info label={t("list.deliveryAddress")} icon={<TruckIcon />}>
              <Address
                title={t("list.deliveryAddress")}
                a={{
                  name: s.delivery_name,
                  street: s.delivery_street,
                  city: s.delivery_city,
                  zip: s.delivery_zip,
                  country: s.delivery_country,
                }}
              />
            </Info>
          )}
        </div>
        <div className="w-8 flex-none empty:hidden">
          {hasPerson && (
            <Info label={t("fields.contactPerson")} icon={<UserIcon />}>
              <PopoverTitle>{t("fields.contactPerson")}</PopoverTitle>
              {s.full_name && <p>{s.full_name}</p>}
              {s.phone && <a href={`tel:${s.phone.replace(/\s/g, "")}`}>{s.phone}</a>}
            </Info>
          )}
        </div>
        <div className="flex min-w-0 flex-none items-center justify-end gap-2 px-2 empty:hidden">
          {s.country !== account?.country && (
            <>
              <span role="img" aria-label={s.country} className="text-lg">
                {flag(s.country)}
              </span>
              <span className="hidden text-sm text-muted-foreground md:inline">{s.country}</span>
            </>
          )}
        </div>
      </div>
      {writable && !s.archived && (
        <ButtonLink
          variant="ghost-muted"
          size="icon-sm"
          href={`/${supplier ? "expenses" : "invoices"}/create?contact_id=${s.id}`}
          aria-label={action}
          title={`${action} · ${s.name}`}
        >
          <FilePlus2Icon />
        </ButtonLink>
      )}
    </li>
  );
}
