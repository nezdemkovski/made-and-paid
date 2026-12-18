import { glyph, icon, gold, lilac, mint, paper, peach } from "./icon";

const tray = <path d="M2.5 15h3v3.5h13V15h3v5q0 1.5-1.5 1.5H4q-1.5 0-1.5-1.5Z" fill={paper} />;

const glass = (
  <>
    <path d="M13.5 16.5l3-3 5 5a2.1 2.1 0 0 1-3 3Z" fill={gold} />
    <circle cx="10" cy="10" r="7.6" fill={paper} />
    <path d="M5.8 8q.4-1.6 2.4-2.2" stroke={peach} strokeWidth={1.7} />
  </>
);

export const DownloadIcon = icon(
  <>
    {tray}
    <path d="M10 2h4v6.5h5l-7 7-7-7h5Z" fill={gold} />
  </>,
);

export const UploadIcon = icon(
  <>
    {tray}
    <path d="M10 15.5h4V9h5l-7-7-7 7h5Z" fill={mint} />
  </>,
);

export const RefreshCwIcon = glyph(
  <>
    <path d="M3.2 10C5.4 1 16 1 20 7.7m.8 6.3C19 23 7.5 23 4 16.3" strokeWidth={2.6} />
    <path d="M20.5 3.2l-.2 5.5-5.7-.5M3.3 21l.2-5.9 5.5.5" strokeWidth={2.6} />
  </>,
);

export const RotateCcwIcon = glyph(
  <path d="M3.5 9.4C6-1 22 1 21 13c-.7 9.5-13 11.6-17 2.4M3 3.5 3.4 10l6-.7" strokeWidth={2.5} />,
);

export const Undo2Icon = icon(<path d="M2 10l9-8v5q11 0 11 14-3-7.5-11-8v5Z" fill={lilac} />);

export const RepeatIcon = icon(
  <>
    <path d="M3 11V9q0-3 3-3h10m5 7v2q0 3-3 3H8" strokeWidth={2.2} />
    <path d="M15 2l6 4-6 4Z" fill={mint} />
    <path d="M9 14l-6 4 6 4Z" fill={gold} />
  </>,
);

export const Repeat2Icon = glyph(
  <path d="M2 9q0-3 4-3h14m-4-4 4.5 4-4.5 4M22 15q0 3-4 3H4m4 4-4.5-4L8 14" strokeWidth={2.4} />,
);

export const MergeIcon = icon(
  <>
    <path d="M4 21q0-4 4-7t4-7m8 14q0-4-4-7t-4-7" strokeWidth={3} />
    <path d="M6 8l6-6 6 6Z" fill={gold} />
  </>,
);

export const Trash2Icon = icon(
  <>
    <path d="M5 7h14l-1.2 13q-.1 2-2.2 2H8q-2 0-2-2Z" fill={peach} />
    <path d="M9.5 11l.3 7m4.7-7-.4 7M9 5V2h6v3" />
    <path d="M3 5l18-.3v3L3 8Z" fill={paper} />
  </>,
);

export const SearchIcon = icon(glass);

export const ZoomInIcon = icon(
  <>
    {glass}
    <path d="M7 10h6m-3-3v6" strokeWidth={2} />
  </>,
);

export const ZoomOutIcon = icon(
  <>
    {glass}
    <path d="M7 10h6" strokeWidth={2} />
  </>,
);

export const ListFilterIcon = glyph(
  <path d="M3 5.5l18-.5M5.5 12.2l13-.4M9 19l6-.3" strokeWidth={2.7} />,
);

export const ArrangeWidgetsIcon = icon(
  <>
    <rect
      x="1.5"
      y="2.5"
      width="9"
      height="19"
      rx="2.2"
      fill={gold}
      className="motion-safe:transition-transform motion-safe:group-hover/button:translate-x-1/2 motion-safe:group-focus-visible/button:translate-x-1/2"
    />
    <g className="motion-safe:transition-transform motion-safe:group-hover/button:-translate-x-1/2 motion-safe:group-focus-visible/button:-translate-x-1/2">
      <rect x="13.5" y="2.5" width="9" height="8" rx="2.2" fill={lilac} />
      <rect x="13.5" y="13.5" width="9" height="8" rx="2.2" fill={mint} />
    </g>
  </>,
);

export const SlidersHorizontalIcon = icon(
  <>
    <path d="M2 5h20M2 12h20M2 19h20" strokeWidth={2} />
    <circle cx="8" cy="5" r="2.7" fill={gold} />
    <circle cx="16" cy="12" r="2.7" fill={mint} />
    <circle cx="6" cy="19" r="2.7" fill={lilac} />
  </>,
);

export const Settings2Icon = icon(
  <>
    <path d="M2 7h20M2 17h20" strokeWidth={2.4} />
    <circle cx="16" cy="7" r="3.6" fill={lilac} />
    <circle cx="8" cy="17" r="3.6" fill={gold} />
  </>,
);

export const SettingsIcon = icon(
  <>
    <path
      d="M10 2h4l.5 2.6 1.1.5 2.3-1.5 2.5 2.5-1.5 2.3.5 1.1L22 10v4l-2.6.5-.5 1.1 1.5 2.3-2.5 2.5-2.3-1.5-1.1.5L14 22h-4l-.5-2.6-1.1-.5-2.3 1.5-2.5-2.5 1.5-2.3-.5-1.1L2 14v-4l2.6-.5.5-1.1-1.5-2.3 2.5-2.5 2.3 1.5 1.1-.5Z"
      fill={lilac}
    />
    <circle cx="12" cy="12" r="3.5" fill={paper} />
  </>,
);
