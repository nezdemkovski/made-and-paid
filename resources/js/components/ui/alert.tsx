import * as React from "react"
import { cva, type VariantProps } from "class-variance-authority"
import { cn } from "cn"

const alertVariants = cva(
  "group/alert relative grid w-full gap-1 rounded-xl border p-inset text-left text-sm has-data-[placement=corner]:pr-20 has-[>svg]:grid-cols-[auto_1fr] sm:has-[>svg]:has-data-[placement=trailing]:grid-cols-[auto_1fr_auto] has-[>svg]:gap-x-3 *:[svg]:row-span-2 *:[svg]:translate-y-0.5 *:[svg]:text-current *:[svg:not([class*='size-'])]:size-4",
  {
    variants: {
      variant: {
        default: "border-control bg-highlight text-foreground",
        destructive:
          "border-destructive bg-destructive-soft text-destructive *:data-[slot=alert-description]:text-destructive *:[svg]:text-current",
      },
    },
    defaultVariants: {
      variant: "default",
    },
  }
)

function Alert({
  className,
  variant,
  ...props
}: React.ComponentProps<"div"> & VariantProps<typeof alertVariants>) {
  return (
    <div
      data-slot="alert"
      role="alert"
      className={cn(alertVariants({ variant }), className)}
      {...props}
    />
  )
}

function AlertTitle({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="alert-title"
      className={cn(
        "font-bold group-has-[>svg]/alert:col-start-2 [&_a]:font-bold [&_a]:text-current [&_a]:hover:link-mark",
        className
      )}
      {...props}
    />
  )
}

function AlertDescription({
  className,
  ...props
}: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="alert-description"
      className={cn(
        "text-sm text-balance text-foreground group-has-[>svg]/alert:col-start-2 md:text-pretty [&_a]:font-bold [&_a]:text-current [&_a]:hover:link-mark [&_p:not(:last-child)]:mb-4",
        className
      )}
      {...props}
    />
  )
}

const alertActionVariants = cva("", {
  variants: {
    placement: {
      corner: "absolute top-2 right-2",
      trailing:
        "mt-control group-has-[>svg]/alert:col-start-2 sm:row-span-2 sm:row-start-1 sm:mt-0 sm:self-center sm:pl-control sm:group-has-[>svg]/alert:col-start-3",
    },
  },
  defaultVariants: {
    placement: "corner",
  },
})

function AlertAction({
  className,
  placement = "corner",
  ...props
}: React.ComponentProps<"div"> & VariantProps<typeof alertActionVariants>) {
  return (
    <div
      data-slot="alert-action"
      data-placement={placement}
      className={cn(alertActionVariants({ placement }), className)}
      {...props}
    />
  )
}

export { Alert, AlertTitle, AlertDescription, AlertAction }
