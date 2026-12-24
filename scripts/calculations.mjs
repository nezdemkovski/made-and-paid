import { execFileSync } from "node:child_process";
import { existsSync, readFileSync, readdirSync } from "node:fs";
import { dirname, relative, resolve } from "node:path";

const root = "docs/calculations";
const git = (...args) => execFileSync("git", args, { encoding: "utf8" });
const inventory = process.argv.includes("--inventory");
const base =
  process.argv
    .slice(2)
    .find((arg) => arg !== "--inventory")
    ?.replace(/^0+$/, "HEAD") ?? "HEAD";
const revision = git("rev-parse", "--verify", "--end-of-options", base + "^{commit}").trim();
const previous = new Set(git("ls-tree", "-r", "--name-only", revision, root).trim().split("\n"));
const changed = new Set(
  git("diff", "--no-renames", "--name-only", "-z", revision, "--").split("\0"),
);
for (const path of git("ls-files", "--others", "--exclude-standard", "-z").split("\0"))
  changed.add(path);
const files = readdirSync(root, { recursive: true })
  .filter((file) => file.endsWith(".md"))
  .map((file) => root + "/" + file);
const log = root + "/reviews.md";
const errors = [];
const read = (file) => readFileSync(file, "utf8");
const before = (file) =>
  !previous.has(file) ? "" : changed.has(file) ? git("show", revision + ":" + file) : read(file);
const source =
  /^(?!tests\/|\.railway\/)(?!.*_test\.go$)(?:.+\.go|resources\/.+\.(?:tsx?|js|html|txt|css))$/;
const core = /^support\/(tax|money|documents|reportquery|recurrence|statements|numbering)\//;

