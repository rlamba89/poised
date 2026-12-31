"""Accessibility (session S67; PX-01, PX-02, NFR-11: WCAG 2.2 AA).

axe-core runs on every page a patient or a clinician sees, and the journey fails on a **serious or
critical** fault. axe finds only part of the standard, so the session's test plan also checks by
hand: keyboard only, 200 % zoom, 320 px wide, and VoiceOver on the patient's form.

The patient's pages run on a phone, as their own journeys do. The authoring tool is not held to the
full standard (Rahul, 29 Dec): it must work by keyboard, which the test plan checks by hand.
"""

import re
import secrets

from playwright.sync_api import BrowserContext, Page, expect

import axe
from support import PATIENT_ANSWERS, choose, invite_path, pick, sign_in, unique

# 320 px is the narrowest width WCAG 2.2's Reflow (1.4.10) asks for.
NARROW = {"width": 320, "height": 800}


def made_up_patient() -> tuple[str, str]:
    return f"a11y.{secrets.token_hex(4)}@e2e.example", f"A11y {unique()}"


def test_the_patients_pages_meet_wcag_22_aa(phone: BrowserContext, as_user, patient_link):
    """Every page the patient sees: the invite link, their date of birth, the sections list, an open
    Question Set (with its error showing), the thank-you, the sign-in page and their home."""
    hq = as_user("Alex Author").published_hq("workflow-hq.json", f"E2E A11y P {unique()}")
    email, surname = made_up_patient()
    episode = as_user("Cara Clinician").episode(hq, surname, email=email)

    patient = phone.new_page()
    patient.goto(invite_path(email))
    expect(patient.get_by_role("button", name="Continue")).to_be_visible()
    axe.check(patient, "the invite link")

    patient.get_by_role("button", name="Continue").click()
    expect(patient.get_by_label("Day")).to_be_visible()
    axe.check(patient, "the date-of-birth check")

    # A wrong date of birth: the message must be reachable by a screen reader.
    patient.get_by_label("Day").fill("1")
    patient.get_by_label("Month").fill("1")
    patient.get_by_label("Year").fill("1900")
    patient.get_by_role("button", name="Continue").click()
    expect(patient.get_by_role("alert")).to_be_visible()
    axe.check(patient, "the date-of-birth check, refused")

    patient.get_by_label("Day").fill("17")
    patient.get_by_label("Month").fill("5")
    patient.get_by_label("Year").fill("1980")
    patient.get_by_role("button", name="Continue").click()
    expect(patient.get_by_role("heading", name=hq["name"])).to_be_visible()
    axe.check(patient, "the questionnaire's sections")

    about = patient.get_by_test_id("set-About you")
    about.get_by_role("button", name="Start").click()
    expect(patient.get_by_role("radiogroup", name="Do you smoke?")).to_be_visible()
    axe.check(patient, "an open Question Set")

    # The error state: Next with nothing answered.
    patient.get_by_role("button", name="Next", exact=True).click()
    expect(patient.get_by_text("Response required.").first).to_be_visible()
    axe.check(patient, "an open Question Set with errors")

    choose(patient, "Do you smoke?", "Yes")
    patient.get_by_role("button", name="Next", exact=True).click()
    choose(patient, "How often do you drink alcohol?", "Sometimes")
    patient.get_by_role("button", name="Finish this section").click()
    health = patient.get_by_test_id("set-Your health")
    health.get_by_role("button", name="Start").click()
    choose(patient, "Do you have diabetes?", "No")
    patient.get_by_role("button", name="Finish this section").click()
    expect(patient.get_by_text("2 of 2 sections complete")).to_be_visible()

    patient.get_by_role("button", name="Send my answers").click()
    confirm = patient.get_by_role("dialog", name="Send your answers?")
    expect(confirm).to_be_visible()
    axe.check(patient, "the send confirmation")
    confirm.get_by_role("button", name="Send my answers").click()
    expect(patient.get_by_role("heading", name="Thank you, Sam")).to_be_visible()
    axe.check(patient, "the thank-you page")

    # The sign-in page. The form is scanned, but no link is asked for: a sign-in link costs one of
    # the 10 requests an hour this network is allowed (PAT-11), and J7c's journey needs them. The
    # "check your email" page that follows is a heading and one sentence with nothing to press, and
    # the test plan has the tester look at it. Their home is reached with the session the invite
    # link already gave them.
    patient.goto("/signin")
    expect(patient.get_by_label("Mobile number or email address")).to_be_visible()
    axe.check(patient, "the patient's sign-in page")
    patient.goto("/home")
    expect(patient).to_have_url(re.compile(r"/home$"))
    axe.check(patient, "the patient's home")

    # Their episode's own page, and at 320 px (Reflow): nothing sideways, nothing broken.
    patient.get_by_test_id("home-episode").first.get_by_role("link").first.click()
    expect(patient.get_by_role("heading", name="Thank you, Sam")).to_be_visible()
    axe.check(patient, "the patient's episode page")
    patient.set_viewport_size(NARROW)
    patient.goto("/home")
    expect(patient.get_by_test_id("home-episode").first).to_be_visible()
    assert patient.evaluate("document.documentElement.scrollWidth <= window.innerWidth"), "the home scrolls sideways at 320 px"
    axe.check(patient, "the patient's home at 320 px")


