"""J13: files on an episode (plan C8, session S50; FIL-01, FIL-03, FIL-05). S51 adds the patient's side.

  - Cara adds files on the episode page: a .exe and a 26 MB PDF are refused in plain words before
    anything is sent; a text file renamed .pdf is sent, and Go refuses it (its first bytes aren't a
    PDF's). A PDF hospital only and a PNG shared with the patient are listed with their size, who,
    when and who can see them.
  - Download saves the PDF under its own name, with its own bytes (never shown inside our site);
    a link storage refuses says so, and the app stays on the page.
  - She shares the PDF, then stops sharing it, and removes the PNG with a reason: it stays, struck
    through, with who and why, and can't be downloaded. Each change has a General notes line.
  - A reload keeps it all, and the POA Summary lists both files.
"""

from pathlib import Path

from playwright.sync_api import Page, expect

from support import sign_in, unique

# A tiny made-up PDF and PNG: real signatures, no real content.
PDF = b"%PDF-1.4\n1 0 obj << /Type /Catalog >> endobj\ntrailer << /Root 1 0 R >>\n%%EOF\n"
PNG = bytes.fromhex(
    "89504e470d0a1a0a0000000d4948445200000001000000010806000000"
    "1f15c4890000000d49444154789c63000100000500010d0a2db40000000049454e44ae426082"
)


def write(folder: Path, name: str, data: bytes) -> str:
    path = folder / name
    path.write_bytes(data)
    return str(path)


def choose_file(page: Page, path: str) -> None:
    page.get_by_test_id("file-add").locator("input[type=file]").set_input_files(path)


def upload(page: Page, path: str, who: str) -> None:
    """Chooses the file, who can see it, then Upload."""
    form = page.get_by_test_id("file-add")
    choose_file(page, path)
    form.get_by_label(who).check()
    form.get_by_role("button", name="Upload").click()


def entry(page: Page, name: str):
    return page.get_by_test_id("file").filter(has_text=name)


