"""J13: files on an episode (plan C8, sessions S50 and S51; FIL-01, FIL-02, FIL-03, FIL-05).

  - Cara adds files on the episode page: a .exe and a 26 MB PDF are refused in plain words before
    anything is sent; a text file renamed .pdf is sent, and Go refuses it (its first bytes aren't a
    PDF's). A PDF hospital only and a PNG shared with the patient are listed with their size, who,
    when and who can see them.
  - Download saves the PDF under its own name, with its own bytes (never shown inside our site);
    a link storage refuses says so, and the app stays on the page.
  - She shares the PDF, then stops sharing it, and removes the PNG with a reason: it stays, struck
    through, with who and why, and can't be downloaded. Each change has a General notes line.
  - A reload keeps it all, and the POA Summary lists both files.

The patient's side (S51), the second test:
  - Cara adds one file hospital only and one shared: the patient is texted and emailed once (captured),
    and the message doesn't name the file.
  - The patient, on a phone (iPhone 13, WebKit), opens Files on their home: only the shared one is
    there, and Download saves it. A .exe and a 26 MB file are refused in plain words before anything
    is sent; a photo from the camera is sent, and listed as theirs.
  - Cara sees the photo marked "Uploaded by the patient" on the episode (it can't be unshared) and on
    the POA Summary. She stops sharing the leaflet: after a reload the patient sees only their photo.

The HQ's file question (S52), the third test:
  - The patient, on a phone, answers "A photo of your wound": a .exe and a 26 MB file are refused in
    plain words; a camera photo uploads at once and shows by name only (no picture); they remove it
    (it's marked removed, with no General notes line: S52 answers 2), add another, and send.
  - Cara sees the photo in the episode's files, "Uploaded by the patient", and the removed one
    "Removed by the patient". Validate shows the set's file by name with Download, never the picture,
    and the download is the patient's bytes; the POA Summary shows it with Download too.
"""

import secrets
from pathlib import Path

from playwright.sync_api import BrowserContext, Page, expect

from support import captured, choose, invite_path, sign_in, unique

# A tiny made-up PDF and PNG: real signatures, no real content.
PDF = b"%PDF-1.4\n1 0 obj << /Type /Catalog >> endobj\ntrailer << /Root 1 0 R >>\n%%EOF\n"
PNG = bytes.fromhex(
    "89504e470d0a1a0a0000000d4948445200000001000000010806000000"
    "1f15c4890000000d49444154789c63000100000500010d0a2db40000000049454e44ae426082"
)
# A made-up camera photo: a JPEG's first bytes, no real picture.
JPG = bytes.fromhex("ffd8ffe000104a46494600010100000100010000") + b"made-up camera photo"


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
    # The signed link: the local store's dev route, or S3's presigned GET on QA (S53).
    def refuse(url: str) -> bool:
        return "/api/dev/storage/download" in url or "X-Amz-Signature=" in url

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


def open_home(patient: Page, email: str, dob: str) -> None:
    """The patient opens their invite on the phone: Continue, their date of birth, then their home."""
    year, month, day = dob.split("-")
    patient.goto(invite_path(email))
    patient.get_by_role("button", name="Continue").click()
    patient.get_by_label("Day").fill(str(int(day)))
    patient.get_by_label("Month").fill(str(int(month)))
    patient.get_by_label("Year").fill(year)
    patient.get_by_role("button", name="Continue").click()
    patient.get_by_role("link", name="Your questionnaires").click()


