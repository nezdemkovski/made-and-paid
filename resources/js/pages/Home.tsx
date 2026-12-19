import { Head, Link } from "@inertiajs/react";
import { useLayoutEffect, useRef } from "react";
import { useTranslation } from "react-i18next";

import { ButtonAnchor, ButtonLink } from "@/components/common/button-link";
import { LanguageLinks, LanguageMenu } from "@/components/common/language-menu";
import {
  ArrowRightIcon,
  ArrowUpIcon,
  ArrowUpRightIcon,
  BarChart3Icon,
  FileCheckIcon,
  FileCodeIcon,
  FileSignatureIcon,
  GlobeIcon,
  LandmarkIcon,
  PlusIcon,
  ReceiptIcon,
  ServerIcon,
  AssistantIcon,
} from "@/components/icons";
import { Brand } from "@/components/layout/brand";
import { ThemeMenu } from "@/components/layout/theme-menu";
import { Countries } from "@/features/home/showcase";
import receipt from "@/components/layout/receipt.svg";
import { Cat } from "@/components/layout/cats";
import { flag } from "@/lib/flag";
import { CountryCode } from "@/types/countries";
import { Assistant } from "@/features/home/assistant";
import { FeaturePoster } from "@/features/home/feature-poster";
import { pauseOffscreen } from "@/features/home/offscreen";
import { Runner } from "@/features/home/runner";
import { setAppearance } from "@/lib/appearance";
import { contributingUrl, sourceUrl } from "@/lib/source";
import { useMediaQuery } from "@/lib/use-media-query";

type Props = { canSignUp: boolean };

type MotionProps = { moving: boolean };

function Header({ canSignUp }: Props) {
  const { t } = useTranslation("home");
  return (
    <header className="home-masthead relative flex items-center justify-between gap-3 py-4 sm:py-5">
      <img src={receipt} alt="Made &amp; Paid" className="size-11 sm:size-14" />
      <nav
        aria-label={t("navigation")}
        className="mr-auto ml-6 hidden items-center gap-6 font-bold lg:flex xl:gap-8"
      >
        <a className="home-link" href="#features">
          {t("features.nav")}
        </a>
        <a className="home-link" href="#faq">
          {t("questions")}
        </a>
      </nav>
      <div className="flex items-center gap-4 xl:gap-6">
        <ThemeMenu side="bottom" onSelect={setAppearance} />
        <LanguageMenu />
        {canSignUp && (
          <Link href="/login" className="home-link font-bold">
            {t("login")}
          </Link>
        )}
        <ButtonLink
          href={canSignUp ? "/register" : "/login"}
          variant="default"
          size="view"
          className={canSignUp ? "hidden md:inline-flex" : undefined}
        >
          {canSignUp ? t("register") : t("login")}
        </ButtonLink>
      </div>
    </header>
  );
}

function Hero({ canSignUp, moving }: Props & MotionProps) {
  const { t } = useTranslation("home");
  return (
    <section className="home-hero" data-moving={moving}>
      <Runner key={String(moving)} moving={moving} />
      <div className="home-copy">
        <h1 className="home-headline">
          {t("hero.first")}{" "}
          <span>
            {t("hero.second")}
            <svg aria-hidden="true" viewBox="0 0 310 23" preserveAspectRatio="none">
              <path d="M3 16C45 5 198-7 304 6q9 3 2 6c-99-6-199-1-295 10Q-3 23 3 16Z" />
            </svg>
          </span>
        </h1>
        <p className="home-intro">{t("hero.intro")}</p>
        <div className="flex flex-wrap items-center justify-center gap-x-4 gap-y-4 sm:gap-x-7">
          <ButtonLink href={canSignUp ? "/register" : "/login"} variant="poster" size="poster">
            {canSignUp ? t("register") : t("login")}
            <ArrowRightIcon data-icon="inline-end" />
          </ButtonLink>
        </div>
        <div className="mt-5 flex flex-wrap items-center justify-center gap-2 text-xs font-bold sm:gap-5 sm:text-sm">
          <a href={sourceUrl} className="home-link inline-flex items-center gap-1.5">
            <FileCodeIcon className="size-5" />
            {t("hosting.source")}
          </a>
          <a href="#hosting" className="home-link inline-flex items-center gap-1.5">
            <ServerIcon className="size-5" />
            {t("hosting.nav")}
          </a>
          <a href="#countries" className="home-link inline-flex items-center gap-1.5">
            <GlobeIcon className="size-5" />
            {t("countries.nav")}
            <span aria-hidden="true">{flag(CountryCode.Czechia)}</span>
            {t("countries.local")}
          </a>
        </div>
      </div>
      <Ribbon moving={moving} />
    </section>
  );
}

