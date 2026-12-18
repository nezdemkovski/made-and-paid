import { normalized } from "@/lib/normalized";
import { useContext, useMemo } from "react";
import { useWorkspacePage } from "@/lib/workspace";
import { SettingsYear } from "./settings-layout";
import { useTranslation } from "react-i18next";
import {
  ArrowLeftRightIcon,
  BadgePercentIcon,
  BarChart3Icon,
  FileCheckIcon,
  BellIcon,
  BriefcaseBusinessIcon,
  Building2Icon,
  CalculatorIcon,
  CalendarDaysIcon,
  CircleUserIcon,
  HashIcon,
  HistoryIcon,
  KanbanIcon,
  KeyRoundIcon,
  LandmarkIcon,
  AssistantIcon,
  MailsIcon,
  MonitorSmartphoneIcon,
  PaletteIcon,
  QrCodeIcon,
  FileTextIcon,
  SendIcon,
  ServerIcon,
  ShieldCheckIcon,
  SlidersHorizontalIcon,
  StampIcon,
  SunMoonIcon,
  TagsIcon,
  UsersIcon,
  WebhookIcon,
} from "@/components/icons";
import { useAccess, useShellProps } from "@/features/navigation/lib/shell-props";
import { appearanceHref } from "@/features/appearance/lib/tabs";
import { AppearanceTab, SettingsGroup } from "@/types/settings";
import { taxesHref } from "@/features/countries/cz/income-tax/lib/links";
import { TaxTab } from "@/types/taxes";
import { CountryFeature, Fiscalization, Section } from "@/types/shared";

const Gate = {
  Settings: "settings",
  Reports: "reports",
  Owner: "owner",
  Members: "members",
  Member: "member",
  ConnectedApps: "connectedApps",
  None: "none",
} as const;

const directory = [
  {
    group: SettingsGroup.Business,
    entries: [
      { key: "billing", href: "/settings/company", icon: Building2Icon, gate: Gate.Settings },
      { key: "members", href: "/settings/members", icon: UsersIcon, gate: Gate.Members },
    ],
  },
  {
    group: SettingsGroup.Documents,
    entries: [
      {
        key: "defaults",
        href: "/settings/documents",
        icon: SlidersHorizontalIcon,
        gate: Gate.Settings,
      },
      {
        key: "appearance",
        href: appearanceHref(AppearanceTab.Look),
        icon: PaletteIcon,
        gate: Gate.Settings,
      },
      {
        key: "output",
        href: appearanceHref(AppearanceTab.Options),
        icon: QrCodeIcon,
        gate: Gate.Settings,
      },
      { key: "numbering", href: "/settings/number-series", icon: HashIcon, gate: Gate.Settings },
    ],
  },
  {
    group: SettingsGroup.Tax,
    entries: [
      {
        key: "reports",
        href: "/settings/reports",
        icon: BarChart3Icon,
        gate: Gate.Reports,
      },
      {
        key: "filingProfile",
        href: "/settings/vat-filing-profile",
        icon: FileCheckIcon,
        gate: Gate.Settings,
        capability: CountryFeature.VatFilings,
      },
      {
        key: "taxes",
        href: "/settings/taxes/profile",
        icon: CalculatorIcon,
        gate: Gate.Reports,
        capability: CountryFeature.IncomeTax,
      },
      {
        key: TaxTab.Advances,
        href: "/settings/taxes",
        icon: CalendarDaysIcon,
        gate: Gate.Reports,
        capability: CountryFeature.IncomeTax,
      },
      {
        key: TaxTab.Deductions,
        href: "/settings/taxes?tab=deductions",
        icon: BadgePercentIcon,
        gate: Gate.Reports,
        capability: CountryFeature.IncomeTax,
      },
      {
        key: "eet",
        capability: { fiscalization: Fiscalization.Eet },
        href: "/settings/eet",
        icon: StampIcon,
        gate: Gate.Owner,
      },
    ],
  },
  {
    group: SettingsGroup.Payments,
    entries: [
      {
        key: "bankAccounts",
        href: "/settings/bank-accounts",
        icon: LandmarkIcon,
        gate: Gate.Settings,
      },
      {
        key: "exchange",
        href: "/settings/exchange-rates",
        icon: ArrowLeftRightIcon,
        gate: Gate.Settings,
      },
    ],
  },
  {
    group: SettingsGroup.Workflow,
    entries: [
      { key: "tags", href: "/settings/tags", icon: TagsIcon, gate: Gate.Settings },
      { key: "dealFlows", href: "/settings/deal-flows", icon: KanbanIcon, gate: Gate.Settings },
    ],
  },
  {
    group: SettingsGroup.Integrations,
    entries: [
      { key: "integrations", href: "/settings/webhooks", icon: WebhookIcon, gate: Gate.Owner },
    ],
  },
  {
    group: SettingsGroup.Mail,
    entries: [
      { key: "emails", href: "/settings/emails", icon: MailsIcon, gate: Gate.Settings },
      { key: "sending", href: "/settings/emails/edit", icon: SendIcon, gate: Gate.Settings },
      { key: "smtp", href: "/settings/smtp/edit", icon: ServerIcon, gate: Gate.Owner },
    ],
  },
  {
    group: SettingsGroup.Personal,
    entries: [
      { key: "user", href: "/settings/user", icon: CircleUserIcon, gate: Gate.None },
      { key: "preferences", href: "/settings/interface", icon: SunMoonIcon, gate: Gate.None },
      { key: "accounts", href: "/settings/accounts", icon: BriefcaseBusinessIcon, gate: Gate.None },
      { key: "notifications", href: "/settings/notifications", icon: BellIcon, gate: Gate.Member },
    ],
  },
  {
    group: SettingsGroup.Security,
    entries: [
      {
        key: "twoFactor",
        href: "/settings/user/two-factor",
        icon: ShieldCheckIcon,
        gate: Gate.None,
      },
      {
        key: "sessions",
        href: "/settings/user/sessions",
        icon: MonitorSmartphoneIcon,
        gate: Gate.None,
      },
      { key: "events", href: "/settings/user/events", icon: HistoryIcon, gate: Gate.None },
      { key: "api", href: "/settings/user/api-credentials", icon: KeyRoundIcon, gate: Gate.None },
    ],
  },
  {
    group: SettingsGroup.Assistants,
    entries: [
      {
        key: "connectedApps",
        href: "/settings/user/connected-apps",
        icon: AssistantIcon,
        gate: Gate.ConnectedApps,
      },
    ],
  },
] as const;

