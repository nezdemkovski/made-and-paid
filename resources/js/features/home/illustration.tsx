import { useRef, useState } from "react";
import { currencySign, localAmount, price } from "./price";
import { useTranslation } from "react-i18next";

import receipt from "@/components/layout/receipt.svg";

function Sheet() {
  const { t } = useTranslation("home");
  return (
    <g clipPath="url(#slot)">
      <g className="press-sheet">
        <path
          d="M143 283V55l18 -15 18 15 18 -15 18 15 18 -15 18 15 18 -15 18 15 18 -15 18 15 18 -15 18 15 18 -15 18 15 18 -15 18 15 18 -15 18 15 18 -15 18 15V283Z"
          fill="var(--paper)"
        />
        <g fill="var(--ink)" stroke="none" fontWeight="800">
          <text x="169" y="115" fontSize="46" letterSpacing="-2">
            {t("demo.invoice.document")}
          </text>
          <text x="478" y="111" textAnchor="end" fontSize="22">
            #0042
          </text>
          <path stroke="currentColor" d="M171 136H476" strokeWidth="3" strokeDasharray="9 10" />
          <text x="170" y="177" fontSize="29">
            Studio North
          </text>
          <text x="170" y="209" fontSize="23" fontWeight="600">
            {t("demo.item")}
          </text>
          <path d="M171 232H282M321 232H413" stroke="currentColor" strokeWidth="6" />
        </g>

        <g transform="rotate(-11 330 154)">
          <g className="press-seal">
            <rect x="162" y="113" width="330" height="87" rx="8" fill="var(--color-mint)" />
            <rect x="171" y="122" width="312" height="69" rx="4" strokeWidth="2" />
            <path d="M188 155L202 169L226 142" strokeWidth="9" />
            <text
              x="355"
              y="171"
              fill="var(--ink)"
              stroke="none"
              textAnchor="middle"
              fontSize="41"
              fontWeight="800"
              className="uppercase"
            >
              {t("hero.paid")}
            </text>
          </g>
        </g>
      </g>
    </g>
  );
}

const wideWheels = { start: 135, step: 76, gap: 14 };
const narrowWheels = { start: 116, step: 66, gap: 10 };

function Case() {
  const digits = [...String(localAmount(2400))];
  const wheels = digits.length > 4 ? narrowWheels : wideWheels;
  return (
    <>
      <path
        d="M110 515v40q0 11 13 11h64q11 0 11-11v-40M464 515v40q0 11 13 11h64q11 0 11-11v-40"
        fill="var(--ink)"
      />
      <path
        fill="var(--color-vermilion)"
        d="M69 345L91 256Q97 226 133 226H510Q544 226 550 249L574 343Z"
      />
      <path
        fill="var(--color-peach)"
        d="M92 302L102 261Q106 236 133 236H504Q524 236 529 249H151Q119 249 115 267L106 302Z"
        stroke="none"
      />
      <rect x="108" y="258" width="431" height="30" fill="var(--ink)" rx="15" />
      <clipPath id="slot">
        <path d="M115 0H531V272H115Z" />
      </clipPath>
      <rect x="64" y="308" width="518" height="235" rx="46" fill="var(--press-dark)" />
      <rect x="64" y="295" width="518" height="228" rx="46" fill="var(--vermilion)" />
      <path
        stroke="var(--color-peach)"
        strokeWidth="9"
        d="M79 356V337Q83 310 112 310H162M180 310H189"
      />
      <rect x="98" y="329" width="450" height="111" rx="20" fill="var(--color-peach)" />
      <rect x="98" y="323" width="450" height="111" rx="20" fill="var(--ink)" />
      <g clipPath="url(#wheels)">
        <clipPath id="wheels">
          <rect x="106" y="333" width="433" height="91" rx="13" />
        </clipPath>
        {digits.map((digit, index) => (
          <g
            key={index}
            transform={`translate(${wheels.start + index * wheels.step + (index >= digits.length - 3 ? wheels.gap : 0)} 335)`}
          >
            <g
              className="press-dial"
              style={{ "--delay": `${60 * index}ms` } as React.CSSProperties}
            >
              <rect width="63" height="87" rx="7" stroke="none" fill="var(--color-mint)" />
              <text
                x="31.5"
                y="68"
                fontSize="73"
                fontWeight="800"
                textAnchor="middle"
                stroke="none"
                fill="var(--ink)"
              >
                {digit}
              </text>
              <path d="M0 43H63" strokeWidth="2" opacity=".38" />
            </g>
          </g>
        ))}
      </g>
      <text
        x="498"
        y="393"
        fill="var(--paper)"
        stroke="none"
        fontSize="40"
        fontWeight="800"
        textAnchor="middle"
      >
        {currencySign()}
      </text>
      <g strokeWidth="4">
        <rect x="103" y="461" width="110" height="38" rx="18" fill="var(--press-dark)" />
        {[0, 1, 2].map((n) => (
          <circle key={n} cx={127 + 31 * n} cy="480" r="10" fill="var(--color-mint)" />
        ))}
        <image href={receipt} x="289" y="445" width="64" height="64" />
        <path
          strokeWidth="8"
          d="M431 468L423 492M451 468L443 492M471 468L463 492M491 468L483 492M511 468L503 492M531 468L523 492"
        />
      </g>
    </>
  );
}
function Handle() {
  return (
    <>
      <path d="M578 374H607Q642 374 642 409V440Q642 464 612 464H578Z" fill="var(--color-gold)" />
      <g className="press-handle">
        <g className="press-shaft">
          <path d="M592 408L592 196H619V408Z" fill="var(--paper)" />
          <path d="M610 218V395" strokeWidth="7" opacity=".29" />
        </g>
        <g className="press-knob">
          <circle cx="605" cy="195" r="52" fill="var(--color-gold)" />
          <path stroke="var(--paper)" strokeWidth="10" d="M574 191Q576 173 595 165" />
          <path d="M622 229L641 210M634 227L641 220" strokeWidth="3" />
        </g>
      </g>
      <circle cx="605" cy="413" r="31" fill="var(--color-gold)" />
      <circle cx="605" cy="413" r="14" fill="var(--paper)" />
      <path d="M598 422L612 404" />
    </>
  );
}

