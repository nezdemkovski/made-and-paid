import { VisitMethod } from "@/types/shared";
import { ShortcutHints } from "@/features/navigation/components/shortcut-hints";
import {
  cloneElement,
  Fragment,
  lazy,
  memo,
  Suspense,
  useEffect,
  useLayoutEffect,
  useMemo,
  useState,
} from "react";
import type { ReactElement, ReactNode } from "react";
import type { PageProps } from "@inertiajs/core";
import { Head, Link, router, usePage } from "@inertiajs/react";
import { ChevronRightIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { date } from "@/lib/format";
import {
  AccessContext,
  CurrencyContext,
  usePermissions,
  useToday,
} from "@/features/navigation/lib/shell-props";
import type { DashboardProps } from "@/types/dashboard";
import { CreateButton } from "@/features/navigation/components/create-button";
import { Masthead } from "@/components/layout/masthead";
import { HeaderActionsContext } from "@/components/layout/header-actions";
import { useCreateTargets } from "@/features/navigation/lib/create-targets";

import { useAppPreferences } from "@/features/navigation/lib/use-preferences";
import { useCurrentSection } from "@/features/navigation/lib/use-current-section";
import { usePagePath } from "@/features/navigation/lib/use-page-path";
import { useShortcuts } from "@/features/navigation/lib/use-shortcuts";
import { Dialog, DialogContent } from "@/components/ui/dialog";
import { SettingsOrigin } from "@/features/settings/lib/settings-exit";
import { isSettingsPage } from "@/features/settings/lib/settings-layout";
import {
  WorkspaceContext,
  usePageAddress,
  useRelativePage,
  useWorkspaceScroll,
} from "@/lib/workspace";
import type { WorkspaceLocation } from "@/lib/workspace";
import { ContentWidth } from "@/layouts/content-width";
import { cn } from "cn";

const Dashboard = lazy(() => import("@/pages/Dashboard"));
const CommandPalette = lazy(() =>
  import("@/features/navigation/components/command-palette").then((m) => ({
    default: m.CommandPalette,
  })),
);
const ShortcutsDialog = lazy(() =>
  import("@/features/navigation/components/shortcuts-dialog").then((m) => ({
    default: m.ShortcutsDialog,
  })),
);

export type AppLayoutProps = {
  width?: ContentWidth;
  title?: string;
  parentHref?: string;
};

type LayoutProps = AppLayoutProps & { children: ReactElement<PageProps> };

type Workspace = LayoutProps &
  WorkspaceLocation & {
    visitKey: string | null;
  };

export default function AppLayout(props: LayoutProps) {
  useAppPreferences();
  const { account, auth } = usePage().props;
  const accountId = account?.id;
  useLayoutEffect(() => {
    if (!accountId) return;
    return router.on("before", ({ detail: { visit } }) => {
      if (visit.url.origin === window.location.origin) {
        visit.headers["X-Account-ID"] = String(accountId);
        if (visit.method !== VisitMethod.Get) visit.headers["X-Inertia-Visit"] = visit.id;
      }
    });
  }, [accountId]);
  return <AccountLayout key={`${auth.user?.id}:${account?.id}`} {...props} />;
}

function AccountScope({
  page,
  address,
  covered,
  children,
}: WorkspaceLocation & { children: ReactNode }) {
  const permissions = usePermissions(page.props);
  const location = useMemo(() => ({ page, address, covered }), [page, address, covered]);
  return (
    <WorkspaceContext value={location}>
      <AccessContext value={permissions}>
        <CurrencyContext value={page.props.account?.local_currency}>{children}</CurrencyContext>
      </AccessContext>
    </WorkspaceContext>
  );
}

function AccountLayout({ children, width, title, parentHref }: LayoutProps) {
  const page = useRelativePage(usePage<PageProps & { workspaceDashboard?: DashboardProps }>());
  const address = usePageAddress(page.url);
  const notifications = page.component === "Todos/Index" || page.component === "Events/Index";
  const overlay = notifications || isSettingsPage(page);
  const [workspace, setWorkspace] = useState<Workspace | null>(null);
  const holdScroll = useWorkspaceScroll(workspace?.address);
  const dashboard = page.props.workspaceDashboard;
  const waitingForWidgets = (
    workspace?.page.initialDeferredProps ?? workspace?.page.deferredProps
  )?.workspace?.some(
    (key) => workspace?.page.props[key.slice("workspaceDashboard.".length)] === undefined,
  );
  const interrupted = overlay && !dashboard && waitingForWidgets;
  useEffect(() => {
    if (interrupted) router.reload({ only: ["workspaceDashboard"] });
  }, [interrupted, address]);

  if (overlay) {
    if (
      dashboard &&
      (!workspace || (waitingForWidgets && workspace.page.props.workspaceDashboard !== dashboard))
    ) {
      setWorkspace({
        address: "/dashboard",
        page: {
          ...page,
          component: "Dashboard",
          url: "/dashboard",
          props: { ...page.props, ...dashboard },
        },
        covered: true,
        visitKey: null,
        children: <Dashboard {...dashboard} />,
      });
    } else if (workspace && !workspace.covered) setWorkspace({ ...workspace, covered: true });
  } else if (
    workspace?.page !== page ||
    workspace.address !== address ||
    workspace.covered ||
    workspace.visitKey !== children.key ||
    workspace.width !== width ||
    workspace.title !== title ||
    workspace.parentHref !== parentHref
  ) {
    const samePage = workspace?.page.component === page.component && workspace.address === address;
    const resume =
      workspace && (workspace.covered ? samePage : workspace.visitKey === children.key);
    const key = resume ? workspace.children.key : children.key;
    const pending: PageProps = {};
    if (resume && samePage) {
      for (const prop of Object.values(page.initialDeferredProps ?? {}).flat()) {
        if (page.props[prop] === undefined && !page.rescuedProps?.includes(prop))
          pending[prop] = workspace.children.props[prop];
      }
    }
    setWorkspace({
      page,
      address,
      width,
      title,
      parentHref,
      visitKey: children.key,
      covered: false,
      children: cloneElement(children, { ...pending, key: key ?? "initial" }),
    });
  }

  return (
    <>
      {workspace && (
        <AccountScope page={workspace.page} address={workspace.address} covered={overlay}>
          <div inert={overlay} ref={overlay ? holdScroll : undefined}>
            <WorkspaceLayout {...workspace} />
          </div>
        </AccountScope>
      )}
      {overlay && (
        <AccountScope page={page} address={address} covered={false}>
          {notifications ? (
            <Dialog
              open
              onOpenChange={(open) => {
                if (!open)
                  router.visit(workspace?.address ?? "/dashboard", {
                    preserveScroll: true,
                    replace: true,
                  });
              }}
            >
              <DialogContent size="drawer">{children}</DialogContent>
            </Dialog>
          ) : (
            <SettingsOrigin value={workspace?.address}>
              <Head title={title} />
              {children}
            </SettingsOrigin>
          )}
        </AccountScope>
      )}
    </>
  );
}

const WorkspaceLayout = memo(function WorkspaceLayout({
  children,
  width = ContentWidth.Page,
  title,
  parentHref,
  covered,
}: Workspace) {
  const { t: ts } = useTranslation("shell");

  const location = useCurrentSection();
  const { parents, heading, detail, dashboard, documentTitle } = usePagePath(
    location,
    title,
    parentHref,
  );
  const create = useCreateTargets().main;
  const [paletteOpen, setPaletteOpen] = useState<boolean>();
  const [helpOpen, setHelpOpen] = useState<boolean>();

  const [pageActions, setPageActions] = useState<HTMLElement | null>(null);
  const shortcuts = useShortcuts({
    onPalette: () => setPaletteOpen(true),
    onHelp: () => setHelpOpen(true),
    onCreate: create ? () => router.visit(create.href) : undefined,
  });

  const today = useToday();
  return (
    <div className="flex min-h-dvh flex-col bg-background desk:flex-row">
      {!covered && <Head title={documentTitle} />}
      {!covered && <ShortcutHints targets={shortcuts} />}
      <Masthead location={location} onSearch={() => setPaletteOpen(true)} />
      <Suspense fallback={null}>
        {paletteOpen !== undefined && (
          <CommandPalette
            open={paletteOpen}
            onOpenChange={setPaletteOpen}
            onClosed={(showHelp) => {
              setPaletteOpen(undefined);
              if (showHelp) setHelpOpen(true);
            }}
          />
        )}
        {helpOpen !== undefined && (
          <ShortcutsDialog
            targets={shortcuts}
            create={create}
            onPalette={() => setPaletteOpen(true)}
            open={helpOpen}
            onOpenChange={setHelpOpen}
            onClosed={() => setHelpOpen(undefined)}
          />
        )}
      </Suspense>
      <div className="relative flex min-w-0 flex-1 flex-col">
        <div
          className={cn(
            "mx-auto flex w-full flex-1 flex-col md:px-6 xl:px-9 2xl:px-12",
            width === ContentWidth.Page && "max-w-7xl",
          )}
        >
          <header
            className={cn(
              "flex flex-none flex-wrap items-center gap-x-3 gap-y-2 px-4 md:px-0",
              detail ? "py-4 md:py-5" : "py-4 md:py-6",
            )}
          >
            <nav
              aria-label={ts("breadcrumb")}
              className={cn(
                "flex min-w-36 flex-1",
                detail ? "items-center gap-2" : "flex-col gap-1",
              )}
            >
              {parents.length > 0 && (
                <div className="flex min-w-0 items-center gap-1 text-sm font-medium text-muted-foreground md:gap-1.5">
                  {parents.map((parent, index) => (
                    <Fragment key={parent.href}>
                      <Link
                        href={parent.href}
                        className="relative truncate py-0.5 text-current hover:text-foreground"
                        title={parent.label}
                      >
                        {parent.label}
                      </Link>
                      {(detail || index < parents.length - 1) && (
                        <ChevronRightIcon aria-hidden className="size-3.5 shrink-0" />
                      )}
                    </Fragment>
                  ))}
                </div>
              )}
              {detail ? (
                <span className="shrink-0 text-sm font-bold" aria-current="page">
                  {heading}
                </span>
              ) : (
                <div className="flex min-w-0 items-center gap-4">
                  {heading && (
                    <h1
                      className={cn(
                        "min-w-0 text-2xl font-extrabold tracking-tighter wrap-anywhere",
                        heading.length > 30 ? "md:text-3xl" : "md:text-display",
                      )}
                      aria-current="page"
                    >
                      {heading}
                    </h1>
                  )}
                  {dashboard && (
                    <time
                      dateTime={today}
                      className="hidden shrink-0 text-sm font-medium text-muted-foreground md:block"
                    >
                      {date(today)}
                    </time>
                  )}
                </div>
              )}
            </nav>
            <div
              ref={setPageActions}
              className="flex flex-wrap items-center justify-end gap-1.5 empty:hidden md:gap-2"
            />
            <CreateButton />
          </header>
          <HeaderActionsContext.Provider value={pageActions}>
            <main className="w-full flex-1 pb-10">
              <Suspense fallback={null}>{children}</Suspense>
            </main>
          </HeaderActionsContext.Provider>
        </div>
      </div>
    </div>
  );
});
