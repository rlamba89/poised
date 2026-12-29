"""Tests for the session conductor's decisions (python3 -m unittest discover -s tools/conductor)."""

import tempfile
import unittest
from pathlib import Path
from unittest import mock

import conductor as c


class StatusLine(unittest.TestCase):
    def test_reads_the_last_status_line_of_an_agents_reply(self):
        reply = "Built it.\nSTATUS: READY_FOR_TEST\n- plan written\n- all tests pass"
        self.assertEqual(c.parse_status(reply), ("READY_FOR_TEST", ""))

    def test_keeps_what_follows_the_status_word(self):
        self.assertEqual(c.parse_status("STATUS: FAILURES 2\ndocs/x.md"), ("FAILURES", "2"))
        self.assertEqual(c.parse_status("STATUS: VERIFIED abc123 def456"), ("VERIFIED", "abc123 def456"))

    def test_a_lost_connection_is_told_apart_from_an_agent_that_gave_up(self):
        lost = "API Error: Can't reach the API server — check your internet or DNS (ENOTFOUND)"
        self.assertTrue(c.lost_connection(lost))
        self.assertTrue(c.lost_connection("API Error: Connection error. (ECONNRESET)"))
        self.assertFalse(c.lost_connection("I couldn't finish.\nSTATUS: BLOCKED tests fail"))
        self.assertFalse(c.lost_connection(None))

    def test_an_expired_sign_in_is_told_apart_from_a_crash(self):
        self.assertTrue(c.signed_out("Failed to authenticate: OAuth session expired and could not be refreshed"))
        self.assertTrue(c.signed_out("Invalid API key · Please run /login"))
        self.assertFalse(c.signed_out("API Error: Can't reach the API server (ENOTFOUND)"))
        self.assertFalse(c.signed_out("Checked the login page.\nSTATUS: ALL_PASSED"))
        self.assertFalse(c.signed_out(None))

    def test_a_reply_without_a_status_line_has_none(self):
        self.assertIsNone(c.parse_status("I ran out of time."))
        self.assertIsNone(c.parse_status(""))


def folder(files):
    """A session folder in a temp dir; files maps name -> text, written in order (later = newer)."""
    d = Path(tempfile.mkdtemp()) / "S99-example"
    d.mkdir()
    for i, (name, text) in enumerate(files.items()):
        p = d / name
        p.write_text(text)
        import os
        os.utime(p, (1_000_000 + i * 10, 1_000_000 + i * 10))
    return d


REPORT_CLEAN = "# S99 test report 2\n\n**Summary: 11 passed, 0 failed, 0 blocked** (T-01…)\n"
REPORT_FAILS = "# S99 test report 1\n\n**Summary: 20 passed, 2 failed, 1 blocked**\n"
VERIFY_FIX = "# S99 verification\n\n## Verification 1 (1 Dec 2026)\n\n**Verdict: Needs fixes.** Two faults.\n"
VERIFY_OK = (
    "# S99 verification\n\n## Verification 2 (4 Dec 2026)\n\n**Verdict: Verified.** All good.\n\n"
    "## Verification 1 (1 Dec 2026)\n\n**Verdict: Needs fixes.** Two faults.\n"
)