export function useSettingsGroups() {
  const { t } = useTranslation("settings");
  const { account, connectedAppsEnabled } = useShellProps();
  const access = useAccess();
  const { taxYear } = useWorkspacePage<{ taxYear?: { year: number } }>().props;
  const lastYear = useContext(SettingsYear);
  const year = taxYear?.year ?? lastYear;
  return useMemo(() => {
    const visible = {
      [Gate.None]: true,
      [Gate.ConnectedApps]: connectedAppsEnabled,
      [Gate.Member]: !!account,
      [Gate.Members]: access.manageMembers,
      [Gate.Owner]: access.owner,
      [Gate.Settings]: access.sees(Section.Settings),
      [Gate.Reports]: access.sees(Section.Reports),
    };
    return directory
      .map(({ group, entries }) => {
        const title =
          group === SettingsGroup.Assistants ? t("menu.connectedApps.title") : t(`groups.${group}`);
        const matches = entries
          .filter(
            (entry) =>
              visible[entry.gate] &&
              (!("capability" in entry) || access.supports(entry.capability)),
          )
          .map((entry) => {
            const { key } = entry;
            const documentOutput =
              key === "output" && !access.supports(CountryFeature.PaymentQRCode);
            const label = documentOutput ? t("menu.documentsOutput.title") : t(`menu.${key}.title`);
            const description = documentOutput
              ? t("menu.documentsOutput.text")
              : t(`menu.${key}.text`);
            const keywords = [
              label,
              description,
              documentOutput ? "" : t(`keywords.${key}`),
              key === "billing" && access.supports(CountryFeature.CompanyRegistry) ? "ARES" : "",
              key === "exchange" && access.supports(CountryFeature.DailyExchangeRates) ? "ČNB" : "",
              title,
            ];
            const href =
              year && (key === TaxTab.Advances || key === TaxTab.Deductions)
                ? taxesHref(year, key)
                : entry.href;
            return {
              ...entry,
              icon: documentOutput ? FileTextIcon : entry.icon,
              href,
              label,
              description,
              keywords,
              searchText: normalized(keywords.join(" ")),
            };
          });
        const profile =
          group === SettingsGroup.Assistants ||
          group === SettingsGroup.Personal ||
          group === SettingsGroup.Security;
        return { group, title, profile, entries: matches };
      })
      .filter((group) => group.entries.length > 0);
  }, [access, account, connectedAppsEnabled, t, year]);
}
