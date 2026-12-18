import source from "./made-and-paid.svg?raw";

const group = source.match(/<g class="letters"[^>]*>([\s\S]*?)<\/g>/)?.[1];
const letters = Array.from(group?.matchAll(/<path d="([^"]+)"/g) ?? [], ([, d]) => d);
const dot = group?.match(/<path class="dot"[^>]* d="([^"]+)"/)?.[1];
const mark = source.match(/<path class="compact"[^>]* d="([^"]+)"/)?.[1];
if (letters.length !== 8 || !dot || !mark) throw new Error("Invalid wordmark SVG");

export const made = letters.slice(0, 4);
export const paid = letters.slice(4);
export const lettering = letters.join("") + dot;
export const compact = mark;
