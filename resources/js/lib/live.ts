import type { HttpRequestConfig, LiveTransport } from "@inertiajs/core";
import { createEchoTransport } from "@inertiajs/core/echo";
import { http, router } from "@inertiajs/react";
import { useEffect } from "react";
import { languageHeader } from "@/i18n";
import { useInBackground } from "@/lib/workspace";
import { VisitMethod } from "@/types/shared";
import { configureEcho, echo, echoIsConfigured } from "@laravel/echo-react";

const HTTPS = "https";
const CATCH_UP_MS = 2000;
const PARTIAL_DATA = "X-Inertia-Partial-Data";

type AccountRevision = { accountId: number; revision: number };

async function hasChanged(snapshot: AccountRevision) {
  try {
    const response = await fetch("/account-revision", {
      headers: { Accept: "application/json", ...languageHeader() },
      cache: "no-store",
      signal: AbortSignal.timeout(5000),
    });
    if (!response.ok) return true;
    const current: AccountRevision = await response.json();
    return current.accountId !== snapshot.accountId || current.revision !== snapshot.revision;
  } catch {
    return true;
  }
}

type ReverbClient = {
  snapshot?: AccountRevision;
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
    const snapshot = reverb.snapshot;
    let active = true;
    let pending = true;
    echo()
      .private(channel.name)
      .subscribed(() => {
        if (!pending) return;
        pending = false;
        if (!snapshot || channel.name !== `accounts.${snapshot.accountId}`) {
          handler({});
          return;
        }
        void hasChanged(snapshot).then((changed) => {
          if (active && changed) handler({});
        });
      });
    return () => {
      active = false;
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

function pageReload(config: HttpRequestConfig) {
  const only = config.headers?.[PARTIAL_DATA];
  if (config.method !== VisitMethod.Get || typeof only !== "string") return null;
  const here = new URL(window.location.href);
  here.hash = "";
  return config.url === here.href ? only.split(",") : null;
}

function signalUntil(stop: AbortController, signal?: AbortSignal) {
  if (signal?.aborted) stop.abort();
  signal?.addEventListener("abort", () => stop.abort(), { once: true });
  return stop.signal;
}

export function restartReloadsAfterWrites() {
  const client = http.getClient();
  const reloads = new Map<AbortController, string[]>();
  const stopped = new Set<string>();
  let writes = 0;
  http.setClient({
    async request(config) {
      const only = pageReload(config);
      if (only) {
        const stop = new AbortController();
        reloads.set(stop, only);
        try {
          return await client.request({ ...config, signal: signalUntil(stop, config.signal) });
        } finally {
          reloads.delete(stop);
        }
      }
      if (!config.headers?.["X-Inertia"] || config.method === VisitMethod.Get) {
        return client.request(config);
      }
      writes++;
      reloads.forEach((props, stop) => {
        props.forEach((prop) => stopped.add(prop));
        stop.abort();
      });
      try {
        return await client.request(config);
      } finally {
        writes--;
        if (writes === 0 && stopped.size > 0) {
          const props = [...stopped];
          stopped.clear();
          router.reload({ only: props, preserveErrors: true });
        }
      }
    },
  });
}
