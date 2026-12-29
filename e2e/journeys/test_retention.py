"""Deleting old records (S64; EPI-06). A trust keeps an episode's data for its retentionYears,
counted from the day the episode was archived, and a daily job deletes it; a whole-trust admin sees
what is due in the next 90 days and can keep one record, with a reason.

This journey covers the screen and the hold only. It never runs the jobs eight years ahead: on a
long-lived local database that would delete every archived episode whose years are up, including
other journeys' (the local database is disposable, but the suite's other journeys aren't). The
deletion itself is proved by the API-to-database tests and by the manual test plan."""

import re

from playwright.sync_api import Page, expect

from support import sign_in, unique


def open_retention(page: Page, base: str) -> None:
    page.goto(f"{base}/settings")
    expect(page.get_by_role("heading", name="Settings")).to_be_visible()
    page.get_by_role("link", name="See what's due for deletion").click()
    expect(page.get_by_role("heading", name="Due for deletion")).to_be_visible()


def rows(page: Page):
    return page.get_by_role("table", name="Due for deletion").locator("tbody tr")


def test_an_admin_keeps_a_record_past_its_retention_period(page: Page, as_user):
    hq = as_user("Alex Author").published_hq("workflow-hq.json", f"E2E Retention {unique()}")
    cara = as_user("Cara Clinician")
    surname = f"Retention {unique()}"
    episode = cara.episode(hq, surname)
    alex = as_user("Alex Author")
    status = alex.h(f"/episodes/{episode['id']}")
    revision = alex.call("GET", status)["episode"]["revision"]
    alex.call("POST", f"{status}/archive", {"reason": "Not going ahead", "revision": revision})

    base = sign_in(page.context, "Ada Admin")
    open_retention(page, base)
    # Archived today, so it isn't due for eight years: the list looks only 90 days ahead.
    expect(page.get_by_text(re.compile(r"keeps an episode's data for 8 years"))).to_be_visible()
    expect(rows(page).filter(has_text=surname)).to_have_count(0)

    # "Show every archived episode" lists it whatever its date, so an admin can keep a record long
    # before its years are up (a complaint rarely waits for the last 90 days). The Patient box finds
    # it among a trust's thousands.
    page.get_by_label("Show every archived episode").check()
    page.get_by_label("Patient").fill(surname)
    page.get_by_role("button", name="Show", exact=True).click()
    row = rows(page).filter(has_text=surname)
    expect(row).to_have_count(1)
    expect(row).to_contain_text("Due")

    # Keep this record: the reason is required, then it shows with who kept it.
    row.get_by_role("button", name="Keep this record").click()
    expect(row.get_by_role("button", name="Keep this record")).to_be_disabled()
    row.get_by_label("Why is this record being kept?").fill(f"Complaint {surname}")
    row.get_by_role("button", name="Keep this record").click()
    row = rows(page).filter(has_text=surname)
    expect(row).to_contain_text("Kept")
    expect(row).to_contain_text(f"Complaint {surname}")
    expect(row).to_contain_text("Kept by Ada Admin")

    # A kept record is listed whatever its date, so it is there without the checkbox too.
    page.get_by_label("Show every archived episode").uncheck()
    expect(rows(page).filter(has_text=surname)).to_contain_text("Kept")

    # Stop keeping takes it off the list again (it isn't due for eight years).
    rows(page).filter(has_text=surname).get_by_role("button", name="Stop keeping").click()
    expect(rows(page).filter(has_text=surname)).to_have_count(0)


def test_show_with_nothing_new_to_look_for_still_lists(page: Page):
    """S65 test report 1, finding 2: Show cleared the list, but the page asked for a new one only
    when the search or the tick box had changed, so the spinner stayed for ever."""
    base = sign_in(page.context, "Ada Admin")
    open_retention(page, base)
    page.get_by_label("Show every archived episode").check()
    expect(rows(page).first).to_be_visible()  # ticking the box fetches by itself
    spinner = page.get_by_label("Loading what's due for deletion")
    for _ in range(2):
        with page.expect_response(re.compile(r"/retention\?all=true$")):
            page.get_by_role("button", name="Show", exact=True).click()
        expect(spinner).to_have_count(0)
        expect(rows(page).first).to_be_visible()


