import { glyph, icon, gold, lilac, mint, paper, peach } from "./icon";

export const CheckIcon = glyph(
  <path
    d="M2.8 12.2 5 10l5.2 4.5L19.6 4l1.9 1.8-11 13.9Z"
    fill="currentColor"
    strokeWidth={0.45}
  />,
);

export const MinusIcon = glyph(
  <path d="M3.7 11 20 10.4l.2 2.8L4 13.6Z" fill="currentColor" strokeWidth={0.45} />,
);

export const PlusIcon = glyph(
  <path
    d="M10.6 3.4h3l-.2 7 7-.3v3l-7 .2-.2 7.3-2.8-.1.2-7.1-7 .2.1-2.9 7-.2Z"
    fill="currentColor"
    strokeWidth={0.45}
  />,
);

export const XIcon = glyph(
  <path
    d="M5.4 3.8 12 10l6.6-6 1.9 2.1-6.5 6 6 6.4-2.1 1.8-6-6.1L5.2 20 3.5 18l6.4-6.1L3.5 6Z"
    fill="currentColor"
    strokeWidth={0.45}
  />,
);

export const ChevronDownIcon = glyph(
  <path d="M3 9.2 5.2 7l7 6.4 6.9-6.6L21 9l-8.8 9Z" fill="currentColor" strokeWidth={0.45} />,
);

export const ChevronLeftIcon = glyph(
  <path d="M14.7 3 17 5l-6.5 7.2 6.6 6.7-2 2.2-9-8.9Z" fill="currentColor" strokeWidth={0.45} />,
);

export const ChevronRightIcon = glyph(
  <path d="M9.2 3 7 5.1l6.6 6.9L7 19l2.2 2 8.9-9.2Z" fill="currentColor" strokeWidth={0.45} />,
);

export const EllipsisIcon = glyph(
  <>
    <circle cx="4.6" cy="12.3" r="2.4" fill="currentColor" stroke="none" />
    <circle cx="12.2" cy="11.9" r="2.4" fill="currentColor" stroke="none" />
    <circle cx="19.6" cy="11.6" r="2.4" fill="currentColor" stroke="none" />
  </>,
);

export const GripVerticalIcon = glyph(
  <path
    d="M6 4a2 2 0 1 0 4 0 2 2 0 1 0-4 0M6 12a2 2 0 1 0 4 0 2 2 0 1 0-4 0M6 20a2 2 0 1 0 4 0 2 2 0 1 0-4 0M14 4a2 2 0 1 0 4 0 2 2 0 1 0-4 0M14 12a2 2 0 1 0 4 0 2 2 0 1 0-4 0M14 20a2 2 0 1 0 4 0 2 2 0 1 0-4 0"
    fill="currentColor"
    stroke="none"
  />,
);

export const MenuIcon = icon(
  <>
    <path d="M2.5 4 21 3l.4 3.5-18.7.7Z" fill={gold} />
    <path d="M3 10.4 21 10v3.6l-18 .3Z" fill={paper} />
    <path d="M3 17h15l-.3 3.6L3 21Z" fill={peach} />
  </>,
);

export const PlayIcon = icon(
  <>
    <path d="M6 2.8Q6 1.6 8 3l13 8.7q1 .7-.5 1.7L6.8 21Q5 22 5 20Z" fill={mint} />
    <path d="M9 8v7" fill={paper} />
  </>,
);

export const PauseIcon = icon(
  <>
    <path d="M4 3.5 9.5 3 9 20.5 4 21Z" fill={gold} />
    <path d="M15 3h5l-.4 17.4-5.3.6Z" fill={peach} />
  </>,
);

export const Loader2Icon = icon(
  <>
    <path d="M21 12a9 9 0 1 1-10-9" stroke="currentColor" strokeWidth={3} />
    <circle cx="17.5" cy="4.8" r="2.7" fill={gold} />
  </>,
);

export const ArrowDownIcon = icon(<path d="M10 2h4l.4 11 5.9-1L12 22 3.5 12l6.4 1Z" fill={gold} />);

export const ArrowUpIcon = icon(<path d="M10 22h4l.4-11 6 .8L12 2l-8.5 9.8L10 11Z" fill={gold} />);

export const ArrowRightIcon = icon(
  <path d="M2.3 10.2 13 10l-.6-6 9.4 8-9.6 8 .8-6-10.7.4Z" fill={gold} />,
);

export const ArrowDownLeftIcon = icon(
  <path d="M18.1 3.2 21 6l-9.8 10 5.6 2L3 21 5.5 7 8 12.9Z" fill={mint} />,
);

export const ArrowDownRightIcon = icon(
  <path d="M3 6 6 3l10 10 2-5.6 3 13.5L7 19l5.8-2.9Z" fill={peach} />,
);

export const ArrowUpRightIcon = icon(
  <path d="M3 18 13 8l-5.9-2.5L21 3l-2.1 14-2.8-6L6 21Z" fill={peach} />,
);

export const ArrowLeftRightIcon = icon(
  <>
    <path d="M2 8 9 2v4l11-.5v4.1L9 10v3Z" fill={lilac} />
    <path d="M22 16l-7 6v-4l-11 .5v-4l11-.5v-3Z" fill={gold} />
  </>,
);

export const ArrowRightLeftIcon = icon(
  <>
    <path d="M22 8 15 2v4L4 5.5v4l11 .5v3Z" fill={mint} />
    <path d="M2 16l7 6v-4l11 .5v-4L9 14v-3Z" fill={peach} />
  </>,
);

export const ArrowDownToLineIcon = icon(
  <>
    <path d="M10 2h4l.3 7 5-.6-7.3 7.8-7.3-7.8 5 .6Z" fill={mint} />
    <path d="M3 19.2h18v2.6H3Z" fill={paper} />
  </>,
);

export const ArrowUpFromLineIcon = icon(
  <>
    <path d="M10 16.2h4l.3-7 5 .6L12 2 4.7 9.8l5-.6Z" fill={peach} />
    <path d="M3 19.2h18v2.6H3Z" fill={paper} />
  </>,
);

export const ExternalLinkIcon = icon(
  <>
    <path d="M10 5 3 6l-.6 15 16-.5.3-6.5H15v3L6 17.5 6.4 9H10Z" fill={paper} />
    <path d="M9 12.7 16 6l-4-1.6L22 2l-1.8 10-1.9-3.4-6.7 6.9Z" fill={gold} />
  </>,
);

export const Maximize2Icon = icon(
  <>
    <path d="M3 13v8h8l-2.6-2.7 3.2-3.2-2.8-2.7-3.3 3.3Z" fill={lilac} />
    <path d="M21 11V3h-8l2.6 2.7-3.2 3.2 2.8 2.7 3.3-3.3Z" fill={gold} />
  </>,
);

export const Minimize2Icon = icon(
  <>
    <path d="M2 14h8v8l-2.6-2.6L4.6 22 2 19.4l2.7-2.8Z" fill={lilac} />
    <path d="M22 10h-8V2l2.6 2.5L19.4 2 22 4.6l-2.7 2.8Z" fill={gold} />
  </>,
);
