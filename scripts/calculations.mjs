import { execFileSync } from "node:child_process";
import { existsSync, readFileSync, readdirSync } from "node:fs";
import { dirname, relative, resolve } from "node:path";

const root = "docs/calculations";
const source =
  /^(?!tests\/|\.railway\/)(?!.*_test\.go$)(?:.+\.go|resources\/.+\.(?:tsx?|js|html|txt|css))$/;
const index = new Map();
for (const name of readdirSync(root, { recursive: true })) {
  const id = name.match(/(?:^|\/)([A-Z]+-\d+)-.+\.md$/)?.[1];
  if (!id) continue;
  const file = root + "/" + name;
  const implementation = readFileSync(file, "utf8")
    .split(/^## Current implementation$/m)[1]
    ?.split(/^## /m)[0];
  for (const [, link] of (implementation ?? "").matchAll(/\]\(([^#)]+)/g)) {
    const path = relative(".", resolve(dirname(file), link));
    if (!index.has(path)) index.set(path, new Set());
    index.get(path).add(id);
  }
}

const reasons = new Map();
const exclusions = root + "/exclusions.tsv";
if (existsSync(exclusions)) {
  for (const row of readFileSync(exclusions, "utf8").split("\n")) {
    const [path, reason] = row.split("\t");
    if (reason) reasons.set(path, reason);
  }
}
const paths = execFileSync(
  "git",
  ["ls-files", "-z", "--cached", "--others", "--exclude-standard"],
  {
    encoding: "utf8",
  },
);
for (const path of paths.split("\0").toSorted()) {
  if (!source.test(path) || !existsSync(path)) continue;
  const ids = index.get(path);
  console.log(path + "\t" + (ids ? [...ids].join(", ") : (reasons.get(path) ?? "UNCLASSIFIED")));
}
