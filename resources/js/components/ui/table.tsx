import * as React from "react"
import { cn } from "cn"

function Table({ className, variant = "default", ...props }: React.ComponentProps<"table"> & { variant?: "default" | "receipt" | "print" }) {
  return (
    <div
      data-slot="table-container"
      className={cn("relative w-full overflow-x-auto overscroll-x-contain",variant === "receipt" && "@container/receipt")}
    >
      <table
        data-slot="table"
        className={cn(
          "w-full caption-bottom text-body tabular-nums @max-xl/receipt:block",
          variant === "print" && "[&_th]:py-1 [&_td]:py-1 [&_tbody_th]:font-normal [&_td:first-child]:pr-4",
          className
        )}
        {...props}
      />
    </div>
  )
}

function TableHeader({ className, ...props }: React.ComponentProps<"thead">) {
  return (
    <thead
      data-slot="table-header"
      className={cn("bg-wash @max-xl/receipt:sr-only [&_tr]:border-b [&_tr]:border-input/65 [&_tr]:hover:bg-transparent", className)}
      {...props}
    />
  )
}

function TableBody({ className, ...props }: React.ComponentProps<"tbody">) {
  return (
    <tbody
      data-slot="table-body"
      className={cn("@max-xl/receipt:block [&_tr:last-child]:border-0 [&_tr]:hover:bg-surface [&_tr]:focus-within:bg-highlight", className)}
      {...props}
    />
  )
}

function TableFooter({ className, ...props }: React.ComponentProps<"tfoot">) {
  return (
    <tfoot
      data-slot="table-footer"
      className={cn(
        "border-t border-dashed border-input bg-wash font-bold [&>tr]:last:border-b-0",
        className
      )}
      {...props}
    />
  )
}

function TableRow({ className, variant = "default", ...props }: React.ComponentProps<"tr"> & { variant?: "default" | "payment" }) {
  return (
    <tr
      data-slot="table-row"
      className={cn(
        "border-b transition-colors aria-current:font-medium @max-xl/receipt:items-start @max-xl/receipt:gap-y-2 @max-xl/receipt:py-4 has-aria-expanded:bg-highlight data-[state=selected]:bg-highlight",
        variant === "payment" ? "@max-xl/receipt:grid @max-xl/receipt:grid-cols-[minmax(0,1fr)_fit-content(48%)_auto] @max-xl/receipt:gap-x-2" : "@max-xl/receipt:flex @max-xl/receipt:flex-wrap @max-xl/receipt:gap-x-5",
        className
      )}
      {...props}
    />
  )
}

function TableHead({ className, variant, ...props }: React.ComponentProps<"th"> & { variant?: "default" | "document" }) {
  return (
    <th
      data-slot="table-head"
      className={cn(
        "h-10 px-control text-left align-middle text-caption font-bold whitespace-nowrap text-muted-foreground [&:has([role=checkbox])]:pr-0",
        variant === "document" && "text-xs uppercase",
        className
      )}
      {...props}
    />
  )
}

function TableCell({ className, entry, caption, variant, tone, truncate, ...props }: React.ComponentProps<"td"> & {
  entry?: "title" | "amount" | "action"
  caption?: string
  variant?: "default" | "expanded" | "empty"
  tone?: "default" | "muted" | "primary" | "destructive"
  truncate?: boolean
}) {
  return (
    <td
      data-slot="table-cell"
      data-caption={caption}
      className={cn(
        "px-control py-3 align-middle whitespace-nowrap [&:has([role=checkbox])]:pr-0 @max-xl/receipt:min-w-0 @max-xl/receipt:max-w-full @max-xl/receipt:p-0 @max-xl/receipt:whitespace-normal @max-xl/receipt:wrap-anywhere @max-xl/receipt:empty:hidden",
        variant === "expanded" && "bg-surface p-2 md:pl-8",
        variant === "empty" && "py-6 text-center text-muted-foreground",
        tone === "muted" && "text-muted-foreground",
        tone === "primary" && "text-primary",
        tone === "destructive" && "text-destructive",
        truncate && "truncate",
        caption && "@max-xl/receipt:before:block @max-xl/receipt:before:text-caption @max-xl/receipt:before:font-medium @max-xl/receipt:before:text-muted-foreground @max-xl/receipt:before:content-[attr(data-caption)]",
        entry === "title" && "@max-xl/receipt:order-first @max-xl/receipt:w-full @max-xl/receipt:font-bold @max-xl/receipt:whitespace-pre-wrap",
        !entry && "@max-xl/receipt:col-start-1",
        entry === "amount" && "@max-xl/receipt:col-start-2 @max-xl/receipt:row-start-1 @max-xl/receipt:ml-auto @max-xl/receipt:font-bold",
        entry === "action" && "@max-xl/receipt:col-start-3 @max-xl/receipt:row-start-1 @max-xl/receipt:self-center",
        className
      )}
      {...props}
    />
  )
}

function TableCaption({
  className,
  ...props
}: React.ComponentProps<"caption">) {
  return (
    <caption
      data-slot="table-caption"
      className={cn("mt-4 text-sm text-muted-foreground", className)}
      {...props}
    />
  )
}

export {
  Table,
  TableHeader,
  TableBody,
  TableFooter,
  TableHead,
  TableRow,
  TableCell,
  TableCaption,
}