class SessionFolder(unittest.TestCase):
    def test_a_new_session_has_only_its_brief(self):
        f = c.read_folder(folder({"brief.md": "# S99\n\n**Ask Rahul first:**\n1. x?"}))
        self.assertEqual((f.reports, f.verifications), (0, 0))
        self.assertTrue(f.asks_first)
        self.assertFalse(f.has_answers or f.has_build_notes or f.has_test_plan)

    def test_counts_reports_and_reads_the_newest_ones_failures(self):
        f = c.read_folder(folder({
            "brief.md": "", "build-notes.md": "", "test-plan.md": "",
            "test-report-1.md": REPORT_FAILS, "test-report-2.md": REPORT_CLEAN,
        }))
        self.assertEqual(f.reports, 2)
        self.assertEqual(f.newest_report_failures, 0)

    def test_report_10_is_newer_than_report_9(self):
        files = {"brief.md": ""}
        for n in range(1, 11):
            files[f"test-report-{n}.md"] = REPORT_FAILS if n == 10 else REPORT_CLEAN
        self.assertEqual(c.read_folder(folder(files)).newest_report_failures, 2)

    def test_reads_a_report_whose_first_line_is_the_count_without_summary(self):
        report = "# S99 test report 2 (retest)\n\n**11 passed, 0 failed, 0 blocked.** The 4 cases...\n"
        f = c.read_folder(folder({"brief.md": "", "test-report-1.md": REPORT_FAILS, "test-report-2.md": report}))
        self.assertEqual(f.newest_report_failures, 0)

    def test_a_report_without_a_summary_counts_as_failed(self):
        f = c.read_folder(folder({"brief.md": "", "test-report-1.md": "# half written"}))
        self.assertIsNone(f.newest_report_failures)

    def test_reads_the_newest_verdict_and_counts_verifications(self):
        f = c.read_folder(folder({"brief.md": "", "verify.md": VERIFY_OK}))
        self.assertEqual((f.verifications, f.verdict), (2, "Verified"))
        f = c.read_folder(folder({"brief.md": "", "verify.md": VERIFY_FIX}))
        self.assertEqual((f.verifications, f.verdict), (1, "Needs fixes"))

    def test_reads_a_verdict_written_in_the_heading(self):
        # S59's verifier wrote "## Verification 1 (13 Dec 2026): **Verified**" and no Verdict line.
        verify = "# S99 verification\n\n## Verification 1 (13 Dec 2026): **Verified**\n\nReviewed...\n"
        f = c.read_folder(folder({"brief.md": "", "verify.md": verify}))
        self.assertEqual((f.verifications, f.verdict), (1, "Verified"))

    def test_a_heading_that_names_an_earlier_verification_is_not_one(self):
        verify = VERIFY_OK.replace("## Verification 1 (", "## Verification 1's findings: all fixed\n\n## Verification 1 (")
        self.assertEqual(c.read_folder(folder({"brief.md": "", "verify.md": verify})).verifications, 2)

    def test_knows_whether_the_verdict_is_newer_than_the_newest_report(self):
        f = c.read_folder(folder({"brief.md": "", "test-report-1.md": REPORT_CLEAN, "verify.md": VERIFY_FIX}))
        self.assertTrue(f.verdict_after_report)
        f = c.read_folder(folder({"brief.md": "", "verify.md": VERIFY_FIX, "test-report-2.md": REPORT_CLEAN}))
        self.assertFalse(f.verdict_after_report)

    def test_open_questions_are_ones_newer_than_the_answers(self):
        f = c.read_folder(folder({"brief.md": "", "answers.md": "a", "questions.md": "q"}))
        self.assertTrue(f.questions_open)
        f = c.read_folder(folder({"brief.md": "", "questions.md": "q", "answers.md": "a"}))
        self.assertFalse(f.questions_open)


class WhereASessionStands(unittest.TestCase):
    """The next step from the folder alone (a session started by hand, or no state file)."""

    def step(self, files):
        return c.infer_step(c.read_folder(folder(files)))

    def test_a_brief_with_questions_and_no_answers_waits_for_rahul(self):
        self.assertEqual(self.step({"brief.md": "**Ask Rahul first:**"}), "answer")

    def test_a_brief_without_open_questions_is_built(self):
        self.assertEqual(self.step({"brief.md": "scope"}), "build")
        self.assertEqual(self.step({"brief.md": "**Ask Rahul first:**", "answers.md": "a"}), "build")

    def test_open_builder_questions_wait_for_rahul(self):
        self.assertEqual(self.step({"brief.md": "", "build-notes.md": "", "questions.md": "q"}), "answer")

    def test_a_build_with_no_test_plan_carries_on_building(self):
        self.assertEqual(self.step({"brief.md": "", "build-notes.md": ""}), "build")

    def test_a_test_plan_with_no_report_is_tested(self):
        self.assertEqual(self.step({"brief.md": "", "build-notes.md": "", "test-plan.md": ""}), "test")

    def test_a_report_with_failures_is_fixed(self):
        base = {"brief.md": "", "build-notes.md": "", "test-plan.md": ""}
        self.assertEqual(self.step({**base, "test-report-1.md": REPORT_FAILS}), "fix-report")
        self.assertEqual(self.step({**base, "test-report-1.md": "# half written"}), "fix-report")

    def test_a_clean_report_is_finished_then_verified(self):
        base = {"brief.md": "", "build-notes.md": "", "test-plan.md": ""}
        self.assertEqual(self.step({**base, "test-report-1.md": REPORT_CLEAN}), "finish")

    def test_a_needs_fixes_verdict_newer_than_the_report_is_fixed(self):
        base = {"brief.md": "", "build-notes.md": "", "test-plan.md": "", "test-report-1.md": REPORT_CLEAN}
        self.assertEqual(self.step({**base, "verify.md": VERIFY_FIX}), "fix-verify")

    def test_a_retest_after_the_verdict_counts_again(self):
        files = {"brief.md": "", "build-notes.md": "", "test-plan.md": "", "verify.md": VERIFY_FIX}
        self.assertEqual(self.step({**files, "test-report-2.md": REPORT_CLEAN}), "finish")

    def test_a_verified_session_is_done(self):
        base = {"brief.md": "", "build-notes.md": "", "test-plan.md": "", "test-report-1.md": REPORT_CLEAN}
        self.assertEqual(self.step({**base, "verify.md": VERIFY_OK}), "done")


