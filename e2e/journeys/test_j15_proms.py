"""J15: the PROMs baseline (plan C9, session S57; PRM-01, PRM-02, PRM-08).

  - Sam opts Hospital A1 in to PROMs, EQ-5D-5L and the Oxford Hip Score (put back afterwards).
  - Cara makes an episode for the seeded "Total hip replacement", whose plan asks EQ-5D-5L and the
    Oxford Hip Score before the operation, with the HQ (S57 answers 4). The PROMs card lists both,
    not started, "Baseline: not yet completed", and the 6-month lines as after discharge.
  - The patient, on their phone: the HQ lists the two as "A few more questions", optional; Send is
    ready once the HQ's own sections are complete. They answer EQ-5D-5L (3, 2, 4, 3, 2; health
    today 70) and the Oxford Hip Score (every item its best answer but the last), and send: the
    confirmation says both are sent too. Their home says each is Sent.
  - Cara sees both completed by the patient, with their scores: EQ-5D-5L's profile 32432, index
    0.613 (the value set paper's worked example) and health today 70; Oxford Hip 47 out of 48.
  - Alex gives a new procedure a line 800 days after discharge, then a window of 0: the editor keeps
    the numbers as typed and shows Go's messages, saving nothing (S57 test report 1, F1).
  - Cara changes a hip episode's procedure to Total knee replacement: the PROMs card follows at once,
    without a reload (S57 test report 1, F2), and its Fill in for the patient opens the Oxford Knee
    Score, its banner naming it ("0 of 1 section complete").
  - **S67:** the patient never reads an instrument's official name: their sections and their home
    say "Your health today" and "Your hip" (`hq-sets` holds the HQ's own sections, `hq-proms` the
    extra ones, because an HQ may have a Question Set called "Your hip" too). Staff's panel, and the
    line telling staff which questionnaire they are filling in, keep the official name.
  - An HQ asks the Oxford Hip Score's first question, so that form is pre-filled. Untouched, Send doesn't
    say it's sent too, and it isn't: the home still asks for it (S57 verification 1, finding 1).
  - A PROMs answer whose save fails holds Send back, says which one, and is kept: opened again with the
    connection back, it's saved, and that answer is the one sent (S57 test report 3, F1).
  - An untouched pre-filled form follows the HQ's answer when it's changed, without a reload (Rahul, 30 Nov).
  - "Everything is still correct" on the HQ's last section goes straight into the first PROMs section, which
    holds the HQ's answer as changed just before (S57 verification 2, finding 1); while a baseline loads, no
    other section can be opened (note 5).
  - Its card left open in one tab while another changes the HQ's answer: the first tab's button is
    refused, and Reload shows the latest answer (S57 test report 4, F1).
"""

import contextlib

import json
from pathlib import Path

from playwright.sync_api import BrowserContext, Page, expect

from support import choose, invite_path, sign_in, unique

PROMS = Path(__file__).resolve().parents[2] / "apps" / "api" / "internal" / "proms"


def questions(instrument: str) -> list[dict]:
    """The instrument's locked questions, as Go holds them (written from packages/clinical)."""
    content = json.loads((PROMS / f"{instrument}.json").read_text())
    return [e for e in content["pages"][0]["elements"] if e["type"] == "radiogroup"]


@contextlib.contextmanager
def opted_in(as_user, opt_ins: dict):
    """Hospital A1 opted in for the test, put back afterwards."""
    sam = as_user("Sam Superadmin", None)
    trust, hospital = as_user("Cara Clinician").base.removeprefix("/o/").split("/h/")
    sam.call("PATCH", f"/admin/orgs/{trust}/hospitals/{hospital}", {"optIns": opt_ins})
    try:
        yield
    finally:
        sam.call("PATCH", f"/admin/orgs/{trust}/hospitals/{hospital}", {"optIns": {k: None for k in opt_ins}})


