import type { InertiaFormProps } from "@inertiajs/react";
import type { ChangeEvent } from "react";

import { FieldError } from "@/components/ui/field";

type TextChange = ChangeEvent<HTMLInputElement | HTMLTextAreaElement>;

export function bindFields<T extends object>(form: InertiaFormProps<T>) {
  const errors = form.errors as Partial<Record<string, string>>;
  const error = (k: (keyof T & string) | `${keyof T & string}.${string}`) =>
    errors[k] && <FieldError className="w-full">{errors[k]}</FieldError>;
  const bind = (k: keyof T & string, value: (input: string) => string | null) => ({
    id: k,
    "aria-invalid": !!errors[k],
    value: (form.data[k] as string | null | undefined) ?? "",
    onChange: (e: TextChange) => form.setData((d) => ({ ...d, [k]: value(e.target.value) })),
  });
  const text = (k: keyof T & string) => bind(k, (input) => input);
  const optional = (k: keyof T & string) => bind(k, (input) => input || null);
  return { errors, error, text, optional };
}
