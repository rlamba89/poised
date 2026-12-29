"""The session conductor: runs one or more work sessions (S58…) with no one watching.

Each role is a fresh headless `claude -p` process that has seen nothing before it: a builder, a
new tester every round, a new verifier every verification. Where a session stands is read from
its folder (docs/sessions/<id>-<slug>/) and a small state file in .conductor/, so a run that
stops (a crash, a limit, a question for Rahul) carries on when the same command is run again.

Run it with `make run-sessions FROM=S58 [TO=S59]`. The decisions are pure functions, tested in
test_conductor.py; the rest only runs processes.
"""

import re
from dataclasses import dataclass
from pathlib import Path

STATUS_RE = re.compile(r"^STATUS:[ \t]*([A-Z_]+)[ \t]*(.*?)[ \t]*$", re.MULTILINE)


LOST_RE = re.compile(r"^API Error:.*(ENOTFOUND|ECONNRESET|ECONNREFUSED|ETIMEDOUT|Connection error|Can't reach)",
                     re.MULTILINE)


def lost_connection(reply):
    """True when the agent ended because Claude's API couldn't be reached (the Mac's network),
    not because of anything in the session: wait for the network and run it again, free."""
    return bool(reply) and not parse_status(reply) and bool(LOST_RE.search(reply))


SIGNED_OUT_RE = re.compile(r"Failed to authenticate|OAuth session expired|Invalid API key|Please run /login",
                           re.IGNORECASE)


def signed_out(reply):
    """True when the agent ended because the `claude` command line is no longer signed in (S58,
    13 Dec: "OAuth session expired"): no retry can work until Rahul signs in again."""
    return bool(reply) and not parse_status(reply) and bool(SIGNED_OUT_RE.search(reply))


def parse_status(reply):
    """The last `STATUS: WORD rest` line of an agent's reply, as (WORD, rest), or None."""
    found = STATUS_RE.findall(reply or "")
    return found[-1] if found else None


@dataclass
class Folder:
    """What a session folder says about where the session stands."""

    path: Path
    asks_first: bool  # the brief has an "Ask Rahul first" list
    has_answers: bool
    questions_open: bool  # a questions.md newer than answers.md
    has_build_notes: bool
    has_test_plan: bool
    reports: int  # test-report-<n>.md files, in total
    newest_report_failures: "int | None"  # None: no summary line (count it as failed)
    verifications: int  # "## Verification <n>" sections in verify.md
    verdict: "str | None"  # the newest: "Verified" or "Needs fixes"
    verdict_after_report: bool  # verify.md is newer than the newest test report


# The report's first count, "N passed, M failed", with or without "Summary:" before it.
SUMMARY_RE = re.compile(r"\d+ passed, (\d+) failed", re.IGNORECASE)
# The newest verdict: a "**Verdict: Verified.**" line, or in the heading itself,
# "## Verification 1 (13 Dec 2026): **Verified**" (S59's verifier).
VERDICT_RE = re.compile(r"\*\*Verdict:\s*(Verified|Needs fixes)|^## Verification \d+[^\n]*\*\*(Verified|Needs fixes)",
                        re.IGNORECASE | re.MULTILINE)


def read_folder(path):
    path = Path(path)

    def text(name):
        p = path / name
        return p.read_text() if p.exists() else ""

    def mtime(p):
        return p.stat().st_mtime if p.exists() else 0

    reports = sorted(path.glob("test-report-*.md"), key=lambda p: int(re.findall(r"\d+", p.stem)[-1]))
    failures = None
    if reports:
        m = SUMMARY_RE.search(reports[-1].read_text())
        failures = int(m.group(1)) if m else None

    verify = text("verify.md")
    verdict = VERDICT_RE.search(verify)
    questions, answers = path / "questions.md", path / "answers.md"
    return Folder(
        path=path,
        asks_first="Ask Rahul first" in text("brief.md"),
        has_answers=answers.exists(),
        questions_open=questions.exists() and mtime(questions) > mtime(answers),
        has_build_notes=(path / "build-notes.md").exists(),
        has_test_plan=(path / "test-plan.md").exists(),
        reports=len(reports),
        newest_report_failures=failures,
        # "## Verification 2 — 6 Dec", not "## Verification 1's findings" (S58's second verdict)
        verifications=len(re.findall(r"^## Verification \d+(?:\s|$)", verify, re.MULTILINE)),
        verdict=(verdict.group(1) or verdict.group(2)).capitalize() if verdict else None,
        verdict_after_report=bool(verify) and mtime(path / "verify.md") > (mtime(reports[-1]) if reports else 0),
    )


