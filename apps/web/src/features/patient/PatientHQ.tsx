// Step 3 of plan-workflow.md: the patient fills in their HQ, once their link and date of birth
// have started a session (S14). Staff use the same form to fill it in on the patient's behalf
// (PAT-09, `onBehalf`): only the API path and a few words differ.
// Question Sets are listed as tiles; each opens in the patient view, answers save as they go
// (PX-05), and "Send my answers" submits the whole HQ once every set is complete. Saves carry the
// set's revision: if the HQ is open on another device that saved since, the save gets a 409 and
// the page asks for a reload instead of overwriting (S02a). A 401 means the patient's session
// ended (30 minutes idle, a resend or a lock): the page says so, and the link in their message
// starts a new one. If a save or Send was what got refused, it also says what wasn't kept
// (`lostWork`): nothing may be lost without a word (S14 verification 1).
//
// Two copies of the answers, kept apart (S02a verify.md, verifications 1 and 2):
//   - what the server has: the answers loaded with the HQ, then each save it accepts (each set's
//     saver tracks them);
//   - what's on screen (drafts). A set saves whenever its draft differs from what the server has.
// A set counts as complete only when the server's answers are complete and its draft is saved
// (isSetReadyToSend), so a change whose save failed keeps "Send my answers" disabled.
//
// Hidden answers are cleared (S44c, Rahul 28 Oct): an answer whose question a condition hides (the
// question, its page or group: cleared in the open set, after a choice at once and after typing
// at the next autosave, loadForPatient; another Question Set the change
// hides, or questions there: clearedAnswers, saved here) goes at once, so the screen and what's
// stored always agree. The send still keeps only what the form showed (S44a), as the backstop.
//
// Pre-filled answers (S25): Go fills a set from the patient's earlier HQs when it's first opened.
// Such a set opens on a card ("We've filled in 23 answers…") with Check each answer and Everything
// is still correct; the button is recorded, and until one is pressed the set isn't complete. Each
// question still holding its pre-filled answer has a marker under it (prefill.ts has the rules).
//
// Answers from another trust (S26; S27: copied without asking, Rahul 24 Oct): the set's card names
// the hospital ("…from your questionnaire at Hospital B1 on 3 Mar 2026…") and adds Start fresh,
// which, once confirmed, has Go clear the set's pre-filled answers; the HQ then loads again, with
// the set empty. It's offered only until a button is pressed, and Go refuses it once the set changed.
//
// PROMs (S57, PRM-02): asked with the HQ (S57 answers 4, the default), the HQ's GET sends its open
// PROMs forms (`proms`), shown as its last sections under "A few more questions", optional (answers
// 5): they don't count towards the sections complete, and Send doesn't wait for them; Go sends each
// one started with the HQ. Each saves on its own form's routes (`${path}/proms/<form>/…`). Opening one
// not started loads the HQ again first, so Go can pre-fill it from the HQ's answers just given. A
// PROMs form on its own (asked separately, or not started before the HQ was sent) is this same
// component on its own path (`promsForm`), e.g. /p/episodes/<id>/proms/<form>.
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Alert, Anchor, Box, Button, Card, Center, Container, Group, Loader, Modal, Stack, Text, Title } from "@mantine/core";
import { Link, useNavigate } from "react-router";
import { IconArrowLeft, IconCircleCheck, IconHistory } from "@tabler/icons-react";

import { Model } from "survey-core";
import { Survey } from "survey-react-ui";
import "@/features/video/VideoQuestion"; // draws Video elements (S34)
import "@/features/information/InformationQuestion"; // draws Information, cleaned (S35)
import "@/features/fileQuestion/FileQuestion"; // draws the file question: uploads into the episode's files (S52)
import "survey-core/survey-core.css";
import {
  answerSaver, clearedAnswers, withTypedNumbers, estimatedMinutes, loadForPatient, hasUnsavedChange, hqSets, estimateText, isSetReadyToSend, modelFor, registerClinicalProperties, sameAnswer, type Answers, type AnswerSaver, type Earlier,
  type ChapterJson, type SamplePatient,
} from "@poised/clinical";
import { ApiError, api } from "@/lib/api";
import { Logo } from "@/features/brand/Logo";
import { secondsPerQuestion } from "@/lib/config";
import { WholeBadge } from "@/lib/WholeBadge";
import { lostWork, type Lost } from "./signedOut";
import { showUnits } from "@/features/preview/units";
import { formatDay } from "@/lib/format";
import { postUpload, uploadBody } from "@/features/episodes/files";
import { onBehalfIntro, onBehalfWords } from "@/features/support/support";
import { setFileHandler, type FileRules, type FileUploads } from "@/features/fileQuestion/handlers";
import {
  awaitsCheck, cardText, errorBannerShown, firstUnfilled, focusQuestion, offersStartFresh, setStarted, showPrefillMarkers, shownPrefilled, type PrefillChoice, type SetPrefill,
} from "./prefill";

registerClinicalProperties();

type QuestionSet = { id: string; name: string; description: string; icon: string; content: ChapterJson };
/** A PROMs form asked with the HQ (S57): one Question Set, saved and sent on its own form's routes. */
type HQProms = { formId: string; instrument: string; name: string; chapter: QuestionSet; answers: Answers; revision: number; prefill: SetPrefill | null };
/**
 * Who the HQ is for: the first name for "Hello Sam", and the survey's {patientName}, {patientAge}
 * and {patientSex}, worked out by the server. Never the date of birth (S14 answers 1).
 */
