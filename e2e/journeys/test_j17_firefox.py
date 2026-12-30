"""J17 Firefox (session S67, NFR-12): the same work in the third engine.

Chromium and WebKit already run the journeys (and the whole suite can run in Firefox with
`make e2e ARGS="--browser firefox"`). These two always do, so a Firefox-only break is caught:

  - the clinician's round: sign in, open a sent episode, validate a Question Set, complete the
    review and read the POA Summary's two tabs;
  - the patient's round at phone width: open the invite link, confirm the date of birth, answer
    both Question Sets and send.
"""

from playwright.sync_api import Page, expect

from support import PATIENT_ANSWERS, choose, invite_path, sign_in, unique

PHONE = {"width": 390, "height": 844}


def test_a_clinician_reviews_an_episode_in_firefox(firefox_page: Page, as_user, patient_link):
    hq = as_user("Alex Author").published_hq("workflow-hq.json", f"E2E J17 {unique()}")
    cara = as_user("Cara Clinician")
    episode = cara.episode(hq, f"J17 {unique()}")
    patient = patient_link(episode)
    for set_name, answers in PATIENT_ANSWERS.items():
        patient.answer(set_name, answers)
    patient.submit()

    page = firefox_page
    base = sign_in(page.context, "Cara Clinician")
    page.goto(f"{base}/episodes/{episode['id']}")
    expect(page.get_by_role("heading", name=episode["name"])).to_be_visible()
    expect(page.get_by_role("combobox", name="Episode status")).to_have_value("Ready for review")

    # Validate the first Question Set in the browser: the patient's answer is there, and the
    # clinician's correction is kept.
    page.get_by_test_id("hq-set-About you").get_by_role("link", name="Validate").click()
    expect(page.get_by_role("radiogroup", name="Do you smoke?").get_by_role("radio", name="Yes")).to_be_checked()
    choose(page, "Do you smoke?", "No")
    expect(page.get_by_text("Patient answered: Yes")).to_be_visible()
    page.get_by_role("button", name="Next", exact=True).click()  # every page must be looked at first (S62)
    page.get_by_role("button", name="Validate", exact=True).click()
    expect(page.get_by_role("row", name="About you")).to_contain_text("Validated by Cara Clinician")

    # The rest through the API, then the POA Summary's two tabs.
    cara.validate(episode, "Your health", PATIENT_ANSWERS["Your health"])
    cara.validate(episode, "Nurse checks", {"q_bp": "120/80"})
    cara.complete_review(episode)
    page.goto(f"{base}/episodes/{episode['id']}/poa")
    expect(page.get_by_role("heading", name="POA Summary")).to_be_visible()
    about = page.get_by_role("region", name="About you")
    expect(about.get_by_text("Non-smoker", exact=True)).to_be_visible()
    page.get_by_role("tab", name="Patient answers").click()
    expect(about.get_by_text("Smoker", exact=True)).to_be_visible()


def test_a_patient_sends_their_hq_in_firefox(firefox_page: Page, as_user):
    hq = as_user("Alex Author").published_hq("workflow-hq.json", f"E2E J17p {unique()}")
    episode = as_user("Cara Clinician").episode(hq, f"J17p {unique()}")

    page = firefox_page
    page.set_viewport_size(PHONE)  # the patient's own screen size
    page.goto(invite_path(episode["email"]))
    page.get_by_role("button", name="Continue").click()
    page.get_by_label("Day").fill("17")
    page.get_by_label("Month").fill("5")
    page.get_by_label("Year").fill("1980")
    page.get_by_role("button", name="Continue").click()
    expect(page.get_by_role("heading", name=hq["name"])).to_be_visible()
    assert page.evaluate("document.documentElement.scrollWidth <= window.innerWidth")

    page.get_by_test_id("set-About you").get_by_role("button", name="Start").click()
    choose(page, "Do you smoke?", "Yes")
    page.get_by_role("button", name="Next", exact=True).click()
    choose(page, "How often do you drink alcohol?", "Sometimes")
    page.get_by_role("button", name="Finish this section").click()
    page.get_by_test_id("set-Your health").get_by_role("button", name="Start").click()
    choose(page, "Do you have diabetes?", "No")
    page.get_by_role("button", name="Finish this section").click()
    expect(page.get_by_text("2 of 2 sections complete")).to_be_visible()

    page.get_by_role("button", name="Send my answers").click()
    page.get_by_role("dialog", name="Send your answers?").get_by_role("button", name="Send my answers").click()
    expect(page.get_by_role("heading", name="Thank you, Sam")).to_be_visible()