def test_the_pathway_editor_shows_gos_messages_for_numbers_out_of_range(page: Page, as_user):
    """S60: the PROMs plan is a care pathway's questionnaire steps, built on the Care pathways page."""
    with opted_in(as_user, {"feature.proms": True, "instrument.eq5d5l": True}):
        alex = as_user("Alex Author")
        name = f"J15 pathway {unique()}"
        pathway = alex.call("POST", alex.o("/pathways"), {"name": name})
        base = sign_in(page.context, "Alex Author")
        page.goto(f"{base}/pathways")
        page.get_by_test_id(f"pathway-{name}").get_by_role("button", name="Edit").click()
        form = page.get_by_test_id("pathway-form")
        form.get_by_role("button", name="Add a questionnaire").click()
        step = form.get_by_test_id("pathway-step-1")
        step.get_by_label("Counted from").click()
        page.get_by_role("option", name="discharge", exact=True).click()

        step.get_by_role("textbox", name="Days (− before)").fill("800")
        step.get_by_role("textbox", name="Days (− before)").blur()
        expect(step.get_by_role("textbox", name="Days (− before)")).to_have_value("800")  # never changed to 730
        form.get_by_role("button", name="Save changes").click()
        expect(form.get_by_text("Pathway, step 1: the days must be from 730 before to 730 after.")).to_be_visible()

        step.get_by_role("textbox", name="Days (− before)").fill("42")
        step.get_by_role("textbox", name="Open for (days)").fill("0")
        step.get_by_role("textbox", name="Open for (days)").blur()
        expect(step.get_by_role("textbox", name="Open for (days)")).to_have_value("0")
        form.get_by_role("button", name="Save changes").click()
        expect(form.get_by_text("Pathway, step 1: the window must be from 1 to 90 days.")).to_be_visible()
        saved = next(w for w in alex.call("GET", alex.o("/pathways")) if w["id"] == pathway["id"])
        assert not saved.get("steps"), saved  # nothing saved


def test_the_pathway_editor_writes_a_message_step(page: Page, as_user):
    """S61 answers 2: a message step carries its own text and email, written in the editor with a
    preview and the privacy warning, and Go refuses one whose words are missing."""
    alex = as_user("Alex Author")
    name = f"J15 message {unique()}"
    pathway = alex.call("POST", alex.o("/pathways"), {"name": name})
    base = sign_in(page.context, "Alex Author")
    page.goto(f"{base}/pathways")
    page.get_by_test_id(f"pathway-{name}").get_by_role("button", name="Edit").click()
    form = page.get_by_test_id("pathway-form")
    form.get_by_role("button", name="Add a message").click()
    step = form.get_by_test_id("pathway-step-1")
    expect(step.get_by_test_id("pathway-message-privacy")).to_be_visible()
    # The words start empty, and an unwritten message isn't saved (S62).
    form.get_by_role("button", name="Save changes").click()
    expect(form.get_by_text("Pathway, step 1: write the text message, the subject and the email.")).to_be_visible()

    step.get_by_role("textbox", name="Text message").fill("Hello {{firstName}}, {{hospital}} has a video: {{link}}")
    # The preview fills the placeholders with made-up names, so the trust reads what the patient will.
    expect(step.get_by_test_id("pathway-message-preview")).to_contain_text("Hello Pat, Hospital A1 has a video")
    step.get_by_role("textbox", name="Email subject").fill("A video from {{hospital}}")
    step.get_by_role("textbox", name="Email", exact=True).fill("Hello {{firstName}},\n\nPlease watch: {{link}}")
    form.get_by_role("button", name="Save changes").click()
    expect(form).not_to_be_visible()
    saved = next(w for w in alex.call("GET", alex.o("/pathways")) if w["id"] == pathway["id"])
    assert len(saved["steps"]) == 1 and saved["steps"][0]["kind"] == "message", saved
    assert saved["steps"][0]["subject"] == "A video from {{hospital}}", saved

    # A message with no words is refused, naming the step.
    page.get_by_test_id(f"pathway-{name}").get_by_role("button", name="Edit").click()
    form = page.get_by_test_id("pathway-form")
    form.get_by_test_id("pathway-step-1").get_by_role("textbox", name="Email subject").fill("")
    form.get_by_role("button", name="Save changes").click()
    expect(form.get_by_text("Pathway, step 1: write the text message, the subject and the email.")).to_be_visible()


