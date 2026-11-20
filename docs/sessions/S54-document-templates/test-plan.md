# S54 test plan: document templates

**Changed after test report 2 (19 Nov; Rahul's answer to its finding 1; web only, no restart needed):**
- **The POA Summary marks a Question Set saved but not validated** on its Validated summary tab (T-24). Its validated sets, and the Patient answers tab, are as before.
- **Retest:** T-24, plus T-21 and R-01.

**Changed after verification 1 (19 Nov; restart `make dev` first, the Go API changed):**
- **The Corrections block lists only validated Question Sets' changes.** A change a clinician saved without pressing Validate no longer shows there (T-21).
- **Before the patient sends their answers,** the Status and ASA block's Suggested ASA says "Not yet: the patient hasn't sent their answers", and a Question Set block heads the answers "The patient's answers so far (not sent yet)" (T-22).
- **A template whose address you open but which isn't offered here** (retired, or another hospital's) still says "This template isn't available here", and now reads nothing about the patient: the Audit page shows no "Opened an episode" row for it (T-23).
- **Retest:** T-21, T-22, T-23, plus T-02, T-05, T-11, T-12 and R-06.

**Corrected after test report 1 (19 Nov; all passed, nothing to retest):**
- **Setup step 2:** sending the Demo pre-op HQ can auto-triage the episode past the review. If the episode isn't Ready for review afterwards, sign in as **Sue Super**, use **Re-open HQ review** with any reason, then carry on as Cara.
- **T-02:** "Validated by Cara Clinician on …" shows only under a Question Set that has a Clinical Summary (or a table answer); a set with only the orange "Changed by the clinician" box has no such line, on the POA Summary too.

**What's new:**
1. **Document templates.** A template is an ordered list of **blocks** (Header, Patient details, Status and ASA, Observations, Assessments and scores, Tasks, General notes, Question Set summary, Corrections, Files list, Sign-off footer) that makes a document for one episode, for example a "GP letter".
2. **The Templates page** (top bar → **Templates**): the trust's templates, with **New template**, **Edit**, **Copy**, **Retire** and **Offer again**. Admins only: an admin of the whole trust builds templates for every hospital or for one; an admin of one hospital builds that hospital's only.
3. **The editor:** add a block, remove it, move it up or down, set its options. A **preview with a made-up patient** ("Sam Sample") sits beside it and follows every change. **Save** keeps it.
4. **Preopsis's ready-made templates:** "Full POA", "Anaesthetist summary" and "GP letter". A hospital with no template of its own is offered these. Sam Superadmin edits them at **/admin → Document templates**.
5. **Documents** (a button on the episode page and on the POA Summary): lists the hospital's templates; picking one opens the document at its own address, read-only.

Print and PDF are **not** in this session (S55).

## Setup

In Rahul's own terminal, from the repo root:

```sh
docker compose up -d db
make migrate seed
make dev
```

**Restart `make dev` if it's already running** (the Go API changed, and migration 00042 must run). Leave it running.

Open **http://localhost:3000**. The sign-in page lists the seeded users; click one to sign in (Sign out, top right, to switch).

| User | Who |
| --- | --- |
| **Ada Admin** | admin, the whole of Trust A |
| **Alex Author** | super clinician, the whole of Trust A |
| **Cara Clinician** | clinician, Hospital A1 only |
| **Sue Super** | super clinician, Hospital A1 only (T-14 makes her an admin of Hospital A1) |
| **Val Clinician** | clinician, Hospital A2 only |
| **Bea Author** | super clinician, the whole of Trust B |
| **Max Multi** | clinician at Hospital A2; admin of the whole of Trust B |
| **Sam Superadmin** | platform admin (`/admin`) |

**Before you start, check Trust A has no template of its own:** as Ada, **Templates**. If the top table lists any template that isn't struck through as Retired (left by an earlier run), press **Retire** on each. T-01 depends on it.

