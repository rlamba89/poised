"""J14: document templates (plan C9, sessions S54 and S55; DOC-01, DOC-02, DOC-03, D-3).

  - Ada, an admin of Trust A, builds "Anaesthetist summary": a new template opens in the editor with
    a Header and Patient details; she adds Tasks and a Files list (four blocks; there's no sign-off block since 21 Nov), moves Tasks up
    above Patient details, and unticks Mobile. The preview, with a made-up patient, follows each
    change. Save; a reload keeps it.
  - Cara, a clinician, opens Documents on an episode, picks the template, and the document at its
    own address shows those four blocks in that order and no others, for the episode's patient.
  - S55: Cara downloads the document's PDF: a real PDF (made in the browser with React-PDF, not a
    printed web page) whose text holds the template's name, the chosen blocks' headings in order,
    the patient on every page, today's date and "Cara Clinician", and none of the unchosen blocks.
    Print opens the same PDF in a new tab. Each press is an audit row naming the template. The POA
    Summary's Print opens the hospital's default document.
  - Cara can't open the Templates page. Once Ada retires the template, it's no longer offered, and
    its address says so.
"""

import re

from playwright.sync_api import Page, expect
from pypdf import PdfReader

from support import sign_in, unique


def drawn_text(page) -> list[str]:
    """The text pieces drawn inside the page's bounds (React-PDF can place a box off the page)."""
    height = float(page.mediabox.height)
    out: list[str] = []

    def visit(text, cm, tm, font, size):
        y = cm[5] + tm[5]  # the text's place from the bottom of the page
        if text.strip() and 0 <= y <= height:
            out.append(text.strip())

    page.extract_text(visitor_text=visit)
    return out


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

    # Two more blocks: four in all. The sign-off block isn't offered any more (Rahul, 21 Nov).
    expect(page.get_by_label("Add a block").locator("option", has_text="Sign-off")).to_have_count(0)
    for label in ["Tasks", "Files list"]:
        page.get_by_label("Add a block").select_option(label=label)
        page.get_by_role("button", name="Add", exact=True).click()
    expect(page.get_by_test_id("template-block")).to_have_count(4)
    assert kinds(preview) == ["header", "patientDetails", "tasks", "files"]
    expect(page.get_by_test_id("unsaved")).to_be_visible()

    # Reorder two: Tasks above Patient details. The preview follows.
    page.get_by_role("button", name="Move Tasks up").click()
    assert kinds(preview) == ["header", "tasks", "patientDetails", "files"]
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
    assert kinds(page.get_by_test_id("template-preview")) == ["header", "tasks", "patientDetails", "files"]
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
    assert kinds(document) == ["header", "tasks", "patientDetails", "files"]
    expect(document.get_by_test_id("poa-detail-Patient name")).to_contain_text(surname)
    expect(document.get_by_test_id("poa-detail-Mobile")).to_have_count(0)
    expect(document.locator('[data-kind="tasks"]')).to_contain_text("No tasks.")  # said, not dropped
    expect(document).not_to_contain_text("Sam Sample")

    # S55: Download PDF. The file is a real PDF; its text is what the template chose, in order.
    with page.expect_download() as download:
        page.get_by_role("button", name="Download PDF").click()
    pdf = download.value
    assert pdf.suggested_filename.endswith(".pdf") and name in pdf.suggested_filename, pdf.suggested_filename
    pages = PdfReader(pdf.path()).pages
    text = "\n".join(p.extract_text() for p in pages)
    order = [text.find(h) for h in [name, "Tasks", "Patient details", "Files list"]]
    assert -1 not in order and order == sorted(order), f"headings out of order or missing: {order}\n{text}"
    for absent in ["Status and ASA", "General notes", "Clinical records", "Corrections", "Sign-off", "Signature", "Mobile"]:
        assert absent not in text, f"{absent!r} is in the PDF, though the template didn't choose it"
    today = page.evaluate("""async () => {
        const c = await (await fetch('/api/config')).json();
        return new Intl.DateTimeFormat(c.locale, { dateStyle: 'short' }).format(new Date());
    }""")
    assert f"Generated {today}" in text and "by Cara Clinician" in text, text
    for n, p in enumerate(pages, 1):  # the patient, the footer and the page number on every page, drawn on the page
        drawn = drawn_text(p)
        assert any(surname in t for t in drawn) and f"Page {n} of {len(pages)}" in drawn, drawn
        assert any(t.startswith(f"{name} · Generated") for t in drawn), drawn
    # Print opens the same PDF in a new tab.
    # A browser with a PDF viewer shows it there (blob: address); headless Chromium has none, so it
    # saves the same file instead.
    saved = []
    page.context.on("page", lambda tab: tab.on("download", lambda d: saved.append(d)))
    with page.expect_popup() as popup:
        page.get_by_role("button", name="Print").click()
    tab = popup.value
    for _ in range(40):
        if tab.url.startswith("blob:") or saved:
            break
        page.wait_for_timeout(250)
    if not tab.url.startswith("blob:"):
        assert saved, f"Print's tab shows {tab.url} and saved nothing"
        with open(saved[0].path(), "rb") as f:
            assert f.read(5) == b"%PDF-"
    tab.close()
    # Each press is an audit row, naming the template, for the trust's admins to see.
    ada = as_user("Ada Admin")
    printed = [r for r in ada.call("GET", ada.o("/audit"))["rows"] if r["action"] == "document.print"]
    assert len(printed) >= 2 and printed[0]["actionLabel"] == f"Printed or downloaded “{name}”", printed[:2]
    assert episode["id"] in printed[0]["episodeIds"]

    # The POA Summary's Print opens the hospital's default document (Preopsis's Full POA until an
    # admin chooses one).
    cara = as_user("Cara Clinician")
    default = next(t for t in cara.call("GET", cara.h("/document-templates")) if t["default"])
    page.goto(f"{base}/episodes/{episode['id']}/poa")
    page.get_by_role("button", name="Print").click()
    expect(page).to_have_url(re.compile(rf"/episodes/{episode['id']}/documents/{default['id']}$"))
    expect(page.get_by_role("button", name="Download PDF")).to_be_visible()

    # The POA Summary offers it too, and a reload of the document's own address keeps it.
    page.goto(f"{base}/episodes/{episode['id']}/poa")
    page.get_by_role("button", name="Documents").click()
    expect(page.get_by_test_id("documents-list").get_by_role("link", name=name)).to_be_visible()
    page.goto(f"{base}/episodes/{episode['id']}/documents/{template_id}")
    assert kinds(page.get_by_test_id("document")) == ["header", "tasks", "patientDetails", "files"]

    # A clinician can't build templates: no link, and the page refuses.
    expect(page.get_by_role("link", name="Templates", exact=True)).to_have_count(0)
    page.goto(f"{base}/document-templates")
    expect(page.get_by_text("Only admins can build document templates.")).to_be_visible()

    # Ada retires it (this also leaves Trust A as it was for the next run): no longer offered.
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