def facts(reports=0, verifications=0):
    return c.Folder(
        path=Path("."), asks_first=False, has_answers=True, questions_open=False, has_build_notes=True,
        has_test_plan=True, reports=reports, newest_report_failures=0, verifications=verifications,
        verdict=None, verdict_after_report=False,
    )


class AfterEachAgent(unittest.TestCase):
    """What the conductor does next, from the step that ran and the agent's STATUS line."""

    def after(self, step, status, reports=0, verifications=0, blocked_before=False):
        d = c.after(step, status, facts(reports, verifications), blocked_before=blocked_before)
        return d.next, d.stop

    def test_a_build_ready_for_test_is_tested(self):
        for step in ("build", "fix-report", "fix-verify", "answer"):
            self.assertEqual(self.after(step, ("READY_FOR_TEST", "")), ("test", None))

    def test_a_finish_is_followed_by_a_verification(self):
        self.assertEqual(self.after("finish", ("READY_FOR_TEST", "")), ("verify", None))

    def test_a_builder_question_stops_for_rahul(self):
        nxt, stop = self.after("build", ("NEEDS_ANSWER", ""))
        self.assertEqual(nxt, "answer")
        self.assertIn("questions.md", stop)

    def test_a_clean_test_round_is_finished(self):
        self.assertEqual(self.after("test", ("ALL_PASSED", ""), reports=1), ("finish", None))

    def test_failures_go_back_to_a_builder_until_the_sixth_report(self):
        self.assertEqual(self.after("test", ("FAILURES", "2"), reports=5), ("fix-report", None))
        nxt, stop = self.after("test", ("FAILURES", "2"), reports=6)
        self.assertEqual(nxt, "fix-report")
        self.assertIn("6 test reports", stop)

    def test_a_blocked_test_round_is_run_once_more_on_a_restarted_app(self):
        self.assertEqual(self.after("test", ("BLOCKED", "app down")), ("test", None))
        nxt, stop = self.after("test", ("BLOCKED", "app down"), blocked_before=True)
        self.assertEqual(nxt, "test")
        self.assertIn("app down", stop)

    def test_a_verified_session_is_done(self):
        self.assertEqual(self.after("verify", ("VERIFIED", "abc def"), verifications=1), ("done", None))

    def test_needs_fixes_goes_back_to_a_builder_until_the_third_verification(self):
        self.assertEqual(self.after("verify", ("NEEDS_FIXES", ""), verifications=2), ("fix-verify", None))
        nxt, stop = self.after("verify", ("NEEDS_FIXES", ""), verifications=3)
        self.assertEqual(nxt, "fix-verify")
        self.assertIn("3 verifications", stop)

    def test_blocked_or_silent_agents_stop_on_the_same_step(self):
        self.assertEqual(self.after("verify", ("BLOCKED", "no db")), ("verify", "verifier BLOCKED: no db"))
        nxt, stop = self.after("build", None)
        self.assertEqual(nxt, "build")
        self.assertIn("no STATUS", stop)