def test_the_clinicians_pages_meet_wcag_22_aa(page: Page, as_user, patient_link):
    """Every page a clinician works on: the worklists, New episode, the episode, Validate, the POA
    Summary, a printed document and the patient's record."""
    author = as_user("Alex Author")
    hq = author.published_hq("workflow-hq.json", f"E2E A11y C {unique()}")
    cara = as_user("Cara Clinician")
    episode = cara.episode(hq, f"A11y C {unique()}")
    patient = patient_link(episode)
    for set_name, answers in PATIENT_ANSWERS.items():
        patient.answer(set_name, answers)
    patient.submit()

    base = sign_in(page.context, "Cara Clinician")
    page.goto("/login")
    expect(page.get_by_role("heading", name=re.compile("Preopsis|Sign in"))).to_be_visible()
    axe.check(page, "the sign-in page")

    page.goto(f"{base}/episodes")
    expect(page.get_by_role("link", name="New episode")).to_be_visible()
    axe.check(page, "the worklists")

    page.goto(f"{base}/episodes/new")
    expect(page.get_by_label("Search", exact=True)).to_be_visible()
    axe.check(page, "New episode")

    page.goto(f"{base}/episodes/{episode['id']}")
    expect(page.get_by_role("heading", name=episode["name"])).to_be_visible()
    axe.check(page, "the episode page")

    page.get_by_role("link", name="Validate").first.click()
    expect(page.get_by_role("button", name="Validate").first).to_be_visible()
    axe.check(page, "Validate")

    for set_name, answers in PATIENT_ANSWERS.items():
        cara.validate(episode, set_name, answers)
    cara.validate(episode, "Nurse checks", {"q_bp": "120/80"})
    cara.complete_review(episode)

    page.goto(f"{base}/episodes/{episode['id']}/poa")
    expect(page.get_by_role("heading", name="POA Summary")).to_be_visible()
    axe.check(page, "the POA Summary")

    page.get_by_role("button", name="Documents").click()
    axe.check(page, "the documents list")
    page.get_by_test_id("documents-list").get_by_role("link", name="Full POA").click()
    expect(page.get_by_role("button", name="Download PDF")).to_be_visible()
    axe.check(page, "a document")

    # The episode page's cards with a form open: tasks, clinical records, assessments, a comment,
    # and the status form. Each is where an unlabelled box or an unnamed button would hide.
    page.goto(f"{base}/episodes/{episode['id']}")
    page.get_by_role("button", name="Add task").click()
    page.get_by_role("button", name="Add comment").click()
    # S73: the clinical records form (every line of a box) and the table it saves into.
    page.get_by_test_id("box-bloods").get_by_role("button", name="Add an entry").click()
    form = page.get_by_test_id("box-bloods").get_by_test_id("observation-add")
    form.get_by_label("Haemoglobin (g/L)").fill("130")  # inside the usual range, so no "Save anyway?"
    form.get_by_role("button", name="Save entry").click()
    expect(page.get_by_test_id("box-bloods").get_by_test_id("cell-haemoglobin")).to_contain_text("130")
    page.get_by_test_id("box-vitals").get_by_role("button", name="Add an entry").click()
    page.get_by_role("combobox", name="Add assessment").click()
    expect(page.get_by_role("option", name="STOP-Bang").first).to_be_visible()
    # Mantine draws a dropdown's options inside a scrolling box whose items carry no tabindex: the
    # combobox itself keeps the focus and names the active option (aria-activedescendant), which is
    # the ARIA pattern, but axe's "scrollable region must have keyboard access" can't tell. The
    # test plan's keyboard-only pass is what really checks a dropdown.
    axe.check(page, "the episode page with its forms open", ignore=[".mantine-ScrollArea-viewport"])
    page.keyboard.press("Escape")
    # S73: the table, its scroll box and the panel a cell opens.
    page.get_by_test_id("box-bloods").get_by_role("button", name="Haemoglobin (g/L) 130").click()
    expect(page.get_by_test_id("value-history")).to_be_visible()
    axe.check(page, "a clinical record value's history", ignore=[".mantine-ScrollArea-viewport"])
    page.get_by_role("combobox", name="Episode status").click()
    page.get_by_role("option", name="POA complete", exact=True).click()
    expect(page.get_by_test_id("status-form")).to_be_visible()
    # The form that just opened takes the focus, so the next Tab is inside it and not on "Cancel
    # episode" beside the dropdown (S67 test report 1, found while exploring).
    expect(page.get_by_label("Reason (optional)")).to_be_focused()
    axe.check(page, "the status form")

    page.goto(f"{base}/patients/{episode['patientId']}")
    expect(page.get_by_role("heading", name=episode["name"])).to_be_visible()
    axe.check(page, "the patient's record")

    page.goto(f"{base}/questionnaires")
    expect(page.get_by_role("heading", name="Questionnaires")).to_be_visible()
    axe.check(page, "the questionnaires list")


