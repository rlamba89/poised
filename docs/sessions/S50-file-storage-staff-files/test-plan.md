> **Changed after verification 2 (15 Nov):** **restart `make dev` first** (the Go API changed: a file is checked again where it's kept, after it's moved there). What to retest: **T-17** (unchanged steps; the recorded file must still be the original), **T-04** (a renamed text file still refused, and the box cleared) and, as regressions, **T-01**, **T-07** (Download) and **T-08**. Nothing else changed for the tester: the new check happens inside the save, and a refusal reads the same as T-04's. (The race the verifier found needs a script timing a re-post during the save; the integration tests cover it, so it isn't a manual case.)

> **Changed after verification 1 (15 Nov):** **restart `make dev` first** (the Go API changed). What to retest: **T-17** and **T-18** (new, below), **T-07** (Download, now through a hidden frame: the page must stay and the file still land in `~/Downloads`), **T-09** step 2 (a stale Download of a removed file now also shows it struck through), **T-13** (files off), and as regressions T-01, T-03, T-04, T-08, T-10 and T-14. Nothing else changed for the tester: uploads now go to a temporary place in the store and are moved once checked, which isn't visible in the app.

# S50 test plan: file storage and the clinician's files

**What's new:**
1. **A Files card on the episode page** (under Assessments, above "Information for the patient"): **Add a file** (choose a file, then **Hospital only** or **Shared with the patient**, then **Upload**), with a progress bar; then the list, newest first.
2. **Allowed files:** PDF, JPG (or JPEG), PNG, HEIC, DOC and DOCX, up to **25 MB** (counted as a Mac counts: 25,000,000 bytes). Another type, an empty file or a larger one is explained **before anything is sent**. A file whose contents aren't what its name says (a text file renamed `.pdf`) is sent, then refused by the server: "This file isn't really a PDF: what's inside doesn't match its name…".
3. **Each file in the list:** its name, who can see it (a badge), its size, who added it and when; **Download** (saves it to `~/Downloads` under its own name; nothing is ever shown inside the site), **Share with the patient** / **Stop sharing**, and **Remove** (a reason is required). A removed file stays in the list, **struck through**, with "Removed by … on …: why", and can't be downloaded or shared again.
4. **General notes** get a line for each: "File added (hospital only): ECG.pdf", "File added (shared with the patient): …", "File shared with the patient: …", "File no longer shared with the patient: …", "File removed: …: <reason>", each by the person who did it.
5. **The POA Summary** has a **Files** section at the bottom: each file's name, who can see it, size, who and when; a removed one struck through with why.
6. **The hospital's Files opt-in** (on by default): off, the card and the POA Summary's Files section are gone.

The patient's side (seeing shared files, adding their own, the "file shared" message) is **S51**, not this session: nothing changes for the patient yet.

## Setup

In Rahul's own terminal, from the repo root:

```sh
docker compose up -d db
make migrate seed
make dev
```

**Restart `make dev` if it's already running** (the Go API changed, and migration 00039 must run). Leave it running. Uploaded files are kept in `apps/api/local-files/` (a local stand-in for the cloud store; nothing leaves the Mac).

Open **http://localhost:3000**. The sign-in page lists the seeded users; click one to sign in (Sign out, top right, to switch).

