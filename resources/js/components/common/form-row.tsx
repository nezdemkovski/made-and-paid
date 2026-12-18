import type { ReactNode } from "react";

import { Field, FieldDescription, FieldLabel } from "@/components/ui/field";
import { cn } from "cn";
import { FieldLabelContext } from "@/lib/validation";

export function FormRow({
  label,
  htmlFor,
  children,
  hint,
  required,
  toggle,
  className,
}: {
  label?: ReactNode;
  htmlFor?: string;
  children: ReactNode;
  hint?: ReactNode;
  required?: boolean;
  toggle?: boolean;
  className?: string;
}) {
  return (
    <Field
      orientation={toggle ? "horizontal" : "responsive"}
      className={cn("gap-1.5 @md/field-group:gap-4", className)}
    >
      {label && (
        <FieldLabel htmlFor={htmlFor} variant={toggle ? "toggle" : "row"}>
          {label}
          {required && <span className="text-destructive">*</span>}
        </FieldLabel>
      )}
      <div
        className={cn(
          "flex min-w-0 max-w-full flex-col items-stretch gap-1",
          toggle ? "@md/field-group:flex-1" : "flex-1",
        )}
      >
        <div className="flex max-w-full flex-wrap items-center gap-3">
          <FieldLabelContext value={typeof label === "string" ? label : undefined}>
            {children}
          </FieldLabelContext>
        </div>
        {hint && <FieldDescription>{hint}</FieldDescription>}
      </div>
    </Field>
  );
}