type FormPatient = { firstName: string; name: string; age: number; sex: string };
/** The HQ as loaded. Nothing changes it afterwards: later saves are tracked by each set's saver. */
type HQ = {
  patient: FormPatient;
  hospital: string;
  /** What the person reading the form is told it is: a PROMs form's plain name for the patient (S67). */
  questionnaireName: string;
  /** The questionnaire's official name, for the line addressed to staff filling it in (S67). */
  officialName: string;
  submitted: boolean;
  /** The episode is archived (S28): its sent answers' View no longer says the hospital will be in touch. */
  archived?: boolean;
  chapters: QuestionSet[];
  answers: Record<string, Answers>;
  /** Each saved set's revision, which its first save sends back. A set with no answers yet has none. */
  revisions: Record<string, number>;
  /** The sets Go pre-filled, and where each answer came from (S25). */
  prefill?: Record<string, SetPrefill>;
  /** The file question's rules (S52): Go's types and limit, and whether the hospital takes files. */
  files?: FileRules;
  /** The PROMs asked with the HQ (S57), as its last sections; none on a PROMs form's own GET. */
  proms?: HQProms[];
  /**
   * The clinical logic number this version was published with (S66), so the patient's own form is
   * worked out with the same rules as the clinician's view and the server. Nothing is forked today.
   */
  logic: number;
};

const SAVE_DELAY_MS = 600;

/** A set's estimated time (PX-10, S36): "About 4 minutes", or "" when the config couldn't be loaded. */
const minutes = (content: ChapterJson) => estimateText(estimatedMinutes(content, secondsPerQuestion()));

type Props = {
  /** The form's API path: `/p/episodes/<id>` for the patient, `<hospital>/episodes/<id>/patient-form` for staff. */
  path: string;
  /** Staff filling it in for the patient (PAT-09): where to go back to, the episode's page. */
  onBehalf?: { back: string; support?: boolean };
  /** A PROMs form on its own (S57): its words differ a little, and its number boxes say what's wrong at once. */
  promsForm?: boolean;
};

