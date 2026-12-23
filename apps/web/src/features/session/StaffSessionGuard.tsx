// The staff session on the page (S63): the idle warning, and leaving when another tab signs out.
//
// It sits inside AuthProvider, so every staff page has it: the hospital pages and the platform
// admin's console. The patient's pages have their own session and never mount it.
//
//   - **The idle warning.** The server ends a session 30 minutes after the last request, so the
//     warning counts from the last request too (lib/session's idle clock), not from the last mouse
//     move: a page nobody is really working in must still end. **Stay signed in** makes one request
//     (GET /api/me), which touches the session on the server; the page and anything typed stay.
//   - **The other tabs.** Signing out in one tab tells the others, which empty themselves and go to
//     /login, instead of leaving patient names on screen until somebody clicks (S12 test report 2).
import { useCallback, useEffect, useState } from "react";
import { Button, Group, Modal, Stack, Text } from "@mantine/core";
import { api } from "@/lib/api";
import { staffIdleSeconds } from "@/lib/config";
import { idleSeconds, leaveForLogin, onSignOutElsewhere } from "@/lib/session";
import { CHECK_EVERY, idleState, signedOutText, warningText } from "./idle";

export function StaffSessionGuard() {
  const [left, setLeft] = useState<number | null>(null); // seconds left, or null while nothing is warned about
  const [staying, setStaying] = useState(false);

  // Another tab signed out: this one shares the cookie, so its session has ended too.
  useEffect(() => onSignOutElsewhere(() => leaveForLogin()), []);

  const look = useCallback(() => {
    const state = idleState(idleSeconds(), staffIdleSeconds());
    if (state.show === "ended") {
      // This page empties itself, but says nothing to the other tabs: they share the session, and
      // another one may have been in use all along, which keeps it alive on the server. Whether it
      // has really ended is the server's to say, and its 401 is what sends the others away.
      leaveForLogin(signedOutText);
      return;
    }
    setLeft(state.show ? state.secondsLeft : null);
  }, []);

  // Every ten seconds while nothing is warned about, every second once the warning is up, so the
  // countdown moves. The idle clock is lib/api's: each answered staff request restarts it.
  useEffect(() => {
    look();
    const t = setInterval(look, left === null ? CHECK_EVERY : 1000);
    return () => clearInterval(t);
  }, [look, left]);

  const stay = async () => {
    setStaying(true);
    try {
      await api("/me"); // touches the session on the server; lib/api restarts the idle clock
      setLeft(null);
    } catch {
      // A 401 has already sent the page to /login; anything else is shown by the page itself.
    } finally {
      setStaying(false);
    }
  };

  return (
    <Modal opened={left !== null} onClose={stay} title="Are you still there?" withCloseButton={false} centered>
      <Stack>
        <Text role="status">{warningText(left ?? 0)}</Text>
        <Text size="sm" c="dimmed">Nothing you've typed is lost: staying signed in keeps this page as it is.</Text>
        <Group justify="flex-end">
          <Button onClick={stay} loading={staying}>Stay signed in</Button>
        </Group>
      </Stack>
    </Modal>
  );
}