def test_a_clinician_cant_see_what_is_due_for_deletion(page: Page):
    base = sign_in(page.context, "Cara Clinician")
    page.goto(f"{base}/retention")
    expect(page.get_by_text("Only the trust's admins can see what's due for deletion")).to_be_visible()
    expect(page.get_by_role("table", name="Due for deletion")).to_have_count(0)


def test_a_refused_keep_says_so_beside_the_row(page: Page, as_user):
    """A refusal from Keep this record belongs beside the button that caused it (S64 test report 2,
    F1): as a page-level alert it landed above the fold, so keeping a record you had scrolled to
    looked as if nothing had happened."""
    hq = as_user("Alex Author").published_hq("workflow-hq.json", f"E2E Retention {unique()}")
    cara = as_user("Cara Clinician")
    surname = f"Retention {unique()}"
    episode = cara.episode(hq, surname)
    alex = as_user("Alex Author")
    status = alex.h(f"/episodes/{episode['id']}")
    revision = alex.call("GET", status)["episode"]["revision"]
    alex.call("POST", f"{status}/archive", {"reason": "Not going ahead", "revision": revision})

    base = sign_in(page.context, "Ada Admin")
    open_retention(page, base)
    expect(page.get_by_text(re.compile(r"keeps an episode's data for 8 years"))).to_be_visible()
    page.get_by_label("Show every archived episode").check()
    page.get_by_label("Patient").fill(surname)
    page.get_by_role("button", name="Show", exact=True).click()
    row = rows(page).filter(has_text=surname)
    expect(row).to_have_count(1)

    row.get_by_role("button", name="Keep this record").click()
    row.get_by_label("Why is this record being kept?").fill("x" * 1001)
    row.get_by_role("button", name="Keep this record").click()

    # The refusal is inside the row, under the box, so it is on screen wherever the row is.
    refusal = row.get_by_text("Keep the reason to 1000 characters or fewer.")
    expect(refusal).to_be_visible()
    expect(refusal).to_be_in_viewport()
    # Nothing was kept, and the box still holds what was typed so it can be shortened.
    expect(row).not_to_contain_text("Kept by")
    row.get_by_role("button", name="Cancel").click()
    expect(row.get_by_role("button", name="Keep this record")).to_be_visible()


def test_a_row_opens_the_episode_at_its_own_hospital(page: Page, as_user):
    """Verification 1, F-1: the list is the whole trust's, so a row has to link to the episode at
    **its own** hospital. Linking to the hospital in the address bar gave "Episode not found." for
    every row from another one, and the episode is the one thing an admin looks at before deciding
    to keep a record."""
    hq = as_user("Alex Author").published_hq("workflow-hq.json", f"E2E Retention {unique()}")
    surname = f"Retention A2 {unique()}"
    episode = as_user("Val Clinician", "Hospital A2").episode(hq, surname)
    alex = as_user("Alex Author", "Hospital A2")
    status = alex.h(f"/episodes/{episode['id']}")
    revision = alex.call("GET", status)["episode"]["revision"]
    alex.call("POST", f"{status}/archive", {"reason": "Not going ahead", "revision": revision})

    # Ada Admin is on Hospital A1; the archived record is at Hospital A2.
    base = sign_in(page.context, "Ada Admin")
    open_retention(page, base)
    page.get_by_label("Show every archived episode").check()
    page.get_by_label("Patient").fill(surname)
    page.get_by_role("button", name="Show", exact=True).click()
    row = rows(page).filter(has_text=surname)
    expect(row).to_have_count(1)
    expect(row).to_contain_text("Hospital A2")

    row.get_by_role("link", name=episode["name"]).click()
    expect(page.get_by_role("heading", name=episode["name"])).to_be_visible()
    expect(page.get_by_text("Episode not found.")).to_have_count(0)
    assert page.url.endswith(f"{alex.base}/episodes/{episode['id']}"), page.url
