import { createInertiaApp } from "@inertiajs/react";
import { renderToString } from "react-dom/server";
import { writeFileSync } from "node:fs";
import { join } from "node:path";
import { withApp } from "./app-providers";
import { applyLanguage, i18nReady, LANDING_LANGUAGES, Language } from "./i18n";
import Home from "./pages/Home";

await i18nReady;
const render = await createInertiaApp<{ canSignUp: boolean }>({
  resolve: () => Home,
  serverHead: true,
  withApp,
});
if (!render) throw new Error("Missing Inertia renderer");

const paths = { [Language.English]: "/", [Language.Czech]: "/cs", [Language.German]: "/de" };
for (const language of LANDING_LANGUAGES) {
  await applyLanguage(language);
  for (const canSignUp of [true, false]) {
    const page = {
      component: "Home",
      url: paths[language],
      version: null,
      props: { errors: {}, canSignUp, seo: { language, ...paths } },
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
