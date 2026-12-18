import { useEffect, useEffectEvent, useRef, useState } from "react";
import { useInBackground } from "@/lib/workspace";

export function useDebounced<T>(value: T, ms = 250): T {
  const [debounced, setDebounced] = useState(value);
  const paused = useInBackground();
  useEffect(() => {
    if (paused) return;
    const timer = setTimeout(() => setDebounced(value), ms);
    return () => clearTimeout(timer);
  }, [value, ms, paused]);
  return debounced;
}

export function useDebouncedInput(initial: string, commit: (value: string) => void, ms = 250) {
  const [value, setValue] = useState(initial);
  const pending = useRef(false);
  const submit = useEffectEvent(commit);
  const paused = useInBackground();
  useEffect(() => {
    if (paused || !pending.current) return;
    const timer = setTimeout(() => {
      pending.current = false;
      submit(value);
    }, ms);
    return () => clearTimeout(timer);
  }, [value, ms, paused]);
  const onChange = (next: string) => {
    setValue(next);
    pending.current = true;
  };
  return [value, onChange] as const;
}
