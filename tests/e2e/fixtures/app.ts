import { request as playwrightRequest } from "@playwright/test";
import type { APIRequestContext, APIResponse, Page } from "@playwright/test";

import { webUrl } from "../scripts/stack";

export type Sent = {
  status: number;
  location: string | null;
  id: number | null;
  body: any;
  text: string;
};

export type InertiaPage = {
  component: string;
  props: Record<string, any>;
  url: string;
  version: string;
  flash?: Record<string, any>;
};

let seq = 0;
const worker = (process.pid % 36 ** 2).toString(36).padStart(2, "0");
export const unique = (label: string) =>
  `${label} ${(Date.now() % 36 ** 6).toString(36)}${worker}${(seq++).toString(36)}`;

export const ACCOUNT_TIME_ZONE = "Europe/Prague";

const pragueDate = new Intl.DateTimeFormat("en-CA", {
  timeZone: ACCOUNT_TIME_ZONE,
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
});

const utc = (iso: string) => new Date(`${iso}T00:00:00Z`);
const iso = (d: Date) => d.toISOString().slice(0, 10);

export const uniqueEmail = (label: string) =>
  `${unique(label).replace(/\W+/g, "-")}@example.com`.toLowerCase();

export const today = () => pragueDate.format(new Date());

export const addDays = (date: string, days: number) => {
  const d = utc(date);
  d.setUTCDate(d.getUTCDate() + days);
  return iso(d);
};

export const addMonths = (date: string, months: number) => {
  const d = utc(date);
  d.setUTCMonth(d.getUTCMonth() + months);
  return iso(d);
};

export const inDays = (days = 0) => addDays(today(), days);

export const endOfMonth = (date = today()) => {
  const d = utc(date);
  return iso(new Date(Date.UTC(d.getUTCFullYear(), d.getUTCMonth() + 1, 0)));
};

export const currentYear = () => Number(today().slice(0, 4));
export const currentMonth = () => Number(today().slice(5, 7));

const xsrf = async (request: APIRequestContext) => {
  let cookie = (await request.storageState()).cookies.find((c) => c.name === "XSRF-TOKEN");
  if (!cookie) {
    await request.get(`${webUrl}/login`, { maxRedirects: 0 });
    cookie = (await request.storageState()).cookies.find((c) => c.name === "XSRF-TOKEN");
  }
  return cookie ? decodeURIComponent(cookie.value) : "";
};

const idOf = (location: string | null) => {
  const match = location?.match(/\/(\d+)(?:[/?#]|$)/);
  return match ? Number(match[1]) : null;
};

const read = async (res: APIResponse): Promise<Sent> => {
  const text = await res.text();
  let body: any = null;
  try {
    body = JSON.parse(text);
  } catch {}
  const location = res.headers()["location"] ?? null;
  return { status: res.status(), location, id: idOf(location), body, text };
};

let version: string | null = null;
const assetVersion = async () => {
  if (version === null) {
    const anonymous = await playwrightRequest.newContext({
      storageState: { cookies: [], origins: [] },
    });
    const html = await (await anonymous.get(`${webUrl}/login`)).text();
    await anonymous.dispose();
    const match = html.match(
      /<script data-page="app" type="application\/json">([\s\S]*?)<\/script>/,
    );
    if (!match) throw new Error("the login page carries no Inertia page object");
    version = String((JSON.parse(match[1]!) as InertiaPage).version ?? "");
  }
  return version;
};

const pathOf = (url: string) => {
  if (!url.startsWith("http")) return url;
  const parsed = new URL(url);
  return parsed.pathname + parsed.search;
};

export const app = (request: APIRequestContext) => {
  const send = async (
    method: string,
    path: string,
    data?: unknown,
    options: { multipart?: Record<string, any>; headers?: Record<string, string> } = {},
  ) =>
    read(
      await request.fetch(`${webUrl}${pathOf(path)}`, {
        method,
        ...(options.multipart ? { multipart: options.multipart } : { data: data ?? {} }),
        maxRedirects: 0,
        headers: {
          Accept: "application/json",
          "X-XSRF-TOKEN": await xsrf(request),
          "X-Interface-Language": "en",
          ...options.headers,
        },
      }),
    );

  const expectOk = async (
    method: string,
    path: string,
    data?: unknown,
    options: Parameters<typeof send>[3] = {},
  ) => {
    const sent = await send(method, path, data, options);
    if (sent.status >= 400)
      throw new Error(`${method} ${path} → ${sent.status} ${sent.text.slice(0, 500)}`);
    return sent;
  };

  const inertia = async (
    path: string,
    headers: Record<string, string> = {},
  ): Promise<InertiaPage> => {
    for (let attempt = 0; attempt < 2; attempt++) {
      const res = await request.get(`${webUrl}${pathOf(path)}`, {
        headers: {
          "X-Inertia": "true",
          "X-Inertia-Version": await assetVersion(),
          "X-Interface-Language": "en",
          ...headers,
        },
      });
      if (res.status() === 409) {
        version = null;
        continue;
      }
      if (!res.ok())
        throw new Error(`GET ${path} → ${res.status()} ${(await res.text()).slice(0, 300)}`);
      return (await res.json()) as InertiaPage;
    }
    throw new Error(`GET ${path}: the asset version keeps changing`);
  };

  const props = async (path: string) => (await inertia(path)).props;

  const partial = async (path: string, only: string[], data?: Record<string, unknown>) => {
    const { component } = await inertia(path);
    const headers = {
      "X-Inertia-Partial-Component": component,
      "X-Inertia-Partial-Data": only.join(","),
    };
    if (data)
      return (
        await expectOk("POST", path, data, {
          headers: { ...headers, "X-Inertia": "true", "X-Inertia-Version": await assetVersion() },
        })
      ).body.props;
    return (await inertia(path, headers)).props;
  };

  const flashAfter = async (sent: Sent) => {
    if (!sent.location) return {};
    const next = await inertia(sent.location);
    return { ...next.props.flash, ...next.flash } as Record<string, any>;
  };

  return { send, expectOk, page: inertia, props, partial, flashAfter };
};

export const breadcrumb = (page: Page) => page.getByRole("navigation", { name: "You are here" });
