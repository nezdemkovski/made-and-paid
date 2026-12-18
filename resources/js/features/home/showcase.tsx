import { useTranslation } from "react-i18next";

import { GlobeIcon, ShieldCheckIcon, StampIcon, LandmarkIcon } from "@/components/icons";

const localTools = [
  ["tax", StampIcon],
  ["business", LandmarkIcon],
  ["eet", ShieldCheckIcon],
] as const;

const currencies = ["CZK", "EUR", "USD", "GBP", "PLN", "CHF"] as const;

function CzechFlag() {
  return (
    <svg
      className="country-flag"
      viewBox="0 0 300 240"
      fill="none"
      stroke="var(--ink)"
      strokeWidth="5"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d="M20 14V232" strokeWidth="9" />
      <path
        fill="var(--paper)"
        d="M22 30C80 5 130 55 190 30S260 10 285 30V105C260 85 250 80 190 105C130 130 80 80 22 105Z"
      />
      <path
        fill="var(--flag-red)"
        d="M22 105C80 80 130 130 190 105S260 85 285 105V180C260 160 250 155 190 180C130 205 80 155 22 180Z"
      />
      <path fill="var(--flag-blue)" d="M22 30L147 112L22 180Z" />
      <circle cx="20" cy="13" r="10" fill="var(--color-gold)" />
    </svg>
  );
}

export function Countries() {
  const { t } = useTranslation("home");
  return (
    <section
      id="countries"
      className="home-block bg-ink text-paper"
      aria-labelledby="countries-title"
    >
      <div className="home-wrap">
        <div className="country-spread">
          <div>
            <GlobeIcon className="mb-5 size-16" />
            <h2 id="countries-title" className="home-title">
              {t("countries.title")}
            </h2>
            <p className="home-description">{t("countries.text")}</p>
            <ul className="country-currencies" aria-hidden="true">
              {currencies.map((code) => (
                <li key={code}>{code}</li>
              ))}
            </ul>
          </div>
          <div className="country-card">
            <CzechFlag />
            <p className="country-first">{t("countries.first")}</p>
            <h3>{t("countries.cz")}</h3>
            <dl>
              {localTools.map(([key, Icon]) => (
                <div key={key}>
                  <dt>
                    <Icon />
                    {t(`countries.${key}.title`)}
                  </dt>
                  <dd>{t(`countries.${key}.text`)}</dd>
                </div>
              ))}
            </dl>
          </div>
        </div>
      </div>
    </section>
  );
}