export default function PatientHQ({ path, onBehalf, promsForm }: Props) {
  const [hq, setHq] = useState<HQ | null>(null);
  const [error, setError] = useState("");
  const [openId, setOpenId] = useState<string | null>(null);
  const [opening, setOpening] = useState<string | null>(null); // a PROMs section being loaded again before it opens
  const [confirming, setConfirming] = useState(false);
  const [sending, setSending] = useState(false);
  // The 409's message: the answers changed on another device (or were sent), so nothing more is
  // saved until Reload.
  const [conflict, setConflict] = useState("");
  // Bumped by each load, so an open set is built again from the latest answers.
  const [loads, setLoads] = useState(0);
  // What's on screen, per set, where it differs from what was loaded.
  const [drafts, setDrafts] = useState<Record<string, Answers>>({});
  // One saver per set for the life of the page (until Reload): its revision and what the server
  // has confirmed survive closing and reopening the set.
  const savers = useRef(new Map<string, AnswerSaver<Answers>>());
  // What the server had at the last save checked for answers it hides elsewhere (S44c).
  const lastSaved = useRef<Record<string, Answers>>({});
  // A save of a set cleared by another set's change has finished: draw again.
  const [, setCleared] = useState(0);
  // The opening cards' buttons pressed since the HQ loaded (Go has recorded them).
  const [choices, setChoices] = useState<Record<string, PrefillChoice>>({});

  const [reloading, setReloading] = useState(false);
  // The open set's "save now": sends a change still waiting for its autosave (and a text box's
  // value not yet committed). Sign out and the on-behalf form's Episode link call it before they
  // leave, so the answer just typed is never dropped (S14 verification 2). True when nothing is
  // left unsaved.
  const flushRef = useRef<(() => Promise<boolean>) | null>(null);
  const navigate = useNavigate();
  // The patient's session ended (401): nothing more can be loaded or saved here. `lost` is what
  // the refused request was carrying.
  const [ended, setEnded] = useState<{ message: string; lost: Lost } | null>(null);
  // Start fresh cleared a set, but the HQ didn't load again (S28): the old answers mustn't stay on
  // screen as if they were still there, so the page asks for a reload instead.
  const [freshUnloaded, setFreshUnloaded] = useState(false);
  // A boolean, not the onBehalf object: a new object on each render would reload the form and
  // drop what staff were typing (S14 verification 1).
  const isPatient = !onBehalf;
  const endedBy = useCallback(
    (lost: Lost = {}) =>
      (e: unknown): never => {
        if (isPatient && e instanceof ApiError && e.status === 401) {
          setEnded((was) => ({ message: e.message, lost: { ...was?.lost, ...lost } }));
        }
        throw e;
      },
    [isPatient],
  );

  // Whether it loaded: on a failure the page shows why, and the caller may say more.
  const load = useCallback(() => {
    setReloading(true);
    return api<HQ>(path)
      .catch(endedBy())
      .then((loaded) => {
        // S57: a PROMs section's number boxes keep what was typed (withTypedNumbers): its limits are
        // a check, so an out-of-range number is never stored as the last one SurveyJS took.
        const typed = (c: QuestionSet): QuestionSet => ({ ...c, content: withTypedNumbers(c.content) });
        const h: HQ = {
          ...loaded,
          chapters: promsForm ? loaded.chapters.map(typed) : loaded.chapters,
          proms: loaded.proms?.map((p) => ({ ...p, chapter: typed(p.chapter) })),
        };
        savers.current = new Map();
        lastSaved.current = h.answers;
        setDrafts({});
        setChoices({});
        setHq(h);
        setConflict("");
        setFreshUnloaded(false);
        setError(""); // an earlier failure's message no longer applies
        setLoads((n) => n + 1);
        return true;
      })
      .catch((e: Error) => {
        setError(e.message);
        return false;
      })
      .finally(() => setReloading(false));
  }, [path, endedBy, promsForm]);
  useEffect(() => {
    load();
  }, [load]);

  const vars = useMemo<SamplePatient | null>(() => (hq ? { name: hq.patient.name, age: hq.patient.age, sex: hq.patient.sex } : null), [hq]);
  // The file question's uploads (S52): into the episode's files as the patient's own upload, through
  // the patient's file routes (S51), or staff's on their behalf (…/patient-form/files). The answer
  // gets the file's id and the name Go gave it.
  const uploads = useMemo<FileUploads | undefined>(() => {
    if (!hq?.files) return undefined;
    return {
      kind: "upload", hospital: hq.hospital, rules: hq.files,
      upload: async (file, contentType, onProgress) => {
        const meta = { name: file.name, contentType, size: file.size };
        const signed = await api<{ key: string; name: string; url: string; fields: Record<string, string> }>(`${path}/files/upload-url`, {
          method: "POST", body: JSON.stringify(meta),
        }).catch(endedBy());
        await postUpload(signed.url, uploadBody(signed.fields, file), onProgress);
        const { id } = await api<{ id: string }>(`${path}/files`, { method: "POST", body: JSON.stringify({ ...meta, key: signed.key }) })
          .catch(endedBy());
        return { fileId: id, name: signed.name };
      },
    };
  }, [hq, path, endedBy]);
  // The earlier sets' answers each set gets (S38), worked out again only when the saved answers change:
  // not on each keystroke (verification 1).
  const earlierCache = useRef<{ key: string; value: { shown: QuestionSet[]; earlier: Map<string, Earlier> } } | null>(null);

  const setDraft = useCallback((id: string, data: Answers) => setDrafts((d) => ({ ...d, [id]: data })), []);

  // Staff leaving the on-behalf form: the answer just typed is saved first; if it can't be, they
  // stay, with the save's message showing.
  const leave = async (e: React.MouseEvent) => {
    if (!onBehalf || !flushRef.current) return;
    e.preventDefault();
    if (await flushRef.current()) navigate(onBehalf.back);
  };
  // The patient's way back to their home, every trust's questionnaires (S15). Like Sign out, it
  // saves the answer just typed first and waits for it (S15 verification 1), so the home shows
  // it; if the save is refused, the patient stays, with the save's message (a 401: "Not saved").
  const goHome = async (e: React.MouseEvent) => {
    if (!flushRef.current) return;
    e.preventDefault();
    if (await flushRef.current()) navigate("/home");
  };
  const homeLink = isPatient && (
    <Anchor component={Link} to="/home" size="sm" mb="md" display="inline-block" onClick={goHome}>
      <Group gap={4}><IconArrowLeft size={14} /> Your questionnaires</Group>
    </Anchor>
  );
  const backLink = onBehalf && (
    <Anchor component={Link} to={onBehalf.back} size="sm" onClick={leave} mb="md" display="inline-block">
      <Group gap={4}><IconArrowLeft size={14} /> Episode</Group>
    </Anchor>
  );

  if (ended) return <PatientFrame hospital={hq?.hospital}><SignedOut message={ended.message} lost={ended.lost} /></PatientFrame>;
  if (!hq || !vars) {
    const waiting = error ? <Alert color="red" m="md">{error}</Alert> : <Center h="60vh"><Loader /></Center>;
    if (isPatient) {
      // e.g. another person's episode address: "not found", or one the hospital cancelled (S20),
      // with the way back to their own (S15) and, once the refusal is in, Sign out (S20 test report 1).
      const signOutHere = async () => {
        await api("/p/logout", { method: "POST" }).catch(() => undefined);
        setEnded({ message: "You've signed out. To come back, open the link in your text message or email again.", lost: {} });
      };
      return <PatientFrame onSignOut={error ? signOutHere : undefined}>{homeLink}{waiting}</PatientFrame>;
    }
    return (
      <Box>
        {backLink}
        {waiting}
      </Box>
    );
  }

  // The PROMs asked with the HQ (S57), by their Question Set's id, and where each one's routes are.
  const promsSets = hq.submitted ? [] : (hq.proms ?? []);
  const promsOf = (id: string) => promsSets.find((p) => p.chapter.id === id);
  const formPath = (id: string) => {
    const p = promsOf(id);
    return p ? `${path}/proms/${p.formId}` : path;
  };
  const saverFor = (id: string) => {
    let saver = savers.current.get(id);
    if (!saver) {
      const p = promsOf(id);
      saver = answerSaver<Answers>(
        p ? p.revision : (hq.revisions[id] ?? 0),
        (data, revision, cleared) =>
          api<{ revision: number }>(`${formPath(id)}/answers/${id}`, { method: "PUT", body: JSON.stringify({ data, revision, ...(cleared ? { cleared } : {}) }) })
            .catch(endedBy({ unsavedSet: p?.name ?? hq.chapters.find((c) => c.id === id)?.name ?? "a section" })),
        p ? p.answers : (hq.answers[id] ?? {}),
      );
      savers.current.set(id, saver);
    }
    return saver;
  };
  // What the server has for each set (the PROMs' too).
  const savedNow = () => {
    const out: Record<string, Answers> = { ...hq.answers };
    for (const p of promsSets) out[p.chapter.id] = p.answers;
    for (const [id, saver] of savers.current) out[id] = saver.confirmed ?? {};
    return out;
  };
  const hqOnly = (all: Record<string, Answers>) => Object.fromEntries(Object.entries(all).filter(([id]) => !promsOf(id)));
  const saved = savedNow();
  // After a set's save (S44c): other sets' answers the change hid are cleared, on screen and saved,
  // e.g. "Do you snore?" back to No clears the snoring follow-up set's answers.
  const clearHidden = (changed: string) => {
    const now = savedNow();
    if (promsOf(changed)) return; // a PROMs set hides nothing in the HQ
    const clears = clearedAnswers(hq.chapters, hqOnly(lastSaved.current), hqOnly(now), vars, changed);
    lastSaved.current = { ...now, ...clears };
    for (const [id, answers] of Object.entries(clears)) {
      setDraft(id, answers);
      // Marked as the form's own clearing, so a pre-filled set it touches can still start fresh (answer 8).
      void saverFor(id).save(answers, true).then((r) => {
        if (!r.ok && r.conflict) setConflict(r.message);
        else if (!r.ok) setError(r.message);
        setCleared((n) => n + 1);
      });
    }
  };

  // The sets shown, and the earlier sets' answers each gets (S38), from what the server has; worked
  // out again only when that changes.
  const hqSaved = hqOnly(saved);
  const earlierKey = JSON.stringify([hqSaved, vars, hq.chapters.map((c) => c.id)]);
  if (earlierCache.current?.key !== earlierKey) earlierCache.current = { key: earlierKey, value: hqSets(hq.chapters, hqSaved, "patient", vars) };
  const { shown: sets, earlier } = earlierCache.current.value;
  const extra = promsSets.map((p) => p.chapter);
  const open = sets.find((s) => s.id === openId) ?? extra.find((s) => s.id === openId);
  const prefillOf = (id: string): SetPrefill | undefined => {
    const p = promsOf(id)?.prefill ?? hq.prefill?.[id];
    return p && choices[id] ? { ...p, choice: choices[id] } : p;
  };
  // Building a survey per set is not free, so only while the list is showing. A pre-filled set
  // waiting for its card's answer isn't complete yet.
  const listing = !open && !hq.submitted;
  const toCheck = new Set(listing ? sets.filter((s) => awaitsCheck(s.content, drafts[s.id] ?? saved[s.id], prefillOf(s.id), vars, earlier.get(s.id))).map((s) => s.id) : []);
  const done = new Set(
    listing ? sets.filter((s) => !toCheck.has(s.id) && isSetReadyToSend(s.content, saved[s.id], drafts[s.id], vars, earlier.get(s.id))).map((s) => s.id) : [],
  );
  // The PROMs sections' badges (S57), apart: they're optional, so never in "x of y complete".
  const promsToCheck = new Set(listing ? extra.filter((s) => awaitsCheck(s.content, drafts[s.id] ?? saved[s.id], prefillOf(s.id), vars, undefined)).map((s) => s.id) : []);
  const promsDone = new Set(
    listing ? extra.filter((s) => !promsToCheck.has(s.id) && isSetReadyToSend(s.content, saved[s.id], drafts[s.id], vars, undefined)).map((s) => s.id) : [],
  );
  // Those the HQ's Send sends too: started by Go's rule, with what the server has (a pre-filled one
  // nobody has touched stays to be filled in: verification 1, finding 1).
  const promsIsStarted = (p: HQProms) => setStarted(savers.current.get(p.chapter.id)?.revision ?? p.revision, prefillOf(p.chapter.id));
  const promsStarted = promsSets.filter(promsIsStarted);
  // A change whose save failed holds Send back, as in the HQ's own sets: sending would freeze the
  // answer it replaced (test report 3, F1).
  const unsaved = (id: string) => hasUnsavedChange(saved[id], drafts[id]);
  const promsUnsaved = promsSets.filter((p) => unsaved(p.chapter.id));
  // Opening a PROMs section nobody has started loads the HQ again first: Go pre-fills it (again)
  // from the HQ's answers saved so far. Not while any section has a change that isn't saved: loading
  // would lose it (verification 1, note 5).
  // Nothing else is opened meanwhile: the load would reset it (S57 verification 2, note 5).
  const openSet = async (id: string) => {
    const p = promsOf(id);
    if (p && !promsIsStarted(p) && !Object.keys(drafts).some(unsaved)) {
      setOpening(id);
      const loaded = await load();
      setOpening(null);
      if (!loaded) return;
    }
    setOpenId(id);
  };
  // The card's button: Go records it, then the set goes on. Start fresh (S27) also has Go clear the
  // set, so the HQ loads again and the set opens empty (its saver then starts from the new revision).
  // A PROMs form's button also says which answers its card showed: Go refuses it if the form was
  // filled again from the HQ since this page loaded, and the page asks for a Reload (test report 4, F1).
  const choose = async (id: string, choice: PrefillChoice) => {
    const isProms = promsForm || !!promsOf(id);
    try {
      const body = JSON.stringify(isProms ? { choice, shown: saved[id] ?? {} } : { choice });
      await api(`${formPath(id)}/prefill/${id}`, { method: "POST", body }).catch(endedBy());
      if (choice !== "start_fresh") {
        setChoices((c) => ({ ...c, [id]: choice }));
        return true;
      }
      if (await load()) return true;
      setFreshUnloaded(true); // the set was cleared: say so, rather than leave its card up (S27 verification 3)
      return false;
    } catch (e) {
      if (isProms && e instanceof ApiError && e.status === 409) setConflict(e.message);
      else setError((e as Error).message);
      return false;
    }
  };

  // "Everything is still correct" with nothing left to answer: the next set shown, or the list. Through
  // openSet, so a baseline nobody started follows the HQ's answers here too (S57 verification 2, finding 1).
  const openNext = async (id: string) => {
    const all = [...sets, ...extra];
    const next = all[all.findIndex((s) => s.id === id) + 1];
    if (next) await openSet(next.id);
    else setOpenId(null);
  };

  const send = async () => {
    setSending(true);
    try {
      await api(`${path}/submit`, { method: "POST" }).catch(endedBy({ unsent: true }));
      setHq({ ...hq, submitted: true });
      setConfirming(false);
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setSending(false);
    }
  };

  const body = (
    <>
        {onBehalf && !hq.submitted && (
          <Alert color={onBehalf.support ? "grape" : "blue"} mb="md" data-testid="on-behalf-banner">
            {/* S67: staff are told which questionnaire it is by its official name ("Oxford Knee Score"),
                even though the form itself is in the patient's own plain words. */}
            {onBehalfWords(hq.patient.name, promsForm ? hq.officialName : "health questionnaire", !!onBehalf.support)}
          </Alert>
        )}
        {/* The cleared card already says the page couldn't load: no network banner over it (S29, S30). */}
        {errorBannerShown(error, freshUnloaded) && <Alert color="red" mb="md" withCloseButton onClose={() => setError("")}>{error}</Alert>}
        {freshUnloaded ? (
          <Card withBorder p="xl" data-testid="fresh-reload-failed">
            <Title order={3}>The answers in this section were cleared</Title>
            <Text mt="xs">The questionnaire couldn&apos;t be loaded again just now. Please try again.</Text>
            <Button mt="md" loading={reloading} onClick={load}>Reload</Button>
          </Card>
        ) : conflict ? (
          <Card withBorder p="xl" data-testid="patient-conflict">
            <Title order={3}>Your answers weren&apos;t saved</Title>
            <Text mt="xs">{conflict}</Text>
            <Button mt="md" loading={reloading} onClick={load}>Reload</Button>
          </Card>
        ) : hq.submitted && onBehalf ? (
          <Card withBorder p="xl" ta="center">
            <IconCircleCheck size={48} color="var(--mantine-color-green-6)" style={{ margin: "0 auto" }} />
            <Title order={3} mt="sm">Sent for {hq.patient.name}</Title>
            {/* Test report 1, E-1: the HQ's rules may have moved it on (S42); the episode page says where. */}
            <Text mt="xs">The answers are with the team. The episode page shows its status now.</Text>
            <Button mt="md" component={Link} to={onBehalf.back}>Back to the episode</Button>
          </Card>
        ) : hq.submitted ? (
          <Card withBorder p="xl" ta="center">
            <IconCircleCheck size={48} color="var(--mantine-color-green-6)" style={{ margin: "0 auto" }} />
            <Title order={3} mt="sm">Thank you, {hq.patient.firstName}</Title>
            <Text mt="xs">
              {/* S44a: one neutral wording for every send (the HQ's rules may move it on, so no review is promised). */}
              Your answers have been sent to the hospital.{hq.archived || promsForm ? "" : " We'll contact you about what happens next."}
            </Text>
          </Card>
        ) : open ? (
          <SetForm
            key={`${open.id}-${loads}`}
            set={open}
            data={drafts[open.id] ?? saved[open.id] ?? {}}
            saver={saverFor(open.id)}
            vars={vars}
            earlier={earlier.get(open.id)}
            prefill={prefillOf(open.id)}
            proms={promsForm || !!promsOf(open.id)}
            whose={onBehalf ? hq.patient.firstName : undefined}
            viewOnly={onBehalf?.support}
            uploads={uploads}
            onChoose={(choice) => choose(open.id, choice)}
            onNextSet={() => openNext(open.id)}
            onChange={(data) => setDraft(open.id, data)}
            onSaved={() => clearHidden(open.id)}
            onConflict={setConflict}
            onError={setError}
            onClose={() => setOpenId(null)}
            flushRef={flushRef}
          />
        ) : (
          <Stack>
            <div>
              <Title order={2}>{hq.questionnaireName}</Title>
              <Text c="dimmed">
                {onBehalf
                  ? onBehalfIntro(hq.patient.name, !!onBehalf.support)
                  : `Hello ${hq.patient.firstName}. Please complete each section. Your answers are saved as you go, so you can come back later.`}
              </Text>
            </div>
            {/* The HQ's own Question Sets, in a box of their own: a PROMs section below may carry the
                same name (S67 — the Oxford Hip Score reads "Your hip", and an HQ may have a set
                called that too), so a journey needs to tell the two apart. */}
            <Stack gap="md" data-testid="hq-sets">
            {sets.map((s) => {
              const started = Object.keys(drafts[s.id] ?? saved[s.id] ?? {}).length > 0;
              return (
                <Card key={s.id} withBorder data-testid={`set-${s.name}`}>
                  {/* The row wraps on a phone, and the badge and button never shrink, so neither is cut short (S36). */}
                  <Group justify="space-between" wrap="wrap" gap="sm">
                    <div style={{ flex: "1 1 12rem", minWidth: 0 }}>
                      <Text fw={700}>{s.name}</Text>
                      {s.description && <Text size="sm" c="dimmed">{s.description}</Text>}
                      {/* PX-10 (S36): seconds per question (the deployment's setting) plus the videos' lengths. */}
                      {minutes(s.content) && <Text size="sm" c="dimmed" data-testid="set-estimate">{minutes(s.content)}</Text>}
                    </div>
                    <Group gap="sm" wrap="nowrap" ml="auto" style={{ flexShrink: 0 }}>
                      {done.has(s.id) ? (
                        <WholeBadge color="green" variant="light">Complete</WholeBadge>
                      ) : toCheck.has(s.id) ? (
                        <WholeBadge color="brand" variant="light">Please check</WholeBadge>
                      ) : (
                        started && <WholeBadge color="orange" variant="light">In progress</WholeBadge>
                      )}
                      <Button variant={done.has(s.id) ? "default" : "filled"} style={{ flexShrink: 0 }} loading={opening === s.id} disabled={!!opening} onClick={() => openSet(s.id)}>
                        {done.has(s.id) ? "Review" : toCheck.has(s.id) ? "Check" : started ? "Continue" : "Start"}
                      </Button>
                    </Group>
                  </Group>
                </Card>
              );
            })}
            </Stack>
            {extra.length > 0 && (
              <Stack gap="sm" data-testid="hq-proms">
                <div>
                  <Title order={4}>A few more questions</Title>
                  <Text size="sm" c="dimmed">
                    {onBehalf
                      ? "About how the patient is before their operation. Optional: the HQ can be sent without them. Each one started is sent with it."
                      : "About how you are before your operation, so the hospital can see how it helps you. They're optional. Any you start are sent with your answers."}
                  </Text>
                </div>
                {extra.map((s) => {
                  const started = Object.keys(drafts[s.id] ?? saved[s.id] ?? {}).length > 0;
                  return (
                    <Card key={s.id} withBorder data-testid={`set-${s.name}`}>
                      <Group justify="space-between" wrap="wrap" gap="sm">
                        <div style={{ flex: "1 1 12rem", minWidth: 0 }}>
                          <Text fw={700}>{promsOf(s.id)?.name ?? s.name}</Text>
                          {minutes(s.content) && <Text size="sm" c="dimmed" data-testid="set-estimate">{minutes(s.content)}</Text>}
                        </div>
                        <Group gap="sm" wrap="nowrap" ml="auto" style={{ flexShrink: 0 }}>
                          {promsDone.has(s.id) ? (
                            <WholeBadge color="green" variant="light">Complete</WholeBadge>
                          ) : promsToCheck.has(s.id) ? (
                            <WholeBadge color="brand" variant="light">Please check</WholeBadge>
                          ) : started ? (
                            <WholeBadge color="orange" variant="light">In progress</WholeBadge>
                          ) : (
                            <WholeBadge color="gray" variant="light">Optional</WholeBadge>
                          )}
                          <Button variant={promsDone.has(s.id) ? "default" : "light"} style={{ flexShrink: 0 }} loading={opening === s.id} disabled={!!opening} onClick={() => openSet(s.id)}>
                            {promsDone.has(s.id) ? "Review" : promsToCheck.has(s.id) ? "Check" : started ? "Continue" : "Start"}
                          </Button>
                        </Group>
                      </Group>
                    </Card>
                  );
                })}
              </Stack>
            )}
            {promsUnsaved.length > 0 && (
              <Text size="sm" c="red" ta="right" data-testid="proms-unsaved">
                {promsUnsaved.map((p) => p.name).join(" and ")} {promsUnsaved.length === 1 ? "has a change" : "have changes"} that {promsUnsaved.length === 1 ? "hasn't" : "haven't"} been saved. Open {promsUnsaved.length === 1 ? "it" : "them"} to try again before you send.
              </Text>
            )}
            <Group justify="flex-end">
              <Text size="sm" c="dimmed">{done.size} of {sets.length} {sets.length === 1 ? "section" : "sections"} complete</Text>
              {!onBehalf?.support && <Button size="md" disabled={done.size < sets.length || promsUnsaved.length > 0} onClick={() => setConfirming(true)}>
                {onBehalf ? "Send the answers" : "Send my answers"}
              </Button>}
            </Group>
          </Stack>
        )}
      <Modal opened={confirming} onClose={() => setConfirming(false)} title={onBehalf ? "Send the answers?" : "Send your answers?"}>
        <Stack>
          <Text>
            {promsForm
              ? "Once sent, you can't change your answers here."
              : onBehalf
                ? "Once sent, the answers can't be changed here. The episode moves to Ready for review, or on from there if the HQ's rules auto-triage it."
                : "Once sent, you can't change your answers here. The hospital team will contact you if they need anything else."}
          </Text>
          {promsStarted.length > 0 && (
            <Text size="sm" data-testid="send-proms-too">
              {promsStarted.map((p) => p.name).join(" and ")} {promsStarted.length === 1 ? "is" : "are"} sent too.
            </Text>
          )}
          <Group justify="flex-end">
            <Button variant="default" onClick={() => setConfirming(false)}>Not yet</Button>
            <Button onClick={send} loading={sending}>{onBehalf ? "Send the answers" : "Send my answers"}</Button>
          </Group>
        </Stack>
      </Modal>
    </>
  );
  const signOut = async () => {
    const openSet = open?.name ?? "a section";
    const kept = flushRef.current ? await flushRef.current() : true; // the answer just typed goes first
    await api("/p/logout", { method: "POST" }).catch(() => undefined); // the cookie is gone either way once it expires
    setEnded((was) => ({
      message: "You've signed out. To come back, open the link in your text message or email again.",
      lost: { ...was?.lost, ...(kept ? {} : { unsavedSet: openSet }) },
    }));
  };
  if (onBehalf) {
    return (
      <Box>
        {backLink}
        {body}
      </Box>
    );
  }
  return <PatientFrame hospital={hq.hospital} onSignOut={signOut}>{homeLink}{body}</PatientFrame>;
}

