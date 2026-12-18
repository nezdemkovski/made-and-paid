import { icon, gold, mint, peach, paper, lilac } from "./icon";

export const HouseIcon = icon(
  <>
    <path d="M2 10 12 2l10 8-2 2-.5 9h-15L4 12Z" fill={gold} />
    <path d="M9 21v-6a3 3 0 0 1 6 0v6Z" fill={paper} />
    <path d="M10 8h4" />
  </>,
);

export const InvoiceIcon = icon(
  <>
    <path d="M2 5 15 2l3 16-13 3Z" fill={peach} />
    <path d="M7 2.5 21 4l-1.5 17L6 19.5Z" fill={paper} />
    <path d="m10 7 7 .8m-7 3 4 .4" />
    <circle cx="17.5" cy="17.5" r="4.7" fill={gold} />
    <path d="m15.6 17.5 1.4 1.3 2.5-2.8" />
  </>,
);

export const ExpenseIcon = icon(
  <>
    <path d="M6 4h13a3 3 0 0 1 0 6h-5" fill={mint} />
    <path fill={paper} d="M19 4c-5 0-1 12-5 17l-3-2-3 2-3-2-3 2C5 15 1 4 7 4Z" />
    <path d="M7 9h5m-5 4h3" />
    <path fill={peach} d="M16 12h4v5h2l-4 5-4-5h2Z" />
  </>,
);

export const GemIcon = icon(
  <>
    <path d="m2 9 5-7 12 1 3 6-10 13Z" fill={gold} />
    <path d="M7 9l5-6 4 6Z" fill={paper} />
    <path d="M2 9h20M7 9l5 13 4-13" />
  </>,
);

export const FolderExportIcon = icon(
  <>
    <path d="M2 19V4l8-.5 2 3 8-.5v13Z" fill={lilac} />
    <path d="m2 20 2-10 18-1-3 11Z" fill={paper} />
    <path d="M8 17q0-3 6-3m-2-2 2 2-2 2" />
  </>,
);
