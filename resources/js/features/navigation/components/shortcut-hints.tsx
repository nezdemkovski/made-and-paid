import { ShortcutGroup } from "@/features/navigation/lib/hotkeys";
import { useHotkeyRegistrations } from "@tanstack/react-hotkeys";
import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";

import { SectionArt } from "@/components/layout/section-art";
import { Kbd } from "@/components/ui/kbd";
import type { ShortcutTarget } from "@/features/navigation/lib/navigation";

export function ShortcutHints({ targets }: { targets: ShortcutTarget[] }) {
  const { t } = useTranslation("shell");
  const pending = useHotkeyRegistrations().find(
    (entry) => entry.kind === "sequence" && entry.status === "active" && entry.matchedStepCount > 0,
  );
  const prefix = pending?.kind === "sequence" ? pending.hotkey[0] : null;
  const [visible, setVisible] = useState(false);
  useEffect(() => {
    setVisible(false);
    if (!prefix) return;
    const timer = setTimeout(() => setVisible(true), 280);
    return () => clearTimeout(timer);
  }, [prefix]);
  if (!prefix || !visible) return null;
  const items = targets.filter((item) => item.shortcut.defaultHotkey[0] === prefix);
  if (!items.length) return null;
  return (
    <div
      role="status"
      aria-label={t("shortcuts.title")}
      className="pointer-events-none fixed bottom-5 left-1/2 z-50 w-76 max-w-full -translate-x-1/2 rounded-2xl border border-foreground bg-card p-3 shadow-dialog"
    >
      <div className="mb-2 flex items-center gap-2 rounded-xl bg-gold px-3 py-2 font-bold text-ink">
        <Kbd>{prefix}</Kbd>
        {items[0]?.shortcut.meta?.group === ShortcutGroup.Create
          ? t("shortcuts.create")
          : t("shortcuts.jump")}
      </div>
      <ul>
        {items.map((item) => (
          <li key={item.key} className="flex items-center gap-3 px-3 py-1.5 text-sm font-medium">
            <SectionArt item={item} />
            <span className="flex-1">{t(`items.${item.key}`)}</span>
            <Kbd>{item.shortcut.defaultHotkey[1]}</Kbd>
          </li>
        ))}
      </ul>
    </div>
  );
}