const ribbon = [
  ["ai", AssistantIcon],
  ["estimates", FileSignatureIcon],
  ["invoices", FileCheckIcon],
  ["expenses", ReceiptIcon],
  ["bank", LandmarkIcon],
  ["reports", BarChart3Icon],
] as const;

const sections = [...ribbon, ...ribbon];
const travelTime = 42000;
const minimumGap = 30;
const trackSamples = 64;
const track = "M-740 20C-270 52 130 188 545 109S1100 43 1440 96S1900 156 2340 65";

function journey(path: SVGPathElement): Keyframe[] {
  const length = path.getTotalLength();
  return Array.from({ length: trackSamples + 1 }, (_, i) => {
    const distance = length * (1 - i / trackSamples);
    const { x, y } = path.getPointAtLength(distance);
    const ahead = path.getPointAtLength(Math.min(length, distance + 1));
    const behind = path.getPointAtLength(Math.max(0, distance - 1));
    const angle = (Math.atan2(ahead.y - behind.y, ahead.x - behind.x) * 180) / Math.PI;
    return { transform: `translate(${x}px, ${y}px) rotate(${angle}deg)` };
  });
}

function Ribbon({ moving }: { moving: boolean }) {
  const { t, i18n } = useTranslation("home");
  const path = useRef<SVGPathElement>(null);
  const stops = useRef<HTMLDivElement>(null);
  const playing = useRef(moving);
  useLayoutEffect(() => {
    const frames = journey(path.current!);
    const length = path.current!.getTotalLength();
    let animations: Animation[] = [];
    const lay = () => {
      for (const animation of animations) animation.cancel();
      const items = Array.from(stops.current!.children);
      stops.current!.style.removeProperty("--module-scale");
      const natural = items.map(
        (stop) => stop.querySelector<SVGGElement>(".home-module")!.getBBox().width,
      );
      const total = natural.reduce((sum, width) => sum + width, 0);
      const scale = Math.min(1, (length - minimumGap * items.length) / total);
      stops.current!.style.setProperty("--module-scale", String(scale));
      const widths = natural.map((width) => width * scale);
      const gap = (length - widths.reduce((sum, width) => sum + width, 0)) / items.length;
      let centre = 0;
      animations = items.map((stop, i) => {
        if (i > 0) centre += widths[i - 1] / 2 + gap + widths[i] / 2;
        stop
          .querySelector(":scope > path")!
          .setAttribute("transform", `translate(${(widths[i] + gap) / 2} 0)`);
        const animation = stop.animate(frames, {
          duration: travelTime,
          delay: -travelTime * (1 - centre / length),
          iterations: Infinity,
        });
        if (!playing.current) animation.pause();
        return animation;
      });
    };
    lay();
    stops.current!.dataset.ready = "";
    let current = true;
    void document.fonts.ready.then(() => current && lay());
    return () => {
      current = false;
      for (const animation of animations) animation.cancel();
    };
  }, [i18n.language]);
  useLayoutEffect(() => {
    playing.current = moving;
    for (const animation of stops.current!.getAnimations({ subtree: true })) {
      if (moving) animation.play();
      else animation.pause();
    }
  }, [moving]);

  return (
    <div className="home-ribbon" aria-hidden="true">
      <svg viewBox="0 0 1600 208">
        <defs>
          <path id="receipt-track" d={track} ref={path} />
        </defs>
        <path className="home-ribbon-ground" d={`${track}V260H-740Z`} />
        <use href="#receipt-track" stroke="var(--ink)" strokeWidth="100" />
        <use href="#receipt-track" stroke="var(--color-gold)" strokeWidth="95" />
      </svg>
      <div className="home-ribbon-stops" ref={stops}>
        {sections.map(([name, Icon], i) => (
          <svg key={i} viewBox="-300 -60 600 120">
            <g className="home-module">
              <Icon x="0" y="-20" width="40" height="40" />
              <text x="50" y="12">
                {t(`strip.${name}`)}
              </text>
            </g>
            <path d="M0 -11Q1 -1 11 0Q1 1 0 11Q-1 1 -11 0Q-1 -1 0 -11Z" fill="currentColor" />
          </svg>
        ))}
      </div>
    </div>
  );
}