def test_the_patient_sees_shared_files_and_sends_a_photo(page: Page, phone: BrowserContext, as_user, tmp_path: Path):
    hq = as_user("Alex Author").published_hq("workflow-hq.json", f"E2E J13 patient {unique()}")
    mobile = f"07700 9{secrets.randbelow(10**5):05d}"
    episode = as_user("Cara Clinician").episode(hq, f"J13p {unique()}", mobile=mobile)
    sms_to = "+44" + mobile.replace(" ", "")[1:]

    # Cara adds a letter hospital only, and a leaflet shared with the patient.
    base = sign_in(page.context, "Cara Clinician")
    page.goto(f"{base}/episodes/{episode['id']}")
    upload(page, write(tmp_path, "Referral letter.pdf", PDF), "Hospital only")
    expect(entry(page, "Referral letter.pdf")).to_contain_text("Hospital only")
    upload(page, write(tmp_path, "Fasting leaflet.pdf", PDF), "Shared with the patient")
    expect(entry(page, "Fasting leaflet.pdf")).to_contain_text("Shared with the patient")
    expect(page.get_by_text('"File shared" message sent by text message and email.', exact=True)).to_be_visible()

    # One text and one email, after the invite's; neither names the file.
    for to in [episode["email"], sms_to]:
        shared = [m for m in captured(to) if "has shared a document with you" in m["body"]]
        assert len(shared) == 1, f"{to}: {captured(to)}"
        assert "/signin" in shared[0]["body"]
        assert "Fasting" not in shared[0]["body"] + (shared[0].get("subject") or "")
        assert "Referral" not in shared[0]["body"]

    # The patient, on their phone: only the shared file.
    patient = phone.new_page()
    open_home(patient, episode["email"], episode["dob"])
    card = patient.get_by_test_id("home-episode").filter(has_text=hq["name"])
    card.get_by_role("button", name="Files").click()
    files = card.get_by_test_id("home-files-list")
    listed = files.get_by_test_id("patient-file")
    expect(listed).to_have_count(1)
    expect(listed.first).to_contain_text("Fasting leaflet.pdf")
    expect(listed.first).to_contain_text("From Hospital A1")
    expect(files.get_by_text("Referral letter.pdf")).to_have_count(0)

    # Download saves it, with its own bytes.
    with patient.expect_download() as download:
        files.get_by_role("button", name="Download Fasting leaflet.pdf").click()
    assert download.value.suggested_filename == "Fasting leaflet.pdf"
    assert Path(download.value.path()).read_bytes() == PDF

    # Refused before anything is sent, in plain words.
    add = files.get_by_test_id("patient-file-add")
    add.get_by_test_id("patient-file-choose").set_input_files(write(tmp_path, "setup.exe", b"MZ made-up program"))
    expect(add.get_by_test_id("patient-file-error")).to_have_text(
        "setup.exe can't be sent: only PDF, JPG, PNG, HEIC, DOC or DOCX files can be added.")
    add.get_by_test_id("patient-file-choose").set_input_files(write(tmp_path, "Big scan.pdf", b"%PDF-" + bytes(26_000_000)))
    expect(add.get_by_test_id("patient-file-error")).to_contain_text("Big scan.pdf can't be sent: the file is larger than 25 MB")

    # A photo from the camera: chosen, then sent; it's listed as theirs.
    add.get_by_test_id("patient-file-photo").set_input_files(write(tmp_path, "IMG_2041.jpg", JPG))
    chosen = add.get_by_test_id("patient-file-chosen")
    expect(chosen).to_contain_text("IMG_2041.jpg")
    expect(chosen).to_contain_text("you can't remove it yourself")
    chosen.get_by_role("button", name="Send to the hospital").click()
    expect(add.get_by_test_id("patient-file-sent")).to_have_text("IMG_2041.jpg has been sent to Hospital A1.")
    expect(listed).to_have_count(2)
    expect(listed.first).to_contain_text("IMG_2041.jpg")
    expect(listed.first).to_contain_text("You added this")
    assert patient.evaluate("document.documentElement.scrollWidth <= window.innerWidth"), "the home scrolls sideways"

    # Cara sees it marked as the patient's, on the episode (no Stop sharing) and on the POA Summary.
    page.reload()
    photo = entry(page, "IMG_2041.jpg")
    expect(photo).to_contain_text("Uploaded by the patient")
    expect(page.get_by_role("button", name="Stop sharing IMG_2041.jpg")).to_have_count(0)
    expect(page.get_by_text("File added by the patient: IMG_2041.jpg", exact=True)).to_be_visible()
    page.get_by_role("link", name="POA Summary").click()
    expect(page.get_by_test_id("poa-file").filter(has_text="IMG_2041.jpg")).to_contain_text("Uploaded by the patient on")
    page.go_back()

    # She stops sharing the leaflet: after a reload the patient sees only their photo.
    page.get_by_role("button", name="Stop sharing Fasting leaflet.pdf").click()
    expect(entry(page, "Fasting leaflet.pdf")).to_contain_text("Hospital only")
    patient.reload()
    card.get_by_role("button", name="Files").click()
    expect(listed).to_have_count(1)
    expect(listed.first).to_contain_text("IMG_2041.jpg")


# Every box inside, on the phone: nothing cut off or wider than its box (S52 test report 1, F1: SurveyJS's
# question container is `white-space: nowrap`, which clipped the refusal, the hint and a long name).
FITS = """el => [el, ...el.querySelectorAll('*')].filter(n => n.clientWidth > 0)
    .every(n => n.scrollWidth <= n.clientWidth + 1)"""

LONG_NAME = "A very long photo name from my phone camera roll taken last tuesday evening 2026.jpg"


