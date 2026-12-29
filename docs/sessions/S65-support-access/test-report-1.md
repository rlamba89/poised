# S65 manual test report 1

**Summary: 24 passed, 0 failed, 0 blocked** (T-16 skipped, as the plan allows; T-10's PROMs part is
not applicable because PROMs are switched off for Trust A).

**Environment.** Local `make dev` (API `localhost:8080`, web `localhost:3000`), Chrome at 1512×900
(and 500×844 for the patient's home: Chrome refuses to go below 500 px wide).
Commit `02e9784`, working tree **not clean** (44 changed/untracked files — S65's own build).
29 December 2026, 10:49–11:25.

**Test data made through the UI:** patient **Pat Supporttest1052** (DOB 14 May 1960, Knee
arthroscopy, Hospital A1, episode `117cb79b…`), with one task (*MT S65 check bloods*), one General
notes comment, one hospital-only file (`mt-s65-report.pdf`) and one information item. Also
*MT S65 R-01 regression task/comment*, the content-library leaflet *MT S65 R-03 leaflet 1117*, and a
status change on an e2e episode that was **put back** with Undo. Trust A was suspended and
**re-activated**; Hospital A2 was suspended and **re-activated**; the "Keep this record" hold added
in R-06 was removed again; the trust setting changed in R-02 was reverted.

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 Open on the console's trust page | Pass | Each hospital row has Open / Edit / Suspend; Open lands on Hospital A1's Episodes inside the ordinary hospital pages. |
| T-02 Banner, badge, way back | Pass | Banner wording exact, on every page checked; badge reads **PREOPSIS SUPPORT**; Back to the console returns to Trust A's console page. See finding 1 about the header being too wide. |
| T-02b Browser console is clean | Pass | Walked Episodes → episode → POA Summary → Settings → Audit in one page load: only Vite's connect lines and the React DevTools notice. No hooks-order error, no invalid-HTML warning. Every `/api/` request 200. |
| T-03 Reading an episode, nothing to change | Pass | None of the listed controls is offered; Episode status card is heading-only; Patient's invite card stays with **View the patient's form** and no Resend; no New episode on the list. Also checked the Pathway card (on a Total hip replacement episode) and an auto-triaged episode (no **Checked** button). |
| T-04 Answers, POA Summary, Documents | Pass | Set opens with "Preopsis support can read these answers but not change them.", no Validate button, answers can't be changed (clicked an option; it stayed). POA Summary has no Print and no status control. Document shows "Preopsis support can read this document but not print or download it." with no Print / Download PDF. |
| T-05 Downloading a file | Pass | `mt-s65-report.pdf` landed in `~/Downloads`, 193 bytes, same as uploaded. No Share / Stop sharing / Remove. |
| T-06 Settings readable, not saveable | Pass | Trust and hospital settings both show every value; the only button on the page is Sign out. (Text boxes are disabled; tick boxes still tick but there is nothing to send them with — the builder kept this on purpose.) |
| T-07 The trust's own screens | Pass | Questionnaires (row menu offers **View** only), Procedures, Care pathways, Content library, Staff (every row **View only**), Audit and Due for deletion all open with the banner and offer no change. |
| T-08 Moving between hospitals | Pass | Dropdown lists Hospital A1 and A2 under "Trust A"; choosing A2 stays on Episodes with the banner. |
| T-09 A second trust, and a suspended one | Pass | Trust B reads the same ("viewing Trust B"). With Trust A suspended, support still opened and read the episode; Cara Clinician was refused sign-in ("Your trust or hospital is suspended…"). Trust A re-activated. |
| T-10 The exports are refused | Pass | Audit **Export CSV** → "Preopsis support can't download exports."; the attempt is in the trust's log as **Exported the audit log**, REFUSED (403). **PROMs part not applicable:** the console shows PROMs **Off** for Trust A and both its hospitals, so the PROMs page is 403 for everyone there. |
| T-11 The trust sees it in its own log | Pass | 154 of Sam's rows under the patient's surname; Who reads "Preopsis support: Sam Superadmin" with his email beneath; the Who dropdown has **Preopsis support**; with it chosen, 280 rows, **none** of them Cara's or Ada's. Actions seen: Listed episodes, Opened an episode, Opened the answers, Opened an episode's tasks / files / observations / assessments / Information / PROMs, Downloaded a file, Viewed the audit log, Opened what's due for deletion. |
| T-12 A refused change is recorded | Pass | `POST …/notes` from the page console → 403 "Preopsis support can look but not change anything."; no new comment in General notes; Ada's log has **Preopsis support tried to change something**, REFUSED (403). Also tried PATCH episode, PATCH settings, POST episodes, POST send-invite, POST flags/clear, POST documents/printed, POST staff sign-out — all 403 with the same message. |
| T-13 Ada's export names Preopsis support | Pass | CSV downloaded; every data row's Who column is "Preopsis support: Sam Superadmin". (299 CSV lines against 280 rows on screen is S64's "(part 1 of 2)" splitting of long patient lists, not a mismatch — checked line by line.) |
| T-14 A read changes nothing | Pass | Patient's invite card shown to Sam with no Send/Resend; the patient's form opened **empty** for him; Cara's **Fill in for the patient** afterwards behaved normally (empty form — this patient has no earlier HQ, so there was no "Please check" card to use up); the patient then opened their own link and the form was still empty. See finding 3 about the wording Sam is shown. |
| T-15 Max gains nothing | Pass | No banner at Hospital A2, badge CLINICIAN; Hospital A1's URL says "You don't have access to this hospital". |
| T-16 Member who is also a platform admin | Skipped | The plan says to skip it: there is no seeded person who is both, and making one needs a database change. Covered by `TestAPlatformAdminWhoIsAlsoAMemberKeepsTheirRole`. |
| T-17 Reload, deep links, back button | Pass | Reload, a fresh tab on the episode URL, and back/forward all kept the banner and the read-only behaviour; nothing flickered into an editable state. |
| T-18 A made-up address | Pass | Made-up trust, made-up hospital, and Trust A + Trust B's hospital all say "You don't have access to this hospital". |
| R-01 A clinician's ordinary day | Pass | Cara: Episodes, episode, Add task, Add comment, status change (Ready for admission → On hold → Undo). No banner, no "View only". |
| R-02 The trust's admin runs the trust | Pass | Ada: Staff shows Invite / Change / Remove / Add access / Sign out everywhere / Remove from trust; Settings saved ("Trust A's settings were saved.", change reverted); Audit Show and Export CSV both work. |
| R-03 The console still works | Pass | Sam: edited Hospital A1's details and saved; suspended and re-activated Hospital A2; added leaflet *MT S65 R-03 leaflet 1117* to Preopsis's content library. |
| R-04 The patient's side | Pass | Invite from `/qa/messages` → date of birth → answered "About you" → "1 of 2 sections complete". Patient home at 500 px reads correctly. |
| R-05 Validate and the POA Summary | Pass | Cara validated "Smoking" after changing an answer; POA Summary's **Print** opened the hospital's default document, whose **Download PDF** saved a 27 KB PDF with the right content. |
| R-06 Due for deletion | Pass | Show, then **Show every archived episode** ("Showing the 200 most recently archived of 10222"), then **Keep this record** with a reason; hold removed again with **Stop keeping**. See finding 2 about the other order of clicks. |

## Found while exploring

Nothing here failed a case in the plan. Listed worst first.

### 1. Minor — support's header is too wide: Sign out and the badge are off the screen

**Steps.** Sign in as **Sam Superadmin**, open Hospital A1 from the console, with the browser window
at **1512×900** (a 15" MacBook) or narrower.

**Expected.** The header reads to the right edge: `… Audit | Platform admin | Sam Superadmin |
PREOPSIS SUPPORT | Sign out`.

**Actual.** The badge is cut off mid-word ("PREOPSIS S…") and **Sign out is entirely off the
screen** — measured at x = 1570 in a 1512-wide viewport. The page itself does not scroll sideways;
only the header's own `Group` does (scrollWidth 1633 vs clientWidth 1480), with no visible
scrollbar, so nothing on the page suggests there is more to the right. A sideways trackpad scroll
over the header, or tabbing to it, brings both back.

Support has nine nav links (the trust's eight plus **Platform admin**) and the longest badge in the
app. `HospitalLayout.tsx` carries the comment "nine still fit a 1400px window with Templates added
(S54)", so this seems to be the budget S65 went past. A whole-trust admin at the same width fits
(her badge is "ADMIN" and she has no Platform admin link), so this is support-only.

**Why it matters.** Signing out is the ordinary way to stop being support; it can only be reached
through *Back to the console* or a sideways scroll. Not a blocker.

### 2. Minor (pre-existing, S64) — Due for deletion spins for ever if you press Show after ticking the box

**Steps.** As **Ada Admin**, open Settings → *See what's due for deletion*. Tick **Show every
archived episode** and then press **Show** straight after.

**Expected.** The list of archived episodes.

**Actual.** The spinner never stops. I left it 55 seconds, then over three minutes on a second try.
No console error; `GET …/retention?all=true` answers 200 in **282 ms** with 200 rows (matched
10222), so the server is fine and the page is stuck. Reproduced twice. Ticking the box **alone**
(which fetches by itself) works and renders in about a second — that is the order the plan uses, so
R-06 passed. Nothing in S65 touched this page; it is S64's.

GIF: `~/Downloads/S65-retention-show-stalls.gif`.

### 3. Minor — the patient's form tells support it is filling the form in, and the trust's log says so too

**Steps.** As Sam, episode → **View the patient's form**.

**Actual.** The blue card at the top still reads *"You're filling in Pat Supporttest1052's health
questionnaire for them. The answers are saved as theirs, marked as entered by you."*, the form's
questions are typeable, and the top right says **Saved**. Nothing is actually saved (every save is
403), and the GET pre-filled nothing — but the words say the opposite of the purple banner two lines
above. The builder's notes list the read-only form as a rough edge kept on purpose; the **wording**
seems worth a line even so.

The same read is recorded in the trust's own log as **"Opened the patient's HQ to fill in for
them"**, so Trust A reads "Preopsis support: Sam Superadmin — Opened the patient's HQ to fill in for
them". The action's words pre-date S65 (the plan puts those out of scope), but a trust reading its
log will think Preopsis typed into their patient's questionnaire.

### 4. Minor — support can't see the trust's document templates at all

`/o/{trust}/h/{hospital}/document-templates` as Sam answers **"Only admins can build document
templates."** and there is no **Templates** link in his nav. Every other trust-level screen in T-07
is readable; this is the one that isn't. Support can still open a *document* on an episode (T-04),
so it isn't blocking, but "read everything in the trust" doesn't quite hold. The plan doesn't list
Templates in T-07, so this is a question rather than a failure.

### 5. Cosmetic — small things noticed while reading

- **"Preopsis support" is the last option in the Audit page's Who dropdown**, below ~120 e2e users;
  typing "Preopsis" finds it. On a real trust with a handful of staff it would sit right under the
  staff, so this is probably only this local database. Worth knowing when retesting.
- **The Episode status card is empty for support** — just the heading, with the status nowhere on
  the card (it is in the title badge and the Status history). The plan expects exactly this; a line
  like "Status: Ready for review" would read better than a card with nothing in it.
- **A suspended trust looks the same to support.** The banner says "viewing Trust A" whether or not
  the trust is suspended; the console's red "This trust is suspended" notice doesn't follow you in.
- **The HQ card's button for support still says "Validate"** although it opens read-only. Sets that
  were auto-triaged say **View** in the same place, which reads better.

### 6. Odd inputs, two tabs, keyboard — all fine

- Audit → Patient box with `   🙂' OR 1=1 --  `: "0 rows — Nothing matches these filters." No error.
- Two tabs open at once, Trust A in one and Trust B in the other: each kept its own banner, nav and
  data; neither leaked into the other.
- Keyboard: tabbed through the header to **Settings** and opened it with Enter; the header scrolled
  sideways to bring the focused link into view, which is also how Sign out can be reached.
- `/qa/messages`: **nothing new was sent** at any point during the support testing — the newest
  captured message is still the setup episode's invite at 10:51. The trust is not told, as decided.

## Console and network errors

None beyond the expected. Across the T-02b walk the console held only `[vite] connecting/connected`
and the React DevTools notice; every `/api/` request on the episode page returned 200. The only
non-2xx responses seen anywhere were the ones a case asked for (403 on support's changes and
exports) plus route-shape answers to hand-made requests (404 on a made-up file id, 405 on a wrong
method).

## GIFs

- `~/Downloads/S65-support-happy-path.gif` — sign in as Sam → Trusts → Trust A → Open → the banner,
  the episode, Settings, Audit, the refused export, the document.
- `~/Downloads/S65-retention-show-stalls.gif` — finding 2.