def infer_step(f):
    """The next step, from the folder alone: answer, build, test, fix-report, finish, fix-verify, done."""
    if f.verdict == "Verified":
        return "done"
    if f.questions_open or (f.asks_first and not f.has_answers):
        return "answer"
    if not (f.has_build_notes and f.has_test_plan):
        return "build"
    if f.verdict == "Needs fixes" and f.verdict_after_report:
        return "fix-verify"
    if f.reports == 0:
        return "test"
    if f.newest_report_failures != 0:
        return "fix-report"
    return "finish"


# Rahul, 5 Dec 2026: stop for him after the 6th test report or the 3rd verification that still fails.
MAX_REPORTS = 6
MAX_VERIFICATIONS = 3

ROLE = {"test": "tester", "verify": "verifier"}  # every other step is a builder's


@dataclass
class Decision:
    next: str  # the step to run next
    stop: "str | None" = None  # why the run stops for Rahul before running it, if it does


def status_from_folder(step, before, now):
    """A tester's status from the report it wrote, when its reply had no STATUS line: it can lose
    the network after writing the report and before its last message (S58, 8 Dec: report 8 passed,
    then three retests were lost to outages). Only a tester's report is read: a verifier's Verified
    needs its commits, and a builder's work its tests."""
    if step != "test" or now.reports <= before.reports or now.newest_report_failures is None:
        return None
    n = now.newest_report_failures
    return ("ALL_PASSED", "") if n == 0 else ("FAILURES", str(n))


def after(step, status, f, blocked_before=False):
    """What comes after `step`, given the agent's parsed STATUS and the folder read afterwards."""
    role = ROLE.get(step, "builder")
    if status is None:
        return Decision(step, f"the {role} ended with no STATUS line (after its retries)")
    word, rest = status
    if word == "BLOCKED":
        if step == "test" and not blocked_before:
            return Decision("test")  # once more, on a restarted app
        return Decision(step, f"{role} BLOCKED: {rest}".strip())
    if role == "builder":
        if word == "NEEDS_ANSWER":
            return Decision("answer", f"the builder has questions: answer {f.path}/questions.md in answers.md")
        if word == "READY_FOR_TEST":
            return Decision("verify" if step == "finish" else "test")
    if role == "tester":
        if word == "ALL_PASSED":
            return Decision("finish")
        if word == "FAILURES":
            stop = f"{MAX_REPORTS} test reports and still failing" if f.reports >= MAX_REPORTS else None
            return Decision("fix-report", stop)
    if role == "verifier":
        if word == "VERIFIED":
            return Decision("done")
        if word == "NEEDS_FIXES":
            stop = f"{MAX_VERIFICATIONS} verifications and still needs fixes" if f.verifications >= MAX_VERIFICATIONS else None
            return Decision("fix-verify", stop)
    return Decision(step, f"the {role} ended with an unexpected STATUS: {word} {rest}".strip())


MESSAGES = {  # what the old in-chat conductor said to its builder; the skill knows each one
    "build": None,
    "fix-report": "Test report {n} is ready.",
    "finish": "Test report {n} is ready, all passed.",
    "fix-verify": "Verification found problems: read `verify.md`, fix them test-first.",
    "answer": "Answers are in `answers.md`.",
}

ENDINGS = {
    "builder": "`STATUS: READY_FOR_TEST`, `STATUS: NEEDS_ANSWER` or `STATUS: BLOCKED <reason>`, then at most 5 lines of summary",
    "tester": "`STATUS: ALL_PASSED`, `STATUS: FAILURES <n>` or `STATUS: BLOCKED <reason>`, then the report's path. "
    "Start the report with its count, e.g. `**Summary: 11 passed, 0 failed, 0 blocked**`",
    "verifier": "`STATUS: VERIFIED <commit hashes>`, `STATUS: NEEDS_FIXES` or `STATUS: BLOCKED <reason>`, then at most 5 lines of summary",
}


