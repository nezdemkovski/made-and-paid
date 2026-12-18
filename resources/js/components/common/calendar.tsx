import { lazy, Suspense, type ComponentProps } from "react";

import { Spinner } from "@/components/ui/spinner";

const Picker = lazy(() => import("./localized-calendar"));

export function Calendar(props: ComponentProps<typeof Picker>) {
  return (
    <Suspense
      fallback={
        <div className="mx-auto grid h-72 w-67 place-items-center">
          <Spinner />
        </div>
      }
    >
      <Picker {...props} />
    </Suspense>
  );
}