| User | Who |
| --- | --- |
| **Cara Clinician** | clinician, Hospital A1 only |
| **Val Clinician** | clinician, Hospital A2 only (same trust) |
| **Bea Author** | super clinician, the whole of Trust B |
| **Max Multi** | clinician at Hospital A2; admin of the whole of Trust B |
| **Sam Superadmin** | platform admin (turns a hospital's opt-ins on and off at `/admin`) |

**Making an episode:** as Cara, Hospital A1 → **Episodes** → **New episode**: first name, surname (e.g. `MT S50 <time>`), date of birth, mobile `07700 900` + 3 digits, an email like `mt-s50-<time>@example.com`, any published HQ, **Create**. The episode page opens.

**Test files** (make them once, in a terminal, e.g. in `~/s50-files/`; all made up):

```sh
mkdir -p ~/s50-files && cd ~/s50-files
printf '%%PDF-1.4\n1 0 obj << /Type /Catalog >> endobj\ntrailer << /Root 1 0 R >>\n%%%%EOF\n' > ECG.pdf
printf 'Just some made-up text, renamed .pdf' > Letter.pdf
printf 'MZ made-up program' > setup.exe
: > Empty.pdf
mkfile -n 26m Big.pdf          # 27,262,976 bytes
mkfile -n 25000000 Exact.pdf   # exactly 25,000,000 bytes (allowed size; refused only by its contents)
```

and any real photo saved as **`Wound photo.jpg`** (e.g. a screenshot exported as JPEG in Preview), plus a PNG (any screenshot, renamed **`Chest X-ray, März.png`**: a name with a comma, a space and an accented letter).

**Downloads** land in `~/Downloads`. Check a downloaded file there: its name, and that it opens (or for `ECG.pdf`, `cmp ~/s50-files/ECG.pdf ~/Downloads/ECG.pdf` prints nothing).

## Test cases

### 1. Adding files

#### T-01 A PDF hospital only and a JPG shared (Manual focus 1)
1. As Cara, make an episode. **Expected:** a **Files** card with "No files yet." and an **Add a file** box saying "PDF, JPG, PNG, HEIC, DOC, DOCX; up to 25 MB."
2. Choose `ECG.pdf`, pick **Hospital only**, **Upload**. **Expected:** a progress bar briefly, then `ECG.pdf` listed with a grey **Hospital only** badge and "… bytes · Added by Cara Clinician on <today, now>". The box is empty again.
3. Choose `Wound photo.jpg`, pick **Shared with the patient**, **Upload**. **Expected:** listed first (newest first) with a teal **Shared with the patient** badge and its size (e.g. "312 kB" or "1.2 MB").
4. **Expected:** General notes (bottom of the page) have "File added (hospital only): ECG.pdf | Cara Clinician on …" and "File added (shared with the patient): Wound photo.jpg | Cara Clinician on …".

#### T-02 Who can see it must be chosen
1. Choose `ECG.pdf` and press **Upload** without picking Hospital only or Shared. **Expected:** "Choose who can see the file." in red; nothing added.
2. Press **Upload** with no file chosen. **Expected:** "Choose a file first."

#### T-03 Refused before anything is sent: a .exe, a 26 MB file, an empty file (Manual focus 2)
1. Choose `setup.exe` (in the file picker, switch the type filter to all files if it hides it). **Expected:** at once, "setup.exe: Only PDF, JPG, PNG, HEIC, DOC or DOCX files can be added." The box is cleared; nothing listed.
2. Choose `Big.pdf`. **Expected:** "Big.pdf: The file is larger than 25 MB (this one is 27.3 MB). Make it smaller and try again."
3. Choose `Empty.pdf`. **Expected:** "Empty.pdf: The file is empty."
4. In each case, Chrome's DevTools Network tab (optional) shows no request to `upload-url`. Nothing is added to the list or the General notes.

#### T-04 Refused by the server: a text file renamed .pdf (Manual focus 2)
1. Choose `Letter.pdf`, **Hospital only**, **Upload**. **Expected:** after the progress bar, "This file isn't really a PDF: what's inside doesn't match its name. Only PDF, JPG, PNG, HEIC, DOC or DOCX files can be added." Nothing listed; no General notes line.
2. (Optional) `apps/api/local-files/` has no file left from it (the refused upload is deleted).

#### T-05 Exactly 25 MB is the limit, not refused for its size
1. Choose `Exact.pdf` (25,000,000 bytes of zeros), **Hospital only**, **Upload**. **Expected:** no "larger than 25 MB" message; it uploads (the bar fills), then the server refuses it as "isn't really a PDF" (its contents are zeros). This proves the size limit lets 25 MB through.

#### T-06 Other types and names
1. Upload `Chest X-ray, März.png`, **Hospital only**. **Expected:** listed with that exact name.
2. If you have a real `.heic` photo (an iPhone photo AirDropped to the Mac), a `.doc` or a `.docx` from Word or Pages, upload one each. **Expected:** each is listed. (Skip any you don't have; say so.)
3. A real photo renamed with the wrong extension (a JPG renamed `.png`). **Expected:** refused: "This file isn't really a PNG…".

### 2. The list

#### T-07 Download saves the file under its name (Manual focus 1)
1. Click **Download** on `ECG.pdf`. **Expected:** the page stays as it is (no new tab showing the PDF), and `~/Downloads/ECG.pdf` appears; `cmp ~/s50-files/ECG.pdf ~/Downloads/ECG.pdf` prints nothing.
2. Download `Wound photo.jpg` and `Chest X-ray, März.png`. **Expected:** each saved under its own name (the accented name kept), and opens in Preview.
3. (Optional) The download comes from a link that stops working after 5 minutes: copy a download's address from Chrome's Downloads page (chrome://downloads → right-click → Copy link address), wait 6 minutes, paste it. **Expected:** "The link has expired."

#### T-08 Share, stop sharing, remove with a reason (Manual focus 3)
1. On `ECG.pdf` (Hospital only) click **Share with the patient**. **Expected:** its badge turns to **Shared with the patient**, and the button reads **Stop sharing**. General notes: "File shared with the patient: ECG.pdf | Cara Clinician on …".
2. **Stop sharing**. **Expected:** back to **Hospital only**; General notes: "File no longer shared with the patient: ECG.pdf".
3. On `Wound photo.jpg` click **Remove**. **Expected:** a box "Why is it removed?" with **Remove file** and **Back**, and a line saying it stays in the list and the patient won't see it.
4. **Remove file** with the box empty. **Expected:** "Say why the file is removed."; nothing changes. **Back** closes it.
5. **Remove** again, type `Made-up: the wrong patient's photo`, **Remove file**. **Expected:** the name and its line struck through, a **Removed** badge, and "Removed by Cara Clinician on …: Made-up: the wrong patient's photo". It has no Download, Share or Remove buttons. General notes: "File removed: Wound photo.jpg: Made-up: the wrong patient's photo".

#### T-09 Two tabs
1. Open the same episode in two tabs. In tab 1 share `ECG.pdf`. In tab 2 (not reloaded) click **Share with the patient** on it. **Expected:** "This file is already shared with the patient. …", and the list in tab 2 then shows it shared.
2. In tab 1 remove a file; in tab 2 (not reloaded) click its **Download**. **Expected:** "This file has been removed." and nothing downloads.

#### T-17 A recorded file can't be swapped by posting its upload again (verification 1)
1. As Cara, open an episode. In Chrome's DevTools console, paste this (it does what the page does, then posts the same signed form a second time with other bytes):
   ```js
   const path = location.pathname.replace(/^\/o\//, "/api/o/");
   const pdf = new Blob(["%PDF-1.4 made-up\n"], { type: "application/pdf" });
   const j = (r) => r.json();
   const form = await fetch(path + "/files/upload-url", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ name: "Swap test.pdf", contentType: "application/pdf", size: pdf.size }) }).then(j);
   const post = (blob) => { const b = new FormData(); for (const [k, v] of Object.entries(form.fields)) b.append(k, v); b.append("file", blob); return fetch(form.url, { method: "POST", body: b }).then((r) => r.status); };
   console.log("upload", await post(pdf));
   console.log("record", (await fetch(path + "/files", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ key: form.key, name: "Swap test.pdf", contentType: "application/pdf", size: pdf.size, visibility: "hospital" }) })).status);
   console.log("re-post", await post(new Blob(["swapped plain text"], { type: "application/pdf" })));
   ```
   **Expected:** `upload 204`, `record 201`, `re-post 204` (the store takes it, somewhere temporary).
2. Reload the page and **Download** `Swap test.pdf`. **Expected:** `~/Downloads/Swap test.pdf` starts `%PDF-1.4 made-up` (e.g. `head -c 20 ~/Downloads/"Swap test.pdf"`), not "swapped plain text".
3. Remove `Swap test.pdf` with the reason `Made-up: retest`.

#### T-18 A Download link storage refuses
1. As Cara, open an episode with a file. In DevTools → Network, right-click a request to `/api/dev/storage/download` (after one Download) → **Block request URL** (or block the pattern `*api/dev/storage/download*`). Click **Download** again.
   **Expected:** the app stays on the episode page, and "The file couldn't be downloaded. Try again." shows under the file. (If the Block feature isn't available, mark Blocked: J13 tests it.)
2. Unblock it; **Download** works again.

### 3. The POA Summary (Manual focus 4)

#### T-10 The Files section
1. Click **POA Summary**. **Expected:** at the bottom, a **Files** section listing every file: "**ECG.pdf** · Hospital only · … bytes · Added by Cara Clinician on …"; the removed photo struck through with "Removed by … : why" under it.
2. **Print** (render to PDF). **Expected:** the Files section is in the printed page.

### 4. Who can see what (Manual focus 5)

#### T-11 Another hospital of the trust
1. Note the episode's address (`…/o/<trust>/h/<hospital A1>/episodes/<id>`). Sign in as **Val Clinician** (Hospital A2). Paste the address. **Expected:** not found / no access: no files shown.
2. Change `<hospital A1>` in the address to Hospital A2's id (from Val's own pages). **Expected:** "Episode not found." (or similar); no files.

#### T-12 Another trust
1. As **Bea Author** (Trust B), paste the episode's address. **Expected:** no access; nothing of the episode.
2. As **Max Multi** (Trust B admin, and Hospital A2 clinician): the address → no access.
3. (Optional, DevTools console as Bea) `fetch('/api/o/<trust A>/h/<hospital A1>/episodes/<id>/files').then(r => r.status)`. **Expected:** 404.

#### T-13 Files switched off
1. As **Sam Superadmin**, `/admin` → Trust A → turn **Files** off for **Hospital A1** → save.
2. As Cara, open the episode (reload). **Expected:** no Files card; the POA Summary has no Files section. Other cards are unchanged.
3. Turn it back on. **Expected:** the card and its files are back, unchanged.

### 5. Read-only episodes

#### T-14 A cancelled episode
1. Make an episode, upload `ECG.pdf` hospital only, then **Cancel episode** (a reason). **Expected:** the Files card still lists it with **Download** (it downloads), but there's no **Add a file** box and no Share or Remove buttons.

### 6. Reload, deep links and Back (Manual focus 6)

#### T-15 Reload and deep links
1. Reload the episode page. **Expected:** the Files card and every file as before (removed one still struck through).
2. Open the episode's address in a new tab. **Expected:** the same.
3. Go to the POA Summary, then browser **Back**. **Expected:** the episode page with the Files card.

### 7. Audit

#### T-16 The audit log
1. As **Ada Admin**, **Audit**. **Expected:** Cara's rows include "Opened an episode's files", "Started uploading a file", "Added a file", "Downloaded a file", "Shared or stopped sharing a file" and "Removed a file", each naming the patient.

## Regression (earlier sessions)

- **R-01 Observations (S46):** on the same episode add a Weight 80 and Height 180: Hospital BMI 24.7 shows, and the POA Summary shows it.
- **R-02 Assessments (S47):** **Add assessment** → STOP-Bang opens on the episode page as before.
- **R-03 Information for the patient (S36):** the card below Files still adds and removes a library item.
- **R-04 General notes:** **Add comment** still saves a comment.
- **R-05 The patient's form (S14), phone size 390×844:** open the invite from `/qa/messages`, Continue, date of birth: the HQ opens and saves as before; nothing about files anywhere on the patient's side (that's S51).

## Out of scope (don't report)

- The patient seeing shared files, adding their own, or a "file shared" text or email: **S51**.
- The HQ's own "Upload a file" question (still keeps the file inside the answers): **S52**.
- Real cloud storage (S3) and its links: **S53** (AWS phase).
- Virus scanning (none, by decision A-14), and any preview or thumbnail of a file (never).
- A DOCX check only confirms it's a zip file inside (that's as far as its first bytes tell): a `.zip` renamed `.docx` is accepted.
- Asking the patient for a file (FIL-06, not planned).
