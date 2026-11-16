# S52 test plan: the HQ's file question uses the file store

**Changed after verification 1 (16 Nov; restart `make dev` first, Go changed):**
- **Pre-fill never copies a file inside a repeating group** (verification 1, F1): T-17 below.
- **Fill in for the patient can't upload once the HQ is sent** (409; N4): a form left open in another tab after sending stays where it is and shows "These answers have already been sent, so no file can be added to them. Use the episode's Files card instead." under the question (it doesn't switch to the thank-you page).
- **Validate and the POA Summary share one Download button** (N5): same behaviour as before (T-11, T-12, T-13).
- **Go reads only a file question's answer for files, and the saved answers leniently** (N1, N2): taking a file out still marks it removed (T-06, T-10), and a repeating group's row saves (T-17). Both are covered by automated tests too.
- **Retest:** T-06, T-10, T-11, T-12, T-13, T-14, T-17, plus R-02 and R-06.

**Changed after test report 1 (15 Nov):**
- **F1 fixed:** at phone width the file question's red refusal, the hint line under the buttons and a long file name now wrap inside the card (they were cut off, and a long name ran over Remove). T-04 and T-05 check it at **390 px**.
- **Setup:** before publishing the test HQ, open its **Rules** and **untick "Patients whose answers give no ASA grade count as ASA I"**, so the default rules don't auto-triage the patient straight past Validate (the tester's T-11 note).
- **Retest:** T-04, T-05 (with a long name), T-06, T-11, plus R-02. The rest passed in report 1.

**What's new:**
1. **The HQ's "Upload a file" question** (Add content → File upload) no longer keeps the file inside the answers. When the patient answers it, the file is **uploaded into the episode's files** as the patient's own upload ("Uploaded by the patient"), and the answer holds only the file's name (and its id). The question shows the file **by name only, never as a picture**.
2. **The patient's form:** **Take a photo** / **Choose a file** under the question. The same types and limit as the Files card (PDF, JPG, PNG, HEIC, DOC, DOCX, up to 25 MB), refused in plain words before anything is sent. The file uploads at once and shows by name with **Remove** (which asks first). A removed file is marked **"Removed by the patient"** in the episode's files, with "Taken out of the answer to “<question>”.".
3. **Staff:** **Validate** shows the question's file by name with **Download** (never the picture; nothing can be added or removed there). The **POA Summary** shows it under its Question Set, by name with **Download**. **Fill in for the patient** uploads the same way, and the file shows "Uploaded by the patient (entered by <you>)".
4. **Preview and Test the whole HQ:** nothing is uploaded: the question has a **File name** box and **Add**.
5. **Editor:** the File upload's settings no longer have "Allowed files" or "Largest file"; the card says "PDF, JPG, PNG, HEIC, DOC or DOCX, up to 25 MB". "Allow several files" stays.

## Setup

In Rahul's own terminal, from the repo root:

```sh
docker compose up -d db
make migrate seed
make dev
```

**Restart `make dev` if it's already running** (the Go API changed, and migration 00041 must run). Leave it running.

Open **http://localhost:3000**. The sign-in page lists the seeded users; click one to sign in (Sign out, top right, to switch).

