import { spawn } from "node:child_process";

import { appEnv, binary, stackDir } from "./stack.ts";

const env = { ...process.env, ...appEnv() };
const children = [
  spawn(binary, [], { cwd: stackDir, env, stdio: "inherit" }),
  spawn(binary, ["queue:work", "--concurrency=4", "--sleep=1"], {
    cwd: stackDir,
    env,
    stdio: "inherit",
  }),
  spawn(binary, ["reverb:start"], { cwd: stackDir, env, stdio: "inherit" }),
];

const stop = () => {
  for (const child of children) child.kill("SIGTERM");
  setTimeout(() => process.exit(0), 5_000).unref();
};
process.on("SIGINT", stop);
process.on("SIGTERM", stop);
for (const child of children)
  child.on("exit", (code) => {
    if (code) {
      console.error(`e2e: ${child.spawnargs.join(" ")} exited with ${code}`);
      stop();
    }
  });
