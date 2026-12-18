import { cn } from "cn";

export const LIST_ROW = cn(
  "grid grid-cols-[1.25rem_minmax(0,1fr)_auto_2rem] items-center gap-x-2 gap-y-1 px-3 md:grid-cols-[1.25rem_8.25rem_minmax(0,1fr)_auto_5rem_8rem_2rem] md:gap-x-3 lg:grid-cols-[1.25rem_10rem_minmax(0,1fr)_10rem_6rem_9rem_2rem] lg:gap-x-4 lg:px-5",
);
export const LIST_COL = {
  check: cn("relative col-start-1 row-start-1 flex"),
  number: cn("col-start-2 row-start-1 min-w-0"),
  status: cn(
    "col-start-3 row-start-2 flex items-center justify-end gap-1.5 md:col-start-4 md:row-start-1 md:min-w-28 lg:justify-start",
  ),
  date: cn("max-md:sr-only md:col-start-5 md:row-start-1 md:block"),
  party: cn("col-start-2 row-start-2 min-w-0 md:col-start-3 md:row-start-1"),
  amount: cn(
    "col-start-3 row-start-1 flex justify-end text-right font-bold tabular-nums wrap-anywhere md:col-start-6",
  ),
  more: cn("col-start-4 row-span-2 row-start-1 flex justify-center md:col-start-7 md:row-span-1"),
};

export const LIST_ROW_CELL = cn(
  LIST_ROW,
  "record-row relative min-h-14 border-b bg-card py-3 text-sm transition-colors hover:bg-surface focus-within:bg-wash",
);
export const LIST_ROW_SELECTED = cn("bg-highlight hover:bg-highlight");
