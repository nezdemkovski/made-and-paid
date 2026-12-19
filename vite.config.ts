import { readFileSync, writeFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { cn } from "cn/vite";
import inertia from "@inertiajs/vite";
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import laravel from "laravel-vite-plugin";
import { defineConfig, lazyPlugins } from "vite-plus";

import { catalogChunk } from "./resources/js/i18n/catalogs";

const registryFile = fileURLToPath(new URL("./lang/languages.json", import.meta.url));
const registryTypesFile = fileURLToPath(
  new URL("./resources/js/i18n/languages.gen.ts", import.meta.url),
);

function writeLanguageTypes() {
  const registry = JSON.parse(readFileSync(registryFile, "utf8")) as Record<string, unknown>[];
  const union = (keep: (language: Record<string, unknown>) => unknown) =>
    registry
      .filter(keep)
      .map((language) => JSON.stringify(language.tag))
      .join(" | ") || "never";
  const types = [
    `export type Tag = ${union(() => true)};`,
    `export type InterfaceTag = ${union((language) => language.interface)};`,
    `export type DocumentTag = ${union((language) => language.documents)};`,
    `export type CommunicationTag = ${union((language) => language.communication)};`,
    `export type LandingTag = ${union((language) => language.landing)};`,
    "",
  ].join("\n");
  let current = "";
  try {
    current = readFileSync(registryTypesFile, "utf8");
  } catch {}
  if (current !== types) writeFileSync(registryTypesFile, types);
}

const languageTypes = () => ({
  name: "language-types",
  buildStart: writeLanguageTypes,
  configureServer(server: {
    watcher: {
      add(file: string): void;
      on(event: "change", listener: (file: string) => void): void;
    };
  }) {
    server.watcher.add(registryFile);
    server.watcher.on("change", (file) => file === registryFile && writeLanguageTypes());
  },
});

const gridTemplates = ["grid-cols-*", "grid-rows-*"];

function allowValues(file: string, ...allow: string[]) {
  return {
    files: [`resources/js/${file}.tsx`],
    rules: {
      "shadcn/no-arbitrary-values": [
        "error",
        { scanAllStrings: true, allow: [...gridTemplates, ...allow] },
      ] satisfies ["error", object],
    },
  };
}

export default defineConfig({
  resolve: {
    alias: [
      {
        find: /^cn$/,
        replacement: fileURLToPath(new URL("./resources/js/lib/cn.js", import.meta.url)),
      },
    ],
  },
  build: {
    license: { fileName: "third-party-licenses.md" },
    rolldownOptions: {
      output: {
        codeSplitting: {
          groups: [
            { name: catalogChunk, test: /resources\/js\/i18n\/locales\// },
            { name: "icons", test: /resources\/js\/components\/icons\//, minShareCount: 2 },
            {
              name: "controls",
              test: /node_modules\/(?:@base-ui|@floating-ui)\//,
              minShareCount: 28,
            },
            { name: "controls-common", test: /resources\/js\/components\/ui\//, minShareCount: 35 },
          ],
        },
      },
    },
  },
  lint: {
    plugins: ["typescript", "unicorn", "oxc", "import"],
    categories: {
      correctness: "error",
      suspicious: "warn",
    },
    env: {
      browser: true,
      node: true,
      es2024: true,
    },
    ignorePatterns: ["public/**", "bootstrap/ssr/**", "storage/**", "**/*.gen.ts"],
    overrides: [
      {
        files: ["resources/js/**/*.{ts,tsx}"],
        plugins: ["typescript", "unicorn", "oxc", "import", "react", "jsx-a11y"],
        jsPlugins: ["@shadcn/lint", "./scripts/lint/design.mjs"],
        rules: {
          "design/tokens": "error",
          "shadcn/no-restyle": [
            "error",
            {
              allow: ["layout"],
              contracts: [
                {
                  pattern: "^(Field|FieldGroup|RadioGroup|ButtonGroup)$",
                  allow: ["layout", "spacing"],
                },
                {
                  pattern: "^(DropdownMenuContent|PopoverContent|DialogContent|CardContent)$",
                  allow: ["layout", "spacing"],
                },
              ],
            },
          ],
          "shadcn/no-raw-colors": ["error", { scanAllStrings: true }],
          "shadcn/no-arbitrary-values": ["error", { scanAllStrings: true, allow: gridTemplates }],
          "shadcn/no-inline-styles": "error",
          "shadcn/no-unknown-classes": "error",
          "shadcn/require-static-classes": "error",
          "react/rules-of-hooks": "error",
          "react/exhaustive-deps": "warn",
          "react/jsx-key": "error",
          "react/only-export-components": ["warn", { allowConstantExport: true }],
        },
      },
      {
        files: ["resources/js/**/*.ts"],
        rules: { "design/class-constants": "error" },
      },
      {
        files: ["resources/js/pages/**", "resources/js/app.tsx"],
        rules: { "react/only-export-components": "off" },
      },
      {
        files: ["resources/js/components/ui/**"],
        plugins: ["typescript", "unicorn", "oxc", "import", "react", "jsx-a11y"],
        rules: {
          "shadcn/no-restyle": "off",
          "react/only-export-components": "off",
          "eslint/no-shadow": "off",
        },
      },
      allowValues("pages/BankAccounts/Index", "[--card-color:var(--icon-*)]"),
      allowValues("components/ui/native-select", "bg-[Canvas]", "text-[CanvasText]"),
      allowValues("components/ui/button", "text-[length:inherit]"),
      allowValues("components/ui/table", "content-[attr(data-caption)]"),
      allowValues(
        "components/ui/card",
        "[--card-spacing:var(--spacing-panel)]",
        "data-[size=sm]:[--card-spacing:var(--spacing-inset)]",
      ),
      allowValues("components/ui/alert-dialog", "w-[calc(100%-2rem)]"),
      allowValues(
        "components/ui/dialog",
        "max-w-[calc(100%-2rem)]",
        "h-[min(52rem,calc(100dvh-3rem))]",
        "w-[calc(100%-4rem)]",
      ),
      allowValues(
        "components/ui/combobox",
        "max-h-[min(*var(--available-height)*)]",
        "min-w-[min(var(--available-width),*)]",
      ),
      allowValues(
        "components/ui/toast",
        "[--gap:var(--spacing-control)]",
        "[--peek:var(--spacing-control)]",
        "[--height:var(--toast-*)]",
        "[--offset-y:calc(*)]",
        "[--scale:calc(*)]",
        "[--shrink:calc(*)]",
        "z-[calc(1000-var(--toast-index))]",
        "h-[calc(var(--gap)+1px)]",
        "[transform:translate*]",
        "*:[transform:translate*]",
        "[transition:transform_*]",
        "ease-[cubic-bezier(*)]",
      ),
    ],
    rules: {
      "import/no-unassigned-import": "off",
      "no-unused-vars": "warn",
    },
  },
  fmt: {
    printWidth: 100,
    ignorePatterns: [
      "**/*.md",
      "**/*.gen.ts",
      "resources/views/**",
      "**/testdata/**",
      "charts/*/templates/**",
      "resources/js/components/ui/**",
    ],
  },
  plugins: lazyPlugins(() => [
    languageTypes(),
    laravel({
      input: ["resources/css/app.css", "resources/js/app.tsx"],
      refresh: false,
      detectTls: false,
    }),
    inertia({ ssr: false }),
    react(),
    tailwindcss(),
    cn({ css: "resources/css/theme.css", out: ".vite/cn-tables.js", full: true }),
  ]),
  server: {
    host: "localhost",
    watch: { ignored: ["**/storage/**", "**/tests/e2e/**"] },
  },
});
