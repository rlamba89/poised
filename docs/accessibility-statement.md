# Accessibility statement (draft, for Rahul to approve)

**Status: a draft. Nothing in the app shows it yet** (session S67). It makes claims about Preopsis
to the public, so it goes live only when Rahul has read it, filled in the four blanks below and
said where it should be published. Nothing here is a decision.

**One statement per deployment, not one per product** (A-20). This draft is the **UK** one: it names
UK law and a UK enforcement body. Another country needs its own, with its own law, from the same
facts; that is part of the new-country runbook, not a code change.

**Who publishes what.** A hospital's own website carries the trust's statement for the service it
offers patients. Preopsis is the supplier, so this text is (a) the statement a trust can quote or
link to about the Preopsis part of their service, and (b) what we publish ourselves if Rahul decides
Preopsis should have a page of its own.

## Blanks only Rahul can fill in

1. **Where it is published**: a page in the app (e.g. `/accessibility`, linked from the patient's
   footer and the staff header), a page on the Preopsis website, or given to each trust to publish.
2. **The contact route for a problem**: an email address and, if there is one, a phone number, with
   how long someone waits for an answer. The draft says "within 5 working days", which is the usual
   promise; change it to one we can keep.
3. **The dates**: when the statement was written, when it was last reviewed, and when Preopsis was
   last tested.
4. **The independent test**: the statement below says the service has **not** yet been tested by
   anyone outside the team. That changes when S72's audit happens (the brief: an outside
   accessibility audit is not in this session).

---

## Accessibility statement for Preopsis

This statement is about the Preopsis pre-operative assessment service: the questionnaire a patient
fills in, and the screens hospital staff use.

### How accessible this service is

We want as many people as possible to be able to use this service. That means you should be able to:

- use it with a keyboard only, without a mouse;
- change colours, contrast levels and fonts in your browser;
- zoom in to 200% and use it on a screen 320 pixels wide (a phone, or a zoomed-in window): the
  patient's pages reflow in full, and on staff's pages everything but the top bar does (see the
  known gaps);
- navigate and fill in the questionnaire with a screen reader;
- read every message about an error, and be taken to the answer that needs fixing.

We also keep the words as simple as we can.

### How well this service meets the standard

The patient's pages and the clinical pages aim to meet the
[Web Content Accessibility Guidelines version 2.2](https://www.w3.org/TR/WCAG22/) level AA in full.
We check them automatically on every change, and by hand with a keyboard, at 200% zoom, at 320
pixels wide and with a screen reader.

**The known gaps:**

- **The questionnaire designer** — the tool a small number of trained hospital authors use to write
  the questionnaires — works with a keyboard, but is not held to the full AA standard. No patient
  ever sees it.
- **A dropdown's list of options** is drawn by the component library we use. It is reached and
  chosen with the arrow keys, but automatic checking tools report it as a scrolling area without
  keyboard access.
- **The staff top bar** scrolls sideways in a narrow window, or past about 175% zoom, instead of
  reflowing: the person's name, their role and **Sign out** stay at the right edge and the section
  links slide under them, so nothing is out of reach, but a link can be partly hidden behind them.
  It was made that way so Sign out is never off the screen. No patient ever sees it, and the
  patient's own pages reflow in full down to 320 pixels wide.
- **A document saved as a PDF** uses one font that covers Latin, Greek and Cyrillic letters. A name
  in another script (for example Chinese, Japanese, Korean, Arabic or Hindi) prints as one "�"
  character. It is shown correctly on screen.
- **No part of this service has been tested by anyone outside the team yet.** `[Rahul: change this
  once the independent audit in S72 is done, and say who did it and when.]`

### Telling us about a problem

If you find a problem, or need something in another format — large print, easy read, audio, braille
or a different colour contrast — tell us at `[email address]`. We will answer within
`[5] working days`.

### If you are not happy with our answer

The Equality and Human Rights Commission (EHRC) is responsible for enforcing the Public Sector
Bodies (Websites and Mobile Applications) (No. 2) Accessibility Regulations 2018. If you are not
happy with how we answer, contact the
[Equality Advisory and Support Service (EASS)](https://www.equalityadvisoryservice.com/).

If the service was given to you by a hospital, you can also use that hospital's own complaints
process.

### How we test this service

- **On every change**, an automatic check (axe-core) runs the WCAG 2.2 A and AA rules on every page
  a patient or a clinician sees, in Chromium, and the service's own journeys run in Chromium, Safari's
  engine and Firefox. A serious fault stops the change.
- **By hand**, before each release: the whole patient journey with a keyboard only, at 200% zoom and
  at 320 pixels wide; the clinical screens with a keyboard only; and the patient's questionnaire with
  a screen reader.

### How this statement was prepared

This statement was prepared on `[date]`. It was last reviewed on `[date]`. The service was last
tested on `[date]`; the testing was carried out by the Preopsis team.