def test_the_trusts_management_pages_meet_wcag_22_aa(page: Page, as_user):
    """The pages a whole-trust admin or super clinician works on, and the platform console. The
    authoring tool (the editor, its Rules and the Preview) is keyboard-only, checked by hand."""
    base = sign_in(page.context, "Ada Admin")
    for path, ready in [
        ("/staff", "Staff"),
        ("/settings", "Settings"),
        ("/audit", "Audit log"),
        ("/procedures", "Procedures"),
        ("/pathways", "Care pathways"),
        ("/record-boxes", "Clinical record boxes"),
        ("/content", "Content library"),
        ("/document-templates", "Document templates"),
        ("/retention", "Due for deletion"),
    ]:
        page.goto(f"{base}{path}")
        expect(page.get_by_role("heading", name=ready).first).to_be_visible()
        axe.check(page, f"the trust's {ready} page")

    # S74: the clinical record boxes page with its form open, where every kind of line is drawn.
    page.goto(f"{base}/record-boxes")
    page.get_by_role("button", name="Add a box").click()
    form = page.get_by_test_id("box-form")
    for kind in ["Number", "Choice", "Yes or no", "Text", "Date"]:
        form.get_by_label("Add a line").select_option(label=kind)
        form.get_by_role("button", name="Add", exact=True).click()
    expect(form.get_by_test_id("box-line")).to_have_count(5)
    axe.check(page, "the trust's Clinical record boxes form")
    # A field's own error, in the theme's colour: the one place this journey shows one (S74).
    form.get_by_label("Name").first.fill("x")
    form.get_by_label("Name").first.fill("")
    expect(form.get_by_text("Enter the box's name.")).to_be_visible()
    axe.check(page, "the trust's Clinical record boxes form with a field's error")

    sign_in(page.context, "Sam Superadmin", None)
    for path, ready in [("/admin", "Trusts"), ("/admin/content", "Content library"), ("/admin/document-templates", "Document templates")]:
        page.goto(path)
        expect(page.get_by_role("heading", name=ready).first).to_be_visible()
        axe.check(page, f"the console's {ready} page")


