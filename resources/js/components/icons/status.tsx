import { glyph, icon, gold, ink, lilac, mint, paper, peach, red } from "./icon";

export const CheckCircle2Icon = icon(
  <>
    <path d="M21.5 12C21.5 25 2 25 2 12.5c0-13 19.5-14 19.5-.5Z" fill={mint} />
    <path d="M6.7 12.3 10.4 16 17.5 8" strokeWidth={2.5} />
  </>,
);

export const CircleCheckIcon = icon(
  <>
    <circle cx="12" cy="12" r="10" fill={mint} />
    <path d="M6.5 12.2 8 11l2.9 2.8L16.7 8 18 9.2l-7.1 7.3Z" fill={ink} />
  </>,
);

export const CirclePlusIcon = icon(
  <>
    <circle cx="12" cy="12" r="10" fill={gold} />
    <path d="M7 12.2l10-.4M12.2 7l-.4 10" strokeWidth={2.8} />
  </>,
);

export const CircleAlertIcon = icon(
  <>
    <circle cx="12" cy="12" r="10" fill={peach} />
    <path d="M11 6h2l-.5 7h-1Z" fill={ink} />
    <circle cx="12" cy="17" r="1.5" fill={ink} stroke="none" />
  </>,
);

export const CircleXIcon = icon(
  <>
    <circle cx="12" cy="12" r="10" fill={peach} />
    <path d="M8 8l8 8m.2-8L8 16" strokeWidth={2.5} />
  </>,
);

export const CircleDashedIcon = glyph(
  <circle cx="12" cy="12" r="9" strokeDasharray="3.1 4" strokeWidth="2.3" />,
);

export const CircleEllipsisIcon = icon(
  <>
    <circle cx="12" cy="12" r="10" fill={paper} />
    <circle cx="6.8" cy="12.3" r="1.6" fill={ink} stroke="none" />
    <circle cx="12" cy="12" r="1.6" fill={ink} stroke="none" />
    <circle cx="17.2" cy="11.7" r="1.6" fill={ink} stroke="none" />
  </>,
);

export const CircleHelpIcon = icon(
  <>
    <circle cx="12" cy="12" r="10" fill={lilac} />
    <path d="M8.7 9a3.3 3.3 0 1 1 5 2.7Q12 12.5 12 14" strokeWidth={2.3} />
    <circle cx="12" cy="17.4" r="1.4" fill={ink} stroke="none" />
  </>,
);

export const InfoIcon = icon(
  <>
    <circle cx="12" cy="12" r="10" fill={lilac} />
    <circle cx="12.3" cy="7" r="1.65" fill={ink} stroke="none" />
    <path d="M10 11h2.4l-.6 6M9.5 17h5" strokeWidth={2.3} />
  </>,
);

export const BanIcon = icon(
  <>
    <circle cx="12" cy="12" r="9.8" fill={paper} />
    <path d="M3.9 6.2 6.7 3.6l13.5 14-2.6 2.7Z" fill={peach} />
  </>,
);

export const OctagonXIcon = icon(
  <>
    <path d="M8 2h8l6 6v8l-6 6H8l-6-6V8Z" fill={peach} />
    <path d="M8 8l8 8m0-8-8 8" strokeWidth={2.6} />
  </>,
);

export const TriangleAlertIcon = icon(
  <>
    <path d="M10.5 3.4q1.6-2.8 3.2 0l8.4 15q1 2.3-1.6 2.3l-17 .3q-2.6 0-1.5-2.6Z" fill={gold} />
    <path d="M11 9h2l-.5 5h-1Z" fill={ink} />
    <circle cx="12" cy="17.4" r="1.25" fill={ink} stroke="none" />
  </>,
);

export const StarIcon = icon(
  <>
    <path
      d="M12 1.6l3.2 6.8 7.2.6-5.2 5.3 1.1 7.5-6.4-3.7-6.8 3.5 1.5-7.4L1.5 9l7.2-.8Z"
      fill={gold}
    />
    <path d="M7 11l3-.2" strokeWidth={1.3} />
  </>,
);