def test_the_pathway_editor_sends_the_hq_once(page: Page, as_user):
    """S61 answers 1: a pathway holds one "Send the HQ" step, and it is never after the operation."""
    alex = as_user("Alex Author")
    name = f"J15 hq {unique()}"
    alex.call("POST", alex.o("/pathways"), {"name": name})
    base = sign_in(page.context, "Alex Author")
    page.goto(f"{base}/pathways")
    page.get_by_test_id(f"pathway-{name}").get_by_role("button", name="Edit").click()
    form = page.get_by_test_id("pathway-form")
    form.get_by_role("button", name="Add the HQ").click()
    expect(form.get_by_test_id("pathway-step-1")).to_contain_text("42 days before the operation")
    # A pathway sends the HQ once only, so the button is off once there is one.
    expect(form.get_by_role("button", name="Add the HQ")).to_be_disabled()
    form.get_by_role("button", name="Save changes").click()
    expect(form).not_to_be_visible()


def test_the_proms_card_follows_a_change_of_procedure(page: Page, as_user):
    with opted_in(as_user, {"feature.proms": True, "instrument.eq5d5l": True, "instrument.oxfordHip": True, "instrument.oxfordKnee": True}):
        cara = as_user("Cara Clinician")
        hq = as_user("Alex Author").published_hq("workflow-hq.json", f"E2E J15 {unique()}")
        episode = cara.episode(hq, f"J15 {unique()}", procedure="Total hip replacement")
        base = sign_in(page.context, "Cara Clinician")
        page.goto(f"{base}/episodes/{episode['id']}")
        card = page.get_by_test_id("proms-panel")
        expect(card.get_by_test_id("proms-form-Oxford Hip Score")).to_be_visible()

        page.get_by_role("button", name="Edit procedure and dates").click()
        edit = page.get_by_test_id("edit-procedure")
        edit.get_by_role("combobox", name="Procedure").click()
        page.get_by_role("option", name="Total knee replacement").click()
        edit.get_by_role("button", name="Save", exact=True).click()
        expect(edit).to_have_count(0)
        expect(card.get_by_test_id("proms-form-Oxford Knee Score")).to_be_visible()  # no reload
        expect(card.get_by_test_id("proms-form-Oxford Hip Score")).to_have_count(0)
        expect(card.get_by_test_id("proms-later")).to_contain_text("Oxford Knee Score")
        expect(card.get_by_test_id("proms-later")).not_to_contain_text("Oxford Hip Score")

        # Its Fill in for the patient opens the new form, named as itself (test report 1, exploring 2, 3).
        card.get_by_test_id("proms-form-Oxford Knee Score").get_by_role("link", name="Fill in for the patient").click()
        expect(page.get_by_role("heading", name="Your knee")).to_be_visible()  # S67: the patient's plain name
        expect(page.get_by_test_id("on-behalf-banner")).to_contain_text("Oxford Knee Score for them.")
        expect(page.get_by_text("0 of 1 section complete")).to_be_visible()


