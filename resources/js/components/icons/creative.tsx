import { icon, gold, lilac, mint, paper, peach, red } from "./icon";

export const PencilIcon = icon(
  <>
    <path d="M3.4 15.5 2 22l6.5-1.4 13-13q2-2-3-5-1-.8-2.2.3Z" fill={paper} />
    <path d="M3.4 15.5l10.5-10.4 5 5.1L8.5 20.6Z" fill={gold} />
    <path d="M14 5l2.4-2.4q1.6-1.5 4.2 1t1 4L19 10Z" fill={peach} />
    <path d="M3 19l2 2" />
  </>,
);

export const PenToolIcon = icon(
  <>
    <path d="M2 22 5 8l9-3 5 5-3 9Z" fill={lilac} />
    <path d="M12 5l4-3 6 6-3 4Z" fill={gold} />
    <circle cx="11" cy="13" r="2.3" fill={paper} />
    <path d="M9 15l-7 7" />
  </>,
);

export const PipetteIcon = icon(
  <>
    <path d="M3 17 14 6l4 4L7 21l-5 1Z" fill={paper} />
    <path d="M10.5 6.5l2-2 2 1.5 3-3a2.5 2.5 0 0 1 3.5 3.5l-3 3 1.5 2-2 2Z" fill={lilac} />
    <path d="M3 17l5-5 4 4-5 5-5 1Z" fill={mint} />
  </>,
);

export const ImagePlusIcon = icon(
  <>
    <rect x="2" y="4" width="18" height="17" rx="2" fill={paper} />
    <circle cx="7.4" cy="9" r="2" fill={gold} />
    <path d="M2 18l5-4 3.5 2 5-6 4.5 6v3q0 2-2 2H4q-2 0-2-2Z" fill={mint} />
    <path d="M17.5 2.8v7m-3.5-3.5h7" stroke={paper} strokeWidth={5} />
    <path d="M17.5 2.8v7m-3.5-3.5h7" strokeWidth={2.3} />
  </>,
);

export const PaletteIcon = icon(
  <>
    <path d="M12 2C-.7 2-2 18 10 22q6 1 4-4c-1.5-4 3-2 5-3 6-2 3-13-7-13Z" fill={paper} />
    <circle cx="7" cy="10" r="2.3" fill={mint} stroke="none" />
    <circle cx="12" cy="6.8" r="2.3" fill={red} stroke="none" />
    <circle cx="17.4" cy="9.5" r="2.3" fill={gold} stroke="none" />
    <circle cx="8.5" cy="16" r="2.3" fill={lilac} stroke="none" />
  </>,
);
