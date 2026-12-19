import { createInstance } from "i18next";
import { initReactI18next } from "react-i18next";

const i18n = createInstance();

export const Language = {
  Czech: "cs",
  English: "en",
  German: "de-DE",
  AustrianGerman: "de-AT",
} as const;
export type Language = (typeof Language)[keyof typeof Language];

const SharedGerman = "de";
type Layer = Language | typeof SharedGerman;
export const SUPPORTED_LANGUAGES = Object.values(Language);
export const DEFAULT_LANGUAGE = Language.English;
export const LANDING_LANGUAGES = [Language.English, Language.Czech, Language.German] as const;
export type LandingLanguage = (typeof LANDING_LANGUAGES)[number];

export const Locale = {
  Czech: "cs-CZ",
  English: "en-GB",
  German: "de-DE",
  AustrianGerman: "de-AT",
} as const;
export type Locale = (typeof Locale)[keyof typeof Locale];

export const languages: Record<
  Language,
  { name: string; endonym: string; country: string; locale: Locale; shared?: Layer }
> = {
  [Language.Czech]: { name: "Čeština", endonym: "Čeština", country: "CZ", locale: Locale.Czech },
  [Language.English]: {
    name: "English",
    endonym: "English",
    country: "GB",
    locale: Locale.English,
  },
  [Language.German]: {
    name: "Deutsch",
    endonym: "Deutsch (Deutschland)",
    country: "DE",
    locale: Locale.German,
    shared: SharedGerman,
  },
  [Language.AustrianGerman]: {
    name: "Deutsch",
    endonym: "Deutsch (Österreich)",
    country: "AT",
    locale: Locale.AustrianGerman,
    shared: SharedGerman,
  },
};

const chainOf = (language: Language): Layer[] => {
  const shared = languages[language].shared;
  return shared ? [language, shared] : [language];
};

const isLanguage = (value: unknown): value is Language =>
  SUPPORTED_LANGUAGES.includes(value as Language);

export const matchLanguage = (tag: string | null | undefined): Language | undefined => {
  if (!tag) return undefined;
  const [base, region] = tag.split(/[-_]/);
  const exact = region ? `${base!.toLowerCase()}-${region.toUpperCase()}` : base!.toLowerCase();
  if (isLanguage(exact)) return exact;
  return SUPPORTED_LANGUAGES.find((language) => language.split("-")[0] === base!.toLowerCase());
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

const bundles = {
  [Language.Czech]: () => import("./locales/cs"),
  [Language.English]: () => import("./locales/en"),
  [SharedGerman]: () => import("./locales/de"),
  [Language.German]: () => import("./locales/de-DE"),
  [Language.AustrianGerman]: () => import("./locales/de-AT"),
};

const publicBundles = {
  [Language.Czech]: () => import("./locales/cs-public"),
  [Language.English]: () => import("./locales/en-public"),
  [SharedGerman]: () => import("./locales/de-public"),
  [Language.German]: () => import("./locales/de-DE-public"),
  [Language.AustrianGerman]: () => import("./locales/de-AT-public"),
};

let activeBundles = publicBundles;

const loadLanguage = async (language: Layer) => {
  const { default: messages } = await activeBundles[language]();
  for (const [path, resource] of Object.entries(messages)) {
    const ns = path.slice(path.lastIndexOf("/") + 1, -".json".length);
    if (!i18n.hasResourceBundle(language, ns)) i18n.addResourceBundle(language, ns, resource);
  }
};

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

const preferred =
  typeof document === "undefined"
    ? undefined
    : (document.documentElement.dataset.landingLanguage ??
      document.documentElement.dataset.language);
const initial = matchLanguage(preferred) ?? storedLanguage();
void i18n.use(initReactI18next).init({
  resources: {},
  partialBundledLanguages: true,
  lng: initial,
  fallbackLng: (code) => [
    ...chainOf(matchLanguage(code) ?? DEFAULT_LANGUAGE).slice(1),
    DEFAULT_LANGUAGE,
  ],
  supportedLngs: [...SUPPORTED_LANGUAGES, SharedGerman],
  defaultNS: "common",
  interpolation: { escapeValue: false },
  returnNull: false,
});

const loadLanguages = (language: Language) =>
  Promise.all([...new Set([...chainOf(language), DEFAULT_LANGUAGE])].map(loadLanguage));

export const i18nReady = loadLanguages(initial);

let appLanguages: ReturnType<typeof loadLanguages> | undefined;
export const loadAppLanguages = () => {
  activeBundles = bundles;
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
  switching = loadLanguages(language).then(() =>
    requestedLanguage === language ? i18n.changeLanguage(language) : undefined,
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

export const intlLocale = (): Locale => languages[currentLanguage()].locale;

export const t = i18n.t.bind(i18n);