/** The patient's pages: Preopsis's bar with their hospital's name, on a phone-sized column. */
export function PatientFrame({ hospital, onSignOut, children }: { hospital?: string; onSignOut?: () => void; children: React.ReactNode }) {
  return (
    <Box bg="gray.0" mih="100vh">
      <Group bg="brand.7" c="white" py="sm" px="md" justify="space-between" wrap="nowrap">
        <Text><Logo inverse /></Text>
        <Group gap="sm" wrap="nowrap" style={{ minWidth: 0 }}>
          {hospital && <Text size="sm" truncate>{hospital}</Text>}
          {onSignOut && <Button size="compact-sm" variant="white" onClick={onSignOut}>Sign out</Button>}
        </Group>
      </Group>
      <Container size="md" py="lg">{children}</Container>
    </Box>
  );
}

/**
 * The patient's session ended (30 minutes without a request, a resend, a lock, or signed out),
 * with what a refused save or Send didn't keep.
 */
export function SignedOut({ message, lost = {} }: { message: string; lost?: Lost }) {
  const notes = lostWork(lost);
  return (
    <Card withBorder p="xl" data-testid="patient-signed-out">
      <Title order={3}>You&apos;ve been signed out</Title>
      {notes.length > 0 && (
        <Alert color="orange" mt="sm" title="Not saved" data-testid="patient-lost-work">
          <Stack gap={4}>{notes.map((n) => <Text key={n} size="sm">{n}</Text>)}</Stack>
        </Alert>
      )}
      <Text mt="xs">{message}</Text>
      <Text mt="xs" size="sm" c="dimmed">You can also sign in with your mobile number or email address.</Text>
      <Button mt="md" variant="default" component={Link} to="/signin">Get a sign-in link</Button>
    </Card>
  );
}

