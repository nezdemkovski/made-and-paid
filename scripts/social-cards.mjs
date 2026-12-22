import { chromium } from "@playwright/test";
import { readFile } from "node:fs/promises";

const data = async (path, type = "image/svg+xml") =>
  `data:${type};base64,${(await readFile(path)).toString("base64")}`;
const font = (range) =>
  data(
    `node_modules/@fontsource-variable/bricolage-grotesque/files/bricolage-grotesque-${range}-wght-normal.woff2`,
    "font/woff2",
  );

const browser = await chromium.launch({ channel: "chrome" });
try {
  const page = await browser.newPage({ viewport: { width: 1200, height: 630 } });
  await page.setContent(`<!doctype html>
    <style>
      @font-face { font-family: Bricolage; src: url(${await font("latin")}); font-weight: 200 800 }
      @font-face { font-family: Bricolage; src: url(${await font("latin-ext")}); font-weight: 200 800; unicode-range: U+0100-024F }
      body { margin: 0; background: #ffda60; color: #221f1a; overflow: hidden }
      main { position: relative; width: 1200px; height: 630px; background: radial-gradient(#8b5a142e 1.4px,transparent 1.6px) 0 0/14px 14px }
      img, svg, p { position: absolute }
      .logo { width: 1040px; top: 42px; left: 80px }
      .cat { width: 430px; top: 159px; left: 385px }
      p { left: 50%; bottom: 36px; margin: 0; transform: translateX(-50%) rotate(-1.5deg); background: #fffaf0; border: 4px solid; border-radius: 17px; box-shadow: 0 7px; padding: 11px 30px 14px; white-space: nowrap; font: 760 43px/1.1 Bricolage; letter-spacing: -1.6px }
    </style>
    <main>
      <svg viewBox="0 0 1200 630" fill="none" stroke="#221f1a" stroke-width="4">
        <defs>
          <path id="star" d="M0 -34Q6 -6 27 0Q6 6 0 34Q-6 6 -27 0Q-6 -6 0 -34Z" fill="#fffaf0"/>
          <path id="speed" d="M0 0H212M100 28H230M42 56H182" stroke-linecap="round" stroke-width="6"/>
        </defs>
        <path d="M-50 518 Q568 343 1250 483V680H-50Z" fill="#d5c7ff"/>
        <path d="M-50 606 Q606 421 1250 575V680H-50Z" fill="#92dfc5"/>
        <use href="#speed" transform="translate(192 344) rotate(-5)"/>
        <use href="#star" transform="translate(130 291)"/>
        <use href="#star" transform="translate(977 345) scale(1.3)"/>
        <use href="#star" transform="translate(1031 299) scale(.5)"/>
        <use href="#star" transform="translate(845 412) scale(.65)"/>
      </svg>
      <img class="logo" src="${await data("resources/js/components/layout/made-and-paid.svg")}">
      <img class="cat" src="${await data("resources/js/components/layout/cats/web/running.svg")}">
      <p></p>
    </main>`);
  const registry = JSON.parse(await readFile("languages/languages.json", "utf8"));
  const landing = registry.filter((language) => language.landing).map(({ tag }) => tag);
  for (const language of landing) {
    const { socialTagline } = JSON.parse(
      await readFile(`resources/js/i18n/locales/${language}/home.json`, "utf8"),
    );
    if (!socialTagline) throw new Error(`Missing social tagline for ${language}`);
    await page.evaluate(async (text) => {
      document.querySelector("p").textContent = text;
      await document.fonts.ready;
      await Promise.all(Array.from(document.images, (image) => image.decode()));
    }, socialTagline);
    await page.screenshot({ path: `public/social/${language}.png` });
  }
} finally {
  await browser.close();
}
