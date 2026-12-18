import type { ReactNode } from "react";
import { memo, useEffect, useState } from "react";
import {
  ArrowRightLeftIcon,
  BanknoteIcon,
  CalendarIcon,
  CalendarRangeIcon,
  CircleDashedIcon,
  CoinsIcon,
  CreditCardIcon,
  FileCheckIcon,
  FilesIcon,
  GlobeIcon,
  ListFilterIcon,
  LockIcon,
  PaperclipIcon,
  ScaleIcon,
  StoreIcon,
  TagIcon,
  UserIcon,
} from "@/components/icons";
import type { DateRange } from "react-day-picker";
import { useTranslation } from "react-i18next";

import { Calendar } from "@/components/common/calendar";
import { Segmented } from "@/components/common/segmented";
import { Button } from "@/components/ui/button";
import { InputGroup, InputGroupAddon, InputGroupInput } from "@/components/ui/input-group";
import { ListSearch } from "@/features/lists/components/list-search";
import type { MoreFilter } from "@/features/lists/components/list-filter";
import { FilterMode } from "@/features/lists/components/filter-mode";
import { FilterOptions, ListFilter, MoreFilters } from "@/features/lists/components/list-filter";
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { lookupValue, reloadLookup } from "@/lib/lookups";
import { useWorkspacePage } from "@/lib/workspace";
import { useDebounced } from "@/lib/use-debounced";
import type { Lookup } from "@/types/shared";
import { flag } from "@/lib/flag";
import { useMediaQuery } from "@/lib/use-media-query";
import {
  countryName,
  currencyPrecision,
  currencySymbol,
  isoDay,
  monthName,
  number,
  parseIsoDay,
  shortDate,
} from "@/lib/format";
import { cn } from "cn";
import { DisplayStatus } from "@/types/invoices";
import { EstimateDisplayStatus } from "@/types/estimates";
import type { ListFacets, ListFilters, ListMoreOptions, PeriodOption } from "@/types/lists";
import { DateBasis, ListKind, ListPeriod } from "@/types/lists";
import type { TagRef } from "@/types/tags";

const MONTHLY = new Set<ListPeriod>([ListPeriod.ThisMonth, ListPeriod.LastMonth]);
const QUARTERLY = new Set<ListPeriod>([ListPeriod.ThisQuarter, ListPeriod.LastQuarter]);

const STATUS_DOT: Record<string, string> = {
  [DisplayStatus.Open]: "bg-primary",
  [DisplayStatus.Sent]: "bg-info",
  [EstimateDisplayStatus.Ordered]: "bg-warning",
  [EstimateDisplayStatus.Invoiced]: "bg-muted-foreground",
  [DisplayStatus.Overdue]: "bg-destructive",
  [DisplayStatus.Paid]: "bg-success",
  [EstimateDisplayStatus.Expired]: "bg-muted-foreground",
  [DisplayStatus.Cancelled]: "bg-muted-foreground",
  [EstimateDisplayStatus.Rejected]: "bg-destructive",
  [DisplayStatus.Uncollectible]: "bg-warning",
};

type More = MoreFilter & { applied?: ReactNode; clear: Partial<ListFilters> };
type MultiKey = "statuses" | "documents" | "payment_methods" | "countries";
type RadioKey = "tax_deductible" | "attachment" | "paid_amount" | "reverse_charge" | "lock";
type ValueFacets = { value: string; count: number }[] | null | undefined;

function periodHint(p: PeriodOption) {
  const [year, month] = p.from.split("-").map(Number) as [number, number];
  if (MONTHLY.has(p.value)) return monthName(month);
  if (QUARTERLY.has(p.value)) return `Q${Math.floor((month - 1) / 3) + 1} ${year}`;
  return String(year);
}

function toggled<T>(list: T[], value: T): T[] {
  return list.includes(value) ? list.filter((v) => v !== value) : [...list, value];
}

function listed(names: string[]) {
  return names.length <= 2 ? names.join(", ") : `${names[0]}, +${names.length - 1}`;
}

const counted = (facets: ValueFacets, value: string) =>
  facets?.find((f) => f.value === value)?.count ?? 0;

type Matches = { contacts: ListFacets["contacts"]; limited: boolean };

