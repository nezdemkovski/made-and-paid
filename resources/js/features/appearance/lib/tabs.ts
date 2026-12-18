import { AppearanceTab } from "@/types/settings";

export const appearanceHref = (tab: AppearanceTab) =>
  tab === AppearanceTab.Options ? "/settings/appearance?tab=options" : "/settings/appearance";
