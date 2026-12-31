"""J18: a trust's own clinical record boxes and lines (plan C11, session S74).

  - Ada, an admin of Trust A, opens Clinical record boxes from Settings and makes a box of her own
    with a line of each type: a date, text, a choice with Positive marked Abnormal, Yes/no with No
    marked Abnormal, and a number. She also adds a line to Preopsis's Blood results (answers 1).
  - Cara, a clinician, fills the box in twice on an episode, in the controls each type gets: a date
    box, a text box, a menu, two buttons with neither picked, and a number box. The table reads the
    two entries side by side, says "Positive, Abnormal", and takes a correction in place.
  - The box shows on the POA Summary (it is marked for it) and in a document's PDF.
  - Ada renames a line a clinician has used and is told why not (answers 2); she retires it instead,
    and the patient's old results are still there.
  - A value marked entered in error on its own leaves an empty cell that still opens what was marked,
    and a save of a box changed somewhere else is refused in words with Reload (test report 1).

The axe check on the page itself is in test_accessibility.py, with the trust's other pages.
"""

import re

from playwright.sync_api import Page, expect
from pypdf import PdfReader

from support import sign_in, unique


def open_boxes(page: Page, base: str) -> None:
    """Settings → Clinical record boxes, the way an admin reaches it."""
    page.goto(f"{base}/settings")
    expect(page.get_by_role("heading", name="Settings")).to_be_visible()
    page.get_by_role("link", name="Clinical record boxes").click()
    expect(page.get_by_role("heading", name="Clinical record boxes")).to_be_visible()


def add_line(form, kind: str, name: str):
    """Adds a line of this kind and names it; returns its card."""
    form.get_by_label("Add a line").select_option(label=kind)
    form.get_by_role("button", name="Add", exact=True).click()
    card = form.get_by_test_id("box-line").last
    card.get_by_label("Name").fill(name)
    return card


def box_section(page: Page, name: str):
    """The episode page's section for one box, found by its own heading."""
    return page.locator('[data-testid^="box-"]').filter(has=page.get_by_role("heading", name=name, exact=True))


