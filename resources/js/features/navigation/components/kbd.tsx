import { useFormatForDisplay } from "@tanstack/react-hotkeys";
import { Kbd, KbdGroup } from "@/components/ui/kbd";
import type { AppHotkey, Hotkey } from "@tanstack/react-hotkeys";

export function Keys({ shortcut }: { shortcut: AppHotkey<string, Hotkey> }) {
  const keys = shortcut.defaultHotkey;
  const format = useFormatForDisplay();
  const labels =
    typeof keys === "string" ? format(keys, { parts: true }) : format(keys, { parts: true }).flat();
  return (
    <KbdGroup>
      {labels.map((label, index) => (
        <Kbd key={index}>{label}</Kbd>
      ))}
    </KbdGroup>
  );
}
