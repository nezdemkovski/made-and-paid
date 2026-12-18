import { createServer } from "node:net";

const listenable = (port: number, host: string) =>
  new Promise<boolean>((resolve, reject) => {
    const server = createServer();
    server.once("error", (error: NodeJS.ErrnoException) => {
      if (error.code === "EADDRINUSE") resolve(false);
      else if (error.code === "EADDRNOTAVAIL" || error.code === "EAFNOSUPPORT") resolve(true);
      else reject(error);
    });
    server.listen({ port, host, exclusive: true }, () => server.close(() => resolve(true)));
  });

export const assertPortFree = async (port: number) => {
  for (const host of ["127.0.0.1", "::1"])
    if (!(await listenable(port, host)))
      throw new Error(
        `e2e: port ${port} is taken (another e2e run or a server left behind: lsof -nP -iTCP:${port} -sTCP:LISTEN); stop it or run on another E2E_APP_PORT with its own E2E_DB_NAME`,
      );
};
