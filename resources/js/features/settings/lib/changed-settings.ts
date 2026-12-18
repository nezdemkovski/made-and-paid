import { useState } from "react";

export function useChangedSettings<T extends object>(initial: T) {
  const [original] = useState(initial);
  return (data: T) => ({
    ...data,
    changed_fields: (Object.keys(data) as (keyof T)[]).filter((key) => data[key] !== original[key]),
  });
}
