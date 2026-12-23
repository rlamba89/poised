// The deployment's public per-country values (A-20), from GET /api/config. The web app has
// none of its own: the same bundle serves every country. main.tsx loads them once, before the
// first page renders.
import { api } from "./api";
import type { Cognito } from "./signin";

export type AppConfig = {
  locale: string;
  timeZone: string;
  /** The deployment's patient identifier, e.g. { type: "nhs", label: "NHS number" } (S13). */
  nationalId: { type: string; label: string };
  /** How staff sign in (S12): the dev login (local only), Cognito's managed login, or both locally. */
  staffSignIn?: { devLogin: boolean; cognito: Cognito | null };
  /** The estimated time's seconds for each question the patient sees (S36, PX-10; Go's SECONDS_PER_QUESTION). */
  secondsPerQuestion?: number;
  /** The units observations show by measure (S46, A-20; Go's GLUCOSE_UNIT and TEMPERATURE_UNIT). */
  observationUnits?: Record<string, string>;
  /** The paper a document's PDF is laid out for (S55, A-20; Go's PAPER_SIZE). */
  paperSize?: "A4" | "LETTER";
  /** EQ-5D-5L's value set id (S56, A-20; Go's EQ5D5L_VALUE_SET), "" for none: then no index. */
  eq5d5lValueSet?: string;
  /** How long a staff session may sit idle before it ends (S63; Go's auth.StaffIdle, 1800). */
  staffIdleSeconds?: number;
};

let current: AppConfig | undefined;

// The first page waits for the config, so a request that hangs (e.g. a Lambda cold start gone
// wrong) is given up after this long; the pages then render with the browser's locale.
const TIMEOUT_MS = 5000;

export async function loadConfig(): Promise<AppConfig> {
  const abort = new AbortController();
  const timer = setTimeout(() => abort.abort(new Error("GET /api/config took more than 5 seconds")), TIMEOUT_MS);
  try {
    current = await api<AppConfig>("/config", { signal: abort.signal });
    return current;
  } finally {
    clearTimeout(timer);
  }
}

/** Whether the config has been loaded; signOut retries loading it rather than guessing (S63). */
export const configLoaded = () => current !== undefined;

/**
 * How long a staff session may sit idle (S63), or undefined if the config couldn't be loaded: then
 * no idle warning is shown, because guessing a shorter time would sign people out early.
 */
export const staffIdleSeconds = () => current?.staffIdleSeconds;

/** The locale for dates, or undefined (the browser's own) if the config couldn't be loaded. */
export const locale = () => current?.locale;

/** The deployment's default time zone, or undefined if the config couldn't be loaded. */
export const deploymentTimeZone = () => current?.timeZone;

/** What staff call the patient identifier ("NHS number"), or a neutral name if the config couldn't be loaded. */
export const nationalIdLabel = () => current?.nationalId?.label ?? "National ID";

/**
 * The estimated time's seconds per question (S36), or undefined if the config couldn't be loaded:
 * then no estimate is shown. The number is the deployment's setting, never one of the web app's.
 */
export const secondsPerQuestion = () => current?.secondsPerQuestion;

/** The unit the deployment shows a measure in (glucose, temperature), or undefined: then the stored unit. */
export const observationUnit = (measure: string): string | undefined => current?.observationUnits?.[measure];

/** The paper a document's PDF is laid out for, or undefined if the config couldn't be loaded: then no PDF is made. */
export const paperSize = () => current?.paperSize;

/** EQ-5D-5L's value set id (S56), or "" (none, or no config): then the profile and scale are shown without an index. */
export const eq5d5lValueSet = () => current?.eq5d5lValueSet ?? "";

/** How staff sign in. Without the config (it couldn't be loaded), the dev login is tried. */
export const staffSignIn = (): { devLogin: boolean; cognito: Cognito | null } =>
  current?.staffSignIn ?? { devLogin: true, cognito: null };

export function resetConfigForTests() {
  current = undefined;
}
