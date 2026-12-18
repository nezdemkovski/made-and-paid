import { mergeProps } from "@base-ui/react/merge-props"
import { useRender } from "@base-ui/react/use-render"
import { cva, type VariantProps } from "class-variance-authority"
import { cn } from "cn"

const badgeVariants = cva(
  "group/badge inline-flex min-h-5 w-fit shrink-0 items-center justify-center gap-1 overflow-hidden rounded-full border border-transparent px-2 py-0.5 text-xs font-bold leading-tight whitespace-nowrap transition-colors focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring has-data-[icon=inline-end]:pr-1.5 has-data-[icon=inline-start]:pl-1.5 aria-invalid:border-destructive aria-invalid:ring-destructive/20 [&>svg]:pointer-events-none [&>svg]:size-3!",
  {
    variants: {
      variant: {
        default: "bg-foreground text-background [a]:hover:bg-inverse-hover",
        secondary:
          "bg-secondary text-secondary-foreground [a]:hover:bg-gold",
        success: "border-success/15 bg-success-soft text-success",
        pending: "border-ink/15 bg-pending text-pending-foreground",
        sent: "border-ink/15 bg-sent text-sent-foreground",
        muted: "border-foreground/10 bg-muted text-foreground [a]:hover:bg-wash",
        soft: "bg-primary-soft text-primary [a]:hover:bg-primary [a]:hover:text-primary-foreground",
        destructive:
          "border-destructive/15 bg-destructive-soft text-destructive focus-visible:ring-destructive [a]:hover:bg-destructive [a]:hover:text-destructive-foreground",
        outline:
          "border-border text-foreground [a]:hover:bg-muted [a]:hover:text-muted-foreground",
        ghost:
          "hover:bg-muted hover:text-muted-foreground",
        link: "text-primary hover:link-mark hover:text-foreground",
      },
      size: {
        default: "",
        sm: "min-h-4 min-w-4",
        status: "min-h-6 gap-1.5 rounded-lg px-2 font-semibold [&>svg]:size-3.5!",
      },
    },
    defaultVariants: {
      variant: "default",
      size: "default",
    },
  }
)

function Badge({
  className,
  variant = "default",
  size = "default",
  render,
  ...props
}: useRender.ComponentProps<"span"> & VariantProps<typeof badgeVariants>) {
  return useRender({
    defaultTagName: "span",
    props: mergeProps<"span">(
      {
        className: cn(badgeVariants({ variant, size }), className),
      },
      props
    ),
    render,
    state: {
      slot: "badge",
      variant,
    },
  })
}

export { Badge, badgeVariants }
