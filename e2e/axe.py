"""The automatic accessibility check (session S67; PX-02, NFR-11: WCAG 2.2 AA).

`check(page, "the patient's home")` runs axe-core in the page and fails the journey on a
**serious or critical** fault. axe finds only part of what the standard asks for, so the session's
test plan also checks by hand: keyboard only, 200% zoom, 320 px wide, and VoiceOver on the
patient's form.

axe-core is a dev dependency of the repo (`npm install`), so nothing is downloaded while the
journeys run and the version is pinned in package-lock.json. The rules it runs are the WCAG 2.0,
2.1 and 2.2 A and AA rule sets; axe's own "best practice" rules are left out, because they aren't
the standard.

A page may hand in `ignore` for a selector whose fault isn't ours to fix: today only Mantine's
dropdown scroll box, where axe can't see the ARIA combobox pattern (the reason is written beside
the one call that does it). Nothing else is ignored, and nothing should be without a reason there.
"""

from pathlib import Path

from playwright.sync_api import Page
from playwright.sync_api import TimeoutError as PlaywrightTimeoutError

AXE = Path(__file__).resolve().parents[1] / "node_modules" / "axe-core" / "axe.min.js"

# WCAG 2.2 AA: every A and AA rule set axe knows, and nothing else.
TAGS = ["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"]

# A fault at or above this counts as a failure. axe's levels are minor, moderate, serious, critical.
FAILING = ("serious", "critical")


# How many frames in a row the page must be still before it is read. One is not enough: Playwright
# calls a dialog visible the moment it is in the page, and its fade starts a frame or two later, so
# the first look finds nothing running and axe reads #e3e3e3 on #f1f1f1 (a real run, caught in the
# suite but never on its own). Ten frames is about a sixth of a second.
STILL_FRAMES = 10


def settle(page: Page) -> None:
    """Waits for the page's fades to finish, so a window caught half-open isn't read as a contrast
    fault (a dialog at opacity 0.4 really is grey on grey, for a fifth of a second).

    The check runs once an animation frame: a transition that starts late puts the count back to
    nought, so the page has to be still, not merely still yet. A spinner animates for ever, so this
    gives up after four seconds rather than waiting for one.
    """
    try:
        page.wait_for_function(
            """(frames) => {
                const running = (document.getAnimations?.() ?? []).some((a) => a.playState === 'running');
                window.__axeStillFrames = running ? 0 : (window.__axeStillFrames ?? 0) + 1;
                return window.__axeStillFrames >= frames;
            }""",
            arg=STILL_FRAMES,
            timeout=4000,
        )
    except PlaywrightTimeoutError:
        pass
    page.evaluate("() => { window.__axeStillFrames = 0; }")


def run(page: Page, within: str | None = None, ignore: list[str] | None = None) -> list[dict]:
    """Every WCAG 2.2 AA fault axe finds on the page (or inside `within`), worst first."""
    if not AXE.exists():  # pragma: no cover - a setup problem, not a test failure
        raise RuntimeError(f"axe-core isn't installed: {AXE} is missing. Run `npm install` in the repo root.")
    settle(page)
    page.add_script_tag(path=str(AXE))
    context: object = within or {"exclude": [[s] for s in (ignore or [])]}
    if within and ignore:
        context = {"include": [[within]], "exclude": [[s] for s in ignore]}
    result = page.evaluate(
        """async ([context, tags]) => {
            const r = await window.axe.run(context, { runOnly: { type: 'tag', values: tags } });
            return r.violations.map((v) => ({
                id: v.id,
                impact: v.impact,
                help: v.help,
                nodes: v.nodes.slice(0, 5).map((n) => ({
                    target: n.target.join(' '),
                    html: n.html.slice(0, 200),
                    why: (n.any || []).concat(n.all || []).map((c) => c.message).join('; '),
                })),
            }));
        }""",
        [context, TAGS],
    )
    order = {"critical": 0, "serious": 1, "moderate": 2, "minor": 3}
    return sorted(result, key=lambda v: order.get(v["impact"], 4))


def describe(where: str, faults: list[dict]) -> str:
    lines = [f"{where}: {len(faults)} accessibility fault(s)"]
    for v in faults:
        lines.append(f"  [{v['impact']}] {v['id']}: {v['help']}")
        for n in v["nodes"]:
            lines.append(f"      {n['target']}")
            lines.append(f"      {n['html']}")
            if n.get("why"):
                lines.append(f"      why: {n['why']}")
    return "\n".join(lines)


def check(page: Page, where: str, within: str | None = None, ignore: list[str] | None = None) -> list[dict]:
    """Fails the journey if the page has a serious or critical WCAG 2.2 AA fault.

    Returns every fault found, so a journey can print or assert on the lesser ones too.
    """
    faults = run(page, within=within, ignore=ignore)
    bad = [v for v in faults if v["impact"] in FAILING]
    assert not bad, describe(where, bad)
    return faults
