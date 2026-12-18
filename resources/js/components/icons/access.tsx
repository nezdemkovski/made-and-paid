import { icon, gold, ink, lilac, mint, paper } from "./icon";

const closed = <path d="M7 11V8C7 .5 17 .5 17 8v3" strokeWidth={3} />;

const open = <path d="M7 11V7C7 1.5 14 1 16.4 4.5" strokeWidth={3} />;

const lock = <rect x="3.5" y="10" width="17" height="12" rx="2.4" fill={gold} />;

const hole = (
  <>
    <circle cx="12" cy="15" r="2.2" fill={ink} stroke="none" />
    <path d="M12 15v3" strokeWidth={2.4} />
  </>
);

export const KeyIcon = icon(
  <>
    <path d="M13 13C20 16 25 6 19 3 14-.2 8 4 10 10L2 18v4h5v-3h3v-3h3Z" fill={gold} />
    <circle cx="16.8" cy="7.5" r="1.8" fill={paper} />
  </>,
);

export const KeyRoundIcon = icon(
  <>
    <path d="M13.5 14.5A6.5 6.5 0 1 0 9.5 10.5l-7 7v4h5v-3h3v-3h2Z" fill={gold} />
    <circle cx="16.6" cy="7.3" r="1.7" fill={paper} />
  </>,
);

export const KeySquareIcon = icon(
  <>
    <path d="M12 2h8q2 0 2 2v8q0 2-2 2h-7l-3 3H7v3l-2 2H2v-5l8-8V4q0-2 2-2Z" fill={lilac} />
    <circle cx="16.5" cy="7.5" r="2" fill={paper} />
  </>,
);

export const LockIcon = icon(
  <>
    {closed}
    {lock}
  </>,
);

export const LockOpenIcon = icon(
  <>
    {open}
    {lock}
  </>,
);

export const LockKeyholeIcon = icon(
  <>
    {closed}
    {lock}
    {hole}
  </>,
);

export const LockKeyholeOpenIcon = icon(
  <>
    {open}
    {lock}
    {hole}
  </>,
);

export const LogInIcon = icon(
  <>
    <path d="M11 3h10v18H11Z" fill={mint} />
    <path d="M2 10h7V6l7 6-7 6v-4H2Z" fill={paper} />
  </>,
);

export const LogOutIcon = icon(
  <>
    <path d="M12 3H3v18h9Z" fill={lilac} />
    <path d="M9 10h6V6l7 6-7 6v-4H9Z" fill={paper} />
  </>,
);
