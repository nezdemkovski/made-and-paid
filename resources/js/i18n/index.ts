import { createInstance } from "i18next";
import { initReactI18next } from "react-i18next";

import { notifyError } from "@/lib/notify";

import registry from "../../../languages/languages.json";
import { catalogOf } from "./catalogs";
import type { CommunicationTag, InterfaceTag, LandingTag, Tag } from "./languages.gen";

const i18n = createInstance();

export type { Tag };
export type Language = InterfaceTag;
export type LandingLanguage = LandingTag;
export type CommunicationLanguage = CommunicationTag;

export type DateDisplay = Pick<Intl.DateTimeFormatOptions, "day" | "month" | "year">;

export type LanguageInfo = {
  tag: Tag;
  parent?: Tag;
  name: string;
  endonym: string;
  country: string;
  intl: string;
  interface?: boolean;
  documents?: boolean;
  communication?: boolean;
  landing?: string;
  capitalizedNouns?: boolean;
  format?: { dateDisplay?: DateDisplay };
};

const entries = registry as unknown as readonly LanguageInfo[];

export const languages = Object.fromEntries(entries.map((entry) => [entry.tag, entry])) as Record<
  Tag,
  LanguageInfo
>;

const tagsWhere = <T extends Tag>(keep: (entry: LanguageInfo) => unknown) =>
  entries.filter(keep).map((entry) => entry.tag as T);

export const SUPPORTED_LANGUAGES = tagsWhere<Language>((entry) => entry.interface);
export const LANDING_LANGUAGES = tagsWhere<LandingLanguage>((entry) => entry.landing);
export const COMMUNICATION_LANGUAGES = tagsWhere<CommunicationLanguage>(
  (entry) => entry.communication,
);
export const DEFAULT_LANGUAGE = "en" satisfies Language;

const isTag = (value: unknown): value is Tag => typeof value === "string" && value in languages;

const lineage = (tag: Tag): Tag[] => {
  const chain: Tag[] = [];
  for (let current: Tag | undefined = tag; current && !chain.includes(current);) {
    chain.push(current);
    current = languages[current].parent;
  }
  return chain;
};

export const chainOf = (tag: Tag): Tag[] => [...new Set<Tag>([...lineage(tag), DEFAULT_LANGUAGE])];

export const dateDisplayOf = (tag: Tag): DateDisplay =>
  chainOf(tag)
    .map((layer) => languages[layer].format?.dateDisplay)
    .find(Boolean) ?? { day: "2-digit", month: "2-digit", year: "numeric" };

const isLanguage = (value: unknown): value is Language =>
  SUPPORTED_LANGUAGES.includes(value as Language);

const baseOf = (tag: string) => tag.split("-")[0]!.toLowerCase();

const matchTag = (tag: string) =>
  isTag(tag) ? tag : entries.find((entry) => baseOf(entry.tag) === baseOf(tag))?.tag;

export const languageOfLocale = (locale: string): Tag =>
  entries.find((entry) => entry.intl === locale)?.tag ?? matchTag(locale) ?? DEFAULT_LANGUAGE;

export const matchLanguage = (tag: string | null | undefined): Language | undefined => {
  if (!tag) return undefined;
  if (isLanguage(tag)) return tag;
  return SUPPORTED_LANGUAGES.find((language) => baseOf(language) === baseOf(tag));
};

type Namespaces = {
  auth: typeof import("./locales/en/auth.json");
  bank: typeof import("./locales/en/bank.json");
  todos: typeof import("./locales/en/todos.json");
  common: typeof import("./locales/en/common.json") & typeof import("./locales/cs/common.json");
  dashboard: typeof import("./locales/en/dashboard.json");
  expenses: typeof import("./locales/en/expenses.json");
  home: typeof import("./locales/en/home.json");
  integrations: typeof import("./locales/en/integrations.json");
  invoices: typeof import("./locales/en/invoices.json");
  reports: typeof import("./locales/en/reports.json");
  settings: typeof import("./locales/en/settings.json") &
    typeof import("./locales/cs/settings.json");
  shell: typeof import("./locales/en/shell.json");
  subjects: typeof import("./locales/en/subjects.json") &
    typeof import("./locales/cs/subjects.json");
  tags: typeof import("./locales/en/tags.json");
  taxes: typeof import("./locales/en/taxes.json");
  templates: typeof import("./locales/en/templates.json");
  vat: typeof import("./locales/en/vat.json");
  webinvoice: typeof import("./locales/en/webinvoice.json");
  deals: typeof import("./locales/en/deals.json");
  inventory: typeof import("./locales/en/inventory.json");
  email: typeof import("./locales/en/email.json");
  eet: typeof import("./locales/en/eet.json");
  estimates: typeof import("./locales/en/estimates.json");
  bulk: typeof import("./locales/en/bulk.json");
  search: typeof import("./locales/en/search.json");
  exports: typeof import("./locales/en/exports.json");
  printouts: typeof import("./locales/en/printouts.json");
  lists: typeof import("./locales/en/lists.json");
};
export declare const resources: Record<Language, Namespaces>;