function Accents() {
  return (
    <>
      <path d="M75 143L47 109M85 120L79 95M58 159L21 151" strokeWidth="7" />
      <path
        fill="var(--color-gold)"
        d="M42 317Q44 353 74 357Q45 360 42 396Q38 360 10 357Q38 353 42 317Z"
      />
      <path
        fill="var(--paper)"
        d="M95 196Q98 218 117 221Q98 223 95 247Q92 223 73 221Q92 218 95 196Z"
      />
      <g className="press-arrow">
        <path
          d="M544 83C618 33 658 99 615 111C554 128 645 19 687 130"
          strokeDasharray="9 13"
          strokeWidth="4.5"
        />
        <path d="M664 119L691 142L701 107" strokeWidth="7" />
      </g>
    </>
  );
}

export function Press() {
  const { t } = useTranslation("home");
  const pullStart = useRef(0);
  const handle = useRef<HTMLDivElement>(null);

  const [print, setPrint] = useState(0);

  function reprint() {
    setPrint((n) => n + 1);
  }

  function release() {
    handle.current?.style.removeProperty("--pull");
  }

  return (
    <div
      className="press"
      ref={handle}
      onAnimationEnd={(event) => {
        if (event.animationName === "crank") release();
      }}
    >
      <svg
        viewBox="0 0 760 625"
        aria-hidden="true"
        fill="none"
        stroke="var(--ink)"
        strokeWidth="6"
        strokeLinecap="round"
        strokeLinejoin="round"
      >
        <ellipse cx="320" cy="571" rx="293" ry="15" fill="var(--ink)" stroke="none" />
        <Accents />
        <g key={print} className="press-mechanism">
          <Handle />
          <Case />
          <Sheet />
        </g>
      </svg>
      <button
        className="press-control"
        type="button"
        aria-label={t("demo.lever")}
        onPointerDown={(event) => {
          if (event.button !== 0 || !event.isPrimary) return;
          release();
          event.currentTarget.dataset.pulling = "true";
          pullStart.current = event.clientY;
          event.currentTarget.setPointerCapture(event.pointerId);
        }}
        onPointerMove={(event) => {
          if (!event.currentTarget.hasPointerCapture(event.pointerId)) return;
          const distance = (event.clientY - pullStart.current) / event.currentTarget.clientWidth;
          handle.current?.style.setProperty(
            "--pull",
            String(Math.min(1, Math.max(0, distance) * 0.48)),
          );
        }}
        onPointerUp={(event) => {
          if (event.currentTarget.hasPointerCapture(event.pointerId)) reprint();
        }}
        onLostPointerCapture={(event) => delete event.currentTarget.dataset.pulling}
        onPointerCancel={release}
        onClick={(event) => {
          if (event.detail === 0) reprint();
        }}
      />
      <div className="sr-only" aria-live="polite">
        {t("demo.invoice.document")} · Studio North · {price(2400)}
      </div>

      <div key={print} className="press-burst" aria-hidden="true">
        {Array.from({ length: 22 }, (_, i) => (
          <i key={i} style={{ "--angle": `${i * 16.36}deg` } as React.CSSProperties} />
        ))}
      </div>
    </div>
  );
}
