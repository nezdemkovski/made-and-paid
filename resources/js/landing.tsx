import { createInertiaApp } from "@inertiajs/react";
import { renderToString } from "react-dom/server";
import { writeFileSync } from "node:fs";
import { join } from "node:path";
import { withApp } from "./app-providers";
import {
  applyLanguage,
  DEFAULT_LANGUAGE,
  i18nReady,
  LANDING_LANGUAGES,
  languages,
  matchLanguage,
} from "./i18n";
import Home from "./pages/Home";

await i18nReady;
const render = await createInertiaApp<{ canSignUp: boolean }>({
  resolve: () => Home,
  serverHead: true,
  withApp,
});
if (!render) throw new Error("Missing Inertia renderer");

const alternates = Object.fromEntries(
  LANDING_LANGUAGES.map((language) => [language, languages[language].landing!]),
);
for (const language of LANDING_LANGUAGES) {
  await applyLanguage(matchLanguage(language) ?? DEFAULT_LANGUAGE);
  for (const canSignUp of [true, false]) {
    const page = {
      component: "Home",
      url: alternates[language],
      version: null,
      props: { errors: {}, canSignUp, seo: { language, alternates } },
      rescuedProps: [],
      rememberedState: {},
      flash: {},
    };
    await render(page, (element) => {
      const html = renderToString(element);
      writeFileSync(join(import.meta.dirname, `home-${language}-${canSignUp}.html`), html);
      return html;
    });
  }
}
