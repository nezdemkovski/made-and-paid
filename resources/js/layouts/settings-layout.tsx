import { Hotkeys } from "@/features/navigation/lib/hotkeys";
import { useHotkeys } from "@tanstack/react-hotkeys";
import { useSettingsHistory } from "@/features/settings/lib/use-settings-history";
import { useEffect, useLayoutEffect, useRef, useState } from "react";
import type { ReactNode } from "react";
import { router } from "@inertiajs/react";
import { useWorkspacePage } from "@/lib/workspace";
import { MenuIcon, XIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import {
  SettingsControlsContext,
  type SettingsEditor,
} from "@/features/settings/lib/pending-changes";
import { PasswordDecision } from "@/features/settings/components/password-confirmation";
import { ConfirmationContext } from "@/components/common/confirm";
import { DecisionBar, type Decision } from "@/components/common/decision-bar";
import { SETTINGS_HOME, SettingsYear } from "@/features/settings/lib/settings-layout";
import { SettingsDirectory } from "@/features/settings/components/settings-directory";
import { HeaderActionsContext } from "@/components/layout/header-actions";
import { Button } from "@/components/ui/button";
import { Dialog, DialogClose, DialogContent, DialogTitle } from "@/components/ui/dialog";
import { useSettingsExit } from "@/features/settings/lib/settings-exit";

export default function SettingsLayout({
  children,
  title,
}: {
  children: ReactNode;
  title?: string;
}) {
  const { t } = useTranslation();
  const { t: ts } = useTranslation("settings");
  const {
    url,
    props: { taxYear },
  } = useWorkspacePage<{ taxYear?: { year: number } }>();
  const [year, setYear] = useState<number>();
  useLayoutEffect(() => {
    if (taxYear) setYear(taxYear.year);
  }, [taxYear]);
  const [menu, setMenu] = useState(url === SETTINGS_HOME);
  const searchInput = useRef<HTMLInputElement>(null);
  const heading = useRef<HTMLHeadingElement>(null);
  const lastField = useRef<HTMLElement | null>(null);
  const [focusRequest, setFocusRequest] = useState<{ menu: boolean; search: boolean }>();
  const menuRequests = useRef(0);
  const showMenu = (focusSearch = false) => {
    if (
      document.activeElement instanceof HTMLElement &&
      document.activeElement.closest(".settings-editor")
    ) {
      lastField.current = document.activeElement;
    }
    menuRequests.current++;
    setMenu(true);
    setFocusRequest({ menu: true, search: focusSearch });
  };
  const showContent = () => {
    setMenu(false);
    setFocusRequest({ menu: false, search: false });
  };
  useLayoutEffect(() => {
    if (!focusRequest) return;
    if (!focusRequest.menu) {
      heading.current?.focus({ preventScroll: true });
      return;
    }
    const current = searchInput.current
      ?.closest(".settings-directory")
      ?.querySelector<HTMLAnchorElement>('[aria-current="page"]');
    if (focusRequest.search || !current) searchInput.current?.select();
    else current.focus();
  }, [focusRequest]);
  const exit = useSettingsExit();
  const [actions, setActions] = useState<HTMLElement | null>(null);
  const [footer, setFooter] = useState<HTMLElement | null>(null);
  const editor = useRef<SettingsEditor | null>(null);
  const [pending, setPending] = useState<Decision | null>(null);
  const [verifying, setVerifying] = useState(false);
  useEffect(
    () =>
      router.on("httpException", (event) => {
        const { status, data } = event.detail.response;
        if (
          status !== 423 ||
          typeof data !== "object" ||
          data?.message !== "Password confirmation required."
        )
          return;
        previous.current =
          document.activeElement instanceof HTMLElement ? document.activeElement : null;
        setMenu(false);
        setVerifying(true);
        event.preventDefault();
      }),
    [],
  );
  const previous = useRef<HTMLElement | null>(null);
  const ask = (question: Decision) => {
    previous.current =
      menu && lastField.current?.isConnected && !heading.current?.getClientRects().length
        ? lastField.current
        : document.activeElement instanceof HTMLElement
          ? document.activeElement
          : null;
    setMenu(false);
    setPending(question);
  };
  useLayoutEffect(() => {
    if (pending || verifying || !previous.current) return;
    previous.current.focus({ preventScroll: true });
    previous.current = null;
  }, [pending, verifying]);
  const canLeave = (after: () => void) => {
    if (pending || editor.current?.processing) return false;
    if (!editor.current?.dirty) return true;
    setVerifying(false);
    ask({
      title: ts("confirmLeave"),
      description: ts("loseEdits"),
      cancel: ts("keepEditing"),
      confirm: editor.current.label ?? t("actions.save"),
      onConfirm: () => {
        requestAnimationFrame(() => editor.current?.save(after));
      },
      discard: {
        label: ts("discard"),
        action: () => {
          editor.current?.reset();
          setPending(null);
          requestAnimationFrame(after);
        },
      },
    });
    return false;
  };
  useSettingsHistory(canLeave);
  const close = () => router.visit(exit, { preserveScroll: true });
  const navigate = (href: string) => {
    if (href === url) {
      showContent();
      return;
    }
    const visit = () => {
      const requested = menuRequests.current;
      router.visit(href, {
        onSuccess: () => {
          if (menuRequests.current === requested) showContent();
        },
      });
    };
    setMenu(false);
    if (canLeave(visit)) visit();
  };
  return (
    <Dialog
      open
      onOpenChange={(open, details) => {
        if (open) return;
        if (verifying && (details.reason === "escape-key" || !editor.current?.dirty)) {
          details.cancel();
          setVerifying(false);
          return;
        }
        if (pending) {
          details.cancel();
          setPending(null);
          return;
        }
        const dismiss = details.reason === "escape-key" ? editor.current?.dismiss : null;
        const leave = dismiss ?? close;
        if (canLeave(leave)) leave();
        if (dismiss || editor.current?.dirty) details.cancel();
      }}
    >
      <DialogContent
        size="sheet"
        showCloseButton={false}
        initialFocus={(interaction) =>
          interaction === "touch" ? false : menu ? searchInput.current : heading.current
        }
      >
        <SettingsShortcuts enabled={!pending && !verifying} search={() => showMenu(true)} />
        <SettingsYear value={year}>
          <div
            className="settings-center"
            data-menu={(menu && !pending && !verifying) || undefined}
          >
            <SettingsDirectory
              url={url}
              search={searchInput}
              navigate={navigate}
              disabled={!!pending || verifying}
            />
            <SettingsControlsContext value={{ editor, footer, canLeave }}>
              <ConfirmationContext value={ask}>
                <div className="settings-editor">
                  <header
                    inert={!!pending}
                    className="flex flex-none flex-wrap items-center gap-3 bg-card px-gutter py-inset md:gap-5"
                  >
                    <div className="hidden max-lg:block">
                      <Button
                        disabled={!!pending || verifying}
                        variant="directory"
                        aria-label={t("nav.settings")}
                        onClick={() => showMenu()}
                      >
                        <MenuIcon />
                        {t("nav.settings")}
                      </Button>
                    </div>
                    <DialogTitle
                      render={<h1 ref={heading} tabIndex={-1} />}
                      variant="setting"
                      className="order-last w-full sm:order-none sm:w-auto sm:min-w-0 sm:flex-1"
                    >
                      {title ?? t("nav.settings")}
                    </DialogTitle>
                    <div
                      ref={setActions}
                      inert={!!pending || verifying}
                      className="ml-auto flex min-w-0 flex-wrap items-center gap-2"
                    />
                    <DialogClose
                      render={
                        <Button variant="ghost" size="icon-round" aria-label={t("actions.close")} />
                      }
                    >
                      <XIcon />
                    </DialogClose>
                  </header>
                  <main inert={!!pending || verifying} scroll-region="" className="settings-scroll">
                    <div className="settings-paper">
                      <HeaderActionsContext.Provider value={actions}>
                        {children}
                      </HeaderActionsContext.Provider>
                    </div>
                  </main>
                  <div
                    ref={setFooter}
                    hidden={!!pending || verifying}
                    className="shrink-0 bg-card empty:hidden"
                  />
                  {verifying ? (
                    <PasswordDecision onClose={() => setVerifying(false)} />
                  ) : (
                    pending && (
                      <DecisionBar
                        question={pending}
                        onCancel={() => setPending(null)}
                        onConfirm={() => {
                          setPending(null);
                          void pending.onConfirm();
                        }}
                      />
                    )
                  )}
                </div>
              </ConfirmationContext>
            </SettingsControlsContext>
          </div>
        </SettingsYear>
      </DialogContent>
    </Dialog>
  );
}

function SettingsShortcuts({ enabled, search }: { enabled: boolean; search: () => void }) {
  useHotkeys(
    [
      { hotkey: Hotkeys.Launcher, callback: search },
      { hotkey: Hotkeys.Search, callback: search },
    ],
    { enabled, ignoreDefaultPrevented: true, requireReset: true },
  );
  return null;
}