def tab_to(page: Page, target, limit: int = 60) -> None:
    """Tab from the top of the page until the focus is on this element, as a keyboard-only user
    does. It fails naming the element, because "never reached" is the fault we are looking for."""
    page.keyboard.press("Tab")  # the first Tab enters the page
    for _ in range(limit):
        if target.evaluate("(el) => el === document.activeElement"):
            return
        page.keyboard.press("Tab")
    raise AssertionError(f"the focus never reached it in {limit} tabs: {target}")


def test_the_clinician_opens_a_list_row_with_the_keyboard(page: Page, as_user):
    """WCAG 2.1.1 Keyboard: every list a clinician works from opens its rows with Tab and Enter, not
    the mouse alone (S67 test report 1, F1: a row was a <tr onClick> with nothing focusable in it)."""
    hq = as_user("Alex Author").published_hq("workflow-hq.json", f"E2E Keys {unique()}")
    episode = as_user("Cara Clinician").episode(hq, f"Keys {unique()}")

    base = sign_in(page.context, "Cara Clinician")
    page.goto(f"{base}/episodes")
    # The episode just made is in the list, as a link of its own.
    expect(page.get_by_role("link", name=episode["name"])).to_be_visible()
    row = page.get_by_role("table").locator("tbody tr").first.get_by_role("link").first
    tab_to(page, row)
    page.keyboard.press("Enter")
    expect(page).to_have_url(re.compile(r"/episodes/[0-9a-f-]{36}$"))
    expect(page.get_by_role("heading", name="Episode")).to_be_visible()

    # The patient's record lists their episodes the same way.
    page.goto(f"{base}/patients/{episode['patientId']}")
    their = page.get_by_role("table", name="Episodes").locator("tbody tr").first.get_by_role("link").first
    tab_to(page, their)
    page.keyboard.press("Enter")
    expect(page).to_have_url(re.compile(rf"/episodes/{episode['id']}$"))

    # And the questionnaires list.
    page.goto(f"{base}/questionnaires")
    expect(page.get_by_role("link", name=hq["name"])).to_be_visible()
    first = page.get_by_role("table").locator("tbody tr").first.get_by_role("link").first
    tab_to(page, first)
    page.keyboard.press("Enter")
    expect(page).to_have_url(re.compile(r"/questionnaires/[0-9a-f-]{36}$"))


def test_a_form_that_opens_in_the_page_takes_the_focus(page: Page, as_user):
    """A form opened by a button puts the focus in its first box, so a keyboard carries on inside it
    (S67 test report 1: Mantine's data-autofocus only works inside a window, so these did nothing)."""
    hq = as_user("Alex Author").published_hq("workflow-hq.json", f"E2E Focus {unique()}")
    episode = as_user("Cara Clinician").episode(hq, f"Focus {unique()}")

    base = sign_in(page.context, "Cara Clinician")
    page.goto(f"{base}/episodes/{episode['id']}")

    page.get_by_role("button", name="Add task").click()
    expect(page.get_by_label("Task", exact=True)).to_be_focused()

    page.get_by_role("button", name="Add comment").click()
    expect(page.get_by_label("Comment", exact=True)).to_be_focused()
