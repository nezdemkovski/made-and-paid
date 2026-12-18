import { createContext, useContext, useLayoutEffect } from "react";
import type { Dispatch, SetStateAction } from "react";

export const Blockers = createContext<Dispatch<SetStateAction<number>> | null>(null);
export const SaveBlocked = createContext(false);

export function useBlockSave(blocked: boolean) {
  const update = useContext(Blockers);
  useLayoutEffect(() => {
    if (!blocked || !update) return;
    update((count) => count + 1);
    return () => update((count) => count - 1);
  }, [blocked, update]);
}
