import { describe, expect, it } from "vitest";
import { WARN_BEFORE, idleState, timeLeftWords, warningText } from "./idle";

// S63: the server ends a staff session 30 minutes after the last request; the page warns two
// minutes before, and once the limit has passed it stops pretending the person is signed in.
describe("idleState", () => {
  const limit = 1800;

  it("says nothing while there is more than two minutes left", () => {
    expect(idleState(0, limit)).toEqual({ show: false });
    expect(idleState(limit - WARN_BEFORE - 1, limit)).toEqual({ show: false });
  });

  it("warns inside the last two minutes, with the seconds left", () => {
    expect(idleState(limit - WARN_BEFORE, limit)).toEqual({ show: true, secondsLeft: WARN_BEFORE });
    expect(idleState(limit - 30.2, limit)).toEqual({ show: true, secondsLeft: 31 });
  });

  it("says the session has ended once the limit has passed", () => {
    expect(idleState(limit, limit)).toEqual({ show: "ended" });
    expect(idleState(limit + 600, limit)).toEqual({ show: "ended" });
  });

  it("shows nothing at all without a limit, rather than guessing one", () => {
    expect(idleState(9999, undefined)).toEqual({ show: false });
    expect(idleState(9999, 0)).toEqual({ show: false });
  });
});

describe("the warning's words", () => {
  it("counts in minutes only when they are whole", () => {
    expect(timeLeftWords(120)).toBe("2 minutes");
    expect(timeLeftWords(119)).toBe("119 seconds");
    expect(timeLeftWords(60)).toBe("60 seconds");
    expect(timeLeftWords(1)).toBe("1 second");
    expect(timeLeftWords(0)).toBe("0 seconds");
    expect(timeLeftWords(-3)).toBe("0 seconds");
  });

  it("says why, in plain words", () => {
    expect(warningText(120)).toBe("You'll be signed out in 2 minutes because you haven't used Preopsis for a while.");
  });
});