def test_a_prefilled_baseline_nobody_touched_isnt_said_to_be_sent(phone: BrowserContext, as_user):
    with opted_in(as_user, {"feature.proms": True, "instrument.eq5d5l": True, "instrument.oxfordHip": True}):
        hq = as_user("Alex Author").published_hq("hip-hq.json", f"E2E J15 {unique()}")
        episode = as_user("Cara Clinician").episode(hq, f"J15 {unique()}", procedure="Total hip replacement")
        patient = phone.new_page()
        patient.goto(invite_path(episode["email"]))
        patient.get_by_role("button", name="Continue").click()
        patient.get_by_label("Day").fill("17")
        patient.get_by_label("Month").fill("5")
        patient.get_by_label("Year").fill("1980")
        patient.get_by_role("button", name="Continue").click()
        patient.get_by_test_id("hq-sets").get_by_test_id("set-Your hip").get_by_role("button", name="Start").click()
        choose(patient, "Do you smoke at all?", "No")
        choose(patient, "How would you describe the pain you usually had from your hip?", "Moderate")
        patient.get_by_role("button", name="Finish this section").click()
        expect(patient.get_by_text("1 of 1 section complete")).to_be_visible()
        patient.reload()  # loaded again, the Oxford Hip Score is pre-filled from the HQ
        oxford = patient.get_by_test_id("hq-proms").get_by_test_id("set-Your hip")
        expect(oxford.get_by_text("Please check")).to_be_visible()

        patient.get_by_role("button", name="Send my answers").click()
        confirm = patient.get_by_role("dialog", name="Send your answers?")
        expect(confirm.get_by_text("Once sent, you can't change your answers here.")).to_be_visible()
        expect(confirm.get_by_test_id("send-proms-too")).to_have_count(0)
        assert patient.evaluate("document.documentElement.scrollWidth <= window.innerWidth")
        confirm.get_by_role("button", name="Send my answers").click()
        expect(patient.get_by_role("heading", name="Thank you, Sam")).to_be_visible()
        patient.get_by_role("link", name="Your questionnaires").click()
        left = patient.get_by_test_id("home-proms").get_by_test_id("home-proms-Your hip")
        expect(left.get_by_role("link")).to_be_visible()  # still to be filled in
        expect(left.get_by_text("Sent")).to_have_count(0)


def test_a_proms_answer_that_failed_to_save_holds_send_back_and_is_kept(page: Page, phone: BrowserContext, as_user):
    with opted_in(as_user, {"feature.proms": True, "instrument.eq5d5l": True, "instrument.oxfordHip": True}):
        hq = as_user("Alex Author").published_hq("hip-hq.json", f"E2E J15 {unique()}")
        episode = as_user("Cara Clinician").episode(hq, f"J15 {unique()}", procedure="Total hip replacement")
        patient = phone.new_page()
        patient.goto(invite_path(episode["email"]))
        patient.get_by_role("button", name="Continue").click()
        patient.get_by_label("Day").fill("17")
        patient.get_by_label("Month").fill("5")
        patient.get_by_label("Year").fill("1980")
        patient.get_by_role("button", name="Continue").click()
        patient.get_by_test_id("hq-sets").get_by_test_id("set-Your hip").get_by_role("button", name="Start").click()
        choose(patient, "Do you smoke at all?", "No")
        choose(patient, "How would you describe the pain you usually had from your hip?", "Moderate")
        patient.get_by_role("button", name="Finish this section").click()
        send = patient.get_by_role("button", name="Send my answers")
        expect(send).to_be_enabled()
        eq = patient.get_by_test_id("hq-proms").get_by_test_id("set-Your health today")
        unsaved = patient.get_by_test_id("proms-unsaved")
        saves = "**/api/p/episodes/*/proms/*/answers/*"
        items = questions("eq5d5l")

        def level(i: int, n: int) -> str:
            return items[i]["choices"][n - 1]["text"]

        def answer_unsaved(i: int, n: int) -> None:
            """Answers with the connection down, then goes back to the list."""
            patient.route(saves, lambda route: route.abort("internetdisconnected"))
            choose(patient, items[i]["title"], level(i, n))
            expect(patient.get_by_test_id("patient-save-status")).to_have_text("Not saved")
            patient.get_by_role("button", name="All sections").click()
            expect(eq.get_by_text("In progress")).to_be_visible()
            expect(unsaved).to_have_text("Your health today has a change that hasn't been saved. Open it to try again before you send.")
            expect(send).to_be_disabled()
            assert patient.evaluate("document.documentElement.scrollWidth <= window.innerWidth")
            patient.unroute(saves)

        # The very first answer fails to save: kept when the section is opened again.
        eq.get_by_role("button", name="Start").click()
        answer_unsaved(0, 3)
        eq.get_by_role("button", name="Continue").click()
        expect(patient.get_by_role("radiogroup", name=items[0]["title"]).get_by_role("radio", name=level(0, 3), exact=True)).to_be_checked()
        for i, n in [(1, 2), (2, 4), (3, 3), (4, 2)]:
            choose(patient, items[i]["title"], level(i, n))
        patient.get_by_label("Your health today").fill("70")
        patient.get_by_role("button", name="Finish this section").click()
        expect(eq.get_by_text("Complete")).to_be_visible()
        expect(unsaved).to_have_count(0)
        expect(send).to_be_enabled()

        # A complete section's answer changed, and the save fails.
        eq.get_by_role("button", name="Review").click()
        answer_unsaved(0, 5)
        eq.get_by_role("button", name="Continue").click()
        patient.get_by_role("button", name="All sections").click()  # saved on the way out
        expect(unsaved).to_have_count(0)
        send.click()
        confirm = patient.get_by_role("dialog", name="Send your answers?")
        expect(confirm.get_by_test_id("send-proms-too")).to_have_text("Your health today is sent too.")
        confirm.get_by_role("button", name="Send my answers").click()
        expect(patient.get_by_role("heading", name="Thank you, Sam")).to_be_visible()

        page.goto(f"{sign_in(page.context, 'Cara Clinician')}/episodes/{episode['id']}")
        expect(page.get_by_test_id("proms-form-EQ-5D-5L").get_by_test_id("proms-result")).to_contain_text("Profile 52432")