class StatusFromTheFolder(unittest.TestCase):
    """An agent that wrote its file but lost the network before its STATUS line (S58, 8 Dec)."""

    def test_a_new_clean_report_counts_as_all_passed(self):
        self.assertEqual(c.status_from_folder("test", facts(reports=7), self.report(8, 0)), ("ALL_PASSED", ""))

    def test_a_new_report_with_failures_counts_as_failures(self):
        self.assertEqual(c.status_from_folder("test", facts(reports=7), self.report(8, 2)), ("FAILURES", "2"))

    def test_no_new_report_or_an_unreadable_one_is_no_status(self):
        self.assertIsNone(c.status_from_folder("test", facts(reports=8), self.report(8, 0)))
        self.assertIsNone(c.status_from_folder("test", facts(reports=7), self.report(8, None)))

    def test_only_a_testers_report_is_read(self):
        # A verifier's Verified needs its commits, and a builder's work its tests: neither is read.
        self.assertIsNone(c.status_from_folder("verify", facts(reports=7), self.report(8, 0)))
        self.assertIsNone(c.status_from_folder("fix-report", facts(reports=7), self.report(8, 0)))

    def report(self, n, failures):
        f = facts(reports=n)
        f.newest_report_failures = failures
        return f


class Prompts(unittest.TestCase):
    """Each agent is a new process: its prompt names its skill, its message and its rules."""

    def prompt(self, step, reports=0, browser=None):
        return c.prompt(step, "S58", facts(reports=reports), browser=browser)

    def test_builders_run_build_session_in_automatic_mode_with_the_conductors_message(self):
        cases = {
            "build": None,
            "fix-report": "Test report 3 is ready.",
            "finish": "Test report 3 is ready, all passed.",
            "fix-verify": "Verification found problems: read `verify.md`",
            "answer": "Answers are in `answers.md`.",
        }
        for step, message in cases.items():
            p = self.prompt(step, reports=3)
            self.assertIn("`build-session` skill with the arguments `S58 auto`", p, step)
            self.assertIn("new builder process", p, step)
            if message:
                self.assertIn(message, p, step)

    def test_the_first_test_round_tests_and_later_ones_retest(self):
        self.assertIn("`manual-test` skill with the arguments `S58 auto`", self.prompt("test", reports=0))
        self.assertIn("`manual-test` skill with the arguments `S58 retest auto`", self.prompt("test", reports=2))

    def test_the_verifier_runs_verify_session(self):
        self.assertIn("`verify-session` skill with the arguments `S58 auto`", self.prompt("verify"))

    def test_the_verifier_does_its_own_review_without_the_code_review_skill(self):
        # S58, 12 Dec: a verifier waited 9 hours on the code-review skill's background reviewers.
        self.assertIn("Don't run the `code-review` skill", self.prompt("verify"))
        self.assertNotIn("code-review", self.prompt("test"))

    def test_the_chrome_rahul_chose_is_named_to_browser_users_only(self):
        self.assertIn('named "trk"', self.prompt("test", browser="trk"))
        self.assertIn('named "trk"', self.prompt("verify", browser="trk"))
        self.assertNotIn("trk", self.prompt("build", browser="trk"))

    def test_every_prompt_forbids_pushing_and_asks_for_a_status_line(self):
        for step in ("build", "test", "verify", "finish", "fix-report", "fix-verify", "answer"):
            p = self.prompt(step)
            self.assertIn("Never push", p, step)
            self.assertIn("STATUS:", p, step)


README = """
| ID | Plan | Builds | Needs | Status |
| --- | --- | --- | --- | --- |
| [S57](S57-proms-plans-baseline/brief.md) | C9 | x | y | **Verified 4 Dec** |
| [S58](S58-proms-followups/brief.md) | C9 | x | y | Not started |
| [S59](S59-proms-results/brief.md) | C9 | x | y | Not started |
Text naming [S12](S12-x/brief.md) in a sentence isn't a row.
"""


class RunOrder(unittest.TestCase):
    def test_the_run_order_is_the_tables_rows(self):
        self.assertEqual(c.run_order(README), ["S57", "S58", "S59"])

    def test_a_range_runs_from_one_session_to_another(self):
        self.assertEqual(c.session_range(README, "S58", "S59"), ["S58", "S59"])
        self.assertEqual(c.session_range(README, "S58", None), ["S58"])
        self.assertEqual(c.session_range(README, "S57", None), ["S57"])

    def test_an_unknown_or_backwards_range_is_refused(self):
        with self.assertRaises(ValueError):
            c.session_range(README, "S99", None)
        with self.assertRaises(ValueError):
            c.session_range(README, "S59", "S58")

    def test_the_session_before(self):
        self.assertEqual(c.previous(README, "S58"), "S57")
        self.assertIsNone(c.previous(README, "S57"))


