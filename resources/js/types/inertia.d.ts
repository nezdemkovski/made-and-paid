import type { AppLayoutProps } from "@/layouts/app-layout";
import type { FlashData } from "@/types/flash";
import type { SharedProps } from "@/types/shared";

declare module "@inertiajs/core" {
  export interface InertiaConfig {
    sharedPageProps: SharedProps;
    flashDataType: FlashData;
    layoutProps: AppLayoutProps;
  }
}
