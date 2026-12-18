import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import * as icons from "../../../resources/js/components/icons";
import { expect, test } from "../fixtures/test";

test("text, icons, form controls and chart series stay legible in both themes", async ({
  page,
}) => {
  await page.goto("/dashboard");
  const drawings = Object.entries(icons).map(([name, Icon]) => ({
    name,
    svg: renderToStaticMarkup(createElement(Icon)),
  }));
  for (const dark of [false, true]) {
    const violations = await page.evaluate(
      ({ isDark, gallery }) => {
        const root = document.documentElement;
        root.classList.toggle("dark", isDark);
        const styles = getComputedStyle(root);
        const canvas = new OffscreenCanvas(1, 1).getContext("2d", { willReadFrequently: true })!;
        function luminance(color: string) {
          if (!CSS.supports("color", color)) throw new Error(color);
          canvas.fillStyle = color;
          canvas.fillRect(0, 0, 1, 1);
          const [r, g, b] = Array.from(canvas.getImageData(0, 0, 1, 1).data, (byte) => {
            const v = byte / 255;
            return v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4;
          });
          return 0.2126 * r! + 0.7152 * g! + 0.0722 * b!;
        }
        const failures: string[] = [];
        function token(name: string) {
          return styles.getPropertyValue("--" + name);
        }
        function compare(label: string, foreground: string, background: string, minimum: number) {
          const a = luminance(foreground);
          const b = luminance(background);
          const ratio = (Math.max(a, b) + 0.05) / (Math.min(a, b) + 0.05);
          if (ratio < minimum) failures.push(label + " " + ratio.toFixed(2));
        }
        function check(foreground: string, background: string, minimum = 4.5) {
          compare(foreground + " on " + background, token(foreground), token(background), minimum);
        }
        for (const surface of [
          "background",
          "card",
          "field",
          "popover",
          "sidebar",
          "surface",
          "muted",
          "highlight",
          "accent",
          "wash",
        ]) {
          for (const text of [
            "foreground",
            "muted-foreground",
            "primary",
            "success",
            "info",
            "warning",
            "destructive",
          ])
            check(text, surface);
          check("ring", surface, 3);
        }
        for (const surface of ["field", "card", "background", "popover", "surface"])
          check("input", surface, 3);
        check("control", "muted", 3);
        check("control", "highlight", 3);
        check("chart-edge", "card", 3);
        check("scrollbar", "sidebar", 3);
        check("background", "inverse-hover");
        for (const series of [
          "chart-1",
          "chart-1-muted",
          "chart-2",
          "chart-3",
          "chart-4",
          "chart-5",
        ])
          check(series, "card", 3);
        for (const action of [
          "action",
          "selected",
          "primary",
          "secondary",
          "destructive",
          "sent",
          "pending",
        ])
          check(action + "-foreground", action);
        for (const surface of ["receivable", "payable", "estimate"])
          check("summary-foreground", surface);
        for (const surface of ["vermilion", "gold", "peach", "lilac", "mint", "studio-sunset"])
          check("ink", surface);
        for (const text of ["success", "primary", "destructive"]) check(text, text + "-soft");
        check("action-foreground", "action-hover");
        check("selected-foreground", "settings-current");
        check("print-danger", "paper");
        check("sidebar-current-foreground", "sidebar-current");
        check("sidebar-current", "sidebar", 3);
        if (isDark) {
          for (const surface of ["background", "sidebar", "card", "field", "popover", "surface"]) {
            check("muted-foreground", surface, 7);
            check("foreground", surface, 10);
          }
        }
        check("foreground", "marker");
        check("foreground", "marker-mint");
        check("background", "foreground");
        const sample = document.createElement("div");
        sample.style.transition = "none";
        document.body.append(sample);
        for (const { name, svg } of gallery) {
          sample.className = "";
          sample.innerHTML = svg;
          const drawing = sample.querySelector("svg")!;
          const outline = getComputedStyle(drawing).stroke;
          const fills = new Set(
            Array.from(drawing.querySelectorAll("[fill]"), (node) => getComputedStyle(node).fill),
          );
          fills.delete("none");
          fills.delete(outline);
          for (const color of fills) compare(name + " on " + color, outline, color, 3);
          for (const surface of [
            "background",
            "card",
            "sidebar",
            "popover",
            "selected",
            "action",
            "action-hover",
          ]) {
            compare(name + " on " + surface, outline, token(surface), 3);
          }
          for (const context of [
            "index-row is-current",
            "bg-gold text-ink",
            "bg-mint text-ink",
            "bg-ink text-paper",
          ]) {
            sample.className = context;
            compare(
              name + " in " + context,
              getComputedStyle(drawing).stroke,
              getComputedStyle(sample).backgroundColor,
              3,
            );
          }
        }
        sample.remove();
        return failures;
      },
      { isDark: dark, gallery: drawings },
    );
    expect.soft(violations, dark ? "dark" : "light").toEqual([]);
  }
});
