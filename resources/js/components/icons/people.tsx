import { icon, gold, lilac, mint, paper, peach } from "./icon";

const smallBust = (
  <>
    <circle cx="9.5" cy="7.3" r="4.3" fill={paper} />
    <path d="M2 21q.4-8 7.5-8 6.5 0 7.5 7.7Z" fill={mint} />
  </>
);

export const UserIcon = icon(
  <>
    <circle cx="12" cy="7" r="4.7" fill={peach} />
    <path d="M3.5 21.5q.4-8.3 8.5-8.3t8.5 8.3Z" fill={mint} />
  </>,
);

export const UserPlusIcon = icon(
  <>
    {smallBust}
    <path d="M18.5 8v6.5m-3.25-3.25h6.5" stroke={paper} strokeWidth={4.7} />
    <path d="M18.5 8v6.5m-3.25-3.25h6.5" strokeWidth={2.4} />
  </>,
);

export const UserRoundIcon = icon(
  <>
    <circle cx="12" cy="7" r="4.7" fill={paper} />
    <path d="M3.5 21q0-7.7 8.5-7.7 8 0 8.6 7.2Z" fill={lilac} />
  </>,
);

export const UserRoundClockIcon = icon(
  <>
    {smallBust}
    <circle cx="17.5" cy="16.8" r="5.2" fill={gold} />
    <path d="M17.5 14v3l2 1" />
  </>,
);

export const UsersIcon = icon(
  <>
    <path d="M13 5a4 4 0 1 1 0 6ZM12 14q10-3 10 6h-7Z" fill={peach} />
    {smallBust}
  </>,
);

export const CircleUserIcon = icon(
  <>
    <circle cx="12" cy="12" r="10.1" fill={lilac} />
    <circle cx="12" cy="9.5" r="3.8" fill={paper} />
    <path d="M4.8 19q1.6-5.3 7.2-5.3t7.2 5.3Q12 25 4.8 19Z" fill={mint} />
  </>,
);

export const ContactIcon = icon(
  <>
    <rect x="2" y="4" width="20" height="16" rx="2" fill={paper} />
    <circle cx="8.5" cy="10" r="2.3" fill={peach} />
    <path d="M5 16q.5-3.4 3.5-3.4T12 16Z" fill={lilac} />
    <path d="M15 9h4m-4 4h3" />
  </>,
);

export const ContactRoundIcon = icon(
  <>
    <rect x="4" y="2" width="17" height="20" rx="2" fill={gold} />
    <path d="M2 7h4m-4 5h4m-4 5h4" strokeWidth={2} />
    <circle cx="13" cy="9" r="2.8" fill={paper} />
    <path d="M8.7 17.5q0-5.5 4.3-5.5t4.5 5Z" fill={paper} />
  </>,
);

export const HandshakeIcon = icon(
  <>
    <path d="M2 8l4-4 4 2-5 9Z" fill={gold} />
    <path d="M5 15l4-9h5l5 8-5.5 5.5q-1.2 1.2-2.5 0Z" fill={paper} />
    <path d="M22 10l-4-6-6 1-4 4q1.5 3 4 1l1-.8 5.5 5.3Z" fill={peach} />
    <path d="M12 15.5l2.5 2.5m0-5 2.5 2.5" />
  </>,
);

export const BriefcaseBusinessIcon = icon(
  <>
    <path d="M8.5 7V3h7v4" strokeWidth={2} />
    <rect x="2" y="6" width="20" height="15" rx="2.5" fill={peach} />
    <path d="M2 8q0-2 2-2h16q2 0 2 2v4l-10 2-10-2Z" fill={gold} />
    <rect x="10" y="12" width="4" height="4" rx="1" fill={paper} />
  </>,
);

export const BuildingIcon = icon(
  <>
    <path d="M4.5 22V3l15-1v20Z" fill={paper} />
    <path d="M9.5 22v-6h5v6Z" fill={lilac} />
    <path d="M8.5 7h1m5-.3h1m-7 5h1m5-.3h1M2 22h20" strokeWidth={2} />
  </>,
);

export const Building2Icon = icon(
  <>
    <path d="M2 21V10l8-2v13Z" fill={lilac} />
    <path d="M9 21V2l12 3v16Z" fill={paper} />
    <path d="M13 8h.6m3.3.8h.6m-4.5 3.5h.6m3.3.5h.6M5.5 14v2M2 21h20" strokeWidth={2} />
    <path d="M13 21v-4h4v4" fill={peach} />
  </>,
);

export const StoreIcon = icon(
  <>
    <rect x="3.5" y="7" width="17" height="14.5" rx="1" fill={paper} />
    <path d="M7 21.5V14h5v7.5Z" fill={mint} />
    <path d="M15.5 15h2" />
    <path d="M2 8l2.5-5h15L22 8q0 6-5 2-2 3.5-5 0-3 3.5-5 0-5 4-5-2Z" fill={peach} />
    <path d="M7 10l1-7h4v7q-3 3.5-5 0Zm10 0-1-7h3.5L22 8q0 6-5 2Z" fill={paper} />
  </>,
);

export const ShoppingCartIcon = icon(
  <>
    <path d="M5 6l17-.7-2.6 9.1-12 .6Z" fill={gold} />
    <path d="M1.5 3H4l4 15h11" strokeWidth={2} />
    <circle cx="9.5" cy="20" r="1.8" fill={paper} />
    <circle cx="18" cy="20" r="1.8" fill={paper} />
    <path d="M11 9l.3 2.5M16 9l-.5 2" />
  </>,
);

export const TruckIcon = icon(
  <>
    <path d="M2 17V4h12v13Z" fill={mint} />
    <path d="M14 8h5l3 5v4h-8Z" fill={peach} />
    <circle cx="6" cy="18" r="2.6" fill={paper} />
    <circle cx="18" cy="18" r="2.6" fill={paper} />
    <path d="M17 9v4h4M2 8h5m-5 4h3" />
  </>,
);

export const BoxIcon = icon(
  <>
    <path d="M2 6.5 12 2l10 4.5v11L12 22 2 17.5Z" fill={gold} />
    <path d="M12 11 22 6.5v11L12 22Z" fill={peach} />
    <path d="M2 6.5 12 11" />
    <path d="M6 5l9.8 4.4v4l2.8-1.3v-4L9 3.5Z" fill={paper} />
  </>,
);

export const PackageSearchIcon = icon(
  <>
    <path d="M2 6l9-4 9 4v8l-9 7-9-5Z" fill={gold} />
    <path d="M2 6l9 4 9-4M11 10v10M7 4l8.5 3.5" />
    <path d="M18 18l3.5 3.5" strokeWidth={3} />
    <circle cx="15.8" cy="15.3" r="4.8" fill={paper} />
    <path d="M13.5 15q.1-1.4 1.5-1.8" />
  </>,
);
