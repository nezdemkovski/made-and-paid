import { readFileSync, writeFileSync } from "node:fs";
import { fileURLToPath } from "node:url";

export const registryFile = fileURLToPath(new URL("../languages/languages.json", import.meta.url));
const typesFile = fileURLToPath(new URL("../resources/js/i18n/languages.gen.ts", import.meta.url));

const render = () => {
  const registry = JSON.parse(readFileSync(registryFile, "utf8"));
  const union = (keep) =>
    registry
      .filter(keep)
      .map((language) => JSON.stringify(language.tag))
      .join(" | ") || "never";
  return [
    `export type Tag = ${union(() => true)};`,
    `export type InterfaceTag = ${union((language) => language.interface)};`,
    `export type DocumentTag = ${union((language) => language.documents)};`,
    `export type CommunicationTag = ${union((language) => language.communication)};`,
    `export type LandingTag = ${union((language) => language.landing)};`,
    "",
  ].join("\n");
};

const current = () => {
  try {
    return readFileSync(typesFile, "utf8");
  } catch {
    return "";
  }
};

export const writeLanguageTypes = () => {
  const types = render();
  if (current() !== types) writeFileSync(typesFile, types);
};

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  if (!process.argv.includes("--check")) writeLanguageTypes();
  else if (current() !== render()) {
    console.error(
      "resources/js/i18n/languages.gen.ts is out of date with languages/languages.json: run node scripts/language-types.mjs",
    );
    process.exit(1);
  }
}
