import { listenForSettingsHistory } from "@/features/settings/lib/use-settings-history";
import { isSettingsPage } from "@/features/settings/lib/settings-layout";
import "../css/app.css";
import { createInertiaApp } from "@inertiajs/react";

import { Toaster } from "@/components/ui/toast";
import { TooltipProvider } from "@/components/ui/tooltip";
import { i18nReady } from "@/i18n";
import AppLayout from "@/layouts/app-layout";
import GuestLayout from "@/layouts/guest-layout";
import type { SharedProps } from "@/types/shared";
import SettingsLayout from "@/layouts/settings-layout";
import { listenForFlash } from "@/lib/flash";
import { liveTransport } from "@/lib/live";

const GUEST = /^(Auth|MCPApprovals|Invitations|PublicOwnershipTransfers)\//;
const BARE = /^Public(Invoices|Estimates)\//;

await i18nReady;
listenForFlash();
listenForSettingsHistory();

const appName = import.meta.env.VITE_APP_NAME || "Made & Paid";

void createInertiaApp({
  serverHead: true,
  live: liveTransport(),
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
    if (isSettingsPage(page)) return [AppLayout, SettingsLayout];
    if (GUEST.test(name)) return GuestLayout;
    if (name === "Error" && !(page.props as Partial<SharedProps>).auth?.user) {
      return [GuestLayout, { surface: true }];
    }
    return AppLayout;
  },
  withApp: (app) => (
    <TooltipProvider delay={200}>
      <Toaster>{app}</Toaster>
    </TooltipProvider>
  ),
});
