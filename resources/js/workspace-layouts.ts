import { configureLive } from "@inertiajs/core";
import { liveTransport, restartReloadsAfterWrites } from "@/lib/live";

export { default as AppLayout } from "@/layouts/app-layout";
export { default as SettingsLayout } from "@/layouts/settings-layout";

const live = liveTransport();
if (live) configureLive(live);
restartReloadsAfterWrites();
