import { execFileSync } from "node:child_process";

import { appEnv, binary, stackDir } from "../scripts/stack";

export const runJob = (command: string, day?: string) =>
  execFileSync(binary, day ? [command, `--date=${day}`] : [command], {
    cwd: stackDir,
    env: { ...process.env, ...appEnv() },
    encoding: "utf8",
    stdio: ["ignore", "pipe", "pipe"],
  });