def test_an_untouched_prefilled_baseline_follows_the_hq(phone: BrowserContext, as_user):
    with opted_in(as_user, {"feature.proms": True, "instrument.eq5d5l": True, "instrument.oxfordHip": True}):
        hq = as_user("Alex Author").published_hq("hip-hq.json", f"E2E J15 {unique()}")
        episode = as_user("Cara Clinician").episode(hq, f"J15 {unique()}", procedure="Total hip replacement")
        patient = phone.new_page()
        patient.goto(invite_path(episode["email"]))
        patient.get_by_role("button", name="Continue").click()
        patient.get_by_label("Day").fill("17")
        patient.get_by_label("Month").fill("5")
        patient.get_by_label("Year").fill("1980")
        patient.get_by_role("button", name="Continue").click()
        hip = "How would you describe the pain you usually had from your hip?"
        patient.get_by_test_id("hq-sets").get_by_test_id("set-Your hip").get_by_role("button", name="Start").click()
        choose(patient, "Do you smoke at all?", "No")
        choose(patient, hip, "Moderate")
        patient.get_by_role("button", name="Finish this section").click()
        expect(patient.get_by_text("1 of 1 section complete")).to_be_visible()  # saved: a reload would cancel the save
        patient.reload()
        oxford = patient.get_by_test_id("hq-proms").get_by_test_id("set-Your hip")
        expect(oxford.get_by_text("Please check")).to_be_visible()
        patient.get_by_test_id("hq-sets").get_by_test_id("set-Your hip").get_by_role("button", name="Review").click()
        choose(patient, hip, "Severe")
        patient.get_by_role("button", name="Finish this section").click()
        oxford.get_by_role("button", name="Check").click()
        patient.get_by_role("button", name="Check each answer").click()
        first = questions("oxfordhip")[0]
        expect(patient.get_by_role("radiogroup", name=first["title"]).get_by_role("radio", name="Severe", exact=True)).to_be_checked()