type SetFormProps = {
  set: QuestionSet;
  /** What to show: the set's draft, else what the server has. */
  data: Answers;
  saver: AnswerSaver<Answers>;
  vars: SamplePatient;
  /** The earlier sets' answers, for a score that uses them (S38). */
  earlier?: Earlier;
  onChange: (data: Answers) => void;
  /** After each save the server accepted (S44c: answers it hides in other sets are cleared). */
  onSaved: () => void;
  /** Called with the 409's message; the page then shows it with Reload instead of the set. */
  onConflict: (message: string) => void;
  onError: (message: string) => void;
  onClose: () => void;
  /** Set to this set's "save now" while it's open (see PatientHQ's flushRef). */
  flushRef: React.MutableRefObject<(() => Promise<boolean>) | null>;
  /** Where the set's pre-filled answers came from, if Go pre-filled it (S25). */
  prefill?: SetPrefill;
  /** The patient's first name when staff fill it in for them, for the card and the markers. */
  whose?: string;
  /** Preopsis support is reading: every save is refused, so the page never says "Saved" (S65). */
  viewOnly?: boolean;
  /** The file question's uploads (S52). */
  uploads?: FileUploads;
  /** Records the opening card's button; false if it couldn't be (the page shows why). */
  onChoose: (choice: PrefillChoice) => Promise<boolean>;
  /** Opens the next set shown (or the list): "Everything is still correct" with nothing left here. */
  onNextSet: () => Promise<void>;
  /** A PROMs instrument (S57): a number box says what's wrong as soon as it's typed (S56 test report 1, F-2). */
  proms?: boolean;
};

