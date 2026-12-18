import { glyph, icon, gold, ink, lilac, mint, paper, peach } from "./icon";

export const BadgePercentIcon = icon(
  <>
    <path
      d="M12 2l3.3 2.2 4 .5.6 4L22 12l-2.2 3.3-.5 4-4 .6L12 22l-3.3-2.2-4-.5-.6-4L2 12l2.2-3.3.5-4 4-.6Z"
      fill={gold}
    />
    <path d="M15.7 8.3l-7.5 7.6" strokeWidth={2} />
    <circle cx="8.6" cy="8.5" r="1.6" fill={ink} stroke="none" />
    <circle cx="15.4" cy="15.4" r="1.6" fill={ink} stroke="none" />
  </>,
);

export const PercentIcon = icon(
  <>
    <circle cx="6" cy="6.3" r="3.6" fill={gold} />
    <circle cx="18" cy="17.8" r="3.6" fill={mint} />
    <path d="M19 3 5 21" strokeWidth={2.5} />
  </>,
);

export const BanknoteIcon = icon(
  <>
    <path d="M3 6l18 1-.5 13L2 19Z" fill={gold} />
    <path d="M2 5.2 21 3l1 13L3 18Z" fill={mint} />
    <circle cx="12" cy="10.6" r="3.8" fill={paper} />
    <path d="M5.4 11.4l.8-.1m11.6-1.6.9-.2" />
  </>,
);

export const CoinsIcon = icon(
  <>
    <circle cx="9" cy="9" r="7" fill={mint} />
    <path d="M6 9a3 3 0 0 1 3-3" stroke={paper} strokeWidth={2} />
    <circle cx="15" cy="15" r="7" fill={gold} />
    <circle cx="15" cy="15" r="3.2" fill={paper} />
  </>,
);

export const HandCoinsIcon = icon(
  <>
    <path d="M5 4l14-2 1 9-14 2Z" fill={mint} />
    <circle cx="12.6" cy="7.6" r="2.5" fill={paper} />
    <path d="M6 16q3-4 9-2 2 1 0 3l5-3c2-1 3 1 1 3l-7 5-9-2Z" fill={gold} />
    <path d="M11 17h4" />
    <path d="M2 14h4v8H2Z" fill={lilac} />
  </>,
);

export const CreditCardIcon = icon(
  <>
    <path d="M2 6.5 19 3.5q1.5-.2 1.7 1.5L22 17.5 3.5 21Z" fill={`var(--card-color, ${peach})`} />
    <path d="M2.3 10 21 6.7l.2 1.7-18.7 3.3Z" fill={ink} />
    <path d="M6.5 16l5-.9" />
    <circle cx="18" cy="13.8" r="1.7" fill={paper} />
  </>,
);

export const WalletIcon = icon(
  <>
    <path d="M3 8l15-6 2 12L4 18Z" fill={gold} />
    <rect x="2" y="7" width="19" height="14" rx="2" fill={peach} />
    <rect x="13" y="11" width="9" height="6" rx="2" fill={paper} />
    <circle cx="16.3" cy="14" r="1.1" fill={ink} stroke="none" />
  </>,
);

export const WalletCardsIcon = icon(
  <>
    <path d="M3 9l2-7 15 3-2 5Z" fill={lilac} />
    <path d="M4 11l-1-5 14-1 1 8Z" fill={mint} />
    <path d="M2 9h20l-1 12H3Z" fill={gold} />
    <path d="M2 9h20l-3 5H5Z" fill={paper} />
    <circle cx="12" cy="14.5" r="1.2" fill={ink} />
  </>,
);

export const CalculatorIcon = icon(
  <>
    <rect x="5" y="3" width="16" height="19" rx="2" fill={ink} />
    <rect x="3" y="2" width="16.5" height="19" rx="2" fill={lilac} />
    <path d="M6 5h10.5v4H6Z" fill={paper} />
    <path d="M7 12.6h.1m4.2 0h.1M7 17h.1m4.2 0h.1" strokeWidth={2.4} />
    <rect x="14.5" y="12" width="2.8" height="6" rx="1" fill={gold} />
  </>,
);

