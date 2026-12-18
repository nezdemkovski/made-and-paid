import {
  AssistantIcon,
  StoreIcon,
  InvoiceIcon,
  CreditCardIcon,
  TagsIcon,
  KanbanIcon,
  WebhookIcon,
  CalculatorIcon,
  MailIcon,
  ContactIcon,
  LockKeyholeIcon,
} from "@/components/icons";
import { SettingsIllustration } from "@/types/settings";

const icons = {
  assistants: AssistantIcon,
  business: StoreIcon,
  documents: InvoiceIcon,
  payments: CreditCardIcon,
  workflow: TagsIcon,
  [SettingsIllustration.Pipeline]: KanbanIcon,
  integrations: WebhookIcon,
  tax: CalculatorIcon,
  mail: MailIcon,
  personal: ContactIcon,
  security: LockKeyholeIcon,
};

const illustrations = {
  assistants: (
    <>
      <g transform="rotate(-8 24 24)">
        <path
          d="M5 22 6 8l12 8h12l12-8 1 14a16 16 0 0 1-13 20H18A16 16 0 0 1 5 22Z"
          fill="currentColor"
          transform="translate(1 2)"
        />
        <path
          d="M5 22 6 8l12 8h12l12-8 1 14a16 16 0 0 1-13 20H18A16 16 0 0 1 5 22Z"
          fill="var(--color-mint)"
        />
        <path d="m10 15 3 2-3 1Zm28 0-3 2 3 1Z" fill="var(--color-peach)" strokeWidth="1.5" />
        <rect x="10" y="21" width="28" height="15" rx="7.5" fill="currentColor" />
        <path d="m16 27 3 2-3 2m12-2.5q2-4 4 0" stroke="var(--color-paper)" />
        <path d="M24 2q1 7 8 8-7 1-8 8-1-7-8-8 7-1 8-8Z" fill="var(--color-gold)" />
      </g>
    </>
  ),
  payments: (
    <>
      <g transform="rotate(-10 24 24)">
        <rect x="4" y="9" width="36" height="27" rx="4" fill="var(--color-mint)" />
        <path d="M4 16h36v5H4z" fill="currentColor" />
        <path d="M11 28h6m4 0h3" />
      </g>
      <circle cx="34" cy="33" r="10" fill="var(--color-gold)" />
      <path d="M32 29v8m5-8-4 4 4 4" />
    </>
  ),
  [SettingsIllustration.Pipeline]: (
    <>
      <rect x="5" y="9" width="41" height="33" rx="4" fill="currentColor" />
      <rect x="2" y="6" width="41" height="33" rx="4" fill="var(--color-paper)" />
      <path d="M2 14h41M16 14v25m13-25v25" />
      <path d="M7 10h4m10 0h3m10 0h4" />
      <rect x="5" y="18" width="8" height="6" rx="1" fill="var(--color-peach)" />
      <rect x="5" y="28" width="8" height="6" rx="1" fill="var(--color-lilac)" />
      <rect x="19" y="18" width="7" height="10" rx="1" fill="var(--color-gold)" />
      <circle cx="37" cy="31" r="9" fill="var(--color-mint)" />
      <path d="m33 31 3 3 5-6" />
    </>
  ),
  integrations: (
    <>
      <path d="M5 38c0-7 12-1 15-12M28 22c3-10 15-4 15-13" strokeWidth="4" />
      <g transform="rotate(36 24 24)">
        <path d="M14 6h20v7a10 10 0 0 1-20 0Z" fill="var(--color-gold)" />
        <path d="M14 42h20v-9H14zM14 33a10 8 0 0 1 20 0Z" fill="var(--color-mint)" />
        <path d="M20 6V1m8 5V1m-8 12v2m8-2v2" />
      </g>
    </>
  ),
  tax: (
    <>
      <g transform="rotate(10 24 24)">
        <rect x="10" y="5" width="30" height="40" rx="4" fill="currentColor" />
        <rect x="7" y="3" width="31" height="39" rx="4" fill="var(--color-lilac)" />
        <path d="M12 9h21v8H12Z" fill="var(--color-paper)" />
        <path d="M13 23h2m5 0h2m-9 6h2m5 0h2m-9 6h2m5 0h2" strokeWidth="3.5" />
        <rect x="27" y="22" width="6" height="14" rx="2" fill="var(--color-gold)" />
      </g>
    </>
  ),
  security: (
    <>
      <path d="M12 24V14a12 12 0 0 1 24 0v9h-6v-8a6 6 0 0 0-12 0v9Z" fill="var(--color-paper)" />
      <rect x="7" y="18" width="35" height="26" rx="5" fill="currentColor" />
      <rect x="5" y="17" width="34" height="25" rx="5" fill="var(--color-gold)" />
      <path d="M20 30a4 4 0 1 1 4 0l1 5h-6Z" fill="currentColor" />
      <path d="m39 9 4-4m-2 8h5" />
    </>
  ),
};

export function SettingsArt({
  group,
  large,
}:
  | { group: SettingsIllustration; large?: false }
  | { group: keyof typeof illustrations; large: true }) {
  if (!large) {
    const Icon = icons[group];
    return <Icon className="size-8 shrink-0" />;
  }
  return (
    <svg
      aria-hidden="true"
      viewBox="0 0 48 48"
      className="mx-auto size-24 -rotate-6 text-ink drop-shadow-md md:size-40"
      fill="none"
      stroke="currentColor"
      strokeWidth="2.3"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      {illustrations[group]}
    </svg>
  );
}