/** One Question Set in the patient view. Answers save shortly after each change. */
function SetForm({ set, data, saver, vars, earlier, onChange, onSaved, onConflict, onError, onClose, flushRef, prefill, whose, viewOnly, uploads, onChoose, onNextSet, proms }: SetFormProps) {
  // "Not saved" while what's on screen differs from what the server has (e.g. after a failed save).
  const [status, setStatus] = useState<"saving" | "saved" | "unsaved">(() => (sameAnswer(data, saver.confirmed ?? {}) ? "saved" : "unsaved"));
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  // A change is waiting for its autosave (the timer is running).
  const pending = useRef(false);
  const latest = useRef(data);

  // The model, and what clears answers a condition hides (S44c): built together, so the clearing
  // always belongs to the model shown (React may build the memo twice in development).
  const { model, clearing } = useMemo(() => {
    const m: Model = modelFor(set.content, "patient", vars, earlier);
    showUnits(m);
    m.showPageTitles = false;
    m.completeText = "Finish this section";
    // A text answer counts as it's typed, not only when its box loses the focus, so "save now"
    // (Sign out, leaving the on-behalf form) always has it (S14 verification 2).
    m.textUpdateMode = "onTyping";
    if (proms) m.checkErrorsMode = "onValueChanged"; // S57: e.g. "Your health today" of 150 says so at once
    if (uploads) setFileHandler(m, uploads); // S52: the file question uploads into the episode's files
    // Loading clears nothing (verification 1, F1); an answer a condition hides later is cleared,
    // after a choice at once, after typing at the next save (persist; verification 2, F3).
    const clears = loadForPatient(m, data);
    // The marker (PRE-03) under each question still holding its pre-filled answer. Added before the
    // survey first draws, so no question is missed (as the clinician's corrections are).
    if (prefill) showPrefillMarkers(m, prefill, whose);
    return { model: m, clearing: clears };
    // Built once per set: answers then live in the model.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [set]);

  // The opening card (PRE-02): while pre-filled answers show and no button has been pressed.
  const [card, setCard] = useState(() => !prefill?.choice && shownPrefilled(model, prefill).length > 0);
  const [choosing, setChoosing] = useState(false);
  // Start fresh (S27) asks first: it clears the answers, and can't be undone.
  const [confirmFresh, setConfirmFresh] = useState(false);
  // The question "Everything is still correct" goes to, focused once the survey is showing.
  const [focusOn, setFocusOn] = useState<string | null>(null);
  const choose = async (choice: PrefillChoice) => {
    setChoosing(true);
    const ok = await onChoose(choice);
    // Nothing left to answer: the next set may load first, with the card's buttons still held.
    const next = ok && choice === "still_correct" ? firstUnfilled(model, prefill) : undefined;
    if (ok && choice === "still_correct" && !next) await onNextSet();
    setChoosing(false);
    if (!ok) {
      setConfirmFresh(false); // the page shows why (e.g. changed in another tab: reload)
      return;
    }
    if (choice === "start_fresh") return; // the HQ loads again, and the set with it
    if (choice === "check_each") {
      model.currentPageNo = 0;
      setCard(false);
      return;
    }
    if (!next) return;
    model.currentPage = next.page;
    setFocusOn(next.name);
    setCard(false);
  };
  useEffect(() => {
    if (card || !focusOn) return;
    let stop = () => {};
    const t = setTimeout(() => (stop = focusQuestion(model, focusOn)));
    return () => {
      clearTimeout(t);
      stop();
    };
  }, [card, focusOn, model]);


  // The latest onSaved, so persist stays the same function across renders.
  const onSavedRef = useRef(onSaved);
  onSavedRef.current = onSaved;

  /** Saves the latest answers now; whether the server has them, and whether it refused them as stale. */
  const persist = useCallback(async () => {
    // S44c: answers a typed change hid go here, after the pause in typing rather than on each key
    // (verification 2, F3: a number typed 20 → 2 → 25 mustn't wipe the follow-up it shows).
    // Clearing is a change, so the timer it starts is stopped.
    clearing.atSave();
    latest.current = model.data;
    clearTimeout(timer.current);
    pending.current = false;
    // Nothing to save if the server already has these answers: a tab left open elsewhere mustn't
    // overwrite newer answers, or be told it can't. A save that failed is sent again here.
    const answers = latest.current;
    if (sameAnswer(answers, saver.confirmed ?? {})) {
      setStatus("saved");
      return { ok: true, conflict: false };
    }
    setStatus("saving");
    const result = await saver.save(answers);
    setStatus(result.ok ? "saved" : "unsaved");
    if (result.ok) onSavedRef.current();
    if (!result.ok && result.conflict) onConflict(result.message);
    else if (!result.ok) onError(result.message);
    return { ok: result.ok, conflict: !result.ok && result.conflict };
  }, [saver, model, clearing, onConflict, onError]);

  /** Saves the latest answers; false if the answers changed on another device. */
  const save = useCallback(async () => {
    const r = await persist();
    return r.ok || !r.conflict;
  }, [persist]);

  // "Save now" for the page (Sign out, the on-behalf Episode link): a text box commits its value
  // only when it loses the focus, so take the focus off first.
  useEffect(() => {
    flushRef.current = async () => {
      if (document.activeElement instanceof HTMLElement) document.activeElement.blur();
      latest.current = model.data;
      return (await persist()).ok;
    };
    return () => {
      flushRef.current = null;
    };
  }, [flushRef, model, persist]);

  useEffect(() => {
    const changed = (_: unknown, options: { question?: { getType(): string } }) => {
      latest.current = model.data;
      onChange(model.data);
      clearTimeout(timer.current);
      pending.current = true;
      // A file answer saves at once (S52): its file is in the episode's files already, so the answer
      // naming it is saved before it can be taken out again (Go then marks a file taken out removed).
      timer.current = setTimeout(save, options?.question?.getType() === "file" ? 0 : SAVE_DELAY_MS);
    };
    const completed = async () => {
      latest.current = model.data;
      onChange(model.data);
      if (await save()) onClose();
    };
    model.onValueChanged.add(changed);
    model.onComplete.add(completed);
    return () => {
      model.onValueChanged.remove(changed);
      model.onComplete.remove(completed);
    };
  }, [model, save, onChange, onClose]);

  // Leaving the set by an in-app change (a link, a route change) sends a save still waiting rather
  // than dropping it (S14 verification 2). After a 409 the saver refuses it without a request, so
  // the Reload message's set doesn't overwrite newer answers; a 401 shows the "Not saved" message.
  // This cleanup does NOT run when the page itself unloads (the patient's browser Back, a reload,
  // closing the tab): a change from the last ~0.6 s is then lost (S14 test report 4, X-1; in
  // pending.md).
  useEffect(
    () => () => {
      clearTimeout(timer.current);
      if (pending.current) {
        clearing.atSave();
        void saver.save(model.data);
      }
    },
    [saver, clearing],
  );

  const back = async () => {
    if (await save()) onClose();
  };

  return (
    <Stack>
      <Group justify="space-between">
        <Button variant="subtle" leftSection={<IconArrowLeft size={16} />} onClick={back}>All sections</Button>
        <Text size="sm" c={status === "unsaved" ? "red" : "dimmed"} data-testid="patient-save-status">
          {status === "saving" ? "Saving…" : status === "unsaved" ? "Not saved" : viewOnly ? "View only" : "Saved"}
        </Text>
      </Group>
      <Title order={3}>{set.name}</Title>
      {card && prefill ? (
        <Card withBorder p="lg" data-testid="prefill-card">
          <Group gap="xs" wrap="nowrap">
            <IconHistory size={20} color="var(--mantine-color-brand-7)" />
            <Text fw={700}>Your earlier answers</Text>
          </Group>
          <Text mt="xs">{cardText(shownPrefilled(model, prefill).map((q) => prefill.answers[q.name]), formatDay, whose)}</Text>
          {confirmFresh ? (
            <Stack mt="md" gap="sm" data-testid="start-fresh-confirm">
              <Text size="sm" fw={600}>
                Clear these answers? You&apos;ll answer every question in this section again{whose ? ` with ${whose}` : ""}. This can&apos;t be undone.
              </Text>
              <Button color="red" onClick={() => choose("start_fresh")} loading={choosing}>Yes, start fresh</Button>
              <Button variant="default" onClick={() => setConfirmFresh(false)} disabled={choosing}>Keep the answers</Button>
            </Stack>
          ) : (
            <Stack mt="md" gap="sm">
              <Button onClick={() => choose("check_each")} loading={choosing}>Check each answer</Button>
              <Button variant="light" onClick={() => choose("still_correct")} disabled={choosing}>Everything is still correct</Button>
              {offersStartFresh(prefill, shownPrefilled(model, prefill).map((q) => prefill.answers[q.name])) && (
                <Button variant="subtle" onClick={() => setConfirmFresh(true)} disabled={choosing}>Start fresh</Button>
              )}
            </Stack>
          )}
        </Card>
      ) : (
        <Card withBorder padding={0}>
          <Survey model={model} />
        </Card>
      )}
    </Stack>
  );
}
