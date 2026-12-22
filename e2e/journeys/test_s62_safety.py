"""The safety gaps the hands-on walkthrough found (S62). A patient on the library's questions with a
past difficult intubation and a penicillin allergy isn't auto-triaged: they go to Ready for review,
their form refuses an impossible height, Validate asks for every page to be opened, and both answers
reach the POA Summary and the hospital's own document. A fit patient on the same HQ is still auto-triaged."""

from pathlib import Path

from playwright.sync_api import BrowserContext, Page, expect

from support import invite_path, sign_in, unique

FIT = {"smoker": "never", "alcohol_units": 4, "height": 178, "weight": 82}
WELL = {"q_diabetes": "o_no", "snoring": "no", "pregnant": "no", "ponv_history": "no", "anaesthetic_problems": "no",
        "family_anaesthetic_problems": "no"}
RISKY = {**WELL, "anaesthetic_problems": "yes", "anaesthetic_problems_details": "They struggled to get the tube in",
         "allergies": [{"allergies_what": "Penicillin", "allergies_reaction": "My face swelled up"}]}


def summary_document(api) -> str:
    """The link to click under Documents: a document this hospital really offers that summarises every
    Question Set. Preopsis's "Anaesthetist summary" can't be named: a trust with templates of its own is
    offered only those and the default (S54), as Trust A is here and QA will be once anyone builds one."""
    offered = api.call("GET", api.h("/document-templates"))
    whole = [t for t in offered if any(b["kind"] == "questionSet" and not b.get("set") for b in t["blocks"])]
    assert whole, f"no document here summarises the Question Sets: {[t['name'] for t in offered]}"
    t = next((t for t in whole if t["default"]), whole[0])
    return f"{t['name']} (default)" if t["default"] else t["name"]


def demo_hq(as_user) -> dict:
    """The seed's Demo pre-op HQ as it is in the repo, published anew: a database seeded before S62 keeps the old one."""
    seed = Path(__file__).parents[2] / "apps/api/cmd/seed/demo-hq.json"
    return as_user("Alex Author").published_hq(seed, f"E2E Safety {unique()}", auto_triage=True)


def test_a_risky_patient_is_reviewed_and_their_answers_reach_the_anaesthetist(phone: BrowserContext, page: Page, as_user, patient_link):
    hq = demo_hq(as_user)
    cara = as_user("Cara Clinician")
    risky, fit = cara.episode(hq, f"Risky {unique()}"), cara.episode(hq, f"Fit {unique()}")

    # An impossible height is refused in the patient's own form.
    form = phone.new_page()
    form.goto(invite_path(risky["email"]))
    form.get_by_role("button", name="Continue").click()
    for label, value in (("Day", "17"), ("Month", "5"), ("Year", "1980")):
        form.get_by_label(label).fill(value)
    form.get_by_role("button", name="Continue").click()
    form.get_by_test_id("set-About you").get_by_role("button").click()
    form.get_by_text("No, I have never smoked").click()
    form.get_by_role("spinbutton", name="About how many units").fill("4")
    form.get_by_role("button", name="Next").click()
    form.get_by_role("spinbutton", name="How tall are you?").fill("17")
    form.get_by_role("spinbutton", name="What do you weigh now?").fill("82")
    form.get_by_role("button", name="Finish").click()
    expect(form.get_by_text("Please enter a number at least 30 and at most 250.")).to_be_visible()
    form.close()

    for episode, health in ((risky, RISKY), (fit, WELL)):
        p = patient_link(episode)
        p.answer("About you", FIT)
        p.answer("Your health", health)
        p.submit()
    status = lambda e: cara.call("GET", cara.h(f"/episodes/{e['id']}"))["episode"]["status"]
    assert (status(risky), status(fit)) == ("ready_for_review", "ready_for_admission")

    base = sign_in(page.context, "Cara Clinician")
    # The fit patient's set doesn't claim anyone reviewed it.
    page.goto(f"{base}/episodes/{fit['id']}/sets/{hq['chapters']['Your health']}")
    expect(page.get_by_text("This HQ was auto-triaged and no clinician has reviewed it")).to_be_visible()

    # Validate from page 1 opens the next page not looked at, until all three have been.
    page.goto(f"{base}/episodes/{risky['id']}/sets/{hq['chapters']['Your health']}")
    validate = page.get_by_role("button", name="Validate")
    validate.click()
    expect(page.get_by_text("Not opened yet: Anaesthetics, Allergies and medicines.")).to_be_visible()
    expect(page.get_by_text("Have you ever had a problem with an anaesthetic?")).to_be_visible()
    validate.click()
    expect(page.get_by_text("Not opened yet: Allergies and medicines.")).to_be_visible()
    validate.click()
    expect(page.get_by_role("row", name="Your health")).to_contain_text("Validated by Cara Clinician")

    page.goto(f"{base}/episodes/{risky['id']}/poa")
    for words in ("Anaesthetic problem: They struggled to get the tube in", "Allergies: Penicillin (My face swelled up)"):
        expect(page.get_by_text(words)).to_be_visible()
    page.get_by_role("button", name="Documents").click()
    page.get_by_role("link", name=summary_document(cara)).click()
    for words in ("Anaesthetic problem: They struggled to get the tube in", "Allergies: Penicillin (My face swelled up)"):
        expect(page.get_by_text(words)).to_be_visible()