function ContactOptions({
  facets,
  selected,
  placeholder,
  onSelect,
}: {
  facets?: ListFacets;
  selected: number[];
  placeholder: string;
  onSelect: (id: number) => void;
}) {
  const { t } = useTranslation();
  const [query, setQuery] = useState("");
  const term = facets?.contacts_limited ? query.trim() : "";
  const search = useDebounced(term);
  const { url } = useWorkspacePage();
  const [found, setFound] = useState<{ term: string; matches: Matches }>();
  useEffect(() => {
    if (!search) return;
    let active = true;
    reloadLookup("contactMatches", { contact_query: search }, (props) => {
      const matches = lookupValue(props.contactMatches as Lookup<Matches>);
      if (active && matches) setFound({ term: search, matches });
    });
    return () => {
      active = false;
    };
  }, [search, url]);
  const matches = term && found?.term === term ? found.matches : undefined;
  const contacts = term ? matches?.contacts : facets?.contacts;
  return (
    <>
      <FilterOptions
        mode={FilterMode.Multiple}
        searchPlaceholder={placeholder}
        onSearch={!facets || facets.contacts_limited ? setQuery : undefined}
        loading={!contacts}
        selected={selected.map(String)}
        options={(contacts ?? []).map((c) => ({
          value: String(c.id),
          label: c.name,
          keywords: [c.name],
          hint: c.count,
        }))}
        onSelect={(v) => onSelect(Number(v))}
      />
      {matches?.limited && (
        <p className="p-2 text-sm text-muted-foreground">{t("filters.refine")}</p>
      )}
    </>
  );
}