export const HeartIcon = icon(
  <>
    <path
      d="M12 21C9 18 1.6 14 1.8 8.5 2 2 9 2 12 7c3.5-6.4 11-4 10.3 2C21.8 14 16.3 18.3 12 21Z"
      fill={peach}
    />
    <path d="M4.5 10Q4 6 8 6q-2 2-3.5 4Z" fill={paper} stroke="none" />
  </>,
);

export const BellIcon = icon(
  <>
    <circle cx="12.8" cy="19" r="3.2" fill={gold} />
    <path
      d="M3 18c-1-2 1.7-2 1.2-8Q4 4 11 3.8q6.6-.6 7.5 6.2c.4 4 3.7 4.2 2.8 6.2Q17 19 3 18Z"
      fill={gold}
    />
    <path d="M10.7 3.4l-.2-1.8M7.4 10Q7 8 9 7" />
    <circle cx="18.5" cy="5.8" r="3.4" fill={red} />
  </>,
);

export const ClockIcon = icon(
  <>
    <circle cx="12" cy="12" r="10" fill={gold} />
    <circle cx="12" cy="12" r="7" fill={paper} />
    <path d="M12 7.5v5l3 2" strokeWidth={1.9} />
  </>,
);

export const Clock3Icon = icon(
  <>
    <circle cx="12" cy="12" r="10" fill={mint} />
    <circle cx="12" cy="12" r="7" fill={paper} />
    <path d="M12 7.6v4.6l4.4-.2" strokeWidth={2} />
  </>,
);

export const AlarmClockIcon = icon(
  <>
    <path d="M2 8q-1-6 5-6l2 2-6 6Zm20 0q1-6-5-6l-2 2 6 6Z" fill={peach} />
    <path d="M7 19l-2 3m12-3 2 3" strokeWidth={2.4} />
    <circle cx="12" cy="13" r="8.5" fill={gold} />
    <circle cx="12" cy="13" r="6" fill={paper} />
    <path d="M12 9v4l3 1.5" />
  </>,
);

export const HourglassIcon = icon(
  <>
    <path d="M5 4h14c0 5-5 7-5 8s5 2 5 8H5c0-6 5-7 5-8S5 9 5 4Z" fill={paper} />
    <path d="M8 6h8l-4 4Zm0 13 4-4 4 4Z" fill={peach} stroke="none" />
    <path d="M4 2h16v3H4ZM4 19h16v3H4Z" fill={gold} />
  </>,
);

export const HistoryIcon = icon(
  <>
    <path d="M5 7a9.5 9.5 0 1 1-1 9L7 15a6.3 6.3 0 1 0 1-6l3 2-9 .7L2.7 3Z" fill={lilac} />
    <circle cx="13.3" cy="12.9" r="6.6" fill={paper} />
    <path d="M13 9v4l3 1.5" />
  </>,
);

export const EyeIcon = icon(
  <>
    <path d="M2 12Q12-2 22 12 12 26 2 12Z" fill={paper} />
    <circle cx="12" cy="12" r="4.6" fill={mint} />
    <circle cx="12" cy="12" r="1.6" fill={ink} />
    <circle cx="13.6" cy="10.4" r="1.1" fill={paper} stroke="none" />
  </>,
);

export const EyeOffIcon = icon(
  <>
    <path d="M2 12Q12-2 22 12 12 26 2 12Z" fill={paper} />
    <circle cx="12" cy="12" r="4.6" fill={lilac} />
    <path d="M3.5 2 22 20.5 20.5 22 2 3.5Z" fill={peach} />
  </>,
);

export const ShieldCheckIcon = icon(
  <>
    <path d="M12 1.8Q8 5 3 5.5C3 14 4 18 12 22.3 20 18 21 13 21 5.5Q16 5 12 1.8Z" fill={mint} />
    <path d="M7.5 12.2l3.1 3.3 6-7" strokeWidth={2.4} />
  </>,
);

export const ShieldOffIcon = icon(
  <>
    <path d="M12 1.8Q8 5 3 5.5C3 14 4 18 12 22.3 20 18 21 13 21 5.5Q16 5 12 1.8Z" fill={paper} />
    <path d="M3 2l19 18-2 2L1.8 4Z" fill={peach} />
  </>,
);
