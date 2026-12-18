import { glyph, icon, gold, ink, lilac, mint, paper } from "./icon";

const rays = (
  <path
    d="M12 2v1.5m0 17V22M2 12h1.5m17 0H22M4.6 4.6l1.1 1.1m12.6 12.6 1.1 1.1M4.6 19.4l1.1-1.1M18.3 5.7l1.1-1.1"
    strokeWidth={2}
  />
);

export const AssistantIcon = icon(
  <>
    <path d="M3 11 3.5 4 9 8h6l5.5-4 .5 7a8 8 0 0 1-6 10H9a8 8 0 0 1-6-10Z" fill={mint} />
    <rect x="5.5" y="11" width="13" height="7" rx="3.5" fill={ink} />
    <path d="M9 14v1.3m6-1.3v1.3" stroke={paper} />
    <path
      d="M12 1.8Q12.6 4.4 15 5q-2.4.5-3 3-0.6-2.5-3-3 2.4-.6 3-3.2Z"
      fill={gold}
      strokeWidth={1.3}
    />
  </>,
);

export const LaptopIcon = icon(
  <>
    <rect x="4" y="4" width="16" height="13" rx="1.8" fill={lilac} />
    <path d="M4 17h16l2 2.5Q21.5 21 20 21H4q-1.5 0-2-1.5Z" fill={paper} />
    <path d="M8 10l2.5-2.5m1 4.5 2-2" stroke={paper} strokeWidth={2} />
  </>,
);

export const SmartphoneIcon = icon(
  <>
    <rect x="5" y="1.8" width="14" height="20.4" rx="2.5" fill={mint} />
    <path d="M10 5h4" />
    <path d="M11 19h2" strokeWidth={2.3} />
  </>,
);

export const MonitorSmartphoneIcon = icon(
  <>
    <rect x="2" y="3" width="18" height="14" rx="2" fill={lilac} />
    <path d="M8 17v4m-3 0h5" strokeWidth={2} />
    <rect x="13" y="8" width="9" height="14" rx="1.4" fill={paper} />
    <path d="M17.3 19h.5" strokeWidth={2} />
  </>,
);

export const ServerIcon = icon(
  <>
    <rect x="2" y="3" width="20" height="8" rx="1.8" fill={lilac} />
    <rect x="2" y="13" width="20" height="8" rx="1.8" fill={mint} />
    <path d="M6 7h.5M6 17h.5M14 7h4m-4 10h4" strokeWidth={2} />
  </>,
);

export const QrCodeIcon = icon(
  <>
    <rect x="2" y="2" width="7.5" height="7.5" rx="1" fill={paper} />
    <rect x="14.5" y="2" width="7.5" height="7.5" rx="1" fill={paper} />
    <rect x="2" y="14.5" width="7.5" height="7.5" rx="1" fill={paper} />
    <path d="M5.8 5.8h0m12.4 0h0M5.8 18.2h0M14 18v-4h3m4.5 0v3H18v4h-4m7.5.3h0" strokeWidth={2.6} />
  </>,
);

export const ScanIcon = glyph(
  <path
    d="M2.5 8V5q0-2.5 2.5-2.5h3m8 0h3q2.5 0 2.5 2.5v3m0 8v3q0 2.5-2.5 2.5h-3m-8 0H5q-2.5 0-2.5-2.5v-3M5 12l14-.5"
    strokeWidth={2.3}
  />,
);

export const KanbanIcon = icon(
  <>
    <path d="M2 4h5v12H2Z" fill={lilac} />
    <path d="M9.5 4h5v17h-5Z" fill={gold} />
    <path d="M17 4h5v8h-5Z" fill={mint} />
  </>,
);

export const LayoutDashboardIcon = icon(
  <>
    <rect x="2" y="2" width="8.5" height="11" rx="1" fill={gold} />
    <rect x="13.5" y="2" width="8.5" height="6" rx="1" fill={mint} />
    <rect x="2" y="16" width="8.5" height="6" rx="1" fill={lilac} />
    <rect x="13.5" y="11" width="8.5" height="11" rx="1" fill={paper} />
  </>,
);

export const LayoutGridIcon = icon(
  <>
    <rect x="2" y="2" width="8.5" height="8.5" rx="1.5" fill={paper} />
    <path d="M15 2l7 1.5-1.5 7-7-1.5Z" fill={gold} />
    <rect x="2" y="13.5" width="8.5" height="8.5" rx="1.5" fill={mint} />
    <rect x="13.5" y="13.5" width="8.5" height="8.5" rx="1.5" fill={lilac} />
  </>,
);

export const SunIcon = icon(
  <>
    {rays}
    <circle cx="12" cy="12" r="5.7" fill={gold} />
  </>,
);

export const MoonIcon = icon(
  <>
    <path d="M15 2C-.7 1-3 21 12 22q7.4.4 10-7C14 17 9 8 15 2Z" fill={lilac} />
    <path d="M19 2l1 3 2 1-2 1-1 3-1-3-2.5-1L18 5Z" fill={gold} />
  </>,
);

export const SunMoonIcon = icon(
  <>
    {rays}
    <circle cx="12" cy="12" r="6.7" fill={gold} />
    <path d="M12 5.3a6.7 6.7 0 1 0 6 9.7Q10 16 12 5.3Z" fill={lilac} />
  </>,
);
