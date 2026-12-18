import { icon, gold, mint, paper, peach } from "./icon";

const calendar = (
  <>
    <rect x="2" y="4" width="20" height="18" rx="2.5" fill={paper} />
    <path d="M2 7Q2 4 5 4h14q3 0 3 3v2H2Z" fill={peach} />
    <path d="M7 2v4m10-4v4" strokeWidth={2.4} />
  </>
);

export const CalendarIcon = icon(
  <>
    {calendar}
    <path d="M6 13h8m-8 4h3" />
  </>,
);

export const CalendarCheckIcon = icon(
  <>
    {calendar}
    <path d="M8 15l2.8 2.8 5-5.3" strokeWidth={2.4} />
  </>,
);

export const CalendarClockIcon = icon(
  <>
    {calendar}
    <path d="M6 13h2.5M6 17h1" />
    <circle cx="16.5" cy="16.8" r="5.2" fill={gold} />
    <path d="M16.5 14v2.8l2 1.2" />
  </>,
);

export const CalendarDaysIcon = icon(
  <>
    {calendar}
    <path d="M6.7 13h.4m4.7 0h.4m4.7 0h.4m-10.6 4.5h.4m4.7 0h.4m4.7 0h.4" strokeWidth={2.4} />
  </>,
);

export const CalendarRangeIcon = icon(
  <>
    {calendar}
    <rect x="5" y="12" width="14" height="6" rx="2" fill={mint} />
    <path d="M8.5 15h.2m6.6 0h.2" strokeWidth={2} />
  </>,
);
