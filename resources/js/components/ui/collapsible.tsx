import { cn } from "cn"
import { Collapsible as CollapsiblePrimitive } from "@base-ui/react/collapsible"

function Collapsible({ ...props }: CollapsiblePrimitive.Root.Props) {
  return <CollapsiblePrimitive.Root data-slot="collapsible" {...props} />
}

function CollapsibleTrigger({
  className,
  variant,
  ...props
}: CollapsiblePrimitive.Trigger.Props & { variant?: "row" }) {
  return (
    <CollapsiblePrimitive.Trigger
      data-slot="collapsible-trigger"
      className={
        variant === "row"
          ? cn(
              "flex min-h-12 min-w-0 flex-1 cursor-pointer items-center gap-3 py-2 pr-4 text-left text-sm font-semibold hover:text-primary focus-visible:underline aria-expanded:[&_svg]:rotate-180",
              className
            )
          : className
      }
      {...props}
    />
  )
}

function CollapsibleContent({ ...props }: CollapsiblePrimitive.Panel.Props) {
  return (
    <CollapsiblePrimitive.Panel data-slot="collapsible-content" {...props} />
  )
}

export { Collapsible, CollapsibleTrigger, CollapsibleContent }
