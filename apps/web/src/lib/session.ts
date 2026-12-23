/**
 * What the browser knows about the staff session (S63).
 *
 * The session itself lives on the server (a `staff_sessions` row): 30 minutes idle, 12 hours at
 * most. This module is what the pages need around it:
 *
 *   - **the idle clock.** Every staff request counts as activity on the server, so the warning two
 *     minutes before counts from the last request too, never from the last mouse move: a page left
 *     open with somebody idly scrolling must still end.
 *   - **leaving for /login.** Any 401 from the staff API empties the page and goes there, so a list
 *     of patients can't stay readable in another tab after the session has ended (S12 test report 2).
 *   - **telling the other tabs** (`BroadcastChannel`), so signing out in one empties them all.
 *   - **the one line /login shows** about why you're there (the key is S12's, so /login reads it
 *     exactly as it always has).
 *
 * It imports nothing else of ours, so `lib/api.ts` can call it without an import loop.
 */

const CHANNEL = "poised.staff-session";
const SIGNED_OUT = "signed-out";
const NOTE = "poised.signin.refused";

// ---- the idle clock -------------------------------------------------------

let lastRequestAt = Date.now();

/** A staff request has just been answered: the server has touched the session, so has the browser. */
export const staffRequestMade = () => {
  lastRequestAt = Date.now();
  leaving = false; // it was answered, so this tab is signed in and isn't leaving after all
};

/** How long since the last staff request, in seconds. */
export const idleSeconds = () => (Date.now() - lastRequestAt) / 1000;

/**
 * Whether an API path is one of the app's own staff requests, so that it counts as activity and a
 * 401 on it empties the page. Not staff requests:
 *   - the patient's own routes (`/p/…`): their session is their own, and a 401 there is theirs;
 *   - the ones that need no sign-in at all (`/config`, `/health`, `/dev/…`, `/auth/…`);
 *   - the testers' tools (`/qa/…`), which aren't part of the clinical app and say "Sign in as a
 *     platform admin to use this page." with a link, which is more use than being sent to /login
 *     (S12; `features/qa/access.ts`).
 */
export const isStaffRequest = (path: string) => !/^\/(p\/|qa\/|config|health|dev\/|auth\/)/.test(path);

// ---- leaving the page -----------------------------------------------------

/**
 * Empties the page, so the copy the browser keeps for Back (its back/forward cache) shows nothing
 * of the signed-out person's work (S12 test report 1, finding 1: shared hospital workstations).
 * React's tree goes with it, which is fine: the browser is leaving.
 */
export function blankPage() {
  document.getElementById("root")?.replaceChildren();
}

/** The line /login shows next time, e.g. why the person was signed out (""  for none). */
export const refusal = (): string => {
  try {
    return sessionStorage.getItem(NOTE) ?? "";
  } catch {
    return ""; // a browser with storage blocked: the page still works, without the line
  }
};

/** /login has shown it: it isn't shown again. */
export const clearRefusal = () => {
  try {
    sessionStorage.removeItem(NOTE);
  } catch {
    /* nothing to clear */
  }
};

/** Leaves this line for /login. */
export function noteForLogin(message: string) {
  try {
    sessionStorage.setItem(NOTE, message);
  } catch {
    /* the page still goes to /login, without the line */
  }
}

// Whether this tab is on its way out, set by announceSignOut: it must then ignore its own
// announcement, because a BroadcastChannel message reaches every *other* channel object of the name
// in the origin, including the ones in the tab that posted it. Without this, Sign out's own
// StaffSessionGuard heard it and did a same-origin page load of /login, which cancels the navigation
// to the managed login's /logout — leaving Cognito signed in, so the next Sign in on a shared
// computer went straight back in as that person (S12 test report 1, finding 2; found again at S63
// verification 1, F-1). An answered staff request clears it again: the tab stayed.
let leaving = false;

/**
 * Empties this page and goes to /login, with a line saying why. It's a real page load, not a route
 * change, so nothing of the signed-out person is left in memory. Already on /login: nothing to do.
 */
export function leaveForLogin(note?: string) {
  if (note) noteForLogin(note);
  if (window.location.pathname === "/login") return;
  blankPage();
  window.location.replace("/login");
}

// ---- telling the other tabs ----------------------------------------------

function channel(): BroadcastChannel | null {
  try {
    return typeof BroadcastChannel === "undefined" ? null : new BroadcastChannel(CHANNEL);
  } catch {
    return null; // an old browser, or one that blocks it: the other tabs leave on their next 401
  }
}

/** Tells this browser's other tabs that the session has ended. This tab acts on its own leaving. */
export function announceSignOut() {
  leaving = true;
  const c = channel();
  if (!c) return;
  c.postMessage(SIGNED_OUT);
  c.close();
}

/** Runs `leave` when another tab says the session has ended. Returns a function that stops listening. */
export function onSignOutElsewhere(leave: () => void): () => void {
  const c = channel();
  if (!c) return () => undefined;
  c.onmessage = (e: MessageEvent) => {
    if (e.data === SIGNED_OUT && !leaving) leave();
  };
  return () => c.close();
}

// ---- a 401 from the staff API --------------------------------------------

let held = 0;

/**
 * Runs something that deals with its own 401, so the page isn't sent to /login underneath it: the
 * sign-in callback has to end the managed login's session first (S12 test report 1, finding 2).
 */
export async function holdSignOut<T>(run: () => Promise<T>): Promise<T> {
  held++;
  try {
    return await run();
  } finally {
    held--;
  }
}

/**
 * The staff API answered 401: the session has ended, here and in every other tab, which share the
 * one cookie. `lib/api.ts` calls this for every staff request.
 */
export function staffUnauthorized(note?: string) {
  if (held > 0) return;
  announceSignOut();
  leaveForLogin(note);
}

/** Starts the idle clock again, for tests. */
export const resetSessionForTests = () => {
  lastRequestAt = Date.now();
  held = 0;
  leaving = false;
};
