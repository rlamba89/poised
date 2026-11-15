# S51 test plan: the patient's files and the "file shared" message

**What's new:**
1. **The "file shared" message.** When staff add a file **Shared with the patient**, or press **Share with the patient** on a hospital-only one, the patient is sent a text and an email (captured, never really sent) saying the hospital has shared a document, with a link to the sign-in page. **It never names the file.** It's **on for every hospital by default**. Several files shared within **15 minutes** of the message send no other one. General notes say how it went: `"File shared" message sent by text message and email.`, or `No new "file shared" message: one was sent less than 15 minutes ago.`, or `"File shared" message not sent. The patient has no mobile or email.`
2. **Settings:** a new group **"Message when a file is shared"**, right after "Messages when the status changes", with a switch and a template each for the text and the email. The templates must keep `{{link}}`.
3. **The patient's Files.** On the patient's home, each questionnaire's card has a **Files** button under **Information**. It opens the files the hospital shared with them (never a hospital-only or removed one) and their own, newest first, each with **Download**, then **Add a file**: **Take a photo** or **Choose a file**, then **Send to the hospital** (or Cancel). Another type, an empty file or one over 25 MB is refused in plain words before anything is sent. Files show only while the episode is open (not once it's cancelled or archived).
4. **Staff side:** a patient's upload shows **"Uploaded by the patient"** (a blue badge, and "… · Uploaded by the patient on …"), on the episode's Files card and the POA Summary's Files list. It has **no Stop sharing** button (it stays shared with the patient); staff can **Remove** it. Its General notes line is "File added by the patient: <name>", by **Patient**.

## Setup

In Rahul's own terminal, from the repo root:

```sh
docker compose up -d db
make migrate seed
make dev
```

**Restart `make dev` if it's already running** (the Go API changed, and migration 00040 must run). Leave it running.

Open **http://localhost:3000**. The sign-in page lists the seeded users; click one to sign in (Sign out, top right, to switch).