const catalogs = Object.entries(
  import.meta.glob<Record<string, unknown>>("./locales/*/*.json", { import: "default" }),
).flatMap(([path, load]) => {
  const catalog = catalogOf(path);
  return catalog ? [{ ...catalog, load }] : [];
});

let publicOnly = true;

const loadLanguage = (tag: Tag) =>
  Promise.all(
    catalogs
      .filter((catalog) => catalog.tag === tag && (catalog.public || !publicOnly))
      .filter((catalog) => !i18n.hasResourceBundle(tag, catalog.namespace))
      .map(async (catalog) => {
        const resource = await catalog.load();
        if (!i18n.hasResourceBundle(tag, catalog.namespace))
          i18n.addResourceBundle(tag, catalog.namespace, resource);
      }),
  );

const STORAGE_KEY = "language";

const storedLanguage = (): Language => {
  if (typeof window === "undefined") return DEFAULT_LANGUAGE;
  try {
    return (
      matchLanguage(localStorage.getItem(STORAGE_KEY) ?? navigator.language) ?? DEFAULT_LANGUAGE
    );
  } catch {
    return DEFAULT_LANGUAGE;
  }
};

export const regionalVariant = (tag: Tag): Language => {
  const stored = storedLanguage();
  if (lineage(stored).includes(tag)) return stored;
  return matchLanguage(tag) ?? DEFAULT_LANGUAGE;
};

export const capitalizesNouns = (tag: Tag) =>
  lineage(tag).some((layer) => languages[layer].capitalizedNouns);

const preferred = typeof document === "undefined" ? undefined : document.documentElement.dataset;
const initial =
  matchLanguage(preferred?.landingLanguage) ??
  matchLanguage(preferred?.language) ??
  storedLanguage();
void i18n.use(initReactI18next).init({
  resources: {},
  partialBundledLanguages: true,
  lng: initial,
  fallbackLng: (code) => (isTag(code) ? chainOf(code).slice(1) : [DEFAULT_LANGUAGE]),
  supportedLngs: entries.map((entry) => entry.tag),
  defaultNS: "common",
  interpolation: { escapeValue: false },
  returnNull: false,
});

const loadLanguages = (language: Language) => Promise.all(chainOf(language).map(loadLanguage));

export const i18nReady = loadLanguages(initial);

let appLanguages: ReturnType<typeof loadLanguages> | undefined;
export const loadAppLanguages = () => {
  publicOnly = false;
  return (appLanguages ??= loadLanguages(requestedLanguage));
};

const syncHtml = (language: string) => {
  if (typeof document === "undefined") return;
  document.documentElement.lang = language;
};
void i18nReady.then(() => syncHtml(i18n.language));
i18n.on("languageChanged", syncHtml);

let requestedLanguage = initial;

let switching: Promise<unknown> = Promise.resolve();

export const applyLanguage = (language: Language) => {
  requestedLanguage = language;
  if (language === currentLanguage()) return switching;
  switching = loadLanguages(language).then(
    () => (requestedLanguage === language ? i18n.changeLanguage(language) : undefined),
    () => notifyError(t("errors.generic"), "LANGUAGE_UNAVAILABLE"),
  );
  return switching;
};

export const languageSettled = () => switching;

export const rememberLanguage = (language: Language) => {
  try {
    localStorage.setItem(STORAGE_KEY, language);
  } catch {}
};

export const setLanguage = async (language: Language) => {
  rememberLanguage(language);
  await applyLanguage(language);
};

export const currentLanguage = () => (isLanguage(i18n.language) ? i18n.language : DEFAULT_LANGUAGE);

export const intlLocale = () => languages[currentLanguage()].intl;

export const t = i18n.t.bind(i18n);
