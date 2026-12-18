import { ShortcutScope } from "@/components/common/shortcut-scope"
import { t } from "@/i18n"
import * as React from "react"
import { Dialog as DialogPrimitive } from "@base-ui/react/dialog"
import { cn } from "cn"

import { Button } from "@/components/ui/button"
import { XIcon } from "@/components/icons"

function Dialog({ ...props }: DialogPrimitive.Root.Props) {
  return <DialogPrimitive.Root data-slot="dialog" {...props} />
}

function DialogTrigger({ ...props }: DialogPrimitive.Trigger.Props) {
  return <DialogPrimitive.Trigger data-slot="dialog-trigger" {...props} />
}

function DialogPortal({ ...props }: DialogPrimitive.Portal.Props) {
  return <DialogPrimitive.Portal data-slot="dialog-portal" {...props} />
}

function DialogClose({ ...props }: DialogPrimitive.Close.Props) {
  return <DialogPrimitive.Close data-slot="dialog-close" {...props} />
}

function DialogOverlay({
  className,
  ...props
}: DialogPrimitive.Backdrop.Props) {
  return (
    <DialogPrimitive.Backdrop
      data-slot="dialog-overlay"
      className={cn("dialog-backdrop", className)}
      {...props}
    />
  )
}

function DialogContent({
  className,
  children,
  showCloseButton = true,
  size = "default",
  ...props
}: DialogPrimitive.Popup.Props & {
  showCloseButton?: boolean
  size?: "default" | "sheet" | "navigation" | "drawer"
}) {
  return (
    <DialogPortal>
      <DialogOverlay />
      <DialogPrimitive.Popup
        data-slot="dialog-content"
        data-size={size}
        className={cn(
          "dialog-panel fixed top-1/2 left-1/2 z-50 grid w-full max-w-[calc(100%-2rem)] -translate-x-1/2 -translate-y-1/2 text-sm outline-none sm:max-w-sm",
          size === "default" && "paper-sheet gap-panel p-panel max-h-dialog overflow-y-auto overscroll-contain",
          size === "navigation" &&
            "top-0 left-0 flex h-dvh w-80 max-w-[calc(100%-2rem)] translate-x-0 translate-y-0 flex-col gap-3 overflow-hidden rounded-none rounded-r-2xl border-r border-control bg-sidebar shadow-dialog p-panel text-base",
          size === "drawer" &&
            "top-0 right-0 left-auto flex h-dvh max-w-none translate-x-0 translate-y-0 flex-col gap-0 overflow-hidden bg-card p-0 text-base shadow-dialog sm:max-w-lg sm:rounded-l-3xl sm:border-l sm:border-control",
          size === "sheet" &&
            "top-0 left-0 flex h-dvh max-w-none translate-x-0 translate-y-0 gap-0 overflow-hidden rounded-none bg-background p-0 text-base ring-0 sm:max-w-none md:top-1/2 md:-translate-y-1/2 md:left-1/2 md:h-[min(52rem,calc(100dvh-3rem))] md:w-[calc(100%-4rem)] md:max-w-7xl md:-translate-x-1/2 md:rounded-3xl md:border md:border-control md:shadow-dialog",
          className
        )}
        {...props}
      >
        <ShortcutScope>{children}</ShortcutScope>
        {showCloseButton && (
          <DialogPrimitive.Close
            data-slot="dialog-close"
            render={
              <Button
                variant="close"
                className="absolute top-3 right-3"
                size="icon-sm"
              />
            }
          >
            <XIcon />
            <span className="sr-only">{t("actions.close")}</span>
          </DialogPrimitive.Close>
        )}
      </DialogPrimitive.Popup>
    </DialogPortal>
  )
}

function DialogHeader({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="dialog-header"
      className={cn("flex flex-col gap-2 pr-8", className)}
      {...props}
    />
  )
}

function DialogFooter({
  className,
  showCloseButton = false,
  children,
  ...props
}: React.ComponentProps<"div"> & {
  showCloseButton?: boolean
}) {
  return (
    <div
      data-slot="dialog-footer"
      className={cn(
        "-mx-panel -mb-panel flex flex-col-reverse gap-2 rounded-b-3xl border-t border-dashed border-input bg-wash px-panel py-inset sm:flex-row sm:flex-wrap sm:justify-end",
        className
      )}
      {...props}
    >
      {children}
      {showCloseButton && (
        <DialogPrimitive.Close render={<Button variant="outline" />}>
          {t("actions.close")}
        </DialogPrimitive.Close>
      )}
    </div>
  )
}

function DialogTitle({ className, variant="default", ...props }: DialogPrimitive.Title.Props & {variant?:"default"|"directory"|"setting"}) {
  return (
    <DialogPrimitive.Title
      data-slot="dialog-title"
      className={cn("font-heading text-xl leading-tight font-extrabold tracking-tight text-pretty wrap-anywhere sm:text-2xl", variant==="directory" && "text-hero sm:text-hero lg:text-hero-lg leading-none", variant==="setting" && "text-2xl lg:text-3xl outline-none", className)}
      {...props}
    />
  )
}

function DialogDescription({
  className,
  ...props
}: DialogPrimitive.Description.Props) {
  return (
    <DialogPrimitive.Description
      data-slot="dialog-description"
      className={cn(
        "text-sm text-muted-foreground *:[a]:font-semibold *:[a]:text-foreground *:[a]:hover:link-mark *:[a]:hover:text-primary",
        className
      )}
      {...props}
    />
  )
}

export {
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogOverlay,
  DialogPortal,
  DialogTitle,
  DialogTrigger,
}
