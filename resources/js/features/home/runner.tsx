import { useState } from "react";
import { useTranslation } from "react-i18next";

import { Cat } from "@/components/layout/cats";
import receipt from "@/components/layout/receipt.svg";
import { made, paid } from "@/components/layout/wordmark";
import running from "./runner.svg";

const Phase = { Intro: "intro", Idle: "idle", Sprint: "sprint" } as const;
type Phase = (typeof Phase)[keyof typeof Phase];

const madeLetterEdges = [0, 879, 1440, 2039, 2601];
const paidLetterEdges = [3806, 4405, 4957, 5187, 5785];

type WordProps = { letters: string[]; cuts: number[]; checked?: number };

function Word({ letters, cuts, checked }: WordProps) {
  return (
    <div className="home-word" aria-hidden="true">
      {letters.map((path, index) => {
        const left = cuts[index];
        const width = cuts[index + 1] - left;
        return (
          <div
            className="home-letter"
            key={left}
            style={{ "--letter-width": width, "--index": index } as React.CSSProperties}
          >
            <span>
              <svg preserveAspectRatio="none" viewBox={`${left} 0 ${width} 1080`}>
                <path d={path} fill="currentColor" />
              </svg>
              {checked === index && (
                <svg
                  className="home-cleared"
                  aria-hidden="true"
                  viewBox="0 0 80 80"
                  fill="none"
                  stroke="var(--ink)"
                  strokeWidth="3.7"
                >
                  <circle cx="40" cy="41" r="36" fill="var(--ink)" />
                  <circle cx="40" cy="38" r="35.5" fill="var(--color-mint)" />
                  <path
                    d="M21 39L35 53L59 24"
                    strokeWidth="8"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                  />
                </svg>
              )}
            </span>
          </div>
        );
      })}
    </div>
  );
}

export function Runner({ moving }: { moving: boolean }) {
  const { t } = useTranslation("home");
  const [phase, setPhase] = useState<Phase>(Phase.Intro);
  return (
    <div className="home-wordmark" data-phase={phase}>
      <Word letters={made} cuts={madeLetterEdges} />
      <Word letters={paid} cuts={paidLetterEdges} checked={2} />
      <img className="home-mark" src={receipt} alt="" />
      <button
        type="button"
        className="home-runner"
        disabled={!moving}
        aria-label={t("hero.sprint")}
        onClick={() => setPhase(Phase.Sprint)}
        onAnimationEnd={(event) => {
          if (event.animationName === "home-sprint") setPhase(Phase.Idle);
        }}
      >
        <img
          src={moving ? running : Cat.Running}
          width="1254"
          height="1254"
          alt=""
          fetchPriority="high"
          draggable="false"
        />
        <svg
          className="home-flash"
          aria-hidden="true"
          viewBox="0 0 600 560"
          stroke="var(--ink)"
          strokeWidth="5"
          strokeLinecap="round"
          strokeLinejoin="round"
          fill="var(--color-gold)"
        >
          <path d="M64 34Q68 65 93 66Q68 70 64 101Q60 70 34 66Q60 62 64 34Z" />
          <path d="M488 436Q491 466 516 467Q491 471 488 502Q484 472 459 467Q483 464 488 436Z" />
          <path d="M-4 170L54 157M25 187L47 182" stroke="currentColor" strokeWidth="6" />
          <path
            d="M503 88L517 68M519 108L552 94M536 125L552 123"
            stroke="currentColor"
            strokeWidth="6"
          />
        </svg>
      </button>
    </div>
  );
}