export const ListFilterBar = memo(function ListFilterBar({
  kind,
  total,
  filters,
  facets,
  tags,
  periodOptions,
  moreOptions,
  focus,
  visit: set,
}: {
  kind: ListKind;
  total: number;
  filters: ListFilters;
  facets?: ListFacets;
  tags: TagRef[];
  periodOptions: PeriodOption[];
  moreOptions: ListMoreOptions;
  focus?: boolean;
  visit: (patch: Partial<ListFilters>) => void;
}) {
  const { t } = useTranslation("lists");
  const { t: tc } = useTranslation();
  const localCurrency = useLocalCurrency();
  const compact = useMediaQuery("(width < 40rem)");
  const [expanded, setExpanded] = useState(false);
  const clear = tc("filters.clear");
  const expenses = kind === ListKind.Expenses;

  const contactIds = filters.contact_ids ?? [];
  const tagIds = filters.tag_ids ?? [];
  const currencies = filters.currencies ?? [];

  const contactNames = contactIds.map(
    (id) => facets?.contacts.find((c) => c.id === id)?.name ?? "…",
  );
  const tagNames = tagIds.map((id) => tags.find((x) => x.id === id)?.name ?? "…");
  const basis = filters.date_basis ?? DateBasis.Issued;
  const onBasis = basis === DateBasis.Issued ? "" : ` · ${t(`dateBasis.${basis}`)}`;
  const range =
    filters.date_from || filters.date_to
      ? `${filters.date_from ? shortDate(filters.date_from) : "…"} – ${filters.date_to ? shortDate(filters.date_to) : "…"}`
      : undefined;
  const period = filters.period
    ? `${t(`period.${filters.period}`)}${onBasis}`
    : range
      ? `${range}${onBasis}`
      : undefined;
  const symbol = currencySymbol(localCurrency);
  const digits = currencyPrecision(localCurrency);
  const amount =
    filters.amount_from && filters.amount_to
      ? `${number(filters.amount_from, digits)} – ${number(filters.amount_to, digits)} ${symbol}`
      : filters.amount_from
        ? t("more.over", { amount: `${number(filters.amount_from, digits)} ${symbol}` })
        : filters.amount_to
          ? t("more.under", { amount: `${number(filters.amount_to, digits)} ${symbol}` })
          : undefined;
  const statusLabel = (s: string) => t(`statuses.${kind}.${s}` as "statuses.invoices.open");
  const documentLabel = (d: string) =>
    t(`documents.${kind as "invoices"}.${d}` as "documents.invoices.invoice");
  const paymentLabel = (m: string) => t(`payments.${m}` as "payments.bank");

  const multi = (
    key: MultiKey,
    icon: ReactNode,
    label: string,
    values: string[] | undefined,
    facet: ValueFacets,
    name: (v: string) => string,
    option?: {
      label?: (v: string) => ReactNode;
      keywords?: (v: string) => string[];
      search?: string;
    },
  ): More[] => {
    if (!values) return [];
    const selected: string[] = filters[key] ?? [];
    return [
      {
        key,
        icon,
        label,
        applied: selected.length ? listed(selected.map(name)) : undefined,
        clear: { [key]: undefined },
        body: () => (
          <FilterOptions
            mode={FilterMode.Multiple}
            searchPlaceholder={option?.search}
            selected={selected}
            options={values.map((v) => ({
              value: v,
              label: option?.label?.(v) ?? name(v),
              keywords: option?.keywords?.(v) ?? [name(v)],
              hint: counted(facet, v),
            }))}
            onSelect={(v) => set({ [key]: toggled(selected, v) })}
          />
        ),
      },
    ];
  };

  const radio = <V extends string>(
    key: RadioKey,
    icon: ReactNode,
    label: string,
    values: V[] | undefined,
    name: (v: V) => string,
    option?: { hint?: string; className?: string },
  ): More[] => {
    if (!values) return [];
    const selected = filters[key] as V | undefined;
    return [
      {
        key,
        icon,
        label,
        applied: selected ? name(selected) : undefined,
        clear: { [key]: undefined },
        className: option?.className,
        body: () => (
          <>
            <FilterOptions
              mode={FilterMode.Radio}
              selected={selected}
              options={values.map((v) => ({ value: v, label: name(v) }))}
              onSelect={(v) => set({ [key]: v === selected ? undefined : v })}
            />
            {option?.hint && (
              <p className="px-3.5 pb-3 text-xs text-muted-foreground">{option.hint}</p>
            )}
          </>
        ),
      },
    ];
  };

  const amountFilter: More = {
    key: "amount",
    icon: <BanknoteIcon />,
    label: t("more.amount"),
    applied: amount,
    clear: { amount_from: undefined, amount_to: undefined },
    className: "w-80",
    body: (close) => (
      <AmountRange
        symbol={symbol}
        from={filters.amount_from}
        to={filters.amount_to}
        onApply={(from, to) => {
          close();
          set({ amount_from: from || undefined, amount_to: to || undefined });
        }}
      />
    ),
  };

  const yesNo = (v: string) => t(`yesNo.${v}` as "yesNo.yes");
  const more: More[] = [
    ...multi(
      "statuses",
      <CircleDashedIcon />,
      t("more.status"),
      moreOptions.statuses,
      facets?.statuses,
      statusLabel,
      {
        label: (s) => (
          <span className="flex items-center gap-2">
            <span className={cn("size-2 rounded-full", STATUS_DOT[s])} />
            {statusLabel(s)}
          </span>
        ),
      },
    ),
    ...multi(
      "documents",
      <FilesIcon />,
      t("more.document"),
      moreOptions.documents,
      facets?.documents,
      documentLabel,
    ),
    amountFilter,
    ...radio(
      "tax_deductible",
      <FileCheckIcon />,
      t("more.taxDeductible"),
      moreOptions.tax_deductible,
      yesNo,
    ),
    ...radio("attachment", <PaperclipIcon />, t("more.attachment"), moreOptions.attachments, (v) =>
      t(`attachments.${v}`),
    ),
    ...multi(
      "payment_methods",
      <CreditCardIcon />,
      t("more.payment"),
      moreOptions.payment_methods,
      facets?.payment_methods,
      paymentLabel,
    ),
    ...multi(
      "countries",
      <GlobeIcon />,
      expenses ? t("more.supplierCountry") : t("more.country"),
      (facets?.countries ?? []).map((c) => c.value),
      facets?.countries,
      countryName,
      {
        label: (c) => `${flag(c)} ${countryName(c)}`,
        keywords: (c) => [countryName(c), c],
        search: t("more.findCountry"),
      },
    ),
    ...radio(
      "paid_amount",
      <ScaleIcon />,
      t("more.paidAmount"),
      moreOptions.paid_amounts,
      (v) => t(`paidAmounts.${v}`),
      {
        hint: expenses ? t("more.paidAmountHintExpenses") : t("more.paidAmountHint"),
        className: "w-72",
      },
    ),
    ...radio(
      "reverse_charge",
      <ArrowRightLeftIcon />,
      expenses ? t("more.selfAssessment") : t("more.reverseCharge"),
      moreOptions.reverse_charge,
      yesNo,
    ),
    ...radio("lock", <LockIcon />, t("more.lock"), moreOptions.locks, (v) => t(`locks.${v}`)),
  ];

  const any =
    contactIds.length > 0 ||
    tagIds.length > 0 ||
    currencies.length > 0 ||
    Boolean(period || onBasis) ||
    more.some((f) => f.applied !== undefined);
  const cleared = Object.fromEntries(
    [
      "contact_ids",
      "tag_ids",
      "currencies",
      "period",
      "date_basis",
      "date_from",
      "date_to",
      ...more.flatMap((f) => Object.keys(f.clear)),
    ].map((k) => [k, undefined]),
  );

  return (
    <div className="flex min-w-0 flex-auto flex-wrap items-center gap-1.5 text-sm">
      <ListSearch
        query={filters.q}
        visit={set}
        shortcut
        autoFocus={focus}
        label={t(`searchLabel.${kind}`)}
        placeholder={compact ? tc("nav.search") : t(`search.${kind}`)}
        className="h-9 min-w-0 flex-1 sm:mr-1 sm:w-64 sm:flex-none"
      />
      <div className="sm:hidden">
        <Button
          type="button"
          size="action"
          variant={any ? "soft" : "outline"}
          aria-expanded={expanded}
          onClick={() => setExpanded(!expanded)}
        >
          <ListFilterIcon /> {t("filterToggle")}
          {any && <span className="size-1.5 rounded-full bg-primary" />}
        </Button>
      </div>
      <div className={cn("w-full flex-wrap gap-1.5 sm:contents", expanded ? "flex" : "hidden")}>
        <ListFilter
          icon={expenses ? <StoreIcon /> : <UserIcon />}
          label={expenses ? t("filters.supplier") : t("filters.contact")}
          applied={contactIds.length ? listed(contactNames) : undefined}
          clearLabel={clear}
          onClear={() => set({ contact_ids: undefined })}
          className="w-72"
        >
          {() => (
            <ContactOptions
              facets={facets}
              placeholder={expenses ? t("filters.findSupplier") : t("filters.findContact")}
              selected={contactIds}
              onSelect={(id) => set({ contact_ids: toggled(contactIds, id) })}
            />
          )}
        </ListFilter>

        <ListFilter
          icon={<CalendarIcon />}
          label={t("filters.date")}
          applied={period}
          clearLabel={clear}
          onClear={() =>
            set({
              period: undefined,
              date_basis: undefined,
              date_from: undefined,
              date_to: undefined,
            })
          }
          className={moreOptions.date_bases.length > 3 ? "w-80" : undefined}
        >
          {(close) => (
            <DateMenu
              from={filters.date_from}
              to={filters.date_to}
              onApply={(from, to) => {
                close();
                set({ period: undefined, date_from: from, date_to: to });
              }}
            >
              {moreOptions.date_bases.length > 1 && (
                <div className="border-b p-1.5">
                  <Segmented
                    size="sm"
                    className="w-full *:flex-1"
                    value={basis}
                    onChange={(v) => set({ date_basis: v === DateBasis.Issued ? undefined : v })}
                    options={moreOptions.date_bases.map((b) => ({
                      value: b,
                      label: t(`dateBasis.${b}`),
                    }))}
                  />
                </div>
              )}
              <FilterOptions
                selected={filters.period}
                options={periodOptions.map((p) => ({
                  value: p.value,
                  label: t(`period.${p.value}`),
                  hint: periodHint(p),
                }))}
                onSelect={(v) =>
                  set({
                    period: v === filters.period ? undefined : (v as PeriodOption["value"]),
                    date_from: undefined,
                    date_to: undefined,
                  })
                }
              />
            </DateMenu>
          )}
        </ListFilter>

        <ListFilter
          icon={<TagIcon />}
          label={t("filters.tag")}
          applied={tagIds.length ? listed(tagNames) : undefined}
          clearLabel={clear}
          onClear={() => set({ tag_ids: undefined })}
        >
          {() => (
            <FilterOptions
              mode={FilterMode.Multiple}
              searchPlaceholder={t("filters.findTag")}
              selected={tagIds.map(String)}
              options={(facets?.tags ?? []).map((x) => ({
                value: String(x.id),
                label: (
                  <span className="flex items-center gap-2">
                    <span
                      className="size-2 rounded-full border border-control bg-(--swatch)"
                      style={{ "--swatch": x.color } as React.CSSProperties}
                    />
                    {x.name}
                  </span>
                ),
                keywords: [x.name],
                hint: x.count,
              }))}
              onSelect={(v) => set({ tag_ids: toggled(tagIds, Number(v)) })}
            />
          )}
        </ListFilter>

        <ListFilter
          icon={<CoinsIcon />}
          label={t("filters.currency")}
          applied={currencies.length ? listed(currencies) : undefined}
          clearLabel={clear}
          onClear={() => set({ currencies: undefined })}
          className="w-48"
        >
          {() => (
            <FilterOptions
              mode={FilterMode.Multiple}
              selected={currencies}
              options={(facets?.currencies ?? []).map((c) => ({
                value: c.code,
                label: c.code,
                hint: c.count,
              }))}
              onSelect={(v) => set({ currencies: toggled(currencies, v) })}
            />
          )}
        </ListFilter>

        <MoreFilters icon={<ListFilterIcon />} label={t("filters.more")} filters={more} />

        {more
          .filter((f) => f.applied !== undefined)
          .map((f) => (
            <ListFilter
              key={f.key}
              icon={f.icon}
              label={f.label}
              applied={f.applied}
              clearLabel={clear}
              onClear={() => set(f.clear)}
              className={f.className}
            >
              {f.body}
            </ListFilter>
          ))}

        {any && (
          <Button variant="ghost-muted" size="sm" className="ml-auto" onClick={() => set(cleared)}>
            {tc("filters.clearAll")}
          </Button>
        )}
      </div>
      {(any || filters.q) && (
        <p role="status" className="w-full pt-1 text-xs text-muted-foreground">
          <strong className="font-semibold text-foreground">{t("matches", { total })}</strong>
          {kind !== ListKind.Invoices && <span> · {t("summaryBeforeFilters")}</span>}
        </p>
      )}
    </div>
  );
});

