import { passwordConfirmationHeader } from "@/features/settings/lib/password-confirmation";
import { listenForSettingsHistory } from "@/features/settings/lib/use-settings-history";
import { isSettingsPage } from "@/features/settings/lib/settings-layout";
import "../css/app.css";
import { createInertiaApp, http, type ResolvedComponent } from "@inertiajs/react";

import { withApp } from "./app-providers";
import { currentLanguage, i18nReady, loadAppLanguages } from "@/i18n";
import GuestLayout from "@/layouts/guest-layout";
import type { SharedProps } from "@/types/shared";
import { listenForFlash } from "@/lib/flash";
import { startAnalytics } from "@/lib/analytics";

const GUEST = /^(Auth|MCPApprovals|Invitations|PublicOwnershipTransfers)\//;
const BARE = /^Public(Invoices|Estimates)\//;

const pages = import.meta.glob<ResolvedComponent>("./pages/**/*.tsx", { import: "default" });
let workspace: typeof import("./workspace-layouts") | undefined;

function guestPage(name: string, page?: { component: string; url: string }) {
  return GUEST.test(name) && !(page && isSettingsPage(page));
}

async function preparePage(name: string, guest: boolean) {
  if (name === "Home" || guest) return i18nReady;
  if (BARE.test(name) || workspace) return loadAppLanguages();
  [workspace] = await Promise.all([import("./workspace-layouts"), loadAppLanguages()]);
}

http.onRequest((request) => {
  if (new URL(request.url, window.location.href).origin !== window.location.origin) return request;
  const headers: NonNullable<typeof request.headers> = {
    ...request.headers,
    "X-Interface-Language": currentLanguage(),
  };
  if (request.headers?.[passwordConfirmationHeader]) {
    delete headers[passwordConfirmationHeader];
    headers.Accept = "application/json";
  }
  return { ...request, headers };
});

listenForFlash();
listenForSettingsHistory();
startAnalytics();

const appName = import.meta.env.VITE_APP_NAME || "Made & Paid";

void createInertiaApp({
  serverHead: true,
  resolve: async (name, page) => {
    const load = pages[`./pages/${name}.tsx`];
    if (!load) throw new Error(`Page not found: ${name}`);
    const [component] = await Promise.all([load(), preparePage(name, guestPage(name, page))]);
    return component;
  },
  defaults: {
    visitOptions: (href, options) =>
      options.async && options.only?.length && href === window.location.href
        ? { preserveUrl: true }
        : {},
  },
  title: (title) => (title ? `${title} · ${appName}` : appName),
  progress: {
    color: "var(--primary)",
  },
  layout: (name, page) => {
    if (name === "Home" || BARE.test(name)) return undefined;
    if (guestPage(name, page)) return GuestLayout;
    if (name === "Error" && !(page.props as Partial<SharedProps>).auth?.user) {
      return [GuestLayout, { surface: true }];
    }
    if (!workspace) throw new Error(`Missing workspace for ${name}`);
    const { AppLayout, SettingsLayout } = workspace;
    return isSettingsPage(page) ? [AppLayout, SettingsLayout] : AppLayout;
  },
  withApp,
});