def test_the_patient_answers_a_file_question_and_the_clinician_downloads_it(page: Page, phone: BrowserContext, as_user, tmp_path: Path):
    hq = as_user("Alex Author").published_hq("file-hq.json", f"E2E J13 file question {unique()}")
    episode = as_user("Cara Clinician").episode(hq, f"J13q {unique()}")

    # The patient opens their invite on the phone: their HQ.
    year, month, day = episode["dob"].split("-")
    patient = phone.new_page()
    patient.goto(invite_path(episode["email"]))
    patient.get_by_role("button", name="Continue").click()
    patient.get_by_label("Day").fill(str(int(day)))
    patient.get_by_label("Month").fill(str(int(month)))
    patient.get_by_label("Year").fill(year)
    patient.get_by_role("button", name="Continue").click()
    patient.get_by_test_id("set-Your wound").get_by_role("button", name="Start").click()
    choose(patient, "Do you have a wound that hasn't healed?", "Yes")
    question = patient.get_by_test_id("file-question-q_photo")
    hint = question.get_by_text("The file goes to Hospital A1 as soon as it's added")
    expect(hint).to_be_visible()
    assert hint.evaluate(FITS), "the hint line is cut off"

    # Refused before anything is sent, in plain words.
    question.get_by_test_id("file-question-choose").set_input_files(write(tmp_path, "setup.exe", b"MZ made-up program"))
    expect(question.get_by_test_id("file-question-error")).to_have_text(
        "setup.exe can't be sent: only PDF, JPG, PNG, HEIC, DOC or DOCX files can be added.")
    assert question.get_by_test_id("file-question-error").evaluate(FITS), "the refusal is cut off"
    question.get_by_test_id("file-question-choose").set_input_files(write(tmp_path, "Big scan.pdf", b"%PDF-" + bytes(26_000_000)))
    expect(question.get_by_test_id("file-question-error")).to_contain_text("Big scan.pdf can't be sent: the file is larger than 25 MB")

    # A camera photo uploads at once: shown by its name, never as a picture.
    # A long name wraps beside Remove, never over it.
    question.get_by_test_id("file-question-photo").set_input_files(write(tmp_path, LONG_NAME, JPG))
    expect(question.get_by_test_id("file-answer")).to_have_text(f"{LONG_NAME}Remove")
    line = question.get_by_test_id("file-answer")
    assert line.evaluate(FITS), "the long name is cut off"
    name_box = line.get_by_text(LONG_NAME).bounding_box()
    remove_box = line.get_by_role("button", name=f"Remove {LONG_NAME}").bounding_box()
    assert name_box["x"] + name_box["width"] <= remove_box["x"] + 1, "the long name runs over Remove"
    expect(question.locator("img")).to_have_count(0)
    expect(patient.get_by_test_id("patient-save-status")).to_have_text("Saved")
    # The wrong photo: removed, after asking.
    question.get_by_role("button", name=f"Remove {LONG_NAME}").click()
    question.get_by_test_id("file-answer-remove").get_by_role("button", name="Yes, remove it").click()
    expect(question.get_by_test_id("file-answer")).to_have_count(0)
    expect(patient.get_by_test_id("patient-save-status")).to_have_text("Saved")
    question.get_by_test_id("file-question-photo").set_input_files(write(tmp_path, "IMG_2042.jpg", JPG + b" the right one"))
    expect(question.get_by_test_id("file-answer")).to_contain_text("IMG_2042.jpg")
    assert patient.evaluate("document.documentElement.scrollWidth <= window.innerWidth"), "the form scrolls sideways"
    patient.get_by_role("button", name="Finish this section").click()
    patient.get_by_role("button", name="Send my answers").click()
    patient.get_by_role("dialog", name="Send your answers?").get_by_role("button", name="Send my answers").click()
    expect(patient.get_by_role("heading", name="Thank you, Sam")).to_be_visible()

    # Cara: the photo is in the episode's files as the patient's; the removed one says so.
    base = sign_in(page.context, "Cara Clinician")
    page.goto(f"{base}/episodes/{episode['id']}")
    expect(entry(page, "IMG_2042.jpg")).to_contain_text("Uploaded by the patient")
    removed = entry(page, LONG_NAME)
    expect(removed).to_have_attribute("data-removed", "true")
    expect(removed.get_by_test_id("file-removed")).to_contain_text("Removed by the patient on")
    expect(removed).to_contain_text("Taken out of the answer to “A photo of your wound”.")
    # The patient may change their mind until they send: their take-out adds no General notes line (S52 answers 2).
    expect(page.get_by_text("File added by the patient: IMG_2042.jpg", exact=True)).to_be_visible()
    expect(page.get_by_text("File removed: A very long photo")).to_have_count(0)

    # Validate: the file by name with Download, never the picture; the download is the patient's bytes.
    page.get_by_role("row", name="Your wound").get_by_role("link", name="Validate").click()
    answer = page.get_by_test_id("file-question-q_photo")
    expect(answer.get_by_test_id("file-answer")).to_contain_text("IMG_2042.jpg")
    expect(answer.locator("img")).to_have_count(0)
    expect(answer.get_by_role("button", name="Remove IMG_2042.jpg")).to_have_count(0)
    with page.expect_download() as download:
        answer.get_by_role("button", name="Download IMG_2042.jpg").click()
    assert download.value.suggested_filename == "IMG_2042.jpg"
    assert Path(download.value.path()).read_bytes() == JPG + b" the right one"
    page.get_by_role("button", name="Validate").click()

    # The POA Summary shows it by name with Download.
    page.get_by_role("link", name="POA Summary").click()
    listed = page.get_by_test_id("poa-file-answer")
    expect(listed).to_have_count(1)
    expect(listed).to_contain_text("IMG_2042.jpg")
    with page.expect_download() as download:
        listed.get_by_role("button", name="Download IMG_2042.jpg").click()
    assert download.value.suggested_filename == "IMG_2042.jpg"
