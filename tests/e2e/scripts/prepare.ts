import { join } from "node:path";
import { execFileSync } from "node:child_process";
import { cpSync, mkdirSync, mkdtempSync, rmSync } from "node:fs";

import { assertPortFree } from "./port.ts";
import { appEnv, binary, E2E, root, stackDir } from "./stack.ts";

const run = (cmd: string, args: string[], env: Record<string, string> = {}) =>
  execFileSync(cmd, args, { cwd: root, stdio: "inherit", env: { ...process.env, ...env } });

await assertPortFree(E2E.appPort);
await assertPortFree(E2E.reverbPort);

for (const dir of [
  "public",
  "storage/app/private",
  "storage/app/public",
  "storage/framework/sessions",
  "storage/logs",
])
  mkdirSync(`${stackDir}/${dir}`, { recursive: true });
for (const file of ["favicon.ico", "favicon.svg"])
  cpSync(`${root}/public/${file}`, `${stackDir}/public/${file}`);
rmSync(`${stackDir}/storage/app/private/files`, { recursive: true, force: true });

if (!process.env.E2E_SKIP_BUILD) {
  run("pnpm", ["exec", "vp", "build", "--outDir", `${stackDir}/public/build`, "--emptyOutDir"]);

  const landing = join(stackDir, "bootstrap/ssr");
  run("pnpm", [
    "exec",
    "vp",
    "build",
    "--ssr",
    "resources/js/landing.tsx",
    "--outDir",
    landing,
    "--emptyOutDir",
  ]);
  run("node", [join(landing, "landing.js")]);

  const gotmp = mkdtempSync(`${stackDir}/gotmp-`);
  try {
    run("go", ["build", "-o", binary, "./tests/e2e/server"], { GOTMPDIR: gotmp });
  } finally {
    rmSync(gotmp, { recursive: true, force: true });
  }
}

console.log(`e2e: migrate:fresh --seeder demo on ${E2E.database}`);
execFileSync(binary, ["migrate:fresh", "--seeder", "demo", "--force"], {
  cwd: stackDir,
  stdio: "inherit",
  env: { ...process.env, ...appEnv() },
});