def prompt(step, sid, f, browser=None):
    """The whole prompt for the fresh `claude -p` process that runs `step` of session `sid`."""
    role = ROLE.get(step, "builder")
    skill, args = {
        "builder": ("build-session", f"{sid} auto"),
        "tester": ("manual-test", f"{sid} retest auto" if f.reports else f"{sid} auto"),
        "verifier": ("verify-session", f"{sid} auto"),
    }[role]
    lines = [
        f"You are the {role} for session {sid} in an automatic run by the script conductor "
        f"(tools/conductor). Invoke the `{skill}` skill with the arguments `{args}`, and follow it, "
        "including its \"Automatic mode\" section. Rahul isn't watching: never ask him anything.",
    ]
    if role == "builder":
        lines.append(
            "You are a new builder process: you haven't seen this session before. If `build-notes.md` "
            "exists, read it and carry on from where it stopped (the skill's \"Resuming\")."
        )
        if MESSAGES[step]:
            lines.append("Message from the conductor: " + MESSAGES[step].format(n=f.reports))
    else:
        lines.append("The conductor restarted `make dev` on the latest code just before you started.")
        if role == "verifier":
            # S58, 12 Dec: a verifier waited 9 hours on that skill's background reviewer agents.
            lines.append("Don't run the `code-review` skill: `verify-session` is the review. Read the diff yourself.")
        if browser:
            lines.append(
                f'Rahul chose the Chrome browser named "{browser}" for automatic runs. If several are '
                "connected, call list_connected_browsers and select_browser with that one's deviceId."
            )
    lines.append("Never push, never deploy, never send a real message.")
    lines.append(f"End your final message with one line, {ENDINGS[role]}.")
    return "\n\n".join(lines)


def run_order(readme):
    """Session IDs in the order of docs/sessions/README.md's tables (rows only, not prose)."""
    return re.findall(r"^\| \[(S\d+[a-z]?)\]", readme, re.MULTILINE)


def session_range(readme, first, last):
    order = run_order(readme)
    last = last or first
    if first not in order or last not in order or order.index(last) < order.index(first):
        raise ValueError(f"no such range in docs/sessions/README.md: {first} to {last}")
    return order[order.index(first) : order.index(last) + 1]


def previous(readme, sid):
    order = run_order(readme)
    i = order.index(sid)
    return order[i - 1] if i else None


# ---------------------------------------------------------------------------------------------
# The part that runs things. Not unit-tested: it only starts processes and reads their output.
# ---------------------------------------------------------------------------------------------

import argparse  # noqa: E402
import json  # noqa: E402
import os  # noqa: E402
import signal  # noqa: E402
import socket  # noqa: E402
import subprocess  # noqa: E402
import sys  # noqa: E402
import threading  # noqa: E402
import time  # noqa: E402
import urllib.request  # noqa: E402

ROOT = Path(__file__).resolve().parents[2]
SESSIONS = ROOT / "docs" / "sessions"
STATE = ROOT / ".conductor"  # gitignored: state, logs and each agent's full output
IDLE_MINUTES = 45  # an agent with no output for this long has stalled: kill it and retry
MAX_HOURS = 8  # the most any one agent may take
ATTEMPTS = 3  # an agent that crashes or stalls is retried, after these waits
RETRY_WAIT = (60, 300)
NETWORK_CHECK = 30  # seconds between two looks at the network while it's lost
STEADY_CHECKS = 5  # looks in a row that must find it, with no sleep between, before an agent starts
DOCKER_BIN = "/Applications/Docker.app/Contents/Resources/bin"  # not on agents' PATH (S50's run)


def now():
    return time.strftime("%d %b %H:%M")


