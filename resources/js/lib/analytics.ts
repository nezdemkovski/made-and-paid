import { init } from "@plausible-analytics/tracker";

type PlausibleClient = { domain: string; endpoint: string };

const SECRET_PATH =
  /^(\/(?:public\/(?:invoices|estimates|ownership-transfers|feeds)|invitations|reset-password))\/[^/]+/;
const CAMPAIGN_PARAM = /^(?:utm_\w+|ref|source)$/;

function anonymousUrl(href: string) {
  const url = new URL(href);
  const campaign = new URLSearchParams(
    [...url.searchParams].filter(([name]) => CAMPAIGN_PARAM.test(name)),
  ).toString();
  return `${url.origin}${url.pathname.replace(SECRET_PATH, "$1/:token")}${campaign && `?${campaign}`}`;
}

function sameOriginAnonymous(href: string | null | undefined) {
  if (!href) return href;
  try {
    return new URL(href).origin === location.origin ? anonymousUrl(href) : href;
  } catch {
    return null;
  }
}

export function startAnalytics() {
  const text = document.getElementById("plausible")?.textContent;
  const client = text ? (JSON.parse(text) as PlausibleClient | null) : null;
  if (!client) return;
  init({
    ...client,
    transformRequest: (payload) => ({
      ...payload,
      u: anonymousUrl(payload.u),
      r: sameOriginAnonymous(payload.r),
    }),
  });
}
