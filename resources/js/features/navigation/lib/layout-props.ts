import { setLayoutProps } from "@inertiajs/react";
import { useLayoutEffect } from "react";
import { useInBackground } from "@/lib/workspace";

import type { AppLayoutProps } from "@/layouts/app-layout";

type PageLayoutProps = Partial<Pick<AppLayoutProps, "title" | "parentHref">>;

export function useLayoutProps(props: PageLayoutProps) {
  const key = JSON.stringify(props);
  const covered = useInBackground();
  useLayoutEffect(() => {
    if (covered) return;
    const values: PageLayoutProps = JSON.parse(key);
    setLayoutProps(values);
    const cleared: PageLayoutProps = {};
    if ("title" in values) cleared.title = undefined;
    if ("parentHref" in values) cleared.parentHref = undefined;
    return () => setLayoutProps(cleared);
  }, [key, covered]);
}