| User | Who |
| --- | --- |
| **Alex Author** | super clinician, the whole of Trust A (authors and publishes) |
| **Cara Clinician** | clinician, Hospital A1 only |
| **Val Clinician** | clinician, Hospital A2 only |
| **Bea Author** | super clinician, the whole of Trust B |
| **Sam Superadmin** | platform admin (turns a hospital's opt-ins on and off at `/admin`) |

**Captured messages:** http://localhost:3000/qa/messages lists every text and email (nothing is really sent). Search by the patient's email.

**Phone size:** for every patient case, use a separate Chrome window (incognito, so staff and patient sign-ins don't mix) with the device toolbar at **390 × 844**.

**Test files** (made up; once, in a terminal):

```sh
mkdir -p ~/s52-files && cd ~/s52-files
printf '%%PDF-1.4\n1 0 obj << /Type /Catalog >> endobj\ntrailer << /Root 1 0 R >>\n%%%%EOF\n' > "Letter.pdf"
printf 'MZ made-up program' > setup.exe
: > Empty.pdf
mkfile -n 26m Big.pdf
```

plus any two photos saved as **`IMG_2041.jpg`** and **`IMG_2042.jpg`** (e.g. screenshots exported as JPEG in Preview).

**The test HQ** (T-01 makes it): as **Alex Author**, Hospital A1 → **Questionnaires** → **New questionnaire** named `MT S52 <time>`. In its first Question Set (audience Patient), add:
1. a **Yes / No** question "Do you have a wound that hasn't healed?";
2. a **File upload** (Add content → File upload), titled "A photo of your wound", with a condition: shown when the first question is **Yes**;
3. a second **File upload** titled "Any letters", with **Allow several files** on.

Then press **Rules** (editor header) and **untick "Patients whose answers give no ASA grade count as ASA I"**, so the platform's default rules don't auto-triage the patient on send (Validate needs the episode in Ready for review). Publish it.

**Making an episode:** as **Cara**, Hospital A1 → **Episodes** → **New episode** → a new patient: first name `Sam`, a surname you'll recognise (e.g. `MT S52 A <time>`), date of birth `17/05/1980`, any sex, a made-up email such as `mt-s52-a-<time>@example.org` → the `MT S52 …` HQ → **Create**.

**Opening it as the patient:** in the phone-size window, open the invite link from the captured email, **Continue**, enter the date of birth, **Continue**: the questionnaire opens.

## Test cases

### 1. The editor and the Preview

**T-01 Adding a File upload question**
1. As Alex, build the test HQ above (before publishing).
2. Look at the File upload card, then open its **Settings**.

Expected: the card shows "Drag a file here or choose one" and "PDF, JPG, PNG, HEIC, DOC or DOCX, up to 25 MB" (", several files" for "Any letters"). Settings say "Takes PDF, JPG, PNG, HEIC, DOC or DOCX, up to 25 MB. The file goes into the episode's files, as the patient's upload." and have **Allow several files**; there's no "Allowed files" or "Largest file".

**T-02 The Preview takes a name only**
1. Open **Preview** for the set (patient view). Answer **Yes**.
2. Under "A photo of your wound", type `photo.jpg` in **File name** and press **Add**.
3. Press **Remove** next to it. Type another name and Add again.
4. Under "Any letters", add two names.

Expected: there is no Take a photo / Choose a file in the Preview; the box says "In the preview nothing is uploaded: type a file's name to answer." Each name added shows with a file icon and **Remove** (no question asked in the Preview). "A photo…" takes one name (the box goes once one is there); "Any letters" takes several. Nothing appears in any episode's files.

**T-03 Test the whole HQ**
1. Publish the HQ. From the editor's **Rules** → **Test the whole HQ**, answer the set, adding a file name.

Expected: the same File name box; nothing is uploaded.

### 2. The patient answers it (phone size, 390 × 844)

**T-04 Refused before anything is sent, in plain words**
1. Make an episode (patient A) and open it as the patient. Open the set, answer **Yes**.
2. Under "A photo of your wound", **Choose a file** → `setup.exe`.
3. **Choose a file** → `Big.pdf`. Then `Empty.pdf`.

Expected, each in a red box under the question, **its whole text wrapped inside the box at 390 px** (nothing cut off), nothing added:
- "setup.exe can't be sent: only PDF, JPG, PNG, HEIC, DOC or DOCX files can be added."
- "Big.pdf can't be sent: the file is larger than 25 MB (this one is 27.3 MB). Make it smaller and try again."
- "Empty.pdf can't be sent: the file is empty."

The line under the buttons says "The file goes to Hospital A1 as soon as it's added (PDF, JPG, PNG, HEIC, DOC, DOCX; up to 25 MB).", wrapped onto two lines at 390 px, nothing cut off.

**T-05 A photo uploads at once, by name only**
1. **Take a photo** → `IMG_2041.jpg` (on a Mac it opens the file picker; on a phone it offers the camera).
2. (390 px) Remove it (T-06's steps), then **Take a photo** → a copy renamed `A very long photo name from my phone camera roll taken last tuesday evening 2026.jpg`; look at it; then Remove it again and add `IMG_2041.jpg` back.

Expected: a short progress bar, then `IMG_2041.jpg` with a file icon and **Remove**. **No picture** of it anywhere on the page. The Take a photo / Choose a file buttons go (this question takes one file). "Saved" at the top right. Nothing scrolls sideways. Step 2: the long name wraps over several lines **beside Remove**, never under or over it, and nothing is cut off.

**T-06 Remove asks first; the file is marked removed**
1. Press **Remove** next to `IMG_2041.jpg`. Press **Keep it**.
2. Press **Remove** again, then **Yes, remove it**.
3. **Take a photo** → `IMG_2042.jpg`.

Expected: step 1 shows "Remove this file? The hospital won't keep it." and Keep it leaves it there. Step 2 takes it away and the buttons come back. Step 3 shows `IMG_2042.jpg`.

**T-07 Several files**
1. Under "Any letters", **Choose a file** → `Letter.pdf`; then **Choose a file** → `IMG_2041.jpg`.

Expected: both listed, each with Remove; the buttons stay (several allowed).

**T-08 Reload keeps it; a condition clears it**
1. Reload the page and open the set again.
2. Change the first answer to **No**, wait for "Saved", then back to **Yes**.

Expected: step 1: the answers and files are still there, by name. Step 2: "A photo of your wound" hides, and when shown again it's empty (the photo was taken out of the answer; T-10 checks it's marked removed).

**T-09 Send**
1. Take a photo `IMG_2042.jpg` again for "A photo of your wound" (if T-08 emptied it), **Finish this section**, **Send my answers**, confirm.

Expected: "Thank you, Sam". (Before sending, a required file question with no file stops Finish, as any required question does.)

### 3. Staff see it

**T-10 The episode's files**
1. As Cara, open patient A's episode. Look at the **Files** card and the General notes.

Expected: the files from T-05–T-09 are listed with a blue **Uploaded by the patient** badge. Those taken out (T-06's `IMG_2041.jpg`, T-08's photo) are struck through with "Removed by the patient on <date, time>: Taken out of the answer to “A photo of your wound”.". The others stand, with Download and Remove (no Stop sharing). The General notes have "File added by the patient: …" for each, and **no** "File removed" line for the files the patient took out (they may change their mind until they send; Rahul, 15 Nov). No "file shared" text or email went to the patient (check /qa/messages).

**T-11 Validate: by name with Download, never the picture**
1. On the episode, **Validate** the set.
2. Press **Download** on the photo, then on `Letter.pdf`.

Expected: each file question lists its files by name with **Download**; no picture, no Remove, no Take a photo. Each download saves the file under its name to `~/Downloads` (it opens), and the page stays. Validate the set: it saves.

**T-12 The POA Summary**
1. Open the **POA Summary**. Look under the Question Set, on both tabs (Validated summary, Patient answers).
2. Press **Download** next to a file.
3. Press the question's title link.

Expected: each file question shows as its title (a link), then "Validated by …" or "Patient on …", then each file's name with **Download**; the download saves the file. The title link opens Validate at that question (Back returns). The **Files** section lists the same files (and the removed ones struck through).

**T-13 A file staff remove stays in the answer's history**
1. On the episode's Files card, **Remove** the patient's `Letter.pdf` with a reason ("Made-up: duplicate").
2. Open Validate for the set, press **Download** on `Letter.pdf`.

Expected: Validate still lists it by name; Download says "This file has been removed from the episode's files." and nothing downloads.

### 4. Fill in for the patient

**T-14 Staff upload on the patient's behalf**
1. As Cara, make an episode (patient B) → **Fill in for the patient**.
2. Open the set, answer Yes, **Choose a file** → `IMG_2041.jpg`. Then Remove it (Yes, remove it), and choose `IMG_2042.jpg`.
3. Go back to the episode.

Expected: the upload works as for the patient. On the Files card: `IMG_2042.jpg` "Uploaded by the patient", with "… · Uploaded by the patient (entered by Cara Clinician) on …"; `IMG_2041.jpg` struck through "Removed by Cara Clinician on …: Taken out of the answer to “A photo of your wound”.". General notes: "File added on the patient's behalf: IMG_2041.jpg" by Cara Clinician, and "File removed: IMG_2041.jpg: Taken out of the answer to “A photo of your wound”." by Cara Clinician (staff's take-out keeps its line).

### 5. Refused paths

**T-15 Another hospital's or trust's staff**
1. As **Val Clinician** (Hospital A2), open `http://localhost:3000/o/<trust A id>/h/<A1 id>/episodes/<patient A's episode id>` (copy the address from Cara's window).
2. As **Bea Author** (Trust B), the same.

Expected: neither sees the episode or its files ("not found" or the hospital picker).

**T-16 Files turned off at the hospital**
1. As **Sam Superadmin** → `/admin` → Trust A → Hospital A1's opt-ins: turn **Files** off.
2. Make an episode (patient C) and open it as the patient; open the set, answer Yes.
3. Turn Files back **on** afterwards.

Expected: step 2: under the file question, "Hospital A1 isn't taking files here at the moment." and no buttons.

### 6. Pre-fill (verification 1)

**T-17 A file in a repeating group isn't pre-filled; the set still saves**
1. As **Alex**, make a new HQ `MT S52 PF <time>`: one patient Question Set with a **Group** (Add content → Group) whose Settings have **Repeatable** on, holding a **Text** question "What is it?" and a **File upload** "The document". In Rules, untick "no ASA grade counts as ASA I". Publish.
2. As Cara, make an episode on it for a new patient (note the patient's details). As the patient, add a row: "GP letter", **Choose a file** → `Letter.pdf`. Finish and send.
3. As Cara, make a **second** episode on the same HQ for the **same patient** (search them on New episode and pick their record).
4. Open the second episode's invite as the patient; open the set.
5. Change "What is it?" to "GP letter 2", wait for "Saved".

Expected: step 4 opens on the "Your earlier answers" card; after **Check each answer**, the row shows "GP letter" with **no file** under "The document" (the Take a photo / Choose a file buttons instead). Step 5 saves ("Saved", no red error). The first episode's files still list `Letter.pdf`; the second's none.

## Regression (earlier sessions)

- **R-01 (S50)** On an episode's Files card, Cara adds a PDF Hospital only and a PNG shared; Download and Remove (with a reason) work; the POA Summary lists both.
- **R-02 (S51)** The patient's home **Files** button lists files shared with them and their uploads (including the HQ question's photo from T-05, as "You added this"; a removed one isn't listed), and **Add a file** still sends a photo.
- **R-03 (S44c)** A Yes/No question's follow-up still clears when the answer changes back (any HQ).
- **R-04 (S34/S35)** A Video and an Information block still show in the patient's form and Validate.
- **R-05 (S27)** A POA Summary answer link still opens Validate at the question, and Back returns to the same place.
- **R-06 (S25)** A returning patient's ordinary pre-fill still works: a second episode on any HQ for the same patient opens on "Your earlier answers" with their earlier answers filled in.

## Out of scope (don't report)

- The signature pad (it stays in the answers).
- S3 on AWS (S53).
- Old HQs' file answers saved before S52 (base64 in the answers): local data is made up; such an answer can't be saved again.
- A file question in a clinician-only Question Set (it takes no file in Validate; in pending.md).
- How a real phone's camera behaves (the Mac opens the file picker for Take a photo).
- Pre-existing gaps already in pending.md.
