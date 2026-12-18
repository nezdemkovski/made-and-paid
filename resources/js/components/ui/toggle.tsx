import { Toggle as TogglePrimitive } from "@base-ui/react/toggle"
import { cva, type VariantProps } from "class-variance-authority"
import { cn } from "cn"

const toggleVariants = cva(
  "group/toggle inline-flex items-center justify-center gap-1 rounded-lg text-sm font-medium whitespace-nowrap transition-colors outline-none hover:bg-muted hover:text-foreground focus-visible:ring-2 focus-visible:ring-foreground disabled:pointer-events-none disabled:opacity-50 aria-invalid:border-destructive aria-invalid:ring-destructive/20 aria-pressed:bg-muted data-[state=on]:bg-muted [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
  {
    variants: {
      variant: {
        default: "bg-transparent",
        outline: "border border-input bg-transparent hover:bg-muted",
        method: "flex-col border border-input bg-field shadow-lip hover:border-foreground hover:bg-highlight aria-pressed:border-ink aria-pressed:bg-selected aria-pressed:text-selected-foreground aria-pressed:shadow-key",
        segment:
          "border border-transparent bg-transparent py-1 text-center whitespace-normal text-muted-foreground hover:bg-card/70 hover:text-foreground aria-pressed:border-ink aria-pressed:bg-selected aria-pressed:font-bold aria-pressed:text-selected-foreground aria-pressed:shadow-lip",
      },
      size: {
        default:
          "h-9 min-w-9 px-3 text-sm font-medium has-data-[icon=inline-end]:pr-2 has-data-[icon=inline-start]:pl-2",
        sm: "h-7 min-w-7 rounded-md px-2.5 text-sm font-medium has-data-[icon=inline-end]:pr-1.5 has-data-[icon=inline-start]:pl-1.5 [&_svg:not([class*='size-'])]:size-3.5",
        lg: "h-9 min-w-9 px-2.5 has-data-[icon=inline-end]:pr-2 has-data-[icon=inline-start]:pl-2",
      },
    },
    compoundVariants: [
      {variant: "method", className: "h-auto min-h-20 min-w-0 grow basis-1/4 gap-1.5 px-2 py-3 text-center text-xs font-bold whitespace-normal leading-tight @lg/methods:basis-0 @lg/methods:text-sm"},
      {variant: "segment", size: "default", className: "h-auto min-h-9"},
      {variant: "segment", size: "sm", className: "h-auto min-h-7"},
    ],
    defaultVariants: {
      variant: "default",
      size: "default",
    },
  }
)

function Toggle({
  className,
  variant = "default",
  size = "default",
  ...props
}: TogglePrimitive.Props & VariantProps<typeof toggleVariants>) {
  return (
    <TogglePrimitive
      data-slot="toggle"
      className={cn(toggleVariants({ variant, size, className }))}
      {...props}
    />
  )
}

export { Toggle, toggleVariants }
