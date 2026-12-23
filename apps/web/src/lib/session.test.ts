import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  announceSignOut, clearRefusal, holdSignOut, idleSeconds, isStaffRequest, leaveForLogin,
  noteForLogin, onSignOutElsewhere, refusal, resetSessionForTests, staffRequestMade, staffUnauthorized,
} from "./session";

// A browser tab's bits and pieces (Vitest runs in Node).
type Channel = { postMessage: (d: unknown) => void; close: () => void; onmessage: ((e: MessageEvent) => void) | null };
const channels: Channel[] = [];
const CHANNEL = "poised.staff-session";

function fakeBrowser(pathname = "/o/1/h/2/episodes") {
  const store = new Map<string, string>();
  vi.stubGlobal("sessionStorage", {
    getItem: (k: string) => store.get(k) ?? null,
    setItem: (k: string, v: string) => void store.set(k, v),
    removeItem: (k: string) => void store.delete(k),
  });
  const replace = vi.fn();
  vi.stubGlobal("window", { location: { pathname, replace } });
  const root = { replaceChildren: vi.fn() };
  vi.stubGlobal("document", { getElementById: (id: string) => (id === "root" ? root : null) });
  channels.length = 0;
  vi.stubGlobal(
    "BroadcastChannel",
    class {
      onmessage: ((e: MessageEvent) => void) | null = null;
      constructor(public name: string) {
        channels.push(this as unknown as Channel);
      }
      postMessage(data: unknown) {
        // Every other open channel hears it, as the browser's own does.
        for (const c of channels) if ((c as unknown) !== (this as unknown)) c.onmessage?.({ data } as MessageEvent);
      }
      close() {
        channels.splice(channels.indexOf(this as unknown as Channel), 1);
      }
    },
  );
  return { replace, root };
}

// Another tab of the same browser: it has its own copy of this module, so a channel of its own is
// how the fake stands in for one (announceSignOut's own tab is the one that must stay quiet).
const anotherTabSignsOut = () => new BroadcastChannel(CHANNEL).postMessage("signed-out");

function anotherTabListening() {
  const heard = vi.fn();
  const c = new BroadcastChannel(CHANNEL);
  c.onmessage = (e: MessageEvent) => heard(e.data);
  return heard;
}

beforeEach(() => {
  resetSessionForTests();
});
afterEach(() => vi.unstubAllGlobals());

describe("which requests are the staff session's", () => {
  it("counts the staff API, not the patient's and not the ones needing no sign-in", () => {
    for (const p of ["/me", "/o/1/h/2/episodes", "/admin/orgs", "/logout", "/codes?q=a"]) {
      expect(isStaffRequest(p), p).toBe(true);
    }
    for (const p of ["/p/home", "/p/episodes/1", "/config", "/health", "/dev/users", "/dev/login", "/auth/callback", "/qa/messages", "/qa/jobs"]) {
      expect(isStaffRequest(p), p).toBe(false);
    }
  });
});

describe("the idle clock", () => {
  it("counts from the last answered staff request", () => {
    vi.useFakeTimers();
    try {
      staffRequestMade();
      vi.advanceTimersByTime(90_000);
      expect(idleSeconds()).toBeCloseTo(90, 1);
      staffRequestMade();
      expect(idleSeconds()).toBeCloseTo(0, 1);
    } finally {
      vi.useRealTimers();
    }
  });
});

describe("leaving for /login", () => {
  it("empties the page and goes there, leaving a line to show", () => {
    const { replace, root } = fakeBrowser();
    leaveForLogin("Your session has expired. Please sign in again.");
    expect(root.replaceChildren).toHaveBeenCalled();
    expect(replace).toHaveBeenCalledWith("/login");
    expect(refusal()).toBe("Your session has expired. Please sign in again.");
    clearRefusal();
    expect(refusal()).toBe("");
  });

  it("does nothing when the page is already /login", () => {
    const { replace, root } = fakeBrowser("/login");
    leaveForLogin();
    expect(replace).not.toHaveBeenCalled();
    expect(root.replaceChildren).not.toHaveBeenCalled();
  });

  it("still works where the browser blocks storage", () => {
    const { replace } = fakeBrowser();
    vi.stubGlobal("sessionStorage", {
      getItem() { throw new Error("blocked"); },
      setItem() { throw new Error("blocked"); },
      removeItem() { throw new Error("blocked"); },
    });
    expect(refusal()).toBe("");
    noteForLogin("anything");
    clearRefusal();
    leaveForLogin("anything");
    expect(replace).toHaveBeenCalledWith("/login");
  });
});

describe("telling the other tabs", () => {
  it("another tab's sign-out reaches this one, until it stops listening", () => {
    fakeBrowser();
    const here = vi.fn();
    const stop = onSignOutElsewhere(here);
    anotherTabSignsOut();
    expect(here).toHaveBeenCalledTimes(1);
    stop();
    anotherTabSignsOut();
    expect(here).toHaveBeenCalledTimes(1); // it stopped listening
  });

  it("the tab that announces never acts on its own message (S63 verification 1, F-1)", () => {
    // BroadcastChannel delivers to every other channel object of the same name in the same origin,
    // including the ones in the tab that posted. If this tab's own guard acted on it, Sign out's
    // page load of /login would cancel the navigation to the managed login's /logout, and Cognito
    // would stay signed in on a shared computer.
    fakeBrowser();
    const here = vi.fn();
    onSignOutElsewhere(here);
    announceSignOut();
    expect(here).not.toHaveBeenCalled();
  });

  it("listens again once a staff request shows the tab stayed", () => {
    // A 401 on /login itself announces but goes nowhere (there is nothing to leave for), and the
    // person can sign in again in that very page: this tab must follow the others from then on.
    fakeBrowser("/login");
    const here = vi.fn();
    onSignOutElsewhere(here);
    announceSignOut();
    staffRequestMade();
    anotherTabSignsOut();
    expect(here).toHaveBeenCalledTimes(1);
  });

  it("is harmless where BroadcastChannel isn't there", () => {
    fakeBrowser();
    vi.stubGlobal("BroadcastChannel", undefined);
    const stop = onSignOutElsewhere(vi.fn());
    expect(() => {
      announceSignOut();
      stop();
    }).not.toThrow();
  });
});

describe("a 401 from the staff API", () => {
  it("empties this page, goes to /login and tells the other tabs", () => {
    const { replace } = fakeBrowser();
    const otherTab = anotherTabListening();
    staffUnauthorized("Your session has expired. Please sign in again.");
    expect(replace).toHaveBeenCalledWith("/login");
    expect(otherTab).toHaveBeenCalledWith("signed-out");
    expect(refusal()).toBe("Your session has expired. Please sign in again.");
  });

  it("leaves the page alone while the caller deals with it (the sign-in callback)", async () => {
    const { replace } = fakeBrowser();
    await holdSignOut(async () => {
      staffUnauthorized("whatever");
    });
    expect(replace).not.toHaveBeenCalled();
    // Once it's finished, a 401 leaves as usual again.
    staffUnauthorized("whatever");
    expect(replace).toHaveBeenCalledWith("/login");
  });
});
