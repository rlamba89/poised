"""Staff sessions that really end (S63; NFR-04, NFR-05).

A staff session is a row on the server now, not just a signed cookie, so:
  - signing out in one tab empties the other tabs and sends them to /login, instead of leaving a
    list of patient names readable until somebody clicks (S12 test report 2);
  - a copy of the cookie stops working the moment that session ends;
  - a trust's admin can sign someone out of every browser from the Staff page.

The dev login only (local): on QA each test user signs in through Cognito once per run and the
whole run shares that cookie, so a journey that signs them out would sign the later journeys out
too (support.session_cookie). The API paths are covered by the integration tests on every push.
"""

import re
import time

import pytest
from playwright.sync_api import Browser, Page, expect

from support import sign_in, unique


pytestmark = pytest.mark.dev_login

COOKIE = "sj_token"


def slow_login(route) -> None:
    """Holds the /login page itself back a moment, as a busy ward's network does.

    A dead session is found by the app, which notes the line /login is to show and then does a real
    page load of it. While a second, client-side navigate raced that load (S63 verification 1,
    F-3), /login rendered twice and the first render used the line up, so the person was told
    nothing. A slow load makes that race come out the losing way every time.
    """
    time.sleep(1.5)
    route.continue_()


def test_signing_out_in_one_tab_empties_the_others(page: Page, as_user, browser: Browser, base_url):
    """Two tabs on the Episodes list; Sign out in one. The other shows no patient names."""
    # Alex authors: only a super clinician or admin of the whole trust may publish the trust's
    # questionnaires. Cara, a clinician of one hospital, is who the journey signs in as.
    api = as_user("Alex Author")
    hq = api.published_hq("workflow-hq.json", f"Sessions HQ {unique()}")
    episode = api.episode(hq, f"Sessions{unique()}")

    base = sign_in(page.context, "Cara Clinician")
    page.goto(f"{base}/episodes")
    expect(page.get_by_role("heading", name="Episodes")).to_be_visible()
    expect(page.get_by_text(episode["name"])).to_be_visible()

    # A second tab of the same browser: the same session, the same list.
    other = page.context.new_page()
    other.goto(f"{base}/episodes")
    expect(other.get_by_text(episode["name"])).to_be_visible()

    page.get_by_role("banner").get_by_role("button", name="Sign out").click()
    expect(page).to_have_url(re.compile(r"/login$"))

    # The other tab leaves by itself, with nothing of the patient left on it.
    expect(other).to_have_url(re.compile(r"/login$"), timeout=15_000)
    expect(other.get_by_text(episode["name"])).to_have_count(0)
    expect(other.get_by_role("banner").get_by_role("button", name="Sign out")).to_have_count(0)

    # And the session really has ended: opening the list again goes back to /login, and the line
    # saying so survives that fresh page load (S63 verification 1, F-3: a second, client-side
    # navigate used to race it and use the line up). Sign out clears the cookie for the whole
    # browser, so what this tab is told is "Please sign in.", not the expired session's line.
    other.route("**/login", slow_login)
    other.goto(f"{base}/episodes", wait_until="commit")  # it replaces itself with /login mid-load
    expect(other).to_have_url(re.compile(r"/login$"), timeout=15_000)
    expect(other.get_by_text("Please sign in.")).to_be_visible()
    other.close()


def test_a_copied_cookie_stops_working_once_that_session_is_signed_out(page: Page, browser: Browser, base_url):
    """Copy the cookie to another browser, sign out, and the copy is refused."""
    base = sign_in(page.context, "Cara Clinician")
    page.goto(f"{base}/episodes")
    expect(page.get_by_role("heading", name="Episodes")).to_be_visible()

    [cookie] = [c for c in page.context.cookies() if c["name"] == COOKIE]
    thief = browser.new_context(viewport={"width": 1440, "height": 900}, base_url=base_url)
    try:
        thief.add_cookies([cookie])
        stolen = thief.new_page()
        stolen.goto(f"{base}/episodes")
        expect(stolen.get_by_role("heading", name="Episodes")).to_be_visible()

        page.get_by_role("banner").get_by_role("button", name="Sign out").click()
        expect(page).to_have_url(re.compile(r"/login$"))

        stolen.goto(f"{base}/episodes", wait_until="commit")  # same: a dead session leaves at once
        expect(stolen).to_have_url(re.compile(r"/login$"), timeout=15_000)
        expect(stolen.get_by_text("Your session has expired. Please sign in again.")).to_be_visible()
    finally:
        thief.close()


def test_an_admin_signs_someone_out_everywhere(page: Page, browser: Browser, base_url):
    """Ada signs Cara out from the Staff page; Cara's open tab leaves on its next request."""
    cara = browser.new_context(viewport={"width": 1440, "height": 900}, base_url=base_url)
    try:
        hers = sign_in(cara, "Cara Clinician")
        tab = cara.new_page()
        tab.goto(f"{hers}/episodes")
        expect(tab.get_by_role("heading", name="Episodes")).to_be_visible()

        base = sign_in(page.context, "Ada Admin")
        page.goto(f"{base}/staff")
        row = page.get_by_role("row", name="Cara Clinician")
        row.get_by_role("button", name="Sign out everywhere for Cara Clinician").click()
        dialog = page.get_by_role("dialog")
        dialog.get_by_role("button", name="Sign out everywhere").click()
        expect(page.get_by_role("status")).to_contain_text("Cara Clinician has been signed out of")

        # Her own tab: the next thing it asks for is refused, so it empties itself.
        tab.reload(wait_until="commit")
        expect(tab).to_have_url(re.compile(r"/login$"), timeout=15_000)

        # Her access is untouched: she signs in again.
        again = sign_in(cara, "Cara Clinician")
        tab.goto(f"{again}/episodes")
        expect(tab.get_by_role("heading", name="Episodes")).to_be_visible()
    finally:
        cara.close()
