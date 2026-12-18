import { router } from "@inertiajs/react";
import { useEffect, useEffectEvent } from "react";

const POSITION = "historyPosition";
type CanLeave = (after: () => void) => boolean;
let canLeave: CanLeave | undefined;

const position = (): number =>
  window.navigation?.currentEntry?.index ?? history.state?.[POSITION] ?? 0;

export function listenForSettingsHistory() {
  let current = position();
  let restoring = false;
  if (!window.navigation?.currentEntry) {
    const push = history.pushState.bind(history);
    const replace = history.replaceState.bind(history);
    history.pushState = (state, title, url) =>
      push({ ...state, [POSITION]: position() + 1 }, title, url);
    history.replaceState = (state, title, url) =>
      replace({ ...state, [POSITION]: position() }, title, url);
  }
  router.on("navigate", () => {
    current = position();
  });
  window.addEventListener(
    "popstate",
    (event) => {
      if (restoring) {
        restoring = false;
        event.stopImmediatePropagation();
        return;
      }
      if (!canLeave) return;
      const target = window.navigation?.currentEntry?.index ?? event.state?.[POSITION];
      if (typeof target !== "number" || target === current) return;
      const delta = target - current;
      if (canLeave(() => history.go(delta))) return;
      event.stopImmediatePropagation();
      restoring = true;
      history.go(-delta);
    },
    true,
  );
}

export function useSettingsHistory(check: CanLeave) {
  const allow = useEffectEvent(check);
  useEffect(() => {
    canLeave = allow;
    return () => {
      canLeave = undefined;
    };
  }, []);
}