class Run:
    def __init__(self, browser, dry_run):
        self.browser, self.dry_run = browser, dry_run
        self.app = None  # the make dev process group
        STATE.mkdir(exist_ok=True)
        os.environ["PATH"] = DOCKER_BIN + os.pathsep + os.environ["PATH"]
        os.environ[MARK] = "1"  # inherited by every agent and its make dev: see split_listeners

    # --- the log, the state file and Rahul's notifications -------------------------------------

    def log(self, sid, line):
        line = f"{now()}  {sid}: {line}"
        print(line, flush=True)
        with open(STATE / f"{sid}.log", "a") as fh:
            fh.write(line + "\n")

    def load(self, sid):
        p = STATE / f"{sid}.json"
        return json.loads(p.read_text()) if p.exists() else None

    def save(self, sid, state):
        (STATE / f"{sid}.json").write_text(json.dumps(state, indent=2))

    def notify(self, text):
        print("\a", end="", flush=True)
        subprocess.run(["osascript", "-e", f"display notification {json.dumps(text)} with title \"Conductor\""],
                       capture_output=True)

    # --- the app ----------------------------------------------------------------------------------

    def stop_app(self):
        if self.app:
            kill_group(self.app.pid, signal.SIGTERM)
            try:
                self.app.wait(30)
            except subprocess.TimeoutExpired:
                kill_group(self.app.pid, signal.SIGKILL)
        self.app = None

    def restart_app(self, sid):
        """Before every test round and verification, so the agent sees the latest Go code."""
        self.stop_app()
        if [p for p in APP_PORTS if port_open(p)] and stop_leftovers(APP_PORTS):
            self.log(sid, "stopped a make dev an earlier agent left running")
        busy = wait_until_free(APP_PORTS, PORT_WAIT)  # Rahul's own is never stopped
        if busy:
            return f"ports {busy} are in use: stop your own `make dev`, the conductor runs it"
        db = subprocess.run(["docker", "compose", "up", "-d", "--wait", "db"], cwd=ROOT, capture_output=True, text=True)
        if db.returncode:
            return "the database didn't start (is Docker running?):\n" + db.stderr[-2000:]
        seed = subprocess.run(["make", "migrate", "seed"], cwd=ROOT, capture_output=True, text=True)
        if seed.returncode:
            return "make migrate seed failed:\n" + seed.stdout[-2000:] + seed.stderr[-2000:]
        out = open(STATE / "dev.log", "w")
        self.app = subprocess.Popen(["make", "dev"], cwd=ROOT, stdout=out, stderr=subprocess.STDOUT,
                                    start_new_session=True)
        for url in ("http://localhost:8080/api/health", "http://localhost:3000"):
            if not wait_for(url, 180):
                return f"the app didn't come up ({url}); see .conductor/dev.log"
        self.log(sid, "app restarted")
        return None

    # --- one agent --------------------------------------------------------------------------------

    def run_agent(self, sid, step, text, number, settled=lambda: None):
        """Run one fresh `claude -p`; retry if it crashes or stalls. Returns its final reply or None."""
        chrome = ["--chrome"] if ROLE.get(step) else ["--no-chrome"]
        cmd = ["claude", "-p", text, *chrome, "--permission-mode", "auto",
               "--output-format", "stream-json", "--verbose"]
        attempt, run = 1, 0
        while True:
            run += 1
            out_path = STATE / sid / f"{number:02d}-{step}-{run}.jsonl"
            out_path.parent.mkdir(exist_ok=True)
            self.log(sid, f"{step}: agent started (attempt {attempt}), output in {out_path.relative_to(ROOT)}")
            reply, why = stream(cmd, out_path)
            if reply is not None and parse_status(reply):
                return reply
            if signed_out(reply):
                return reply  # no retry can sign in: the session stops for Rahul
            found = settled()  # its file is written, though its STATUS line never arrived
            if found:
                self.log(sid, f"{step}: no STATUS line, but its report says {' '.join(found).strip()}")
                return f"STATUS: {found[0]} {found[1]}".strip()
            if lost_connection(reply):  # never an attempt: a closed lid can cost any number of these
                self.log(sid, f"{step}: lost the connection to Claude's API; waiting for the network")
                wait_for_network()
                self.log(sid, f"{step}: the network is back")
                continue
            self.log(sid, f"{step}: attempt {attempt} ended without a STATUS line ({why})")
            if attempt == ATTEMPTS:
                return reply
            time.sleep(RETRY_WAIT[attempt - 1])
            attempt += 1

    # --- one session ------------------------------------------------------------------------------

    def session(self, readme, sid):
        """Run one session to Verified. Returns None when done, or why it stopped."""
        path = next(SESSIONS.glob(f"{sid}-*"), None)
        if not path:
            return f"no folder docs/sessions/{sid}-*"
        # The state file says where this run's conductor left the session. With none (a session
        # started by hand), or once the folder says Verified, the folder decides. To make the
        # folder decide again after working by hand, delete .conductor/<id>.json.
        state = self.load(sid)
        f = read_folder(path)
        if state is None or infer_step(f) == "done":
            state = {"step": infer_step(f), "tester_blocked": False, "agents": 0}
        prev = previous(readme, sid)
        if state["step"] != "done" and prev:
            pf = next(SESSIONS.glob(f"{prev}-*"), None)
            if not pf or read_folder(pf).verdict != "Verified":
                return f"the session before it, {prev}, isn't Verified"
        if state["step"] == "build" and not f.has_build_notes and git_dirty():
            return "`git status` isn't clean before a new session: commit or stash first"

        while state["step"] != "done":
            step = state["step"]
            if step == "answer":
                if f.questions_open or (f.asks_first and not f.has_answers):
                    what = "questions.md" if (path / "questions.md").exists() else "the brief's \"Ask Rahul first\""
                    return f"waiting for your answers to {what} (write them in {path.relative_to(ROOT)}/answers.md)"
                if not f.has_build_notes:  # the brief's questions, answered: build from scratch
                    state["step"] = step = "build"
            if ROLE.get(step):
                why = self.restart_app(sid)
                if why:
                    return why
            state["agents"] += 1
            self.save(sid, state)
            text = prompt(step, sid, f, browser=self.browser)
            if self.dry_run:
                print(f"--- {sid} next step: {step}\n{text}")
                return "dry run"
            before = f
            reply = self.run_agent(sid, step, text, state["agents"],
                                   settled=lambda: status_from_folder(step, before, read_folder(path)))
            f = read_folder(path)
            status = parse_status(reply or "") or status_from_folder(step, before, f)
            if status is None and signed_out(reply):
                self.save(sid, state)  # the same step again, once signed in
                return "the `claude` command line isn't signed in any more: run `claude auth login` in a terminal"

            d = after(step, status, f, blocked_before=state["tester_blocked"])
            self.log(sid, f"{step}: {' '.join(status) if status else 'no STATUS'} -> {d.next}")
            state["tester_blocked"] = step == "test" and status is not None and status[0] == "BLOCKED"
            state["step"] = d.next
            self.save(sid, state)
            if d.stop:
                return d.stop
            if d.next == "done":
                if git_dirty():
                    return "verified, but `git status` isn't clean after the commits"
                self.notify(f"{sid} verified and committed")
        self.log(sid, "Verified")
        return None


