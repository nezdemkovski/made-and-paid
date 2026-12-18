import { createInstance } from "i18next";
import { initReactI18next } from "react-i18next";

const i18n = createInstance();

export const Language = {
  Czech: "cs",
  English: "en",
} as const;
export type Language = (typeof Language)[keyof typeof Language];
export const SUPPORTED_LANGUAGES = Object.values(Language);
export const DEFAULT_LANGUAGE = Language.English;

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
};

const publicBundles = {
  [Language.Czech]: () => import("./locales/cs-public"),
  [Language.English]: () => import("./locales/en-public"),
};

let activeBundles = publicBundles;

const loadLanguage = async (language: Language) => {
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
    const v = localStorage.getItem(STORAGE_KEY) ?? navigator.language.split("-")[0];
    return SUPPORTED_LANGUAGES.includes(v as Language) ? (v as Language) : DEFAULT_LANGUAGE;
  } catch {
    return DEFAULT_LANGUAGE;
  }
};

const preferred =
  typeof document === "undefined"
    ? undefined
    : (document.documentElement.dataset.landingLanguage ??
      document.documentElement.dataset.language);
const initial =
  preferred === Language.Czech || preferred === Language.English ? preferred : storedLanguage();
void i18n.use(initReactI18next).init({
  resources: {},
  partialBundledLanguages: true,
  lng: initial,
  fallbackLng: DEFAULT_LANGUAGE,
  supportedLngs: SUPPORTED_LANGUAGES,
  defaultNS: "common",
  interpolation: { escapeValue: false },
  returnNull: false,
});

const loadLanguages = (language: Language) =>
  language === DEFAULT_LANGUAGE
    ? loadLanguage(language)
    : Promise.all([loadLanguage(language), loadLanguage(DEFAULT_LANGUAGE)]);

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

export const applyLanguage = async (language: Language) => {
  requestedLanguage = language;
  if (language === currentLanguage()) return;
  await loadLanguage(language);
  if (requestedLanguage === language) await i18n.changeLanguage(language);
};

export const rememberLanguage = (language: Language) => {
  try {
    localStorage.setItem(STORAGE_KEY, language);
  } catch {}
};

export const setLanguage = async (language: Language) => {
  rememberLanguage(language);
  await applyLanguage(language);
};

export const currentLanguage = () =>
  (SUPPORTED_LANGUAGES.includes(i18n.language as Language)
    ? i18n.language
    : DEFAULT_LANGUAGE) as Language;

export const Locale = { Czech: "cs-CZ", English: "en-GB" } as const;
export type Locale = (typeof Locale)[keyof typeof Locale];

export const intlLocale = () =>
  currentLanguage() === Language.Czech ? Locale.Czech : Locale.English;

export const t = i18n.t.bind(i18n);
