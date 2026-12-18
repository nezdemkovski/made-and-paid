import type { LiveTransport } from "@inertiajs/core";
import { createEchoTransport } from "@inertiajs/core/echo";
import { router } from "@inertiajs/react";
import { useEffect } from "react";
import { useInBackground } from "@/lib/workspace";
import { configureEcho, echo, echoIsConfigured } from "@laravel/echo-react";

const HTTPS = "https";
const CATCH_UP_MS = 2000;

type ReverbClient = {
  key: string;
  host: string;
  port: number;
  scheme: string;
};

function reverbClient(): ReverbClient | null {
  const text = document.getElementById("reverb")?.textContent;
  return text ? (JSON.parse(text) as ReverbClient | null) : null;
}

export function liveTransport() {
  const reverb = reverbClient();
  if (!reverb) return undefined;
  configureEcho({
    broadcaster: "reverb",
    key: reverb.key,
    wsHost: reverb.host,
    wsPort: reverb.port,
    wssPort: reverb.port,
    forceTLS: reverb.scheme === HTTPS,
    enabledTransports: ["ws", "wss"],
    namespace: false,
  });
  const transport = createEchoTransport({ echo, echoIsConfigured });
  const subscribe: LiveTransport["subscribe"] = (channel, event, handler) => {
    const stop = transport.subscribe(channel, event, handler);
    if (channel.type !== "private" || !channel.name.startsWith("accounts.")) return stop;
    let pending = true;
    echo()
      .private(channel.name)
      .subscribed(() => {
        if (!pending) return;
        pending = false;
        handler({});
      });
    return () => {
      pending = false;
      stop();
    };
  };
  return { transport: { ...transport, subscribe } };
}

export function useCatchUp(pending: boolean, only: string[]) {
  const props = only.join(",");
  const paused = useInBackground();
  useEffect(() => {
    if (paused || !pending) return;
    const id = window.setTimeout(() => router.reload({ only: props.split(",") }), CATCH_UP_MS);
    return () => window.clearTimeout(id);
  }, [pending, props, paused]);
}