**An episode with something in every block** (once, before T-10; about 5 minutes). As **Cara**, Hospital A1:
1. **Episodes → New episode** → a new patient: first name `Sam`, surname `MT S54 <time>`, date of birth `17/05/1960`, any sex, mobile left empty, email `mt-s54-<time>@example.org`, procedure **Total hip replacement**, the HQ **Demo pre-op HQ** → **Create**.
2. On the episode page press **Fill in for the patient**, answer every Question Set (say **Yes** to smoking or to any health condition offered, so there is something to summarise), and send it.
3. Back on the episode page:
   - **Observations → Add a reading:** Height `170`, then Weight `82`, then Blood pressure `128` / `82`.
   - **Assessments → Add assessment → STOP-Bang**, answer what's missing, **Save**, **Confirm**.
   - **Tasks → Add task:** "Book an ECG", team Nurse.
   - **Files → Add a file:** any small PDF, **Hospital only**.
   - **General notes** (on the POA Summary) **→ Add comment:** "Prefers a morning appointment."
4. Open one Question Set from **Health questionnaire**, change one answer the patient gave (e.g. smoking Yes → No), and **Validate** it. Leave at least one other Question Set **not** validated.

Call this **the test episode**.

## Test cases

### The platform's templates and the Documents button

**T-01: a hospital with no template of its own is offered Preopsis's three (DOC-03)**
1. As **Cara**, open the test episode. Press **Documents** (top right, beside POA Summary).
- **Expected:** a small list opens under the button with three links: **Anaesthetist summary**, **Full POA**, **GP letter**.
2. Press **Documents** again.
- **Expected:** the list closes.

**T-02: "Full POA" shows every block, each with what the POA Summary shows**
1. Documents → **Full POA**.
- **Expected:**
  - the address ends `/episodes/<id>/documents/<id>`; the breadcrumb reads Episodes / Sam MT S54 … / Full POA;
  - the top shows "Hospital A1" and the title **Full POA**;
  - then, in this order: **Patient details**, **Status and ASA**, **Observations**, **Assessments and scores**, **General notes**, **Question Set summary**, **Corrections**, **Tasks**, **Files list**, **Sign-off footer**.
2. Open the episode's **POA Summary** in another tab and compare:
- **Expected:**
  - Patient details: the same name, hospital number, NHS number, date of birth, age, consultant, procedure, dates, anaesthetic and Patient reported BMI as the POA Summary (an empty one shows "—");
  - Status and ASA: the episode's status, the Suggested ASA (the same grade and reasons), the Nurse and Anaesthetist ASA grades;
  - Observations: Height 170 cm, Weight 82.0 kg, Blood pressure 128/82 mmHg, each "(measured …)", and Hospital BMI 28.4;
  - Assessments and scores: STOP-Bang with the same score and band;
  - General notes: the same lines, with who and when, including your comment. There's no "Add comment";
  - Question Set summary: each Question Set with something to say. The one you validated says **Validated answers** and "Validated by Cara Clinician on …", and shows the orange "Changed by the clinician" box; one you didn't says **The patient's answers (not validated yet)**;
  - Corrections: one row for the answer you changed: the Question Set, the question, what the patient answered, and the answer now;
  - Tasks: "Book an ECG" with "Nurse · Open · Added by Cara Clinician on …";
  - Files list: the PDF's name with "Hospital only · … · Added by Cara Clinician on …";
  - Sign-off footer: three lines, **Name**, **Signature**, **Date**.
3. Nothing in the document is a link or a button (the answers are plain words).

**T-03: reload, deep link and Back**
1. On the document, reload the page.
- **Expected:** the same document.
2. Copy the address, open it in a new tab.
- **Expected:** the same document.
3. Press the browser's Back button from the document.
- **Expected:** the episode page (or the POA Summary, wherever you came from).

**T-04: the POA Summary has Documents too**
1. On the test episode's **POA Summary**, press **Documents** (beside Print) → **GP letter**.
- **Expected:** the document opens with only: the header, Patient details (name, NHS number, date of birth, consultant, procedure, planned procedure date: **no** mobile, age or hospital number), Question Set summary, Observations, Sign-off footer.

**T-05: a block with nothing to show says so**
1. As Cara, make a second episode (New episode, a new patient, any HQ) and do nothing else to it. Documents → **Full POA**.
- **Expected:** every block is still there. Observations says "No observations recorded.", Assessments "No assessments added.", Question Set summary "No answers produce anything for the summary yet.", Corrections "No answers were changed by a clinician.", Tasks "No tasks.", Files list "No files.". General notes shows "Episode created".

### Building a template (Ada)