def test_a_clinician_adds_shares_downloads_and_removes_files(page: Page, as_user, tmp_path: Path):
    hq = as_user("Alex Author").published_hq("workflow-hq.json", f"E2E J13 {unique()}")
    episode = as_user("Cara Clinician").episode(hq, f"J13 {unique()}")

    base = sign_in(page.context, "Cara Clinician")
    page.goto(f"{base}/episodes/{episode['id']}")
    files = page.get_by_test_id("files")
    expect(files.get_by_text("No files yet.")).to_be_visible()
    form = page.get_by_test_id("file-add")

    # Refused before anything is sent: another type, and a file over 25 MB.
    choose_file(page, write(tmp_path, "setup.exe", b"MZ made-up program"))
    expect(form.get_by_role("alert")).to_have_text("setup.exe: Only PDF, JPG, PNG, HEIC, DOC or DOCX files can be added.")
    choose_file(page, write(tmp_path, "Big scan.pdf", b"%PDF-" + bytes(26_000_000)))
    expect(form.get_by_role("alert")).to_contain_text("Big scan.pdf: The file is larger than 25 MB")
    # Who can see it must be chosen.
    choose_file(page, write(tmp_path, "ECG.pdf", PDF))
    form.get_by_role("button", name="Upload").click()
    expect(form.get_by_role("alert")).to_have_text("Choose who can see the file.")

    # A text file renamed .pdf gets as far as Go, which reads its first bytes and refuses it.
    upload(page, write(tmp_path, "Letter.pdf", b"Just some made-up text, renamed .pdf"), "Hospital only")
    expect(form.get_by_role("alert")).to_contain_text("This file isn't really a PDF")
    expect(files.get_by_text("No files yet.")).to_be_visible()
    # The refused file is cleared from the box, as the checks before sending do (test report 2's note).
    form.get_by_role("button", name="Upload").click()
    expect(form.get_by_role("alert")).to_have_text("Choose a file first.")

    # A PDF hospital only, and a PNG shared with the patient.
    upload(page, write(tmp_path, "ECG.pdf", PDF), "Hospital only")
    expect(entry(page, "ECG.pdf")).to_contain_text("Hospital only")
    upload(page, write(tmp_path, "Wound photo.png", PNG), "Shared with the patient")
    photo = entry(page, "Wound photo.png")
    expect(photo).to_contain_text("Shared with the patient")
    expect(page.get_by_test_id("file")).to_have_count(2)
    expect(entry(page, "ECG.pdf")).to_contain_text(f"{len(PDF)} bytes · Added by Cara Clinician on")
    expect(page.get_by_test_id("file").first).to_contain_text("Wound photo.png")  # newest first

    # Download saves the file under its name, with its own bytes.
    with page.expect_download() as download:
        page.get_by_role("button", name="Download ECG.pdf").click()
    assert download.value.suggested_filename == "ECG.pdf"
    assert Path(download.value.path()).read_bytes() == PDF
    page.wait_for_timeout(1500)  # a download loads no page in the hidden frame, so no error comes later
    expect(entry(page, "ECG.pdf").get_by_role("alert")).to_have_count(0)

    # A link storage refuses (expired, or the file gone) says so, and the app stays on the page
    # (verification 1, finding 4: it used to be replaced by storage's error).
    refuse = "**/api/dev/storage/download**"
    page.route(refuse, lambda route: route.fulfill(status=403, content_type="application/json", body='{"error": "The link has expired."}'))
    here = page.url
    page.get_by_role("button", name="Download ECG.pdf").click()
    expect(entry(page, "ECG.pdf").get_by_role("alert")).to_have_text("The file couldn't be downloaded. Try again.")
    assert page.url == here
    expect(page.get_by_test_id("files")).to_be_visible()
    page.unroute(refuse)

    # Share the PDF, then stop sharing it.
    page.get_by_role("button", name="Share ECG.pdf with the patient").click()
    expect(entry(page, "ECG.pdf")).to_contain_text("Shared with the patient")
    page.get_by_role("button", name="Stop sharing ECG.pdf").click()
    expect(entry(page, "ECG.pdf")).to_contain_text("Hospital only")

    # Remove the PNG: a reason is needed; it stays, struck through, and can't be downloaded.
    page.get_by_role("button", name="Remove Wound photo.png").click()
    removing = page.get_by_test_id("file-remove-form")
    removing.get_by_role("button", name="Remove file").click()
    expect(removing.get_by_role("alert")).to_have_text("Say why the file is removed.")
    removing.get_by_label("Why is it removed?").fill("Made-up: the wrong patient's photo")
    removing.get_by_role("button", name="Remove file").click()
    expect(photo).to_have_attribute("data-removed", "true")
    expect(photo.get_by_test_id("file-removed")).to_contain_text("Removed by Cara Clinician on")
    expect(photo).to_contain_text("Made-up: the wrong patient's photo")
    expect(page.get_by_role("button", name="Download Wound photo.png")).to_have_count(0)

    # Each change has its General notes line.
    for line in ["File added (hospital only): ECG.pdf", "File added (shared with the patient): Wound photo.png",
                 "File shared with the patient: ECG.pdf", "File no longer shared with the patient: ECG.pdf",
                 "File removed: Wound photo.png: Made-up: the wrong patient's photo"]:
        expect(page.get_by_text(line, exact=True)).to_be_visible()

    # A reload keeps it all.
    page.reload()
    expect(page.get_by_test_id("file")).to_have_count(2)
    expect(entry(page, "Wound photo.png")).to_have_attribute("data-removed", "true")

    # The POA Summary lists both.
    page.get_by_role("link", name="POA Summary").click()
    listed = page.get_by_test_id("poa-file")
    expect(listed).to_have_count(2)
    expect(listed.filter(has_text="ECG.pdf")).to_contain_text("Hospital only · ")
    expect(listed.filter(has_text="Wound photo.png")).to_contain_text("Removed by Cara Clinician")