def test_everything_is_still_correct_leads_into_a_baseline_that_follows_the_hq(phone: BrowserContext, as_user, patient_link):
    """The HQ's last section, confirmed, goes straight into the first PROMs section: it holds the HQ's
    answers as they are now, not as they were when the page loaded (S57 verification 2, finding 1)."""
    with opted_in(as_user, {"feature.proms": True, "instrument.oxfordHip": True}):
        alex, cara = as_user("Alex Author"), as_user("Cara Clinician")
        name, last_name = f"J15 hip only {unique()}", f"J15 {unique()}"
        pathway = alex.call("POST", alex.o("/pathways"),
                            {"name": f"{name} pathway", "steps": [{"kind": "form", "anchor": "baseline", "instrument": "oxfordhip"}]})
        procedure = alex.call("POST", alex.o("/procedures"), {"name": name, "pathwayId": pathway["id"]})
        try:
            hq = alex.published_hq("hip-health-hq.json", f"E2E J15 {unique()}")
            first = cara.episode(hq, last_name, procedure="")
            p = patient_link(first)
            p.answer("Your hip", {"q_j15_smokes": "o_no", "ohs_1": "1"})
            p.answer("Your health", {"q_j15_diabetes": "o_no"})
            p.submit()
            cara.episode(hq, last_name, email=first["email"], procedure=name)

            patient = phone.new_page()
            patient.goto(invite_path(first["email"]))
            patient.get_by_role("button", name="Continue").click()
            patient.get_by_label("Day").fill("17")
            patient.get_by_label("Month").fill("5")
            patient.get_by_label("Year").fill("1980")
            patient.get_by_role("button", name="Continue").click()
            hip = "How would you describe the pain you usually had from your hip?"
            patient.get_by_test_id("hq-sets").get_by_test_id("set-Your hip").get_by_role("button", name="Check").click()
            patient.get_by_role("button", name="Check each answer").click()
            choose(patient, hip, "Severe")
            patient.get_by_role("button", name="Finish this section").click()
            patient.get_by_test_id("set-Your health").get_by_role("button", name="Check").click()
            patient.get_by_role("button", name="Everything is still correct").click()

            expect(patient.get_by_role("heading", name="Your hip")).to_be_visible()  # S67
            patient.get_by_role("button", name="Check each answer").click()
            item = patient.get_by_role("radiogroup", name=questions("oxfordhip")[0]["title"])
            expect(item.get_by_role("radio", name="Severe", exact=True)).to_be_checked()
            expect(patient.get_by_test_id("patient-conflict")).to_have_count(0)
            assert patient.evaluate("document.documentElement.scrollWidth <= window.innerWidth")
        finally:
            alex.call("PATCH", alex.o(f"/procedures/{procedure['id']}"), {"retired": True})


def test_a_baseline_being_loaded_holds_back_the_other_sections(phone: BrowserContext, as_user):
    """Opening a baseline nobody started loads the HQ again first; nothing else can be opened until it
    has, as the load would reset it (S57 verification 2, note 5)."""
    with opted_in(as_user, {"feature.proms": True, "instrument.oxfordHip": True}):
        hq = as_user("Alex Author").published_hq("hip-hq.json", f"E2E J15 {unique()}")
        episode = as_user("Cara Clinician").episode(hq, f"J15 {unique()}", procedure="Total hip replacement")
        patient = phone.new_page()
        patient.goto(invite_path(episode["email"]))
        patient.get_by_role("button", name="Continue").click()
        patient.get_by_label("Day").fill("17")
        patient.get_by_label("Month").fill("5")
        patient.get_by_label("Year").fill("1980")
        patient.get_by_role("button", name="Continue").click()
        start = patient.get_by_test_id("hq-sets").get_by_test_id("set-Your hip").get_by_role("button")
        expect(start).to_be_enabled()
        held = []
        patient.route(f"**/api/p/episodes/{episode['id']}", lambda route: held.append(route))
        patient.get_by_test_id("hq-proms").get_by_test_id("set-Your hip").get_by_role("button").click()
        expect(start).to_be_disabled()
        held[0].continue_()
        expect(patient.get_by_role("heading", name="Your hip")).to_be_visible()  # S67
        patient.get_by_role("button", name="All sections").click()
        expect(start).to_be_enabled()


