import source from "./made-and-paid.svg?raw";

const logo = new DOMParser().parseFromString(source, "image/svg+xml");
const letters = Array.from(logo.querySelectorAll(".letters path:not(.dot)"), (path) =>
  path.getAttribute("d")!,
);

export const made = letters.slice(0, 4);
export const paid = letters.slice(4);
export const lettering = letters.join("") + logo.querySelector(".dot")!.getAttribute("d");
export const compact = logo.querySelector(".compact")!.getAttribute("d")!;