function DateMenu({
  from,
  to,
  onApply,
  children,
}: {
  from?: string;
  to?: string;
  onApply: (from?: string, to?: string) => void;
  children: ReactNode;
}) {
  const { t } = useTranslation("lists");
  const [custom, setCustom] = useState(Boolean(from || to));
  const [picked, setPicked] = useState<DateRange | undefined>(
    from || to ? { from: parseIsoDay(from), to: parseIsoDay(to) } : undefined,
  );
  return (
    <>
      {children}
      <div className="border-t p-1.5">
        {custom ? (
          <div className="flex flex-col gap-2">
            <Calendar
              mode="range"
              selected={picked}
              onSelect={setPicked}
              defaultMonth={picked?.from}
              className="mx-auto"
            />
            <Button
              disabled={!picked?.from}
              onClick={() =>
                onApply(
                  picked?.from && isoDay(picked.from),
                  picked?.to ? isoDay(picked.to) : picked?.from && isoDay(picked.from),
                )
              }
            >
              {t("more.apply")}
            </Button>
          </div>
        ) : (
          <Button
            variant="ghost"
            size="sm"
            className="w-full justify-start"
            onFocus={() => void import("@/components/common/localized-calendar")}
            onPointerEnter={() => void import("@/components/common/localized-calendar")}
            onClick={() => setCustom(true)}
          >
            <CalendarRangeIcon className="text-muted-foreground" />
            {t("filters.customRange")}
          </Button>
        )}
      </div>
    </>
  );
}

