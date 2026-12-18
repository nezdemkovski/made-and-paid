import { Button as ButtonPrimitive } from "@base-ui/react/button"
import { cva, type VariantProps } from "class-variance-authority"
import { cn } from "cn"

const buttonVariants = cva(
  "group/button inline-flex shrink-0 items-center justify-center rounded-lg bg-clip-padding text-sm font-semibold whitespace-nowrap transition duration-150 outline-none select-none focus-visible:ring-2 focus-visible:ring-foreground focus-visible:ring-offset-2 focus-visible:ring-offset-card disabled:pointer-events-none disabled:not-[.press-key]:opacity-50 aria-invalid:border-destructive aria-invalid:ring-3 aria-invalid:ring-destructive/20 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
  {
    variants: {
      variant: {
        placeholder: "max-w-full flex-wrap justify-start border bg-surface text-left whitespace-normal hover:border-control hover:bg-highlight",
        gridHandle: "relative isolate rounded-full text-foreground before:absolute before:inset-x-0 before:inset-y-2 before:-z-10 before:rounded-full before:border before:border-input before:bg-card before:shadow-lip before:transition-colors hover:before:border-foreground hover:before:bg-wash active:before:shadow-none",
        dockSave: "bg-mint font-bold text-ink hover:bg-paper disabled:bg-paper/15 disabled:text-paper",
        directory: "border border-ink bg-gold text-ink shadow-lip hover:bg-secondary active:shadow-none",
        close: "border border-input bg-card text-foreground hover:bg-highlight hover:border-foreground",
        view: "max-w-full border border-input bg-field text-foreground hover:border-control aria-expanded:border-foreground shadow-lip",
        finder: "w-full justify-start gap-2 border border-input bg-card text-muted-foreground hover:border-control hover:text-foreground",
        default: "border border-foreground bg-foreground text-background shadow-key hover:bg-inverse-hover aria-expanded:bg-inverse-hover motion-safe:active:translate-y-0.5 active:shadow-none",
        create: "bg-action text-action-foreground hover:bg-action-hover font-bold",
        split: "bg-action text-action-foreground shadow-split hover:bg-action-hover aria-expanded:bg-action-hover",
        outline:
          "border border-input bg-card text-foreground shadow-lip hover:border-control hover:bg-wash aria-expanded:border-foreground aria-expanded:bg-highlight active:shadow-none",
        "outline-primary":
          "border border-control bg-field text-foreground shadow-lip hover:border-foreground hover:bg-highlight aria-expanded:border-foreground aria-expanded:bg-highlight",
        secondary:
          "press-key bg-action hover:bg-action-hover aria-expanded:bg-action-hover",
        poster: "border-2 border-ink bg-action font-extrabold text-action-foreground shadow-print hover:bg-action-hover motion-safe:hover:-translate-y-0.5 motion-safe:active:translate-y-0.5 active:shadow-none",
        ghost:
          "hover:bg-muted hover:text-foreground aria-expanded:bg-muted aria-expanded:text-foreground",
        destructive:
          "border border-destructive bg-destructive-soft text-destructive hover:bg-destructive hover:text-destructive-foreground focus-visible:ring-destructive",
        link: "text-primary hover:link-mark hover:text-foreground",
        soft: "border border-control bg-highlight text-foreground hover:border-foreground aria-expanded:border-foreground",
        inverse:
          "text-paper hover:bg-paper/15 hover:text-paper aria-expanded:bg-paper/20 data-popup-open:bg-paper/20 focus-visible:ring-secondary focus-visible:ring-offset-ink",
        dashed:
          "border border-dashed border-control bg-field text-foreground hover:border-foreground hover:bg-highlight",
        "link-destructive":
          "text-destructive hover:link-mark hover:text-foreground",
        "ghost-muted":
          "text-muted-foreground hover:bg-muted hover:text-foreground aria-expanded:bg-muted aria-expanded:text-foreground",
        "outline-muted":
          "border border-input bg-card text-muted-foreground hover:bg-wash hover:text-foreground aria-expanded:bg-wash",
        "link-muted":
          "text-muted-foreground hover:link-mark hover:text-foreground",
        action:
          "border border-input bg-card text-foreground shadow-lip hover:border-control hover:bg-wash aria-expanded:bg-highlight",
      },
      size: {
        placeholder: "min-h-9 gap-x-2 gap-y-0.5 px-2.5 py-1.5",
        default:
          "h-10 gap-1.5 px-4 has-data-[icon=inline-end]:pr-control has-data-[icon=inline-start]:pl-control",
        xs: "h-6 gap-1 rounded-md px-2 text-xs in-data-[slot=button-group]:rounded-lg has-data-[icon=inline-end]:pr-1.5 has-data-[icon=inline-start]:pl-1.5 [&_svg:not([class*='size-'])]:size-3",
        sm: "h-8 gap-1 px-control text-sm in-data-[slot=button-group]:rounded-lg has-data-[icon=inline-end]:pr-1.5 has-data-[icon=inline-start]:pl-1.5 [&_svg:not([class*='size-'])]:size-3.5",
        view:"h-10 gap-1.5 rounded-full px-2.5 text-sm sm:h-11 sm:gap-2 sm:px-4 sm:text-base",
        auth: "min-h-12 w-full gap-2 px-4 py-2 text-base whitespace-normal",
        poster: "min-h-13 gap-3 rounded-full px-6 py-3 text-base sm:min-h-15 sm:gap-4 sm:px-7 sm:text-lg [&_svg:not([class*='size-'])]:size-6",
        submit: "h-10 gap-1.5 px-3 text-sm sm:h-11 sm:px-5 sm:text-base",
        lg: "h-11 gap-2 rounded-lg px-5 text-base has-data-[icon=inline-end]:pr-4 has-data-[icon=inline-start]:pl-4",
        xl: "h-12 gap-2 rounded-lg px-5 text-base has-data-[icon=inline-end]:pr-4 has-data-[icon=inline-start]:pl-4",
        "sm-collapsible":
          "h-8 gap-1 px-control text-sm in-data-[slot=button-group]:rounded-lg has-data-[icon=inline-end]:pr-1.5 has-data-[icon=inline-start]:pl-1.5 max-md:size-8 [&_svg:not([class*='size-'])]:size-3.5",
        bulk: "h-12 min-w-0 flex-auto flex-col gap-1 px-0.5 text-xs leading-tight lg:h-9 lg:flex-none lg:flex-row lg:gap-1.5 lg:px-3 lg:text-sm [&_svg:not([class*='size-'])]:size-4.5",
        gridHandle: "h-11 w-14",
        widget: "h-7 gap-1 px-2 [&_svg:not([class*='size-'])]:size-3.5",
        "widget-icon": "size-7",
        toolbar:
          "h-8 gap-1 rounded-md px-2.5 text-sm in-data-[slot=button-group]:rounded-lg has-data-[icon=inline-end]:pr-1.5 has-data-[icon=inline-start]:pl-1.5 [&_svg:not([class*='size-'])]:size-3.5",
        dock: "h-10 rounded-full gap-1.5 px-3 sm:px-4",
        icon: "size-10",
        "icon-round": "size-10 rounded-full",
        inline: "h-auto gap-1 p-0 text-[length:inherit]",
        "icon-xs":
          "size-6 rounded-md in-data-[slot=button-group]:rounded-lg [&_svg:not([class*='size-'])]:size-3",
        "icon-2xs":
          "size-4 rounded-md in-data-[slot=button-group]:rounded-lg [&_svg:not([class*='size-'])]:size-3",
        "icon-compact":
          "size-6 rounded-md in-data-[slot=button-group]:rounded-lg",
        "icon-sm":
          "size-8 rounded-md in-data-[slot=button-group]:rounded-lg",
        "icon-lg": "size-9",
        action: "min-h-10 gap-2 px-3 py-2 text-sm whitespace-normal in-[aside]:h-full in-[aside]:w-full in-[aside]:px-2 in-[aside]:text-center",
        tile: "h-13 gap-2.5 px-2 has-data-[icon=inline-end]:pr-control has-data-[icon=inline-start]:pl-control",
        card: "h-auto min-h-24 gap-1.5 px-4 has-data-[icon=inline-end]:pr-control has-data-[icon=inline-start]:pl-control",
      },
    },
    defaultVariants: {
      variant: "default",
      size: "default",
    },
  }
)

function Button({
  className,
  variant = "default",
  size = "default",
  ...props
}: ButtonPrimitive.Props & VariantProps<typeof buttonVariants>) {
  return (
    <ButtonPrimitive
      data-slot="button"
      className={cn(buttonVariants({ variant, size, className }))}
      {...props}
    />
  )
}

export { Button, buttonVariants }