export const PiggyBankIcon = icon(
  <>
    <path
      d="M6 7Q10 4 15 7l4-3v5l3 2v5h-3l-2 2-.3 3h-3l-.5-2H8l-.4 2H5l-.5-3C1 15 1 10 6 7Z"
      fill={peach}
    />
    <path d="M8.5 9h4M3 11Q1 10 2 8" />
    <circle cx="16.8" cy="11.9" r="1.2" fill={ink} stroke="none" />
  </>,
);

export const LandmarkIcon = icon(
  <>
    <path d="M4 9h16v11H4Z" fill={paper} />
    <path d="M1.5 9 12 2l10.5 7v1H1.5ZM3 19h18l1 3H2Z" fill={mint} />
    <path d="M7.6 10v9M12 10v9m4.5-9v9" strokeWidth={2.2} />
    <circle cx="12" cy="6.7" r="1.25" fill={ink} stroke="none" />
  </>,
);

export const ScaleIcon = icon(
  <>
    <path d="M12 3v17M3 7l18-2M6 7l-4 8m4-8 4 8m8-9-4 8m4-8 4 8" />
    <path d="M2 15h8q-4 7-8 0Z" fill={gold} />
    <path d="M14 14h8q-4 7-8 0Z" fill={mint} />
    <circle cx="12" cy="5.7" r="2" fill={paper} />
    <path d="M7 21h10" strokeWidth={2.3} />
  </>,
);

export const BarChart3Icon = icon(
  <>
    <path d="M2.2 12.5h4.5V21H2Z" fill={lilac} />
    <path d="M9.6 9h4.6v12H9.6Z" fill={mint} />
    <path d="M17 5.5h4.6V21H17Z" fill={gold} />
    <path d="M2 8l6-5 4 2 3-3" />
  </>,
);

export const ChartNoAxesColumnIcon = icon(
  <>
    <path d="M3 13l4-.3V21H3Z" fill={mint} />
    <path d="M10 3l4-.4.4 18.4H10Z" fill={gold} />
    <path d="M17 9l4-1v13h-4Z" fill={peach} />
  </>,
);

export const GoalIcon = icon(
  <>
    <path d="M5 22V2" fill={paper} />
    <path d="M5 3Q9 1 13 3t8 0l-2.8 5L21 13q-4 2-8 0t-8 0Z" fill={peach} />
    <path d="M9 7l4 1M2 22h7" />
  </>,
);

export const TargetIcon = icon(
  <>
    <circle cx="11" cy="13" r="9.4" fill={peach} />
    <circle cx="11" cy="13" r="5.9" fill={paper} />
    <circle cx="11" cy="13" r="2.1" fill={gold} />
    <path d="M11 13l8-8" strokeWidth={2} />
    <path d="M15 9l.3-4 3.4-3.4.7 3.1L22.5 5 19 8.6Z" fill={mint} />
  </>,
);

export const HashIcon = glyph(
  <path d="M9.5 3l-3 18M17.5 3l-3 18M3 9l18-.8M3 16l18-.8" strokeWidth={2.3} />,
);

export const TagIcon = icon(
  <>
    <path d="M2 3 12 2l10 10-10 10L2 12Z" fill={peach} />
    <circle cx="7.2" cy="7.2" r="2.1" fill={paper} />
    <path d="M10 16l6-6" />
  </>,
);

export const TagsIcon = icon(
  <>
    <path d="M6 2l8 .5 8.5 9.5-8 8-7-8Z" fill={gold} />
    <path d="M1.7 6l9-1 8 9-8.5 8-8.5-9Z" fill={lilac} />
    <circle cx="6.5" cy="9.6" r="1.8" fill={paper} />
    <path d="M9 17l4-4" />
  </>,
);