def test_a_long_name_prints_whole_in_a_header_that_clears_the_page(page: Page, as_user):
    """S55 test report 2: a patient name long enough to wrap the page header onto three lines.
    Every page's content starts below the header (X-1: it ran into "Hospital A1"), and the name is
    broken only after its own hyphens, with no hyphen added (X-2: "Worthingt-" / "on")."""
    hq = as_user("Alex Author").published_hq("hidden-bmi-hq.json", f"E2E J14 long {unique()}")
    first = "Wolfeschlegelsteinhausenbergerdorff-Maximiliana-Alexandrina-Konstantina-Bartholomea"
    surname = f"Featherstonehaugh-Cholmondeley-Worthington-Montgomery J14 {unique()}"
    episode = as_user("Cara Clinician").episode(hq, surname, hospital_number="H55-EXPLORE-1110-LONGHOSPNUMBER", firstName=first)
    base = sign_in(page.context, "Cara Clinician")
    page.goto(f"{base}/episodes/{episode['id']}")
    page.get_by_role("button", name="Documents").click()
    page.get_by_test_id("documents-list").get_by_role("link", name=re.compile(r"^Full POA( \(default\))?$")).click()
    expect(page.get_by_test_id("document")).to_be_visible()
    with page.expect_download() as download:
        page.get_by_role("button", name="Download PDF").click()
    pages = PdfReader(download.value.path()).pages
    assert len(pages) >= 2, "a Full POA runs onto a second page, whose header is checked too"
    for n, p in enumerate(pages, 1):
        pieces: list[tuple[float, float, str]] = []  # (from the bottom of the page, font size, text), in drawing order

        def visit(text, cm, tm, font, size):
            if text.strip():
                pieces.append((cm[5] + tm[5], size, text.strip()))

        p.extract_text(visitor_text=visit)
        # The header is drawn first, in its own size (8 pt); the page's content follows it.
        k = next(i for i, (_, size, _) in enumerate(pieces) if size != 8)
        header, content = pieces[:k], pieces[k:]
        lines = sorted({round(y, 1) for y, _, _ in header}, reverse=True)
        assert len(lines) >= 3, f"page {n}: the header should wrap onto 3 lines here: {header}"
        top_of_content = max(y for y, _, _ in content)
        assert lines[-1] - top_of_content >= 18, f"page {n}: the header's last line ({lines[-1]}) runs into the content ({top_of_content})"
        printed = "".join(t for _, _, t in header).replace(" ", "").replace(" ", "")
        assert (first + surname).replace(" ", "") in printed, f"page {n}: the name isn't printed as typed: {printed}"
        assert "Hospitalnumber" + "H55-EXPLORE-1110-LONGHOSPNUMBER" in printed, printed