const fields = [
  "Purpose",
  "Legal basis",
  "Expected calculation and worked example",
  "Current implementation",
  "Formula and rounding",
  "Edge cases",
  "Tests",
];
const statuses = new Set(["Verified", "Partial", "Mismatch", "Product", "Unverified"]);
function rules(paths, load) {
  const result = new Map();
  for (const file of paths) {
    if (!file.endsWith(".md") || !/^docs\/calculations\/(shared|countries)\//.test(file)) continue;
    const body = load(file);
    const id = file
      .split("/")
      .at(-1)
      .match(/^([A-Z]+-\d+)-.+\.md$/)?.[1];
    if (!id || !body.startsWith("# " + id + " ")) {
      errors.push(file + ": expected a matching rule ID in filename and heading");
      continue;
    }
    const status = body.match(/^\*\*Verification status\*\* (.+)$/m)?.[1];
    const sections = new Map(
      body
        .split(/^## /m)
        .slice(1)
        .map((block) => {
          const [heading, ...lines] = block.split("\n");
          return [heading, lines.join("\n").trim()];
        }),
    );
    for (const field of fields) if (!sections.get(field)) errors.push(id + ": missing " + field);
    if (!statuses.has(status) || !/^\*\*Last verified\*\* .+/m.test(body))
      errors.push(id + ": invalid verification metadata");
    const assessment = sections.get("Legal basis") ?? "";
    if (["Verified", "Mismatch", "Partial"].includes(status) && !assessment.includes("https://"))
      errors.push(id + " needs a source");
    if (status === "Verified" && !/^\*\*Last verified\*\* .*\b\d{4}\b/m.test(body))
      errors.push(id + " needs a verification date");
    if (!/\]\([^)]*(?:_test\.go|\.spec\.ts|\/tests\/)/.test(sections.get("Tests") ?? ""))
      errors.push(id + " needs a test link");
    const implementation = sections.get("Current implementation") ?? "";
    const links = Array.from(implementation.matchAll(/\]\(([^#)]+)/g), (match) =>
      relative(".", resolve(dirname(file), match[1])),
    ).filter((path) => source.test(path));
    if (!links.length) errors.push(id + " needs an implementation link");
    if (result.has(id)) errors.push("Duplicate rule " + id);
    result.set(id, {
      file,
      status,
      assessment,
      links,
      formula: sections.get("Formula and rounding"),
      implementation,
    });
  }
  return result;
}
const old = rules(previous, before);
const current = rules(files, read);
for (const id of old.keys()) if (!current.has(id)) errors.push("Keep a historical entry for " + id);
const listed = new Set();
for (const [, id, link, status] of read(root + "/README.md").matchAll(
  /^\| \[([A-Z]+-\d+)\]\(([^)]+)\) \| [^|]+ \| (\w+) \|$/gm,
)) {
  const rule = current.get(id);
  if (listed.has(id) || rule?.file !== root + "/" + link || rule?.status !== status)
    errors.push(id + ": inconsistent register entry");
  listed.add(id);
}
for (const id of current.keys()) if (!listed.has(id)) errors.push(id + ": missing from register");
const paths = new Set(
  git("ls-files", "-z", "--cached", "--others", "--exclude-standard")
    .split("\0")
    .filter((path) => source.test(path) && existsSync(path)),
);
const reasons = new Map();
const exclusions = root + "/exclusions.tsv";
if (existsSync(exclusions)) {
  for (const row of read(exclusions).trimEnd().split("\n")) {
    if (!row) continue;
    const [path, reason] = row.split("\t");
    if (!paths.has(path) || !reason?.trim() || reasons.has(path))
      errors.push("Invalid exclusion: " + row);
    for (const id of reason?.match(/\b[A-Z]+-\d+\b/g) ?? []) {
      if (!current.has(id)) errors.push(path + ": unknown rule " + id);
    }
    reasons.set(path, reason);
  }
}
function indexRules(entries) {
  const index = new Map();
  for (const [id, rule] of entries) {
    for (const path of rule.links) {
      if (!index.has(path)) index.set(path, new Set());
      index.get(path).add(id);
    }
  }
  return index;
}
const oldIndex = indexRules(old);
const index = indexRules(current);
for (const path of [...paths].toSorted()) {
  const ids = index.get(path);
  const reason = reasons.get(path);
  if (!ids && !reason)
    errors.push(path + ": link a rule or explain its exclusion in exclusions.tsv");
  if (ids && reason) errors.push(path + ": remove the obsolete exclusion");
  if (inventory)
    console.log(path + "\t" + (ids ? [...ids].join(", ") : (reason ?? "UNCLASSIFIED")));
}
const oldReviews = new Set(before(log).split("\n"));
const reviewed = new Set();
const exempt = new Set();
for (const line of read(log).split("\n")) {
  if (!line.startsWith("| ") || oldReviews.has(line) || line.startsWith("| ID ")) continue;
  const [, id, date, status, evidence] = line.split("|").map((part) => part.trim());
  if (!/^\d{4}-\d{2}-\d{2}$/.test(date) || !evidence || !current.has(id)) {
    errors.push("Invalid calculation review " + line);
    continue;
  }
  if (status === "unchanged") {
    exempt.add(id);
  } else if (["verified", "partial", "mismatch", "product"].includes(status)) {
    if (status === "verified" && !evidence.includes("https://"))
      errors.push(id + " needs a source");
    reviewed.add(id);
  } else errors.push("Unknown result for " + id);
}

for (const file of changed) {
  if (!source.test(file)) continue;
  const ids = new Set([...(oldIndex.get(file) ?? []), ...(index.get(file) ?? [])]);
  if (!ids.size && !core.test(file)) continue;
  const updated = [...ids].filter(
    (id) =>
      current.has(id) &&
      (current.get(id).formula !== old.get(id)?.formula ||
        current.get(id).implementation !== old.get(id)?.implementation),
  );
  if (!updated.length && ![...ids].some((id) => exempt.has(id))) {
    errors.push(
      file + ": update a linked rule and reviews.md (" + ([...ids].join(", ") || "new rule") + ")",
    );
  }
  for (const id of updated) {
    const prior = old.get(id);
    const rule = current.get(id);
    if (
      exempt.has(id) &&
      prior &&
      prior.formula === rule.formula &&
      prior.status === rule.status &&
      prior.assessment === rule.assessment
    )
      continue;
    if (!reviewed.has(id)) errors.push(id + ": missing result in reviews.md");
    if (
      old.get(id)?.assessment.includes("https://") &&
      old.get(id).assessment === current.get(id).assessment
    )
      errors.push(id + ": reassess this rule in " + current.get(id).file);
  }
}

if (
  changed.has("go.mod") &&
  git("diff", revision, "--", "go.mod")
    .split("\n")
    .some((line) => /^[+-]\s*github\.com\/invopop\/gobl/.test(line)) &&
  ![...reviewed, ...exempt].some((id) => id.startsWith("DOC-") || id.startsWith("TAX-"))
) {
  errors.push("Review the affected document or tax rule for the GOBL dependency change");
}
const topics = new Set(
  ["documents", "reports", "operations", "actions", "support", "backend", "frontend", "tax"].map(
    (name) => root + "/" + name + ".md",
  ),
);
const byTopic = new Set();
const byCountry = new Map();
for (const file of files) {
  if (file === root + "/README.md") continue;
  const body = read(file);
  const rows = body.matchAll(/^\| \[([A-Z]+-\d+)\]\(([^)]+)\) \| [^|]+ \| (\w+) \|$/gm);
  for (const match of rows) {
    const [, id, link, status] = match;
    const rule = current.get(id);
    if (rule?.file !== root + "/" + link || rule?.status !== status)
      errors.push(id + ": inconsistent entry in " + file);
    if (topics.has(file)) byTopic.add(id);
    const country = link.match(/^countries\/([^/]+)\//)?.[1];
    if (country && file === root + "/" + country + ".md") {
      const start = body.indexOf("## All ");
      if (start >= 0 && match.index > start) byCountry.set(id, country);
    }
  }
}
for (const [id, rule] of current) {
  if (!byTopic.has(id)) errors.push(id + ": missing from topic indexes");
  const country = rule.file.slice(root.length + 1).match(/^countries\/([^/]+)\//)?.[1];
  if (country && byCountry.get(id) !== country)
    errors.push(id + ": missing from the full country index in " + country + ".md");
}
const lengths = new Map();
for (const file of files) {
  for (const [, path, number] of read(file).matchAll(
    /\]\((?!https?:|#)([^)#]+)(?:#L(\d+)|#[^)]*)?\)/g,
  )) {
    const target = resolve(dirname(file), path);
    if (!lengths.has(target)) lengths.set(target, read(target).trimEnd().split("\n").length);
    if (number && (+number < 1 || +number > lengths.get(target)))
      errors.push(file + ": invalid line in " + path + "#L" + number);
  }
}
if (!inventory)
  console.log(
    current.size +
      " calculation rules, " +
      paths.size +
      " source files, " +
      index.size +
      " linked files, " +
      reasons.size +
      " exclusions",
  );
if (errors.length) {
  console.error([...new Set(errors)].join("\n"));
  process.exitCode = 1;
}
