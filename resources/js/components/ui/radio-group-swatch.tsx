import { Radio as RadioPrimitive } from "@base-ui/react/radio"
import { cn } from "cn"

function RadioGroupSwatch({
  className,
  color,
  textColor,
  children,
  ...props
}: Omit<RadioPrimitive.Root.Props, "style"> & {
  color: string
  textColor: string
}) {
  return (
    <RadioPrimitive.Root
      data-slot="radio-group-swatch"
      style={
        { "--swatch": color, "--swatch-text": textColor } as React.CSSProperties
      }
      className={cn(
        "flex size-8 shrink-0 items-center justify-center rounded-full border border-control shadow-lip motion-safe:transition-transform motion-safe:hover:-translate-y-0.5 bg-(--swatch) text-(--swatch-text) ring-offset-2 ring-offset-card outline-none focus-visible:ring-3 focus-visible:ring-ring data-checked:ring-2 data-checked:ring-foreground [&_svg]:size-4",
        className
      )}
      {...props}
    >
      {children}
    </RadioPrimitive.Root>
  )
}

export { RadioGroupSwatch }
