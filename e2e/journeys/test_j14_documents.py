"""J14: document templates (plan C9, session S54; DOC-01, DOC-03). It starts here; S55 completes it
with Print / Download PDF.

  - Ada, an admin of Trust A, builds "Anaesthetist summary": a new template opens in the editor with
    a Header and Patient details; she adds Tasks and a Sign-off footer (four blocks), moves Tasks up
    above Patient details, and unticks Mobile. The preview, with a made-up patient, follows each
    change. Save; a reload keeps it.
  - Cara, a clinician, opens Documents on an episode, picks the template, and the document at its
    own address shows those four blocks in that order and no others, for the episode's patient.
  - Cara can't open the Templates page. Once Ada retires the template, it's no longer offered, and
    its address says so.
"""

import re

from playwright.sync_api import Page, expect

from support import sign_in, unique


def kinds(scope) -> list[str]:
    """The kinds of the blocks drawn, in order (once the document is drawn)."""
    expect(scope.get_by_test_id("doc-block").first).to_be_visible()
    return scope.get_by_test_id("doc-block").evaluate_all("els => els.map(e => e.dataset.kind)")


def test_an_admin_builds_a_template_and_a_clinician_opens_it_on_an_episode(page: Page, as_user, patient_link):
    hq = as_user("Alex Author").published_hq("hidden-bmi-hq.json", f"E2E J14 {unique()}")
    surname = f"J14 {unique()}"
    episode = as_user("Cara Clinician").episode(hq, surname)
    name = f"Anaesthetist summary {unique()}"

    # Ada builds the template.
    base = sign_in(page.context, "Ada Admin")
    page.goto(f"{base}/episodes")
    page.get_by_role("link", name="Templates", exact=True).click()
    page.get_by_role("button", name="New template").click()
    form = page.get_by_test_id("template-form")
    form.get_by_label("Name").fill(name)
    expect(form.get_by_label("For")).to_have_value("every")
    form.get_by_role("button", name="Create").click()
    expect(page).to_have_url(re.compile(r"/document-templates/[0-9a-f-]{36}$"))
    template_id = page.url.rsplit("/", 1)[1]

    # It opens with two blocks; the preview shows them for a made-up patient.
    preview = page.get_by_test_id("template-preview")
    expect(page.get_by_test_id("template-block")).to_have_count(2)
    expect(preview.get_by_test_id("doc-title")).to_have_text(name)
    expect(preview).to_contain_text("Sam Sample")
    assert kinds(preview) == ["header", "patientDetails"]

    # Two more blocks: four in all.
    for label in ["Tasks", "Sign-off footer"]:
        page.get_by_label("Add a block").select_option(label=label)
        page.get_by_role("button", name="Add", exact=True).click()
    expect(page.get_by_test_id("template-block")).to_have_count(4)
    assert kinds(preview) == ["header", "patientDetails", "tasks", "signOff"]
    expect(page.get_by_test_id("unsaved")).to_be_visible()

    # Reorder two: Tasks above Patient details. The preview follows.
    page.get_by_role("button", name="Move Tasks up").click()
    assert kinds(preview) == ["header", "tasks", "patientDetails", "signOff"]
    expect(page.get_by_test_id("template-block").nth(1)).to_have_attribute("data-kind", "tasks")

    # The patient details' fields: without Mobile.
    expect(preview.get_by_test_id("poa-detail-Mobile")).to_be_visible()
    page.get_by_test_id("template-block").nth(2).get_by_label("Mobile").uncheck()
    expect(preview.get_by_test_id("poa-detail-Mobile")).to_have_count(0)
    expect(preview.get_by_test_id("poa-detail-Patient name")).to_be_visible()

    page.get_by_role("button", name="Save", exact=True).click()
    expect(page.get_by_test_id("saved")).to_be_visible()
    page.reload()
    expect(page.get_by_test_id("template-block")).to_have_count(4)
    assert kinds(page.get_by_test_id("template-preview")) == ["header", "tasks", "patientDetails", "signOff"]
    expect(page.get_by_test_id("template-block").nth(2).get_by_label("Mobile")).not_to_be_checked()

    # Cara opens it on the episode: those blocks, in that order, and no others.
    base = sign_in(page.context, "Cara Clinician")
    page.goto(f"{base}/episodes/{episode['id']}")
    page.get_by_role("button", name="Documents").click()
    page.get_by_test_id("documents-list").get_by_role("link", name=name).click()
    expect(page).to_have_url(re.compile(rf"/episodes/{episode['id']}/documents/{template_id}$"))
    document = page.get_by_test_id("document")
    expect(document.get_by_test_id("doc-title")).to_have_text(name)
    expect(document.get_by_test_id("doc-hospital")).to_have_text("Hospital A1")
    assert kinds(document) == ["header", "tasks", "patientDetails", "signOff"]
    expect(document.get_by_test_id("poa-detail-Patient name")).to_contain_text(surname)
    expect(document.get_by_test_id("poa-detail-Mobile")).to_have_count(0)
    expect(document.locator('[data-kind="tasks"]')).to_contain_text("No tasks.")  # said, not dropped
    expect(document).not_to_contain_text("Sam Sample")

    # The POA Summary offers it too, and a reload of the document's own address keeps it.
    page.goto(f"{base}/episodes/{episode['id']}/poa")
    page.get_by_role("button", name="Documents").click()
    expect(page.get_by_test_id("documents-list").get_by_role("link", name=name)).to_be_visible()
    page.goto(f"{base}/episodes/{episode['id']}/documents/{template_id}")
    assert kinds(page.get_by_test_id("document")) == ["header", "tasks", "patientDetails", "signOff"]

    # A clinician can't build templates: no link, and the page refuses.
    expect(page.get_by_role("link", name="Templates", exact=True)).to_have_count(0)
    page.goto(f"{base}/document-templates")
    expect(page.get_by_text("Only admins can build document templates.")).to_be_visible()

    # Ada retires it (this also leaves Trust A as it was for the next run): no longer offered.
    ada = as_user("Ada Admin")
    templates = ada.call("GET", ada.o("/document-templates"))["templates"]
    mine = next(t for t in templates if t["id"] == template_id)
    ada.call("PATCH", ada.o(f"/document-templates/{template_id}"), {"retired": True, "revision": mine["revision"]})
    # …and its address reads none of the patient's data (verification 1, F4: every read is an audit row).
    reads: list[str] = []
    page.on("request", lambda r: reads.append(r.url) if f"/episodes/{episode['id']}" in r.url and "/api/" in r.url else None)
    page.goto(f"{base}/episodes/{episode['id']}/documents/{template_id}")
    expect(page.get_by_test_id("document-gone")).to_be_visible()
    assert reads == [], f"opening a template not offered here read the episode: {reads}"
    page.goto(f"{base}/episodes/{episode['id']}")
    page.get_by_role("button", name="Documents").click()
    expect(page.get_by_test_id("documents-list")).to_be_visible()
    expect(page.get_by_test_id("documents-list").get_by_role("link", name=name)).to_have_count(0)
