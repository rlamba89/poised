// What the idle warning shows, as plain functions (S63). The session itself is the server's: it
// ends 30 minutes after the last request (GET /api/config's staffIdleSeconds) and 12 hours after
// signing in. Two minutes before the idle end, the page warns, with Stay signed in.

/** How long before the session ends the warning appears, in seconds (Rahul, 22 Dec: answers 1). */
export const WARN_BEFORE = 120;

/** How often the page looks at the clock while nothing is warned about, in milliseconds. */
export const CHECK_EVERY = 10_000;

/** What the page should do about the session now. */
export type IdleState =
  | { show: false }
  | { show: true; secondsLeft: number }
  | { show: "ended" };

/**
 * Where the session stands, from how long it has been idle and how long idle it may be.
 *   - no limit (the config couldn't be loaded): nothing is shown, because guessing a shorter
 *     limit would warn people who aren't about to be signed out;
 *   - inside the last WARN_BEFORE seconds: the warning, with how long is left;
 *   - past the limit: ended — the server has already refused the next request.
 */
export function idleState(idleSeconds: number, limit: number | undefined): IdleState {
  if (!limit || limit <= 0) return { show: false };
  const left = limit - idleSeconds;
  if (left <= 0) return { show: "ended" };
  if (left > WARN_BEFORE) return { show: false };
  return { show: true, secondsLeft: Math.ceil(left) };
}

/** "2 minutes", "90 seconds", "1 second": how long is left, for the warning. */
export function timeLeftWords(secondsLeft: number): string {
  const s = Math.max(0, Math.round(secondsLeft));
  if (s >= 120 && s % 60 === 0) return `${s / 60} minutes`;
  return `${s} ${s === 1 ? "second" : "seconds"}`;
}

/** The line the warning shows. */
export const warningText = (secondsLeft: number) =>
  `You'll be signed out in ${timeLeftWords(secondsLeft)} because you haven't used Preopsis for a while.`;

/** The line /login shows after an idle sign-out. */
export const signedOutText = "You were signed out because you hadn't used Preopsis for a while. Please sign in again.";
