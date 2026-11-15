# S51 build notes: the patient's files and the "file shared" message

Builder, automatic run (`/run-sessions S50 S52`), 15 Nov 2026.

## Rahul's answers ([answers.md](answers.md); all as recommended)

1. **The "file shared" message:** on for every hospital by default, by text and email to whichever contacts the patient has; several files shared at once send one; its template in Settings beside the status messages; it never names the file and links to the sign-in page.
2. **Where:** a Files section under each episode's card on the patient's home, like Information, with Add a file (a camera photo or a file).
3. **The patient can't remove their own upload:** they ask the hospital; staff mark it removed.

Recorded in decisions.md by the conductor; this build's own choices are the 15 Nov "S51" entry there.

## What was built

**Go**
- **Migration 00040:** `episode_messages.kind` takes `file`; `episodes.file_message_at` (the latest "file shared" message's claim).
- **Settings** (`internal/settings`): the group "Message when a file is shared", right after the status messages: `fileMessages.sharedSms` / `fileMessages.sharedEmail` (hospital level, **on** by default) and `templates.fileSharedSms` / `templates.fileSharedEmail` (`{{link}}` required; there's no placeholder for the file, so no wording can name it). `files.MessageWindow` (15 minutes) is in the switches' help.
- **`internal/invite`:** `SendStatus` and the new `SendFileShared` share `sendNotice` (the switches, the contacts, the templates, the record). The file message records `episode_messages` kind `file`; a missing mobile or email is noted only when neither works (S51 answers 1: whichever contacts they have). `internal/delivery.Note` words an undelivered one.
- **The message** (`httpapi/patient_files.go`, `fileSharedMessage`): after a file is recorded as shared, or a visibility change to shared, once saved. `ClaimFileMessage` (one UPDATE: no claim since `now - 15 min`) decides; a claim whose message didn't go (switches off, no contact, every send failed, an error) is given back (`ReleaseFileMessage`). The General notes line is the staff member's: `"File shared" message sent by text message and email.`, `"File shared" message not sent. <why>`, or `No new "file shared" message: one was sent less than 15 minutes ago.`; nothing when both switches are off. A failure never refuses the change.
- **Patient routes** (`router.go`, each `audited`, behind the patient session): `GET /api/p/episodes/{eid}/files` (`link.files`), `POST …/files/upload-url` (`link.file_upload_url`), `POST …/files` (`link.file_upload`), `GET …/files/{fid}/download` (`link.file_download`). `patientFileEpisode`: the patient's own episode (else 404, via `loadPatientForm`), open (cancelled: 403 from `loadPatientForm`; archived: 409), files on (403). Queries `ListPatientFiles` (shared and not removed, newest shared first, `shared_at` = the later share date), `GetPatientFile`, `AddPatientFile` (always `shared`, `uploaded_by_patient` = their record).
- **Shared upload code** (`files.go`): `signFileUpload` and `keepUpload` (staging key → checks → row + notes line → move → check again), used by staff's and the patient's routes. The patient's notes line is "File added by the patient: <name>" with no user (the notes show "Patient").
- **Staff:** `GetFile` returns `uploaded_by_patient`; `PUT …/visibility` on a patient's upload is a 409 ("This is the patient's own file, so it stays shared with them…"), and `SetFileVisibility` won't touch one either.
- **Home:** `GET /api/p/home` gives each episode `filesOn`: the hospital has files and the episode isn't cancelled or archived (one settings read per hospital).

**Web** (TypeScript Rahul should know about)
- `features/patient/files.ts`: the patient's types; `patientFileLine` ("From Hospital A1 · 120 kB · 15/11/2026" or "You added this · …"); `checkChosen` (staff's `checkFile`, in a sentence naming the file); `PHOTO_ACCEPT`.
- `features/patient/PatientFiles.tsx`: the **Files** button and list (opened like Information, fetched on first open, as every read is an audit row), **Download** (`startDownload`, the hidden frame; a 404 says "This file isn't available any more. Please reload the page."), **Add a file**: **Take a photo** (Mantine `FileButton`, `accept="image/*"`, `capture="environment"`: the phone offers its camera) or **Choose a file** (the types' extensions), then the chosen file with "Once it's sent, you can't remove it yourself…" and **Send to the hospital** / Cancel; progress bar; "<name> has been sent to Hospital A1."
- `PatientHome.tsx`: the section under Information when `filesOn`.
- Staff: `files.ts` `fileLabel` ("Uploaded by the patient" for theirs) and `addedLine` ("… · Uploaded by the patient on …"); `FilesPanel.tsx` shows that badge (blue) and no Stop sharing on a patient's upload; the POA Summary's line too. `undelivered.ts`: kind `file`, shown with the status messages, not the invite's.

**Tests**
- Go unit: `settings` (`TestFileSharedMessage`: the switches on by default at hospital level, each template beside its switch in its own group after the status messages, filled with the link and no file, refusing `{{fileName}}` and a template without `{{link}}`; the hospital-level key list), `delivery` (`TestNote`, the file kind).
- Integration (`patient_files_integration_test.go`):
  - `TestPatientFiles`: the list (happy path, only shared and not removed, nothing about staff or storage, audited `link.files`; shared later shows first, unshared goes; no session 401; staff 401; another person's or trust's 404; not an episode 404); download (happy path, the link, audited; hospital-only, removed, unknown, malformed 404 and nothing signed; no session, staff 401; another's or another episode's file 404); upload (happy path: HEIC, always shared, by their record, the notes line, listed for both, no message; a JPG with a visibility given ignored; no session / staff 401; another person's or trust's 404, nothing signed; another type, too large, unreadable 400; a renamed text file 400; another episode's key 400 and left alone; cancelled and archived refused, with the home's `filesOn` false); files off 403 and `filesOn` false; staff can't unshare a patient's upload (409), can remove it, and then the patient doesn't see or download it.
  - `TestFileSharedMessage`: on by default, one text and one email with the sign-in link, never naming the file, recorded, noted; hospital-only sends nothing, shared later sends, unsharing sends nothing; only a mobile is no problem; several within 15 minutes send one (noted), and after 16 minutes another; a failed send is noted, recorded as failed, the change still 201, and the next share sends at once; no contact noted; both switches off send and note nothing; one switch off sends the other channel only.
- Web unit: `features/patient/files.test.ts` (the line; HEIC and JPG names in any case; refusals in plain words), `files.test.ts` (`fileLabel`, `addedLine`), `undelivered.test.ts` (the file kind, and which card).
- E2E: **J13** completed: `test_the_patient_sees_shared_files_and_sends_a_photo` (Cara adds one hospital-only and one shared; one text and one email captured, not naming the file; the patient on an iPhone 13 (WebKit) sees only the shared one, downloads it with its bytes, is refused a `.exe` and a 26 MB file in plain words, sends a camera JPG listed as theirs; Cara sees "Uploaded by the patient" with no Stop sharing, the notes line and the POA Summary's line; she stops sharing the leaflet and the patient's reload shows only the photo). `e2e/README.md` updated.

## Results (15 Nov)

- `make lint`: clean.
- `make test`: Go all ok; Vitest 418 + 25 + 653 passed; CDK 132 passed.
- `make test-integration`: all packages ok.
- J13: 2 passed (16 s); the full suite: **126 passed, 5 skipped** (the Cognito-only ones) in 14 min 6 s. Both were run against a **private copy of the app on :3100/:8180** (this build's Go code, `JOBS_TIMER=false`, the same database), since the conductor's `make dev` still runs S50's Go code; it was stopped afterwards. **Go changed and migration 00040 is applied (I ran `make migrate`; it's backward-compatible with S50's code): restart `make dev` before the test round.**

## Decided by the builder (automatic mode)

- **"Several files shared at once send one" = one message per episode per 15 minutes** (`files.MessageWindow`), claimed atomically; a message that didn't go gives the claim back. Staff add one file per Upload, so "at once" has to be a short time.
- **The message's template must hold `{{link}}`** (the brief: it links to the sign-in page), unlike the status messages', where it's optional.
- **A missing contact is noted only when the message can't go at all** (whichever contacts they have).
- **The patient sees Files only while the episode is open** (not cancelled or archived, even if sent); routes refuse after (403 cancelled, 409 archived), and the home hides the button.
- **Shared files are listed newest shared first**, by the date shared (a file shared later shows by that date).
- **A hidden or removed file's download is 404** for the patient, as an unknown one (the brief asked it of hospital-only; removed the same, so nothing's revealed).
- **Staff can't unshare a patient's own upload (409), only remove it.**
- **No message for the patient's own upload, and no notification to staff** (not in the brief); their upload's General notes line is the patient's.
- **The patient confirms with "Send to the hospital"** after choosing, as it can't be taken back.

## Differences from the plan

- The plan's "a notification is sent when a file is shared" is per share, at most one per 15 minutes per episode (answers 1).
- Not in the brief but needed: `episodes.file_message_at` and `episode_messages` kind `file` (migration 00040); the home's `filesOn`.

## Hand checks for Rahul

- **On a real iPhone and Android phone:** Take a photo opens the camera, a HEIC from the iPhone's library is accepted, and Download saves the file (the hidden-frame download is checked in WebKit by J13, but not on a real iPhone; already in pending.md for S53 with S3).

## Suggested commits

1. `S51: the file shared message and the patient's file routes` (one commit: both change `files.sql` and `files.go`): migration 00040, `db/queries/files.sql`, generated `internal/db`, `internal/files` (`MessageWindow`), `internal/settings` (+ test), `internal/invite` (`sendNotice`, `SendFileShared`), `internal/delivery` (+ test), `httpapi/files.go`, `httpapi/patient_files.go`, `router.go`, `audit.go`, `accounts.go` (`filesOn`), `patient_files_integration_test.go`.
2. `S51: the patient's Files and "Uploaded by the patient"`: `features/patient/files.ts` (+ test), `PatientFiles.tsx`, `PatientHome.tsx`, `features/episodes/files.ts` (+ test), `FilesPanel.tsx`, `undelivered.ts` (+ test), `apps/web/AGENTS.md`.
3. `S51: J13 complete`: `e2e/journeys/test_j13_files.py`, `e2e/README.md`.
4. `S51: docs`: CLAUDE.md, decisions.md, pending.md, plans, sessions README, this folder.

## Test report 1 (15 Nov): all passed, 20 of 20

Two notes from exploring:
1. **Cosmetic, fixed test-first (Go):** the "file shared" templates' missing-`{{link}}` refusal said "…so the patient can open their questionnaire". Each template can now say why it needs the link (`settings.Def.LinkFor`); the file message's says "…so the patient can sign in to see the document". The invite's and reminder's wording is unchanged. Test: `TestFileSharedMessage` (failed first), plus an invite check.
2. **Cancelling signs out an invite-link session** (older than S51): in pending.md, "From S51's test report 1".

**Go changed** (`internal/settings` only): restart `make dev` before a verifier spot-checks the Settings message.

Results after the fix: `make lint` clean; `make test` all ok; `make test-integration` all ok.
