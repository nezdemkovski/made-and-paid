import { Hotkeys } from "@/features/navigation/lib/hotkeys";
import { router } from "@inertiajs/react";
import { useHotkeys } from "@tanstack/react-hotkeys";

import { useAccess } from "@/features/navigation/lib/shell-props";
import { QUICK_ADD_SHORTCUTS, SHORTCUT_TARGETS } from "./navigation";

export function useShortcuts({
  onPalette,
  onHelp,
  onCreate,
}: {
  onPalette: () => void;
  onHelp: () => void;
  onCreate?: () => void;
}) {
  const access = useAccess();
  const targets = [
    ...SHORTCUT_TARGETS.filter(access.opens),
    ...QUICK_ADD_SHORTCUTS.filter(access.creates),
  ];
  useHotkeys(
    [
      { hotkey: Hotkeys.Launcher, callback: onPalette },
      { hotkey: Hotkeys.Help, callback: onHelp },
      ...(onCreate ? [{ hotkey: Hotkeys.Create, callback: onCreate }] : []),
      ...targets.map((target) => ({
        hotkey: target.shortcut,
        callback: () => router.visit(target.href),
      })),
    ],
    {
      ignoreDefaultPrevented: true,
      requireReset: true,
      timeout: 1500,
    },
  );
  return targets;
}
