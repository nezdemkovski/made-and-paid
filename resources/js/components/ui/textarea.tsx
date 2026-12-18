import * as React from "react"
import { cn } from "cn"

function Textarea({ className, ...props }: React.ComponentProps<"textarea">) {
  return (
    <textarea
      data-slot="textarea"
      className={cn(
        "writing-field flex field-sizing-content min-h-22 w-full px-control py-2.5 text-base leading-relaxed placeholder:text-muted-foreground",
        className
      )}
      {...props}
    />
  )
}

export { Textarea }
