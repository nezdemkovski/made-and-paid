import { HotkeysProvider } from "@tanstack/react-hotkeys";
import { useId, type ReactNode } from "react";

export function ShortcutScope({ children }: { children?: ReactNode }) {
  const scope = useId();
  return (
    <HotkeysProvider scope={scope} exclusive>
      {children}
    </HotkeysProvider>
  );
}