**T-06: the Templates page**
1. As **Ada**, press **Templates** in the top bar.
- **Expected:** "Document templates", a **New template** button, the line "No templates of your own yet…", and under **Preopsis's templates** the three ready-made ones, each with **View** and **Copy** (no Edit, no Retire).
2. Press **View** on Full POA.
- **Expected:** the editor opens with a grey note "You can look at this template but not change it…". The name box and every tick are greyed out; there are no arrows, bins, Add or Save. The preview shows the whole document for "Sam Sample".

**T-07: a new template; the preview follows each change**
1. Templates → **New template**. Name `MT Anaesthetist <time>`, **For**: Every hospital → **Create**.
- **Expected:** the editor opens. Two blocks: **1. Header**, **2. Patient details** (every field ticked). The preview shows "Example Hospital", the name, and Sam Sample's details.
2. Under **Add a block** choose **Tasks** → **Add**. Then **Sign-off footer** → **Add**.
- **Expected:** four blocks; the preview gains Tasks and the sign-off lines at once. "Unsaved changes" shows beside Save.
3. On **Tasks** press the **up arrow**.
- **Expected:** Tasks is now block 2 and Patient details block 3, in the list and in the preview.
4. In Patient details untick **Mobile** and **Consultant**.
- **Expected:** both rows leave the preview at once; the others stay.
5. Untick every field.
- **Expected:** an orange box: "Block 3 (Patient details): choose at least one of “Fields”." and **Save** is greyed out. Tick **Patient name** again: the box goes.
6. Press the **bin** on Sign-off footer, then add **Question Set summary**. Choose **Both** under Answers.
- **Expected:** the preview's "About you" shows twice: **Validated answers** and **The patient's answers**; "Your heart" once, "(not validated yet)".
7. Type `Your heart` in the **Question Set** box.
- **Expected:** the preview's block is titled **Your heart** and shows only that set. Type `Nothing`: it says "Nothing to show for “Nothing”."  Clear the box.
8. Press **Save**.
- **Expected:** "Saved" shows; Save greys out.
9. Reload the page.
- **Expected:** the same blocks, order and ticks.

**T-08: the first and last arrows, and the name**
1. In the editor from T-07: the first block's up arrow and the last block's down arrow.
- **Expected:** both greyed out.
2. Clear the **Name** box.
- **Expected:** "Enter a name for the template." under it; Save greyed out.
3. Type a new name, **Save**, go back to **← Document templates**.
- **Expected:** the list shows the new name, "Every hospital", the block count, and "… by Ada Admin".

**T-09: a clinician uses it; Preopsis's are no longer offered**
1. As **Cara**, open the test episode → **Documents**.
- **Expected:** only Ada's template is listed (not Full POA, Anaesthetist summary or GP letter).
2. Open it.
- **Expected:** exactly its blocks, in its order, with the test episode's data (not Sam Sample's). The Tasks block shows "Book an ECG".
3. As **Val** (Hospital A2), open any episode there (make one if there's none) → Documents.
- **Expected:** Ada's template is offered there too (it's for every hospital).

**T-10: Copy**
1. As Ada, Templates → **Copy** on Preopsis's **GP letter**.
- **Expected:** a form "Copy “GP letter”" with the name `Copy of GP letter` and **For**.
2. Change the name to `MT GP letter <time>` → **Make the copy**.
- **Expected:** the editor opens on the copy, with GP letter's five blocks, and it can be changed.

**T-11: Retire and Offer again**
1. Templates → **Retire** on `MT GP letter …`.
- **Expected:** it's struck through with a **Retired** badge; its buttons are **View**, **Copy**, **Offer again**.
2. As Cara, Documents on the test episode.
- **Expected:** it isn't listed.
3. As Ada, **Offer again**.
- **Expected:** it's back, and Cara's Documents lists it again.

**T-12: a retired template's address**
1. As Cara, open a document with `MT GP letter …` and keep the tab. As Ada (another window), retire it. Reload Cara's tab.
- **Expected:** "This template isn't available here…" with **Back to the episode**. No document, no error page.

**T-13: a name already used**
1. As Ada, **New template** with the exact name of one of Trust A's templates, in other capitals.
- **Expected:** a red box: "A template called “…” already exists. Choose another name." Nothing is created.
2. New template named `Full POA` (Preopsis's name).
- **Expected:** it's created (a trust may reuse Preopsis's names). Retire it afterwards.

### Who may build what