def test_a_trust_makes_its_own_box_and_a_clinician_fills_it_in(page: Page, as_user):
    alex = as_user("Alex Author")
    hq = alex.published_hq("workflow-hq.json", f"E2E J18 {unique()}")
    cara_api = as_user("Cara Clinician")
    surname = f"Boxes {unique()}"
    episode = cara_api.episode(hq, surname)
    suffix = unique()
    box_name = f"MRSA screen J18 {suffix}"
    blood_line = f"CRP J18 {suffix}"

    # --- Ada builds the box ---
    base = sign_in(page.context, "Ada Admin")
    open_boxes(page, base)
    # Preopsis's two come first, with their own lines, and can't be renamed or retired.
    expect(page.get_by_test_id("box-row-Vital signs")).to_contain_text("Preopsis's")
    expect(page.get_by_test_id("box-row-Vital signs").get_by_role("button", name="Retire")).to_have_count(0)

    page.get_by_role("button", name="Add a box").click()
    form = page.get_by_test_id("box-form")
    form.get_by_label("Name").fill(box_name)
    expect(form.get_by_label("Show on the POA Summary")).to_be_checked()
    add_line(form, "Date", "Date taken")
    add_line(form, "Text", "Site")
    result = add_line(form, "Choice", "Result")
    result.get_by_label("Choice 1").fill("Negative")
    result.get_by_label("Choice 2").fill("Positive")
    result.get_by_label("Abnormal").nth(1).check()  # answers 3: Positive is abnormal
    started = add_line(form, "Yes or no", "Decolonisation started")
    expect(started.get_by_label("Choice 1")).to_be_disabled()  # Yes and No are Preopsis's own words
    started.get_by_label("Abnormal").nth(1).check()  # No is abnormal
    swabs = add_line(form, "Number", "Swabs taken")
    swabs.get_by_label("Refuse above").fill("20")
    # The preview reads as the clinician's form will.
    expect(form.get_by_test_id("box-preview")).to_contain_text("Date taken")
    expect(form.get_by_test_id("box-preview")).to_contain_text("Negative · Positive")
    form.get_by_role("button", name="Save", exact=True).click()
    expect(page.get_by_test_id(f"box-row-{box_name}")).to_contain_text("Every hospital")
    expect(page.get_by_test_id(f"box-row-{box_name}")).to_contain_text("Yes")  # on the POA Summary

    # A line of the trust's own on Preopsis's Blood results (answers 1).
    page.get_by_test_id("box-row-Blood results").get_by_role("button", name="Add lines").click()
    form = page.get_by_test_id("box-form")
    expect(form.get_by_test_id("platform-lines")).to_contain_text("Haemoglobin")
    crp = add_line(form, "Number", blood_line)
    crp.get_by_label("Unit").fill("mg/L")
    crp.get_by_label("Refuse above").fill("500")
    form.get_by_role("button", name="Save", exact=True).click()
    expect(page.get_by_test_id("box-row-Blood results")).to_contain_text("of yours")

    # --- Cara fills it in ---
    base = sign_in(page.context, "Cara Clinician")
    page.goto(f"{base}/episodes/{episode['id']}")
    section = box_section(page, box_name)
    expect(section).to_be_visible()
    expect(section).to_contain_text("No entries yet.")

    def add_entry(date: str, site: str, result: str, started_no: bool, swabs_taken: str) -> None:
        section.get_by_role("button", name="Add an entry").click()
        entry = section.get_by_test_id("observation-add")
        entry.get_by_label("Date taken").fill(date)
        entry.get_by_label("Site").fill(site)
        entry.get_by_label("Result").select_option(label=result)
        if started_no:
            entry.get_by_role("group", name="Decolonisation started").get_by_role("button", name="No").click()
        entry.get_by_label("Swabs taken").fill(swabs_taken)
        entry.get_by_role("button", name="Save entry").click()
        expect(section.get_by_role("button", name="Add an entry")).to_be_visible()

    add_entry("2026-12-01", "Nose", "Positive", True, "2")
    add_entry("2026-12-20", "Groin", "Negative", False, "3")
    # Two entries side by side: the date as a day, the words of each choice, Abnormal where the
    # admin marked it, and a change on the number only (nothing else is a number).
    expect(section).to_contain_text("1 Dec 2026")
    expect(section).to_contain_text("Positive, Abnormal")
    expect(section).to_contain_text("Negative")
    expect(section).to_contain_text("Nose")
    expect(section.get_by_text("+1", exact=True)).to_be_visible()  # 2 → 3 swabs

    # A correction in place: the old value stays in the history, the new one keeps the column.
    section.get_by_role("button", name=re.compile(r"^Result Negative on ")).click()
    history = page.get_by_test_id("value-history")
    history.get_by_role("button", name="Correct", exact=True).click()
    fix = page.get_by_test_id("observation-correct")
    fix.get_by_label("Result").select_option(label="Positive")
    fix.get_by_label("Why is it corrected?").fill("Made-up: the lab corrected it")
    fix.get_by_role("button", name="Save correction").click()
    # The badge, not the open form's "Why is it corrected?".
    expect(section.get_by_text("Corrected", exact=True).first).to_be_visible()

    # One value of an entry whose others still count: the cell is empty, and it still opens what was
    # marked, with who marked it and why (S74 test report 1, F-1: it vanished with no way to see it,
    # because the box's disclosure counts whole entries only).
    section.get_by_role("button", name=re.compile(r"^Site Nose on ")).click()
    page.get_by_test_id("value-history").get_by_role("button", name="Entered in error").click()
    wrong = page.get_by_test_id("observation-error-form")
    wrong.get_by_label("Why was it entered in error?").fill("Made-up: the wrong site typed in")
    wrong.get_by_role("button", name="Mark entered in error").click()
    marked = section.get_by_role("button", name=re.compile(r"^Site entered in error on "))
    expect(marked).to_be_visible()
    marked.click()
    panel = page.get_by_test_id("value-in-error")
    expect(panel).to_contain_text("Nose")
    expect(panel).to_contain_text("marked by Cara Clinician")
    expect(panel).to_contain_text("Made-up: the wrong site typed in")
    panel.get_by_role("button", name="Close").click()

    # The POA Summary shows the box, because it is marked for it.
    page.goto(f"{base}/episodes/{episode['id']}/poa")
    expect(page.get_by_role("heading", name="POA Summary")).to_be_visible()
    records = page.get_by_test_id("poa-records-section")
    expect(records).to_contain_text(box_name)
    expect(records).to_contain_text("Positive, Abnormal")