def stream(cmd, out_path):
    """Run cmd (claude -p ... stream-json), save every line, kill it if it stalls. (reply, why)."""
    proc = subprocess.Popen(cmd, cwd=ROOT, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True,
                            start_new_session=True)
    # time.monotonic() stops while the Mac sleeps, so a night asleep (5 Dec: a flat battery) is
    # never "no output for 45 minutes".
    last = [time.monotonic()]
    result = [None]

    def read():
        with open(out_path, "w") as fh:
            for line in proc.stdout:
                last[0] = time.monotonic()
                fh.write(line)
                fh.flush()
                try:
                    event = json.loads(line)
                except ValueError:
                    continue
                if event.get("type") == "result":
                    result[0] = event.get("result") or ""

    reader = threading.Thread(target=read, daemon=True)
    reader.start()
    start, why = time.monotonic(), "finished"
    while reader.is_alive():
        reader.join(30)
        if time.monotonic() - last[0] > IDLE_MINUTES * 60:
            why = f"no output for {IDLE_MINUTES} minutes"
            break
        if time.monotonic() - start > MAX_HOURS * 3600:
            why = f"ran past {MAX_HOURS} hours"
            break
    # Whatever happened, end the agent and anything it left running (e.g. a private dev server).
    kill_group(proc.pid, signal.SIGTERM)
    proc.wait()
    if result[0] is None and why == "finished":
        why = f"exit code {proc.returncode}"
    return result[0], why


def kill_group(pid, sig):
    """Signal a process and everything it started. A group that's already gone is fine: macOS says
    EPERM, not ESRCH, once its leader has exited."""
    try:
        os.killpg(pid, sig)
    except (ProcessLookupError, PermissionError):
        pass


def online():
    """Whether Claude's API answers on its port."""
    try:
        socket.create_connection(("api.anthropic.com", 443), timeout=10).close()
        return True
    except OSError:
        return False


def wait_for_network(is_online=online, sleep=time.sleep, wall=time.time, awake=time.monotonic):
    """Until Claude's API has answered STEADY_CHECKS times in a row on a Mac that stayed awake,
    however long that takes. With its lid closed a Mac wakes for a few seconds at a time, and an
    agent started then only loses the network again (S64, 25 and 26 Dec). monotonic() stops while
    a Mac sleeps, so a sleep shows as the two clocks drifting apart."""
    steady, drift = 0, wall() - awake()
    while steady < STEADY_CHECKS:
        sleep(NETWORK_CHECK)
        now = wall() - awake()
        slept, drift = now - drift > NETWORK_CHECK, now
        steady = 0 if slept or not is_online() else steady + 1


