import { createContext, useCallback, useContext, useMemo, useSyncExternalStore } from "react";
import type { Page, PageProps, SharedPageProps } from "@inertiajs/core";
import { router } from "@inertiajs/react";

export type WorkspaceLocation = {
  page: Page<PageProps & SharedPageProps>;
  address: string;
  covered: boolean;
};

export const WorkspaceContext = createContext<WorkspaceLocation | null>(null);

function subscribeToHash(onChange: () => void) {
  window.addEventListener("hashchange", onChange);
  return () => window.removeEventListener("hashchange", onChange);
}

export function keepHashThroughInitialVisit() {
  let hash: string | undefined;
  const track = () => {
    hash = window.location.hash;
  };
  window.addEventListener("hashchange", track);
  const stop = router.on("navigate", () => {
    stop();
    window.removeEventListener("hashchange", track);
    if (hash === undefined || hash === window.location.hash) return;
    const { pathname, search } = window.location;
    window.history.replaceState(window.history.state, "", pathname + search + hash);
  });
}

const ORIGIN = /^[a-z][a-z\d+.-]*:\/\/[^/?#]*/i;

export function useRelativePage<T extends Page>(page: T): T {
  return useMemo(() => {
    const url = page.url.replace(ORIGIN, "");
    return url === page.url ? page : { ...page, url };
  }, [page]);
}

export function usePageAddress(url: string) {
  const hash = useSyncExternalStore(
    subscribeToHash,
    () => window.location.hash,
    () => "",
  );
  return url.split("#")[0] + hash;
}

export function useWorkspaceAddress() {
  return useContext(WorkspaceContext)?.address ?? "";
}

export function useWorkspaceScroll(address?: string) {
  return useCallback(
    (viewport: HTMLDivElement) => {
      const { scrollX, scrollY } = window;
      const restore = () => window.scrollTo(scrollX, scrollY);
      viewport.classList.add("h-dvh", "overflow-hidden");
      viewport.scrollTo(scrollX, scrollY);
      return () => {
        viewport.classList.remove("h-dvh", "overflow-hidden");
        const { pathname, search, hash } = window.location;
        if (pathname + search + hash !== address) return;
        restore();
        const stop = router.on("navigate", ({ detail }) => {
          if (detail.type === "history") requestAnimationFrame(restore);
        });
        requestAnimationFrame(stop);
      };
    },
    [address],
  );
}

export function useWorkspacePage<T extends PageProps = PageProps>() {
  const workspace = useContext(WorkspaceContext);
  if (!workspace) throw new Error("Workspace data requires AppLayout.");
  return workspace.page as Page<T & SharedPageProps>;
}

export function useInBackground() {
  return useContext(WorkspaceContext)?.covered ?? false;
}