def test_a_prefill_card_left_open_while_the_hq_changes_elsewhere_asks_for_a_reload(phone: BrowserContext, as_user):
    with opted_in(as_user, {"feature.proms": True, "instrument.eq5d5l": True, "instrument.oxfordHip": True}):
        hq = as_user("Alex Author").published_hq("hip-hq.json", f"E2E J15 {unique()}")
        episode = as_user("Cara Clinician").episode(hq, f"J15 {unique()}", procedure="Total hip replacement")
        a = phone.new_page()
        a.goto(invite_path(episode["email"]))
        a.get_by_role("button", name="Continue").click()
        a.get_by_label("Day").fill("17")
        a.get_by_label("Month").fill("5")
        a.get_by_label("Year").fill("1980")
        a.get_by_role("button", name="Continue").click()
        hip = "How would you describe the pain you usually had from your hip?"
        a.get_by_test_id("hq-sets").get_by_test_id("set-Your hip").get_by_role("button", name="Start").click()
        choose(a, "Do you smoke at all?", "No")
        choose(a, hip, "Moderate")
        a.get_by_role("button", name="Finish this section").click()
        a.get_by_test_id("hq-proms").get_by_test_id("set-Your hip").get_by_role("button").click()
        expect(a.get_by_test_id("prefill-card")).to_be_visible()

        # Another tab changes the HQ's answer, and the form is filled again.
        b = phone.new_page()
        b.goto(a.url)
        b.get_by_test_id("hq-sets").get_by_test_id("set-Your hip").get_by_role("button", name="Review").click()
        choose(b, hip, "Severe")
        b.get_by_role("button", name="Finish this section").click()
        b.get_by_test_id("hq-proms").get_by_test_id("set-Your hip").get_by_role("button", name="Check").click()
        expect(b.get_by_test_id("prefill-card")).to_be_visible()

        a.get_by_role("button", name="Everything is still correct").click()
        conflict = a.get_by_test_id("patient-conflict")
        expect(conflict).to_contain_text("The answers in this section have changed since you opened it.")
        conflict.get_by_role("button", name="Reload").click()
        a.get_by_role("button", name="Check each answer").click()
        first = questions("oxfordhip")[0]
        expect(a.get_by_role("radiogroup", name=first["title"]).get_by_role("radio", name="Severe", exact=True)).to_be_checked()