**T-14: an admin of one hospital builds that hospital's templates only**
1. As **Ada**, **Staff** → find **Sue Super** → change her role at Hospital A1 to **Admin**.
2. As **Sue**, Hospital A1: press **Templates**.
- **Expected:** the page opens. Ada's every-hospital templates are listed with **View** and **Copy** only (no Edit, no Retire).
3. **New template**.
- **Expected:** **For** offers only "Hospital A1 only" (no "Every hospital").
4. Create `MT A1 only <time>`, add any block, **Save**.
- **Expected:** saved; the list shows it "Hospital A1 only" with Edit, Copy, Retire.
5. As **Cara** (A1): Documents on the test episode.
- **Expected:** `MT A1 only …` is offered.
6. As **Val** (A2): Documents on an A2 episode.
- **Expected:** `MT A1 only …` is **not** offered.
7. As **Ada**: Templates.
- **Expected:** Ada sees `MT A1 only …` and can Edit and Retire it.
8. **Afterwards:** as Ada, Staff → put Sue Super back to **Super clinician**.

**T-15: clinicians and super clinicians can't build templates**
1. As **Cara**: the top bar.
- **Expected:** no **Templates** link.
2. Go to `…/h/<hospital>/document-templates` by hand (take Ada's address, sign in as Cara, paste it).
- **Expected:** "Only admins can build document templates." Nothing else.
3. As **Alex Author** (a super clinician of the whole trust): the same two checks.
- **Expected:** the same.

**T-16: Trust B never sees Trust A's**
1. As **Max Multi**, switch to a Trust B hospital → **Templates**.
- **Expected:** none of Trust A's templates; "No templates of your own yet…"; Preopsis's three.
2. As **Bea Author**, a Trust B episode (make one if needed) → Documents.
- **Expected:** Preopsis's three only.
3. Take the address of one of Ada's templates' editor pages (`…/document-templates/<id>`), and as Max open it under Trust B's hospital address with that id.
- **Expected:** "Template not found".

### Two tabs

**T-17: the second save is refused, with a plain message**
1. As Ada, open one template's editor in **two tabs**.
2. In tab 1, move a block and **Save**.
3. In tab 2 (not reloaded), untick a field and **Save**.
- **Expected:** tab 2 shows a red box: "This template was changed somewhere else since you opened it. Reload to see the latest version." with a **Reload** button. Its change isn't saved.
4. Press **Reload** in tab 2.
- **Expected:** the red box goes; the editor shows tab 1's order. A change now saves.

### The platform admin's console

**T-18: Sam edits Preopsis's templates**
1. As **Sam Superadmin**, `/admin` → **Document templates**.
- **Expected:** the three templates with **Edit**, **Copy**, **Retire**; no "For" column.
2. **Edit** GP letter: add **Files list**, **Save**.
- **Expected:** saved.
3. As Bea (Trust B, which has no template of its own): Documents on an episode → GP letter.
- **Expected:** it now has a Files list block at the end.
4. As Sam, **Retire** "Anaesthetist summary".
- **Expected:** Bea's Documents no longer lists it; Ada's Templates page no longer lists it under Preopsis's templates.
5. **Afterwards:** as Sam, **Offer again**, and remove the Files list block from GP letter.

**T-19: the console is closed to everyone else**
1. As Ada, go to `/admin/document-templates`.
- **Expected:** the console's usual refusal for someone who isn't a platform admin. No templates listed.

### Hospitals without a feature

**T-20: a block the hospital hasn't turned on says so**
1. As Sam, `/admin` → Trust A → Hospital A1 → turn **Observations** off. (Turn it back on afterwards.)
2. As Cara, the test episode → Documents → a template with an Observations block (Preopsis's Full POA if Trust A's own are retired, or add the block to one of Ada's).
- **Expected:** the Observations block says "Observations aren't turned on at this hospital." The rest of the document is unchanged.

### Verification 1's fixes

**T-21: a clinician's unvalidated change isn't a correction**
1. As Cara, on the test episode, open a Question Set that **isn't** validated (from Health questionnaire). Change one of the patient's answers and **Save** it, but don't press Validate.
2. Open Documents → **Full POA**.
- **Expected:** that set is headed "The patient's answers (not validated yet)", and the **Corrections** block doesn't list the change. The change you validated in setup is still listed.
3. Back in the set, **Validate** it. Reload the document.
- **Expected:** the change is now listed in Corrections, and the set is headed "Validated answers".
4. **Afterwards:** leave it validated (or put the answer back and validate again).

**T-22: before the patient sends**
1. As Cara, make a new episode (a new patient, the Demo pre-op HQ) and press **Fill in for the patient**. Answer the first Question Set, so something is saved, but **don't send**.
2. Open Documents → **Full POA**.
- **Expected:**
  - Status and ASA: **Suggested ASA** reads "Not yet: the patient hasn't sent their answers", never a grade;
  - Question Set summary: each set with something to show is headed "The patient's answers so far (not sent yet)";
  - Corrections: "No answers were changed by a clinician.".
3. Send the answers (Fill in for the patient → finish and send). Reload the document.
- **Expected:** the Suggested ASA shows a grade (or "None: no answer gives an ASA grade"), and the sets are headed as in T-02.

**T-23: a template that isn't offered reads nothing about the patient**
1. As Ada, retire one of Trust A's own templates (or use one retired in T-11), and note its id from its editor's address.
2. As Cara, open `…/episodes/<the test episode's id>/documents/<that id>`.
- **Expected:** "This template isn't available here…" with Back to the episode.
3. As Ada, **Audit**, filtered to Cara and the last few minutes.
- **Expected:** no "Opened an episode" or answers row at the time of step 2 (rows from other steps are fine).

**T-24: the POA Summary marks a set saved but not validated**
1. As Cara, on the test episode, open a Question Set that is validated, change one of the patient's answers, and let it save (don't press Validate). The set's Validated badge goes.
2. Open the **POA Summary** (Validated summary tab).
- **Expected:** under that set, an orange line "Not validated yet: these are the clinician's changes so far, not final."; the changed note's badge reads **Changed, not validated**; the orange box is titled "Changed by the clinician, not validated yet, on <page>". Other, validated sets show "Changed by clinician" and "Changed by the clinician on <page>" as before.
3. The **Patient answers** tab.
- **Expected:** no such line or badge.
4. Open Documents → **Full POA**.
- **Expected:** as T-21: that set headed "The patient's answers (not validated yet)", its change not in Corrections.
5. Back in the set, **Validate**. Reload the POA Summary.
- **Expected:** the line goes; the badge and box read as for a validated set. Leave it validated.

## Regression

**R-01: the POA Summary is unchanged (S27, S32, S52)**
- On the test episode's POA Summary: both tabs work; each answer and note is still a blue link that opens Validate at its question, and Back returns to the same place; a file answer still has **Download**; **Print** is still there, beside the new **Documents**.

**R-02: the episode page (S20, S46, S47, S50)**
- The **POA Summary** button still opens the summary. Status changes, Observations, Assessments and Files cards work as before. With the Documents list open, the rest of the page still works, and the list closes when Documents is pressed again.

**R-03: the top bar (S08, S33)**
- As **Ada** in a window about 1400 px wide: Questionnaires, Episodes, Procedures, Content library, Templates, Staff, Settings, Audit, her name, her role badge and **Sign out** are all in view without scrolling sideways. Switching hospital while on Templates stays on Templates.
- As **Cara**: only Questionnaires and Episodes.

**R-04: the content library and procedures pages (S19, S33)**
- As Ada, **Content library** and **Procedures** open and list as before. As Sam, `/admin/content` still works.

**R-05: the patient's side is untouched (S14, S51), at 390 × 844**
- Open the test episode's invite link from http://localhost:3000/qa/messages in a phone-size window, enter the date of birth: the patient's home and their questionnaire show as before. There is **no** Documents button anywhere on the patient's pages.

**R-06: the audit log (S11)**
- As Ada, **Audit**: opening a document as Cara added the usual "viewed the episode" rows (and, for Full POA, the observations, assessments, files and tasks reads), and **no** row for building, saving or retiring a template (templates hold no patient data).

## Out of scope: don't report

- **Print and Download PDF**, the paper layout, the date and "generated by" line (S55). The document page has no Print button yet; the POA Summary's own Print is unchanged.
- **Dragging** blocks to reorder (arrows only), logos, colours or fonts per block.
- What Preopsis's "Anaesthetist summary" and "GP letter" hold: it's made up until a clinician checks it.
- A template can't be moved from one hospital to another, or from one hospital to every hospital, after it's made. Copy it instead.
- A named Question Set is matched by its name as typed (any capitals). There's no list to pick from, because a template isn't tied to one HQ.
- PROMs in documents (S59).
- Documents for the patient (the patient never sees one).