const PRESETS = ["10000", "100000"];

function AmountRange({
  symbol,
  from,
  to,
  onApply,
}: {
  symbol: string;
  from?: string;
  to?: string;
  onApply: (from: string, to: string) => void;
}) {
  const { t } = useTranslation("lists");
  const [low, setLow] = useState(from ?? "");
  const [high, setHigh] = useState(to ?? "");
  const field = (value: string, onChange: (v: string) => void, placeholder: string) => (
    <InputGroup className="h-9 flex-1">
      <InputGroupInput
        inputMode="decimal"
        aria-label={placeholder}
        placeholder={placeholder}
        value={value}
        onChange={(e) => onChange(e.target.value.replace(/\s/g, "").replace(",", "."))}
        onKeyDown={(e) => e.key === "Enter" && onApply(low, high)}
      />
      <InputGroupAddon align="inline-end">{symbol}</InputGroupAddon>
    </InputGroup>
  );
  return (
    <div className="flex flex-col gap-2.5 p-2.5">
      <div className="flex items-center gap-2">
        {field(low, setLow, t("more.from"))}
        <span className="text-muted-foreground">–</span>
        {field(high, setHigh, t("more.to"))}
      </div>
      <div className="flex gap-1.5">
        {PRESETS.map((p) => (
          <Button key={p} variant="outline" size="xs" onClick={() => onApply(p, "")}>
            {t("more.over", { amount: number(p, 0) })}
          </Button>
        ))}
      </div>
      <Button onClick={() => onApply(low, high)}>{t("more.apply")}</Button>
    </div>
  );
}