| User | Who |
| --- | --- |
| **Cara Clinician** | clinician, Hospital A1 only |
| **Ada Admin** | admin, the whole of Trust A (Settings) |
| **Bea Author** | super clinician, the whole of Trust B |
| **Sam Superadmin** | platform admin (turns a hospital's opt-ins on and off at `/admin`) |

**Captured messages:** http://localhost:3000/qa/messages lists every text and email (nothing is really sent). Search by the patient's email or mobile.

**Phone size:** for every patient case, use a separate Chrome window (or an incognito one, so staff and patient sign-ins don't mix) with the device toolbar at **390 × 844**.

**Making an episode** (used below): as **Cara**, Hospital A1 → **Episodes** → **New episode** → a new patient: first name `Sam`, a surname you'll recognise (e.g. `MT S51 A <time>`), date of birth `17/05/1980`, any sex, mobile `07700 900` + 3 digits, a made-up email such as `mt-s51-a-<time>@example.org` → any published HQ → **Create**. The episode page opens; its **Files** card is under Assessments.

**Opening it as the patient:** in the phone-size window, open the invite link from the captured email (search /qa/messages by the email), **Continue**, enter the date of birth, **Continue**; on the questionnaire, **← Your questionnaires** goes to the home.

**Test files** (made up; once, in a terminal):

```sh
mkdir -p ~/s51-files && cd ~/s51-files
printf '%%PDF-1.4\n1 0 obj << /Type /Catalog >> endobj\ntrailer << /Root 1 0 R >>\n%%%%EOF\n' > "Fasting leaflet.pdf"
cp "Fasting leaflet.pdf" "Referral letter.pdf"
cp "Fasting leaflet.pdf" "My GP letter.pdf"
cp "Fasting leaflet.pdf" "Medication list.pdf"
printf 'Just some made-up text, renamed .pdf' > Fake.pdf
printf 'MZ made-up program' > setup.exe
: > Empty.pdf
mkfile -n 26m Big.pdf
```

plus any photo saved as **`IMG_2041.jpg`** (e.g. a screenshot exported as JPEG in Preview) and, if you have one, an iPhone photo saved as **`IMG_0042.HEIC`** (Photos → Export unmodified original; if you have none, skip that step).

**Downloads** land in `~/Downloads`; check a downloaded file's name there, and that it opens.

## Test cases

### 1. The "file shared" message

**T-01 A shared file sends one message, which doesn't name the file**
1. Make an episode (patient A, with a mobile and an email). Note the time.
2. On its Files card, add `Referral letter.pdf` as **Hospital only**, Upload.
3. Open /qa/messages and search the patient's email, then their mobile (`+447700900…`).
4. Back on the episode, add `Fasting leaflet.pdf` as **Shared with the patient**, Upload.
5. Search /qa/messages again for the email and the mobile.

Expected: after step 2, only the invite's text and email (no new message). After step 4, **one new text and one new email**: "Hello Sam, Hospital A1 has shared a document with you. Sign in to see it: http://localhost:3000/signin" (the email says the same in more words, subject "Hospital A1: a document has been shared with you"). **Neither names the file** (no "Fasting", no ".pdf"). The episode's General notes: `"File shared" message sent by text message and email.` by Cara Clinician.

**T-02 Several files within 15 minutes send one message**
1. On patient A's episode (T-01), straight away add `My GP letter.pdf` as **Shared with the patient**.
2. Then press **Share with the patient** on `Referral letter.pdf`.
3. Search /qa/messages for patient A's email.

Expected: no new message in either step (still just T-01's). General notes for each: `No new "file shared" message: one was sent less than 15 minutes ago.`

**T-03 Shared later sends it (after 15 minutes)**
1. Make a new episode (patient B, mobile and email). Add `Referral letter.pdf` as **Hospital only**.
2. Press **Share with the patient** on it.
3. Press **Stop sharing**.

Expected: step 1 sends nothing. Step 2 sends one text and one email (as T-01) and notes it. Step 3 sends nothing more. (Optional: wait 15 minutes, press Share with the patient again: another message.)

**T-04 Only an email, or no contact**
1. Make an episode for a patient with **only an email** (no mobile). Add a file as **Shared with the patient**.
2. Make an episode for a patient with **neither a mobile nor an email** (leave both empty if the form lets you; otherwise skip this step). Add a file as shared.

Expected: step 1: one email, no text; the note says `"File shared" message sent by email.` with no complaint about the mobile. Step 2: nothing sent; the note says `"File shared" message not sent. The patient has no mobile or email.` The file is still added in both.

**T-05 The settings: on by default, switched off per hospital, the template's rules**
1. As **Ada Admin**, Hospital A1 → **Settings**. Find the group **"Message when a file is shared"**, right after "Messages when the status changes".
2. Check both switches are **on** by default and the two templates' wording.
3. In the text template, delete `{{link}}` and Save. Then put a placeholder `{{fileName}}` in it and Save.
4. Undo those edits. Switch **off** "Text the patient when a file is shared with them" for Hospital A1, Save.
5. As Cara, make an episode (mobile and email) and add a file as shared.
6. Switch it back on afterwards.

Expected: step 2: both on, each help line says several files within 15 minutes send one message and it never names the file. Step 3: each Save is refused with a plain message (`{{link}}` is required; `{{fileName}}` isn't a placeholder it knows). Step 5: an email only, no text.

### 2. The patient's Files (phone size, 390 × 844)

**T-06 The patient sees only what's shared, and downloads it**
1. Open patient A's invite (T-01) as the patient at 390 × 844, go to the home.
2. On the questionnaire's card, press **Files**.
3. Press **Download** on `Fasting leaflet.pdf`.

Expected: the list shows `Fasting leaflet.pdf`, `My GP letter.pdf` and `Referral letter.pdf` (all shared by now; T-02), each "From Hospital A1 · <size> · <date>", newest shared first. Nothing hospital-only, nothing about who added it. Download saves `Fasting leaflet.pdf` to `~/Downloads` (it opens), and the page stays where it was. Nothing scrolls sideways. Pressing **Files** again closes it.

**T-07 Refused before anything is sent, in plain words**
1. In the Files section, **Choose a file** → `setup.exe`.
2. **Choose a file** → `Big.pdf` (26 MB).
3. **Choose a file** → `Empty.pdf`.

Expected, each in a red box, and nothing is added to the list:
- "setup.exe can't be sent: only PDF, JPG, PNG, HEIC, DOC or DOCX files can be added."
- "Big.pdf can't be sent: the file is larger than 25 MB (this one is 27.3 MB). Make it smaller and try again."
- "Empty.pdf can't be sent: the file is empty."

**T-08 The patient sends a photo and a PDF**
1. **Take a photo** → choose `IMG_2041.jpg` (on a Mac, the button opens the file picker; on a phone it offers the camera).
2. Check what's shown, then press **Cancel**. Choose it again, and press **Send to the hospital**.
3. **Choose a file** → `Medication list.pdf` → **Send to the hospital**.
4. (If you have one) **Choose a file** → `IMG_0042.HEIC` → Send.
5. **Choose a file** → `Fake.pdf` → Send.

Expected: step 1 shows the name with "Once it's sent, you can't remove it yourself. To have it removed, contact Hospital A1." and **Send to the hospital** / **Cancel**. Step 2: a short progress bar, then "IMG_2041.jpg has been sent to Hospital A1." and it's at the top of the list as "You added this · <size> · <date>". Step 3 the same for the PDF. Step 4 the same for the HEIC. Step 5 is sent and then refused: "This file isn't really a PDF: what's inside doesn't match its name…", and it isn't listed. No text or email is sent to the patient for their own uploads (check /qa/messages).

**T-09 Reload and deep links**
1. Reload the home; open **Files** again.
2. Sign out (top right), then open a fresh sign-in link (or the invite link again) and go to the home.

Expected: the list is the same after each (their uploads and the shared files). Their own files still say "You added this".

### 3. Staff see the patient's uploads

**T-10 "Uploaded by the patient" on the episode and the POA Summary**
1. As Cara, open patient A's episode (reload it).
2. Look at the Files card, then the General notes.
3. Download `IMG_2041.jpg`.
4. Open the **POA Summary** and scroll to **Files**.

Expected: the patient's files have a blue **Uploaded by the patient** badge and "… · Uploaded by the patient on <date, time>", with **Download** and **Remove** but **no Stop sharing**. General notes: "File added by the patient: IMG_2041.jpg" (and the PDF, the HEIC), the author shown as **Patient**. The download saves it to `~/Downloads`. The POA Summary lists each as "IMG_2041.jpg · <size> · Uploaded by the patient on …".

**T-11 Stop sharing, or remove: the patient no longer sees it**
1. As Cara, on patient A's episode, press **Stop sharing** on `Fasting leaflet.pdf`.
2. **Remove** the patient's `Medication list.pdf` with a reason ("Made-up: duplicate").
3. As the patient (phone size), reload the home and open Files.
4. If the patient's page still had the list open from before step 1 (don't reload): press **Download** on `Fasting leaflet.pdf`.

Expected: step 3: neither `Fasting leaflet.pdf` nor the removed `Medication list.pdf` is listed; the rest are. Step 4: "This file isn't available any more. Please reload the page." and nothing is downloaded. For Cara, the removed file stays struck through.

### 4. Refused paths

**T-12 Another patient's files: 404**
1. As patient A (phone size), note the address of their questionnaire page (`/home/episodes/<id>`).
2. Make an episode for patient C (a new email); as **Cara** add a file shared with patient C. Note patient C's episode id from Cara's address bar.
3. In patient A's window, open `http://localhost:3000/api/p/episodes/<patient C's id>/files`.
4. Then `http://localhost:3000/api/p/episodes/<patient A's id>/files` (their own).

Expected: step 3 is `{"error":"Episode not found."}` (404); step 4 is patient A's own list (JSON). No sign of patient C's file anywhere for patient A.

**T-13 Signed out, and staff**
1. In a window with no patient sign-in (e.g. the staff window signed in as Cara), open `http://localhost:3000/api/p/episodes/<patient A's id>/files`.

Expected: 401, "For your security, you've been signed out…" (staff aren't the patient).

**T-14 A cancelled episode shows no Files**
1. As Cara, make an episode (patient D, a new email), add a file shared, open it as patient D at phone size and check Files is there.
2. As Cara, **Cancel** the episode (any reason).
3. As patient D, reload the home.

Expected: after step 3 the card says it's cancelled and has **no Files** (and no Information) button.

**T-15 Files turned off at a hospital**
1. As **Sam Superadmin** → `/admin` → Trust A → Hospital A1's opt-ins: turn **Files** off.
2. As patient A, reload the home.
3. Turn Files back **on** afterwards.

Expected: step 2: the card has no Files button. After step 3 and a reload, it's back.

## Regression (earlier sessions)

- **R-01 (S50)** As Cara, adding a PDF **Hospital only** and a PNG shared still works: listed with size, who and when; Download saves each; Remove needs a reason and strikes it through; the POA Summary lists both.
- **R-02 (S50)** `setup.exe` and `Big.pdf` are refused on Cara's Files card before anything is sent.
- **R-03 (S36)** The patient's **Information** button still opens its list (videos, leaflets, the hospital's contacts) above Files.
- **R-04 (S21)** A status message switched on in Settings ("Text the patient when the episode is Ready for admission") still sends when Cara moves an episode there.
- **R-05 (S15)** The patient's home still lists each questionnaire with its state and button, their contact details, and Close my account.

## Out of scope (don't report)

- The HQ's own "Upload a file" question (S52), and S3 on AWS (S53).
- A file request in the patient's to-do list (FIL-06), and messages between the patient and the hospital.
- The patient removing their own upload (by design: they ask the hospital).
- How a real phone's camera behaves (the Mac opens the file picker for Take a photo).
- Pre-existing gaps already in pending.md (for example "Choose a file first." staying after unrelated actions on the staff card).
