import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";

import {
  ArrowDownLeftIcon,
  ArrowUpRightIcon,
  BellIcon,
  BoxIcon,
  Building2Icon,
  CalendarIcon,
  CheckCircle2Icon,
  FileSignatureIcon,
  FolderExportIcon,
  GlobeIcon,
  InboxIcon,
  LandmarkIcon,
  LayoutDashboardIcon,
  MailIcon,
  RepeatIcon,
  UsersIcon,
  WalletIcon,
} from "@/components/icons";
import { price } from "./price";
import receipt from "@/components/layout/receipt.svg";

const looks = ["sheet-noir", "sheet-band", "sheet-plain"] as const;

function Invoices() {
  const { t } = useTranslation("home");
  return (
    <div className="poster-sheets" aria-hidden="true">
      {looks.map((look) => (
        <div key={look} className={look}>
          <div className="flex items-center justify-between">
            <img src={receipt} alt="" />
            {t("demo.invoice.document")}
          </div>
          <b className="truncate">Studio North</b>
          <i />
          <i />
          <i />
          <strong>{price(2400)}</strong>
        </div>
      ))}
      <span>{t("hero.paid")}</span>
    </div>
  );
}

const flows = [
  ["in", 5200, ArrowDownLeftIcon],
  ["out", 1640, ArrowUpRightIcon],
] as const;

function Report() {
  const { t } = useTranslation("home");
  return (
    <div className="poster-ledger" aria-hidden="true">
      <ul>
        {flows.map(([name, amount, Icon]) => (
          <li key={name} data-flow={name}>
            <Icon />
            {t(`features.reports.${name}`)}
            <b>{price(amount)}</b>
          </li>
        ))}
      </ul>
      <span>{t("features.reports.left")}</span>
      <strong>{price(3560)}</strong>
    </div>
  );
}

const extras = [
  ["estimates", FileSignatureIcon],
  ["contacts", UsersIcon],
  ["inventory", BoxIcon],
  ["exports", FolderExportIcon],
  ["currency", GlobeIcon],
  ["dashboard", LayoutDashboardIcon],
  ["companies", Building2Icon],
] as const;

type Topic = "invoices" | "reports" | "bank" | "reminders" | "inbox" | "recurring";

function Tile({
  topic,
  className,
  children,
}: {
  topic: Topic;
  className: string;
  children: ReactNode;
}) {
  const { t } = useTranslation("home");
  return (
    <li className={className}>
      <b>{t(`features.${topic}.label`)}</b>
      <h3>{t(`features.${topic}.text`)}</h3>
      {children}
    </li>
  );
}

export function FeaturePoster() {
  const { t } = useTranslation("home");
  return (
    <section id="features" className="home-wrap home-block" aria-labelledby="features-title">
      <h2 className="home-title text-center" id="features-title">
        {t("features.title")}
      </h2>
      <ul className="feature-poster">
        <Tile topic="invoices" className="poster-invoices bg-gold">
          <Invoices />
        </Tile>
        <Tile topic="reports" className="poster-reports bg-lilac">
          <Report />
        </Tile>
        <Tile topic="bank" className="bg-mint">
          <div className="poster-icons">
            <LandmarkIcon />
            <CheckCircle2Icon />
            <WalletIcon />
          </div>
        </Tile>
        <Tile topic="reminders" className="bg-peach">
          <div className="poster-icons">
            <MailIcon />
            <BellIcon />
          </div>
        </Tile>
        <Tile topic="inbox" className="bg-paper">
          <div className="poster-icons">
            <InboxIcon />
          </div>
        </Tile>
        <Tile topic="recurring" className="poster-recurring bg-gold">
          <div className="poster-icons">
            <CalendarIcon />
            <RepeatIcon />
          </div>
        </Tile>
        <li className="poster-more bg-ink text-paper">
          <b>{t("features.more")}</b>
          <ul>
            {extras.map(([name, Icon]) => (
              <li key={name}>
                <Icon />
                {t(`features.${name}`)}
              </li>
            ))}
          </ul>
        </li>
      </ul>
    </section>
  );
}