class Network(unittest.TestCase):
    """S64 stopped twice (25 and 26 Dec): the lid was closed, so the Mac woke for a few seconds at a
    time, and the wait for the network gave up after three hours."""

    def wait(self, online, asleep=lambda n: 0):
        """Run the wait on made-up clocks. online(n): what the nth look finds; asleep(n): how long
        the Mac also slept during the nth pause between looks."""
        wall, awake, checks, pauses = [0.0], [0.0], [0], [0]

        def sleep(s):
            pauses[0] += 1
            awake[0] += s
            wall[0] += s + asleep(pauses[0])

        def is_online():
            checks[0] += 1
            return online(checks[0])

        c.wait_for_network(is_online, sleep=sleep, wall=lambda: wall[0], awake=lambda: awake[0])
        return checks[0], pauses[0], wall[0]

    def test_an_outage_of_any_length_is_waited_out(self):
        checks, _, seconds = self.wait(lambda n: n > 5000)
        self.assertGreater(checks, 5000)
        self.assertGreater(seconds, 24 * 3600)

    def test_a_steady_network_is_waited_for_not_one_answer(self):
        checks, _, _ = self.wait(lambda n: n != 2)  # it drops again after the first answer
        self.assertGreaterEqual(checks, 2 + c.STEADY_CHECKS)

    def test_a_mac_that_only_wakes_for_a_moment_is_not_back(self):
        # Online at every look, but asleep for a quarter of an hour in each of the first 50 pauses.
        _, pauses, _ = self.wait(lambda n: True, asleep=lambda n: 900 if n <= 50 else 0)
        self.assertEqual(pauses, 50 + c.STEADY_CHECKS)

    def test_lost_connections_never_use_up_the_attempts(self):
        lost = "API Error: Can't reach the API server — check your internet or DNS (ENOTFOUND)"
        replies = [(lost, "finished")] * 12 + [("STATUS: VERIFIED", "finished")]
        with tempfile.TemporaryDirectory() as d, mock.patch.object(c, "ROOT", Path(d)), \
                mock.patch.object(c, "STATE", Path(d)), mock.patch.object(c, "wait_for_network"), \
                mock.patch.object(c.time, "sleep"), mock.patch.object(c, "stream", side_effect=replies):
            run = c.Run(browser=None, dry_run=False)
            with mock.patch.object(run, "log"):
                self.assertEqual(run.run_agent("S01", "verify", "go", 1), "STATUS: VERIFIED")


class Ports(unittest.TestCase):
    """S59 and S60 stopped three times on a busy port: an agent's own make dev left running after it
    was stopped, or the conductor's app still closing when the ports were checked."""

    def test_a_make_dev_the_conductors_agents_started_is_its_to_stop(self):
        env = {
            101: "node vite PATH=/bin POISED_CONDUCTOR=1 HOME=/Users/x",  # an agent's, left running
            102: "api PATH=/bin HOME=/Users/x",  # Rahul's own make dev
            103: "node x.js NOT_POISED_CONDUCTOR=1",
        }
        self.assertEqual(c.split_listeners(env), ([101], [102, 103]))

    def test_ports_that_close_a_moment_later_are_waited_for(self):
        open_until = {8080: 3, 3000: 0}  # 8080 closes on the 3rd look
        looks = {8080: 0, 3000: 0}

        def is_open(p):
            looks[p] += 1
            return looks[p] < open_until[p]

        self.assertEqual(c.wait_until_free([3000, 8080], 60, is_open, sleep=lambda s: None), [])

    def test_a_port_that_stays_busy_is_reported_when_the_wait_runs_out(self):
        clock = [0.0]

        def sleep(s):
            clock[0] += s

        busy = c.wait_until_free([3000, 8080], 60, lambda p: p == 8080, sleep=sleep, clock=lambda: clock[0])
        self.assertEqual(busy, [8080])
        self.assertGreaterEqual(clock[0], 60)


if __name__ == "__main__":
    unittest.main()
