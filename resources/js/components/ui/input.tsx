import * as React from "react"
import { Input as InputPrimitive } from "@base-ui/react/input"
import { cva, type VariantProps } from "class-variance-authority"
import { cn } from "cn"

const inputVariants = cva(
  "writing-field w-full px-control py-1 text-base tabular-nums file:mr-3 file:inline-flex file:h-7 file:items-center file:rounded-md file:border-0 file:bg-wash file:px-2 file:text-sm file:font-semibold file:text-foreground placeholder:text-muted-foreground",
  {
    variants: {
      size: {
        default: "h-10",
        sm: "h-8",
        xl: "h-14",
        code: "h-14 text-center font-mono text-2xl tracking-widest",
        lg: "h-12",
        directory: "h-10 bg-card px-9 [&::-webkit-search-cancel-button]:hidden",
      },
    },
    defaultVariants: {
      size: "default",
    },
  }
)

function Input({
  className,
  type,
  size = "default",
  ...props
}: Omit<React.ComponentProps<"input">, "size"> &
  VariantProps<typeof inputVariants>) {
  return (
    <InputPrimitive
      type={type}
      data-slot="input"
      className={cn(inputVariants({ size, className }))}
      {...props}
    />
  )
}

export { Input, inputVariants }
