"""Preopsis support (S65, OPS-06; Rahul, 29 Dec 2026): a platform admin may open any trust from the
console and read everything in it, view only, and every view is in that trust's own audit log as
"Preopsis support".

Sam Superadmin belongs to no trust. He opens Hospital A1 from Trust A's page in the console, reads a
patient's episode and its POA Summary, and finds nothing there to change. Then Ada, Trust A's admin,
finds his visit in the Audit log and filters the log down to it.
"""

import re

from playwright.sync_api import Browser, Page, expect

from support import pick, sign_in, unique


def test_support_reads_a_trust_and_the_trust_sees_it_in_the_audit_log(page: Page, browser: Browser, base_url, as_user):
    hq = as_user("Alex Author").published_hq("workflow-hq.json", f"E2E Support {unique()}")
    surname = f"Support {unique()}"
    episode = as_user("Cara Clinician").episode(hq, surname)

    # Sam signs in: he is a member of no trust, so he starts in the console.
    sign_in(page.context, "Sam Superadmin", hospital=None)
    page.goto("/admin")
    page.get_by_role("link", name="Trust A").click()
    expect(page.get_by_role("heading", name="Hospitals")).to_be_visible()

    # Open takes him into the hospital's own pages, with the banner saying what this is.
    page.get_by_role("row", name="Hospital A1").get_by_role("link", name="Open Hospital A1").click()
    expect(page).to_have_url(re.compile(r"/o/[^/]+/h/[^/]+/episodes"))
    banner = page.get_by_role("status", name="Preopsis support")
    expect(banner).to_contain_text("Preopsis support: viewing Trust A. You can look but not change anything")
    expect(page.get_by_label("Your role here")).to_have_text("Preopsis support")
    # Test report 1, finding 1: support has the most header links and the longest badge, so Sign out
    # was pushed off the screen with nothing on the page to say it was there. It stays in view.
    sign_out = page.get_by_role("button", name="Sign out").bounding_box()
    width = page.viewport_size["width"]
    assert sign_out["x"] + sign_out["width"] <= width, f"Sign out is off the screen: {sign_out} in {width}px"
    # Nothing that would change the trust's data is offered.
    expect(page.get_by_role("link", name="New episode")).to_have_count(0)

    # He reads the patient's episode.
    page.get_by_role("row", name=f"Sam {surname}").click()
    expect(page.get_by_role("heading", name=f"Sam {surname}")).to_be_visible()
    expect(page.get_by_role("status", name="Preopsis support")).to_be_visible()
    expect(page.get_by_role("combobox", name="Episode status")).to_have_count(0)  # no move
    expect(page.get_by_role("button", name="Add task")).to_have_count(0)
    expect(page.get_by_role("button", name="Add comment")).to_have_count(0)

    # The patient's own form is a read: the words over it say so, rather than S14's "You're filling
    # in …" (test report 1, finding 3), because every save support makes is refused.
    page.get_by_role("link", name="View the patient's form").click()
    expect(page.get_by_test_id("on-behalf-banner")).to_contain_text("Preopsis support can read")
    expect(page.get_by_test_id("on-behalf-banner")).not_to_contain_text("filling in")
    expect(page.get_by_text("saved as you go")).to_have_count(0)
    expect(page.get_by_role("button", name="Send the answers")).to_have_count(0)
    page.get_by_role("button", name=re.compile("^(Start|Check|Review|Continue)$")).first.click()
    expect(page.get_by_test_id("patient-save-status")).to_have_text("View only")  # never "Saved"
    page.get_by_role("button", name="All sections").click()
    page.go_back()
    expect(page.get_by_role("heading", name=f"Sam {surname}")).to_be_visible()

    # …and its POA Summary, which is a read too.
    page.get_by_role("link", name="POA Summary").click()
    expect(page.get_by_role("heading", name="POA Summary")).to_be_visible()
    expect(page.get_by_role("button", name="Print")).to_have_count(0)

    # The trust's document templates are read too: opened with View, and nothing to make or change
    # (test report 1, finding 4).
    episode_url = page.url
    page.get_by_role("link", name="Templates", exact=True).click()
    expect(page.get_by_role("heading", name="Document templates")).to_be_visible()
    expect(page.get_by_role("link", name="View").first).to_be_visible()
    for change in ("New template", "Copy", "Retire", "Offer again"):
        expect(page.get_by_role("button", name=change, exact=True)).to_have_count(0)
    page.get_by_role("link", name="View").first.click()
    expect(page.get_by_test_id("template-read-only")).to_contain_text("Preopsis support can read this template but not change it.")
    expect(page.get_by_role("button", name="Save")).to_have_count(0)
    page.goto(episode_url)

    # The server refuses a change even when it is asked for directly (the one that counts).
    api_base = re.match(r".*(/o/[^/]+/h/[^/]+)/", page.url).group(1)
    refused = page.request.post(f"/api{api_base}/episodes/{episode['id']}/notes", data={"text": "Support was here", "revision": 1})
    assert refused.status == 403, refused.text()
    assert "Preopsis support can look but not change anything." in refused.text()

    # The way back to the console.
    banner_link = page.get_by_role("status", name="Preopsis support").get_by_role("link", name="Back to the console")
    banner_link.click()
    expect(page.get_by_role("heading", name="Hospitals")).to_be_visible()

    # Ada, Trust A's admin, sees every one of those views in her trust's own log, as Preopsis
    # support, with the person named, and can show them alone.
    ada = browser.new_context(viewport={"width": 1440, "height": 900}, base_url=base_url)
    try:
        ada_page = ada.new_page()
        base = sign_in(ada, "Ada Admin")
        ada_page.goto(f"{base}/audit")
        expect(ada_page.get_by_role("heading", name="Audit log")).to_be_visible()
        ada_page.get_by_label("Patient").fill(surname)
        ada_page.get_by_role("button", name="Show", exact=True).click()
        expect(ada_page).to_have_url(re.compile(r"patient="))
        rows = ada_page.get_by_role("table", name="Audit log").locator("tbody tr")
        expect(rows.filter(has_text="Preopsis support: Sam Superadmin").first).to_be_visible()
        expect(rows.filter(has_text="Opened an episode").filter(has_text="Preopsis support").first).to_be_visible()

        # The Who filter has one option for us, and shows our rows alone — the refused change
        # among them. (That row names no patient: the access check refuses before any handler
        # looks one up, so the patient filter above doesn't find it; its route says what was tried.)
        ada_page.get_by_label("Patient").fill("")
        pick(ada_page, "Who", "Preopsis support")
        ada_page.get_by_role("button", name="Show", exact=True).click()
        expect(ada_page).to_have_url(re.compile(r"user=support"))
        only = ada_page.get_by_role("table", name="Audit log").locator("tbody tr")
        expect(only.first).to_contain_text("Preopsis support: Sam Superadmin")
        expect(only.filter(has_text="Preopsis support tried to change something").first).to_be_visible()
        expect(only.filter(has_text="Cara Clinician")).to_have_count(0)
    finally:
        ada.close()
