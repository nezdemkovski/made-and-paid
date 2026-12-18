import { useState } from "react";
import { Trans, useTranslation } from "react-i18next";

import { AssistantIcon, CheckIcon, PrinterIcon, RepeatIcon, TruckIcon } from "@/components/icons";
import receipt from "@/components/layout/receipt.svg";
import { price } from "./price";
import { Press } from "./illustration";
import { Poster } from "./studio-art";

function Inventory() {
  const { t } = useTranslation("home");
  return (
    <div className="story-stock">
      <div>
        <b>Night Run</b>
        <div>
          <strong>150</strong> {t("story.stock")}
        </div>
        <div className="stock-level">
          <i />
        </div>
      </div>
      <div className="story-posters">
        <Poster />
        <Poster />
        <Poster />
      </div>
    </div>
  );
}

function Draft() {
  const { t } = useTranslation("home");
  return (
    <div className="story-draft">
      <div>
        <b>Studio North</b>
        <span>{t("story.draft")}</span>
      </div>
      {t("story.due")}
      <div>
        <Poster />
        <b>Night Run</b>
        <span>120 × {price(20)}</span>
        <b>{price(2400)}</b>
      </div>
      <div>
        {t("story.total")}
        <strong>{price(2400)}</strong>
      </div>
    </div>
  );
}

function Paid() {
  const { t } = useTranslation("home");
  return (
    <div className="story-paid">
      <div>
        <strong>{t("story.paid")}</strong>Studio North
        <br />
        {t("demo.invoice.document")} #0042
      </div>
      <Press />
    </div>
  );
}

const costs = [
  ["printing", PrinterIcon, 750],
  ["rent", RepeatIcon, 300],
  ["shipping", TruckIcon, 150],
] as const;

function Expenses() {
  const { t } = useTranslation("home");
  return (
    <div className="story-expenses">
      {costs.map(([label, Icon, amount]) => (
        <div key={label}>
          <b>
            <Icon />
            {t(`story.${label}`)}
          </b>
          <strong>{price(amount)}</strong>
        </div>
      ))}
      <p>
        {t("story.out")}
        <b>{price(1200)}</b>
      </p>
    </div>
  );
}

function CashFlow() {
  const { t } = useTranslation("home");
  return (
    <div className="story-flow">
      <div>
        <b>{t("story.flow")}</b>
        <strong>+{price(5200)}</strong>
        {t("story.balance")}
      </div>
      <div aria-hidden="true">
        {[36, 48, 42, 78, 59, 100].map((h, index) => (
          <i
            key={h}
            style={{ "--bar-height": `${h}%`, "--bar-index": index } as React.CSSProperties}
          />
        ))}
      </div>
    </div>
  );
}

const topics = [
  ["stock", Inventory, "list_inventory_items"],
  ["draft", Draft, "save_invoice_draft"],
  ["paid", Paid, "record_invoice_payment"],
  ["expenses", Expenses, "list_expenses"],
  ["cash", CashFlow, "get_financial_summary"],
] as const;

const points = ["access", "approval", "optional"] as const;

function Turn({ index, active }: { index: number; active: boolean }) {
  const { t } = useTranslation("home");
  const [id, Card, tool] = topics[index];
  const turn = t(`chat.${id}`, { returnObjects: true });
  return (
    <div
      id={`assistant-answer-${id}`}
      className="story-turn"
      role="tabpanel"
      aria-labelledby={`assistant-${id}`}
      data-active={active ? "" : undefined}
      inert={!active}
    >
      <p className="story-question">{turn.question}</p>
      <div className="story-reply">
        <div className="story-bot">
          <AssistantIcon />
        </div>
        <div className="story-result">
          <div className="story-tool">
            <img src={receipt} alt="" />
            Made &amp; Paid
            <code>{tool}</code>
          </div>
          <p>
            <Trans ns="home" i18nKey={`chat.${id}.reply`} components={{ b: <b /> }} />
          </p>
          <div className="story-card" data-shown={active ? "" : undefined}>
            <Card />
          </div>
          {"result" in turn && <p>{turn.result}</p>}
        </div>
      </div>
    </div>
  );
}

export function Assistant() {
  const { t } = useTranslation("home");
  const [selected, setSelected] = useState(0);
  return (
    <section id="ai" className="assistant" aria-labelledby="assistant-title">
      <div className="home-wrap assistant-spread">
        <div>
          <AssistantIcon className="mb-5 size-16" />
          <h2 id="assistant-title" className="home-title">
            {t("assistant.title")}
          </h2>
          <p className="home-description">{t("assistant.text")}</p>
          <ul className="assistant-points">
            {points.map((point) => (
              <li key={point}>
                <CheckIcon />
                {t(`assistant.${point}`)}
              </li>
            ))}
          </ul>
        </div>
        <div className="assistant-window">
          <div className="studio-head">
            <h3>
              {t("story.title")}
              <small>
                <img src={receipt} alt="" />
                {t("story.connected")}
              </small>
            </h3>
          </div>
          <div className="assistant-topics" role="tablist" aria-label={t("assistant.try")}>
            {topics.map(([topic], index) => (
              <button
                key={topic}
                type="button"
                role="tab"
                id={`assistant-${topic}`}
                aria-selected={index === selected}
                aria-controls={`assistant-answer-${topic}`}
                onClick={() => setSelected(index)}
              >
                {t(`assistant.topics.${topic}`)}
              </button>
            ))}
          </div>
          <div className="assistant-answers">
            {topics.map(([topic], index) => (
              <Turn key={topic} index={index} active={index === selected} />
            ))}
          </div>
        </div>
      </div>
    </section>
  );
}
