import { Switch as SwitchPrimitive } from "@base-ui/react/switch"
import { CheckIcon } from "@/components/icons"
import { cn } from "cn"

function Switch({
  className,
  size = "default",
  ...props
}: SwitchPrimitive.Root.Props & {
  size?: "sm" | "default"
}) {
  return (
    <SwitchPrimitive.Root
      data-slot="switch"
      data-size={size}
      className={cn(
        "peer group/switch relative inline-flex shrink-0 items-center rounded-full border border-control bg-muted p-0.5 outline-none transition-colors after:absolute after:-inset-1.5 hover:border-foreground focus-visible:shadow-focus aria-invalid:border-destructive data-[size=default]:h-6 data-[size=default]:w-11 data-[size=sm]:h-5 data-[size=sm]:w-9 data-checked:border-ink data-checked:bg-mint data-disabled:cursor-not-allowed data-disabled:opacity-50",
        className
      )}
      {...props}
    >
      <SwitchPrimitive.Thumb
        data-slot="switch-thumb"
        className="pointer-events-none relative grid place-items-center rounded-full border border-control bg-card text-ink shadow-lip group-data-[size=default]/switch:size-4.5 group-data-[size=sm]/switch:size-3.5 data-checked:border-ink data-checked:bg-paper group-data-[size=default]/switch:data-checked:translate-x-5 group-data-[size=sm]/switch:data-checked:translate-x-4 motion-safe:transition-transform"
      >
        <CheckIcon aria-hidden strokeWidth={3} className="size-3 opacity-0 group-data-checked/switch:opacity-100" />
      </SwitchPrimitive.Thumb>
    </SwitchPrimitive.Root>
  )
}

export { Switch }