function Hosting() {
  const { t } = useTranslation("home");
  return (
    <section id="hosting" className="border-t-2 border-ink bg-gold text-ink">
      <div className="home-wrap hosting-spread">
        <h2 className="home-title">{t("hosting.title")}</h2>
        <div>
          <p className="max-w-xl text-pretty text-base leading-relaxed md:text-lg">
            {t("hosting.text")}
          </p>
          <p className="mt-3 max-w-xl text-pretty text-base leading-relaxed md:text-lg">
            {t("hosting.invite")}
          </p>
          <div className="mt-6 flex flex-wrap items-center gap-5">
            <ButtonAnchor href={sourceUrl} variant="default" size="poster">
              {t("hosting.link")}
              <ArrowUpRightIcon data-icon="inline-end" />
            </ButtonAnchor>
            <a
              className="home-link inline-flex items-center gap-1 font-bold"
              href={contributingUrl}
            >
              {t("hosting.contribute")}
              <ArrowUpRightIcon className="size-5" />
            </a>
          </div>
        </div>
      </div>
    </section>
  );
}

const questions = [
  "ai",
  "countries",
  "hosting",
  "bank",
  "customers",
  "team",
  "currency",
  "isdoc",
  "vat",
  "api",
] as const;

function Questions() {
  const { t } = useTranslation("home");
  return (
    <section
      id="faq"
      className="home-wrap home-block grid items-start gap-8 md:grid-cols-5 lg:gap-16"
    >
      <h2 className="home-title md:col-span-2 md:sticky md:top-16">{t("questions")}</h2>
      <div className="border-t-2 border-current md:col-span-3">
        {questions.map((name) => (
          <details key={name} className="home-question">
            <summary>
              {t(`faq.${name}.question`)}
              <span>
                <PlusIcon className="size-5" />
              </span>
            </summary>
            <p className="max-w-prose pb-6 text-base leading-relaxed">{t(`faq.${name}.answer`)}</p>
          </details>
        ))}
      </div>
    </section>
  );
}

function Closing({ canSignUp }: Props) {
  const { t } = useTranslation("home");
  return (
    <section className="home-end">
      <div className="home-wrap">
        <div className="end-copy">
          <h2 className="home-title">{t("closing")}</h2>
          {!canSignUp && <p className="mt-5 text-lg">{t("closed")}</p>}
          <ButtonLink
            href={canSignUp ? "/register" : "/login"}
            variant="poster"
            size="poster"
            className="mt-7"
          >
            {canSignUp ? t("register") : t("login")}
            <ArrowRightIcon data-icon="inline-end" />
          </ButtonLink>
        </div>
        <div className="end-signature">
          <div className="end-cat" aria-hidden="true" ref={pauseOffscreen}>
            <img src={Cat.Resting} alt="" width="380" height="300" loading="lazy" />
            <span>z</span>
            <span>z</span>
            <span>Z</span>
          </div>
          <Brand fullWidth />
        </div>
      </div>
    </section>
  );
}

export default function Home({ canSignUp }: Props) {
  const reduced = useMediaQuery("(prefers-reduced-motion: reduce)");
  const moving = !reduced;

  const { t } = useTranslation("home");
  return (
    <div className="home" id="top" data-moving={moving}>
      <Head title={t("title")}>
        <meta head-key="description" name="description" content={t("description")} />
      </Head>
      <main>
        <div className="studio-opening" ref={pauseOffscreen}>
          <a href="#features" className="sr-only focus:not-sr-only">
            {t("story.skip")}
          </a>
          <Header canSignUp={canSignUp} />
          <Hero canSignUp={canSignUp} moving={moving} />
        </div>
        <Assistant />
        <FeaturePoster />
        <Countries />
        <Questions />
        <Hosting />
        <Closing canSignUp={canSignUp} />
      </main>
      <footer className="bg-lilac text-ink">
        <div className="home-wrap flex flex-wrap items-center justify-between gap-4 py-6">
          <a href={sourceUrl} className="home-link inline-flex items-center gap-2 font-bold">
            <FileCodeIcon className="size-5" />
            GitHub
          </a>
          <LanguageLinks />
          <a href="#top" className="home-link inline-flex items-center gap-2 font-bold">
            {t("top")}
            <ArrowUpIcon className="size-5" />
          </a>
        </div>
      </footer>
    </div>
  );
}