def test_the_patient_answers_their_baseline_with_the_hq_and_the_scores_show(page: Page, phone: BrowserContext, as_user):
    sam = as_user("Sam Superadmin", None)
    cara = as_user("Cara Clinician")
    trust, hospital = cara.base.removeprefix("/o/").split("/h/")
    opt_ins = {"feature.proms": True, "instrument.eq5d5l": True, "instrument.oxfordHip": True}
    sam.call("PATCH", f"/admin/orgs/{trust}/hospitals/{hospital}", {"optIns": opt_ins})
    try:
        hq = as_user("Alex Author").published_hq("workflow-hq.json", f"E2E J15 {unique()}")
        episode = cara.episode(hq, f"J15 {unique()}", procedure="Total hip replacement")

        base = sign_in(page.context, "Cara Clinician")
        page.goto(f"{base}/episodes/{episode['id']}")
        card = page.get_by_test_id("proms-panel")
        expect(card.get_by_test_id("proms-form-EQ-5D-5L")).to_contain_text("Not started")
        expect(card.get_by_test_id("proms-form-Oxford Hip Score")).to_contain_text("before the operation")
        expect(card.get_by_test_id("proms-baseline-note")).to_have_text("Baseline: not yet completed (EQ-5D-5L, Oxford Hip Score).")
        expect(card.get_by_test_id("proms-later")).to_contain_text("EQ-5D-5L, 180 days after discharge")

        # The patient, on their phone.
        patient = phone.new_page()
        patient.goto(invite_path(episode["email"]))
        patient.get_by_role("button", name="Continue").click()
        patient.get_by_label("Day").fill("17")
        patient.get_by_label("Month").fill("5")
        patient.get_by_label("Year").fill("1980")
        patient.get_by_role("button", name="Continue").click()
        extra = patient.get_by_test_id("hq-proms")
        expect(extra.get_by_role("heading", name="A few more questions")).to_be_visible()
        expect(extra.get_by_test_id("set-Your health today").get_by_text("Optional")).to_be_visible()
        expect(extra.get_by_test_id("set-Your hip").get_by_text("Optional")).to_be_visible()
        assert patient.evaluate("document.documentElement.scrollWidth <= window.innerWidth")

        # The HQ's own sections.
        patient.get_by_test_id("set-About you").get_by_role("button", name="Start").click()
        choose(patient, "Do you smoke?", "No")
        patient.get_by_role("button", name="Next", exact=True).click()
        choose(patient, "How often do you drink alcohol?", "Never")
        patient.get_by_role("button", name="Finish this section").click()
        patient.get_by_test_id("set-Your health").get_by_role("button", name="Start").click()
        choose(patient, "Do you have diabetes?", "No")
        patient.get_by_role("button", name="Finish this section").click()
        expect(patient.get_by_text("2 of 2 sections complete")).to_be_visible()
        expect(patient.get_by_role("button", name="Send my answers")).to_be_enabled()  # the PROMs are optional

        # EQ-5D-5L: 3, 2, 4, 3, 2, and health today 70.
        extra.get_by_test_id("set-Your health today").get_by_role("button", name="Start").click()
        for q, level in zip(questions("eq5d5l"), [3, 2, 4, 3, 2]):
            choose(patient, q["title"], q["choices"][level - 1]["text"])
        # A number out of range says so, and the section can't finish (it's stored as typed, never as an
        # earlier number: S57, found by hand).
        patient.get_by_label("Your health today").fill("150")
        patient.get_by_label("Your health today").blur()
        expect(patient.get_by_text("Please write a number from 0 to 100.")).to_be_visible()
        assert patient.evaluate("document.documentElement.scrollWidth <= window.innerWidth")
        patient.get_by_label("Your health today").fill("70")
        patient.get_by_role("button", name="Finish this section").click()
        expect(extra.get_by_test_id("set-Your health today").get_by_text("Complete")).to_be_visible()

        # The Oxford Hip Score: each item's best answer (4) but the last (3): 47.
        extra.get_by_test_id("set-Your hip").get_by_role("button", name="Start").click()
        items = questions("oxfordhip")
        for i, q in enumerate(items):
            choose(patient, q["title"], q["choices"][1 if i == len(items) - 1 else 0]["text"])
        patient.get_by_role("button", name="Finish this section").click()
        expect(extra.get_by_test_id("set-Your hip").get_by_text("Complete")).to_be_visible()
        expect(patient.get_by_text("2 of 2 sections complete")).to_be_visible()  # still the HQ's two

        patient.get_by_role("button", name="Send my answers").click()
        confirm = patient.get_by_role("dialog", name="Send your answers?")
        expect(confirm.get_by_test_id("send-proms-too")).to_have_text("Your health today and Your hip are sent too.")  # S67
        confirm.get_by_role("button", name="Send my answers").click()
        expect(patient.get_by_role("heading", name="Thank you, Sam")).to_be_visible()
        patient.get_by_role("link", name="Your questionnaires").click()
        home = patient.get_by_test_id("home-proms")
        expect(home.get_by_test_id("home-proms-Your health today").get_by_text("Sent")).to_be_visible()
        expect(home.get_by_test_id("home-proms-Your hip").get_by_text("Sent")).to_be_visible()
        assert patient.evaluate("document.documentElement.scrollWidth <= window.innerWidth")

        # Cara sees both completed, with their scores.
        page.reload()
        eq = card.get_by_test_id("proms-form-EQ-5D-5L")
        expect(eq).to_contain_text("by the patient")
        expect(eq.get_by_test_id("proms-result")).to_contain_text("Profile 32432")
        expect(eq.get_by_test_id("proms-result")).to_contain_text("Index 0.613")
        expect(eq.get_by_test_id("proms-result")).to_contain_text("Health today 70 out of 100")
        expect(card.get_by_test_id("proms-form-Oxford Hip Score").get_by_test_id("proms-result")).to_contain_text("Score 47 out of 48")
        expect(card.get_by_test_id("proms-baseline-note")).to_have_count(0)
    finally:
        sam.call("PATCH", f"/admin/orgs/{trust}/hospitals/{hospital}", {"optIns": {k: None for k in opt_ins}})
