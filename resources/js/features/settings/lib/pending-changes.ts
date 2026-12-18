import type { FlashData } from "@/types/flash";
import { createContext, useContext, useState } from "react";
import type { RefObject } from "react";

export interface SettingsEditor {
  dirty: boolean;
  label?: string;
  dismiss?: () => void;
  processing: boolean;
  save: (after: () => void) => void;
  reset: () => void;
}

interface SettingsControls {
  editor: RefObject<SettingsEditor | null>;
  footer: HTMLElement | null;
  canLeave: (onSave: () => void) => boolean;
}
export const SettingsControlsContext = createContext<SettingsControls | null>(null);
export const useSettingsControls = () => useContext(SettingsControlsContext);
export function useCanLeave() {
  return useSettingsControls()?.canLeave ?? always;
}
export function useRecordEditor<T extends { id: number }>(
  items: T[],
  initial = items[0],
  startAdding = false,
) {
  const [id, setId] = useState(initial?.id);
  const [creating, setCreating] = useState(startAdding);
  const selected = items.find((item) => item.id === id) ?? initial ?? items[0];
  const pick = (next: number) => {
    setId(next);
    setCreating(false);
  };
  const saved = ({ createdSettingId }: FlashData) => {
    if (createdSettingId !== undefined) pick(createdSettingId);
  };
  return {
    selected,
    current: creating ? undefined : selected,
    creating,
    pick,
    saved,
    start: () => setCreating(true),
    cancel: () => setCreating(false),
  };
}
const always = () => true;
