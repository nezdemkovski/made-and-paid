import { join } from "node:path";
import { fileURLToPath } from "node:url";

const DB_HOST = process.env.E2E_DB_HOST ?? "127.0.0.1:5452";
const DB_AUTH = process.env.E2E_DB_AUTH ?? "made_and_paid:made_and_paid";
const database = process.env.E2E_DB_NAME ?? "laravel_e2e";
const defaultAppPort = 8100;
const appPort = Number(process.env.E2E_APP_PORT ?? defaultAppPort);

if (!/^\w+$/.test(database)) throw new Error(`E2E_DB_NAME must be a plain identifier: ${database}`);
if (database === "laravel") throw new Error("E2E_DB_NAME must not be the development database");
if (appPort !== defaultAppPort && database === "laravel_e2e")
  throw new Error("Set a separate E2E_DB_NAME when using a custom E2E_APP_PORT");

export const E2E = {
  appPort,
  reverbPort: Number(process.env.E2E_REVERB_PORT ?? appPort + 100),
  database,
  databaseUrl: `postgres://${DB_AUTH}@${DB_HOST}/${database}?sslmode=disable`,
  pdfUrl: process.env.E2E_PDF_URL ?? "http://127.0.0.1:3041",
  smtpUrl: process.env.E2E_SMTP_URL ?? "smtp://127.0.0.1:1026",
  mailpitUrl: process.env.E2E_MAILPIT_URL ?? "http://127.0.0.1:8026",
  ownSmtpUrl: process.env.E2E_OWN_SMTP_URL ?? "smtp://127.0.0.1:1026",
} as const;

export const root = fileURLToPath(new URL("../../..", import.meta.url));
export const e2eDir = fileURLToPath(new URL("..", import.meta.url));
const portDir = appPort === defaultAppPort ? "" : String(appPort);
export const stackDir = join(e2eDir, ".stack", portDir);
export const binary = `${stackDir}/app`;
export const artifactsDir = portDir ? stackDir : e2eDir;
const authDir = join(e2eDir, "playwright/.auth", portDir);
export const authFile = join(authDir, "user.json");
export const workerAuthFile = (index: number) => join(authDir, `user-${index}.json`);
export const workerApiAuthFile = (index: number) => join(authDir, `api-${index}.json`);

export const webUrl = `http://localhost:${E2E.appPort}`;
export const apiUrl = webUrl;
export const pdfUrl = E2E.pdfUrl;

export const appEnv = (): Record<string, string> => ({
  APP_ENV: "local",
  APP_DEBUG: "true",
  BCRYPT_ROUNDS: "4",
  APP_KEY: "base64:ZTJlLWtleS1ub3QtZm9yLXByb2R1Y3Rpb24tdXNlLTA=",
  APP_URL: webUrl,
  APP_BASE_PATH: stackDir,
  SERVER_HOST: "127.0.0.1",
  SERVER_PORT: String(E2E.appPort),
  DATABASE_URL: E2E.databaseUrl,
  SESSION_DRIVER: "database",
  CACHE_STORE: "discard",
  QUEUE_CONNECTION: "database",
  MAIL_MAILER: "smtp",
  OZG_RE_EMAIL_DOMAIN: "ozg.example",
  MAIL_SMTP_URL: E2E.smtpUrl,
  PDF_SERVICE_URL: E2E.pdfUrl,
  LANDING_ENABLED: "true",
  ALLOW_SIGNUP: "true",
  BROADCAST_CONNECTION: "reverb",
  REVERB_APP_ID: "e2e",
  REVERB_APP_KEY: "e2e-key",
  REVERB_APP_SECRET: "e2e-secret",
  REVERB_HOST: "localhost",
  REVERB_PORT: String(E2E.reverbPort),
  REVERB_SCHEME: "http",
  REVERB_SERVER_HOST: "127.0.0.1",
  REVERB_SERVER_PORT: String(E2E.reverbPort),
  INERTIA_SSR: "false",
  LOG_CHANNEL: "stderr",
  LOG_LEVEL: "warn",
});