def test_the_box_prints_and_a_used_line_is_locked(page: Page, as_user):
    """The document block names the trust's box, and a line a clinician has used can't be renamed."""
    alex = as_user("Alex Author")
    hq = alex.published_hq("workflow-hq.json", f"E2E J18b {unique()}")
    cara_api = as_user("Cara Clinician")
    episode = cara_api.episode(hq, f"Boxes print {unique()}")
    ada = as_user("Ada Admin")
    suffix = unique()
    box_name = f"Echo J18 {suffix}"

    # The box and its one line, through the API: the browser's part of making one is the test above.
    box_id = ada.call("POST", ada.o("/record-boxes"), {
        "name": box_name, "onSummary": True,
        "lines": [{"label": "Finding", "type": "choice", "options": [{"label": "Normal"}, {"label": "Impaired", "abnormal": True}]}],
    })["id"]
    boxes = ada.call("GET", ada.o("/record-boxes"))["boxes"]
    line = next(b for b in boxes if b["name"] == box_name)["lines"][0]
    line_id = line["id"]
    impaired = next(o["id"] for o in line["options"] if o["label"] == "Impaired")
    template = ada.call("POST", ada.o("/document-templates"), {
        "name": f"J18 echo {suffix}", "hospitalId": None,
        "blocks": [{"kind": "header"}, {"kind": "observations", "boxes": [box_id]}],
    })["id"]

    # A clinician records one value, so the line is used.
    cara_api.call("POST", cara_api.h(f"/episodes/{episode['id']}/observations"), {
        "box": box_id, "takenAt": "2026-12-05T09:00:00Z",
        "values": [{"kind": line_id, "choice": impaired}],
    })

    base = sign_in(page.context, "Cara Clinician")
    page.goto(f"{base}/episodes/{episode['id']}/documents/{template}")
    expect(page.get_by_role("heading", name="Clinical records")).to_be_visible()
    with page.expect_download() as download:
        page.get_by_role("button", name="Download PDF").click()
    text = "\n".join(p.extract_text() for p in PdfReader(download.value.path()).pages)
    assert box_name in text, text
    assert "Impaired" in text, text

    # Ada can't rename the line now, and is told why (answers 2).
    base = sign_in(page.context, "Ada Admin")
    open_boxes(page, base)
    page.get_by_test_id(f"box-row-{box_name}").get_by_role("button", name="Edit").click()
    form = page.get_by_test_id("box-form")
    card = form.get_by_test_id("box-line").first
    expect(card.get_by_test_id("line-locked")).to_contain_text("A clinician has used this line")
    expect(card.get_by_label("Name")).to_be_disabled()
    expect(card.get_by_role("button", name="Remove")).to_have_count(0)
    # Retiring it is allowed, and the patient's old result stays.
    card.get_by_label("Retired").check()
    form.get_by_role("button", name="Save", exact=True).click()
    expect(page.get_by_test_id(f"box-row-{box_name}")).to_contain_text("1 retired")

    # A save of a box that was changed somewhere else since the form opened is refused in words,
    # with Reload (S74 test report 1, F-2: the 409 was swallowed, so the admin's change was thrown
    # away with nothing at all on screen and the form kept showing the lost edit).
    page.get_by_test_id(f"box-row-{box_name}").get_by_role("button", name="Edit").click()
    form = page.get_by_test_id("box-form")
    row = next(b for b in ada.call("GET", ada.o("/record-boxes"))["boxes"] if b["name"] == box_name)
    ada.call("PATCH", ada.o(f"/record-boxes/{box_id}"), {"name": f"{box_name} elsewhere", "revision": row["revision"]})
    form.get_by_label("Name").first.fill(f"{box_name} mine")  # the box's own name, not the line's
    form.get_by_role("button", name="Save", exact=True).click()
    refused = form.get_by_role("alert")
    expect(refused).to_contain_text("This box was changed somewhere else since you opened it.")
    expect(refused.get_by_role("button", name="Reload")).to_be_visible()
    form.get_by_role("button", name="Cancel").click()

    base = sign_in(page.context, "Cara Clinician")
    page.goto(f"{base}/episodes/{episode['id']}")
    section = box_section(page, f"{box_name} elsewhere")
    expect(section).to_contain_text("Impaired, Abnormal")
    expect(section).to_contain_text("(retired)")
    # No new value can be entered on it: every line of the box is retired, so there is nothing to add.
    expect(section.get_by_role("button", name="Add an entry")).to_have_count(0)