def port_open(port):
    with socket.socket() as s:
        s.settimeout(1)
        return s.connect_ex(("127.0.0.1", port)) == 0


# Every agent and the conductor's own make dev inherit this, so a make dev an agent left running
# (it outlives an agent stopped for a lost network, S60 14 Dec) can be told from Rahul's own.
MARK = "POISED_CONDUCTOR"
APP_PORTS = (3000, 8080, 8090)
PORT_WAIT = 60  # the conductor's app can take a few seconds to let go of its ports (S59, S60)


def split_listeners(env):
    """env maps each listening pid to its command and environment (`ps -E`): (ours, Rahul's)."""
    ours = [pid for pid, text in env.items() if f"{MARK}=1" in text.split()]
    return ours, [pid for pid in env if pid not in ours]


def wait_until_free(ports, seconds, is_open=port_open, sleep=time.sleep, clock=time.monotonic):
    """The ports still busy once they have all closed or the time has run out."""
    end = clock() + seconds
    while True:
        busy = [p for p in ports if is_open(p)]
        if not busy or clock() >= end:
            return busy
        sleep(2)


def listeners(ports):
    """{pid: command and environment} of what listens on the ports."""
    args = ["lsof", "-t", "-sTCP:LISTEN"] + [f"-iTCP:{p}" for p in ports]
    pids = {int(p) for p in subprocess.run(args, capture_output=True, text=True).stdout.split()}
    return {pid: subprocess.run(["ps", "-E", "-ww", "-o", "command=", "-p", str(pid)],
                                capture_output=True, text=True).stdout for pid in pids}


def stop_leftovers(ports):
    """Stop what the conductor's agents left listening on the app's ports; the pids it stopped."""
    ours, _ = split_listeners(listeners(ports))
    for sig in (signal.SIGTERM, signal.SIGKILL):
        for pid in ours:
            try:
                os.kill(pid, sig)
            except (ProcessLookupError, PermissionError):
                pass
        if not ours or not wait_until_free(ports, 20):
            break
    return ours


def wait_for(url, seconds):
    end = time.time() + seconds
    while time.time() < end:
        try:
            with urllib.request.urlopen(url, timeout=3):
                return True
        except OSError:
            time.sleep(2)
    return False


def git_dirty():
    out = subprocess.run(["git", "status", "--porcelain"], cwd=ROOT, capture_output=True, text=True).stdout
    return bool(out.strip())


def main(argv=None):
    ap = argparse.ArgumentParser(description="Run work sessions with fresh agents and no one watching.")
    ap.add_argument("first", help="the first session, e.g. S58")
    ap.add_argument("last", nargs="?", help="the last session (default: only the first)")
    ap.add_argument("--browser", default=os.environ.get("CONDUCTOR_BROWSER"),
                    help="the Claude in Chrome browser's name, when more than one is connected")
    ap.add_argument("--dry-run", action="store_true", help="print the next step's prompt and stop")
    args = ap.parse_args(argv)

    branch = subprocess.run(["git", "rev-parse", "--abbrev-ref", "HEAD"], cwd=ROOT, capture_output=True,
                            text=True).stdout.strip()
    if branch != "master":
        sys.exit(f"on branch {branch}, not master")
    readme = (SESSIONS / "README.md").read_text()
    run = Run(args.browser, args.dry_run)
    stopped, sid = None, args.first
    try:
        for sid in session_range(readme, args.first, args.last):
            stopped = run.session(readme, sid)
            if stopped:
                break
    except KeyboardInterrupt:
        stopped = "stopped by Ctrl-C"
    finally:
        run.stop_app()
    if stopped and stopped != "dry run":
        run.log(sid, "STOPPED: " + stopped)
        run.notify(f"{sid} stopped: {stopped[:120]}")
        print(f"\nWhen that's dealt with, run the same command again; it carries on from where it stopped.")
        sys.exit(2)
    if not stopped:
        run.notify(f"Run done: {args.first}" + (f" to {args.last}" if args.last else ""))


if __name__ == "__main__":
    main()
