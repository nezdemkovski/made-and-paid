import { useTranslation } from "react-i18next";

import receipt from "@/components/layout/receipt.svg";
import { compact, lettering } from "./wordmark";

export function ReceiptMark() {
  return <img src={receipt} alt="" className="size-16 shrink-0" />;
}

export function Brand({ fullWidth = false }: { fullWidth?: boolean }) {
  const { t } = useTranslation();
  return (
    <svg
      role="img"
      aria-label={t("appName")}
      viewBox="0 0 5806 1080"
      className={fullWidth ? "w-full" : "h-auto w-32 text-foreground sm:w-44"}
    >
      <path d={lettering} fill="currentColor" />
      <g transform="translate(2692 31) scale(10.05)">
        <image
          href={receipt}
          x="-5"
          y="-4"
          width="108"
          height="108"
          className={fullWidth ? undefined : "hidden sm:block"}
        />
        {!fullWidth && (
          <path className="sm:hidden" d={compact} fill="var(--vermilion)" fillRule="evenodd" />
        )}
      </g>
    </svg>
  );
}
