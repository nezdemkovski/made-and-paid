import { icon, gold, ink, lilac, mint, paper, peach, red } from "./icon";

const envelope = (
  <>
    <rect x="1.8" y="4.5" width="20.4" height="15" rx="2.5" fill={paper} />
    <path d="M3 18l6-6m6 0 6 6" />
    <path d="M2 6q.4-1.6 2.4-1.6h15.2q2 0 2.4 1.6l-9 7q-1 .8-2 0Z" fill={gold} />
  </>
);

export const MailIcon = icon(envelope);

export const MailCheckIcon = icon(
  <>
    {envelope}
    <circle cx="17.5" cy="17" r="5.4" fill={mint} />
    <path d="M15 17l1.8 1.8 3.2-3.6" strokeWidth={2} />
  </>,
);

export const MailPlusIcon = icon(
  <>
    {envelope}
    <circle cx="17.5" cy="17" r="5.4" fill={gold} />
    <path d="M15 17h5m-2.5-2.5v5" strokeWidth={2} />
  </>,
);

export const MailMinusIcon = icon(
  <>
    {envelope}
    <circle cx="17.5" cy="17" r="5.4" fill={peach} />
    <path d="M15 17h5" strokeWidth={2} />
  </>,
);

export const MailsIcon = icon(
  <>
    <path d="M2 7l16-3 2 13-16 3Z" fill={lilac} />
    <rect x="6" y="8" width="16" height="13" rx="1.7" fill={paper} />
    <path d="M6 9l8 6 8-6q0-1-2-1H8q-2 0-2 1Z" fill={gold} />
  </>,
);

export const SendIcon = icon(
  <>
    <path d="M2 9.5 22 2 16 22l-5.4-8Z" fill={mint} />
    <path d="M10.6 14 22 2 8 12.5l-.2 6.3 4-2.8Z" fill={paper} />
  </>,
);

export const PhoneIcon = icon(
  <>
    <path
      d="M4 2.5h4L10 8l-2.6 2.3q2.2 4 6.4 6.3l2.5-2.6 5.6 2.4-.4 4.2q-1 2.1-5.7.7Q5 17.8 2.5 7.7q-1-4 1.5-5.2Z"
      fill={mint}
    />
    <path d="M3 9l6-2m8 8-2 5" />
  </>,
);

export const MegaphoneIcon = icon(
  <>
    <path d="M6 14h5l1 7-4 1Z" fill={lilac} />
    <path d="M3 8h6l9-5v15l-9-3H3Q0 12 3 8Z" fill={paper} />
    <path d="M3 8h6v7H3Q0 12 3 8Z" fill={gold} />
    <path d="M18 3v15m3-10 1-1m-1 5 1 .5" strokeWidth={2} />
  </>,
);

export const MapPinIcon = icon(
  <>
    <path d="M12 22S3.5 14 3.5 9.8C3.5-.8 20.5-.6 20.5 10 20.5 14 12 22 12 22Z" fill={peach} />
    <circle cx="12" cy="9.8" r="3.25" fill={paper} />
  </>,
);

export const GlobeIcon = icon(
  <>
    <circle cx="12" cy="12" r="10" fill={mint} />
    <path d="M12 2C5 6 5 18 12 22 19 18 19 6 12 2Z" fill={paper} />
    <path d="M3 8q9 2 18 0M3 16q9-2 18 0" />
  </>,
);

export const LanguagesIcon = icon(
  <>
    <path d="M2 4.5h13l-1 11H2Z" fill={gold} />
    <path d="M8 2v2.5M5 8h6.5M10 8q-.6 3.2-5 5M6 8.5q1 3 5 4.5" />
    <path d="M10 21.5 15 9h2.5l5 12.5h-3.4l-.9-2.7h-4l-1 2.7Zm5.3-5.7h1.8l-.9-2.7Z" fill={paper} />
  </>,
);

export const LinkIcon = icon(
  <>
    <path
      d="M10.5 7.5l3-3a4.25 4.25 0 0 1 6 6l-3 3M13.5 16.5l-3 3a4.25 4.25 0 0 1-6-6l3-3"
      strokeWidth={4.2}
    />
    <path d="M10.5 7.5l3-3a4.25 4.25 0 0 1 6 6l-3 3" stroke={lilac} strokeWidth={1.5} />
    <path d="M13.5 16.5l-3 3a4.25 4.25 0 0 1-6-6l3-3" stroke={mint} strokeWidth={1.5} />
    <path d="M8 16l8-8" strokeWidth={2.4} />
  </>,
);

export const Share2Icon = icon(
  <>
    <path d="M6 12l12-7M6 12l12 7" strokeWidth={2.2} />
    <circle cx="5.5" cy="12" r="3.5" fill={gold} />
    <circle cx="18" cy="5" r="3.4" fill={mint} />
    <circle cx="18" cy="19" r="3.4" fill={lilac} />
  </>,
);

export const WebhookIcon = icon(
  <>
    <path d="M12 6l-6 11m0 0h12m0 0L12 6" strokeWidth={2} />
    <circle cx="12" cy="5.5" r="3.7" fill={mint} />
    <circle cx="5.7" cy="17.5" r="3.7" fill={gold} />
    <circle cx="18.3" cy="17.5" r="3.7" fill={lilac} />
    <circle cx="12" cy="5.5" r="1.1" fill={ink} stroke="none" />
    <circle cx="5.7" cy="17.5" r="1.1" fill={ink} stroke="none" />
    <circle cx="18.3" cy="17.5" r="1.1" fill={ink} stroke="none" />
  </>,
);

export const RssIcon = icon(
  <g transform="rotate(-5 12 12)">
    <rect x="2" y="2" width="20" height="20" rx="5" fill={red} />
    <circle cx="7.5" cy="16.5" r="1.6" fill={ink} stroke="none" />
    <path d="M7 11a6 6 0 0 1 6 6M7 6.5A10.5 10.5 0 0 1 17.5 17" stroke={ink} strokeWidth="2.3" />
  </g>,
);

export const MessageSquareMoreIcon = icon(
  <>
    <path d="M3 4h18v13h-9l-5 4v-4H3Z" fill={paper} />
    <path d="M7 10.5h.1m4.9 0h.1m4.9 0h.1" strokeWidth={2.6} />
  </>,
);
