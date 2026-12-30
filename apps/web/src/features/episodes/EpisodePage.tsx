// One episode: the patient, the procedure, the patient's invite (S14: resend it, or fill in the HQ
// on their behalf), the Question Sets to validate (Step 4 of plan-workflow.md), the status and the
// General notes, and the patient's Information (S36).
import { useCallback, useEffect, useMemo, useState, type FormEvent } from "react";
import { Link } from "react-router";
import {
  Alert, Anchor, Badge, Button, Card, Center, Group, List, Loader, SimpleGrid, Stack, Table, Text, TextInput, Title,
} from "@mantine/core";
import { IconArrowLeft } from "@tabler/icons-react";
import { ageFrom, hqSuggestedAsa, shownSets } from "@poised/clinical";
import { AUDIENCE_LABELS } from "@/features/chapters/types";
import { DocumentsButton } from "@/features/documents/DocumentsButton";
import { api, ApiError } from "@/lib/api";
import { nationalIdLabel } from "@/lib/config";
import { formatDate, formatDateTime, formatDayOf, formatOptionalDate } from "@/lib/format";
import { EpisodeInformation } from "@/features/information/EpisodeInformation";
import { EditProcedure } from "./EditProcedure";
import { FlagBadge, StatusBadge } from "./EpisodeList";
import { GeneralNotes } from "./GeneralNotes";
import { useEditable, useReadOnly } from "./readOnly";
import { allCurrentAnswers, hqPatient, useEpisodeHQ, type EpisodeHQ } from "./hq";
import { awaitingCheck, editButton, flagAddedBy, historyWho, inviteWhenText, isAmberFlag, notResponding, pathwayCardOn, standingFlagNames, triageAnswers, triageStamp, type StatusEvent, type StatusOption, type UndoOption } from "./status";
import { StatusControl, StatusHistory } from "./StatusControl";
import { isStale, SaveError } from "./StatusControl";
import { SuggestedAsaLine } from "./SuggestedAsa";
import { TasksPanel } from "./TasksPanel";
import { ObservationsPanel, useObservations } from "./ObservationsPanel";
import { AssessmentsPanel } from "./AssessmentsPanel";
import { PromsPanel, usePromsPanel } from "./PromsPanel";
import { FilesPanel, useFiles } from "./FilesPanel";
import { inputsState, useAssessments } from "./assessments";
import type { AnaesthetistGrade } from "./asaGrades";
import { patientName, STATUS_LABELS, type Episode, type EpisodeEvent, type EpisodeFlag, type EpisodeInvite } from "./types";
import { inviteUndelivered, statusUndelivered, undeliveredText, type Undelivered } from "./undelivered";

/**
 * GET …/episodes/:id. S20 added the status: `moves` (what this user may do from here), `undo`
 * (the last move made by hand, if it can be stepped back) and `statusHistory`. S22: `unarchive`,
 * the way back from Archived for a super clinician (null otherwise).
 */
export type EpisodeDetail = {
  episode: Episode;
  events: EpisodeEvent[];
  invite: EpisodeInvite;
  undelivered: Undelivered[];
  moves: StatusOption[];
  undo: UndoOption;
  unarchive: UndoOption;
  statusHistory: StatusEvent[];
  /** S43: the rules' flags, standing and cleared, oldest first. */
  flags: EpisodeFlag[];
  /** S44b: the anaesthetist's ASA grades, oldest first; episode.anaesthetistAsa is the one that counts. */
  anaesthetistAsaGrades: AnaesthetistGrade[];
  /** S46: whether the hospital has observations; off, the panel never calls their routes. */
  observationsOn: boolean;
  /** S47: whether the hospital has assessments; off, the card never calls their routes. */
  assessmentsOn: boolean;
  /** S50: whether the hospital has files; off, the card never calls their routes. */
  filesOn: boolean;
  /** S57: whether PROMs are on at the hospital; off, the PROMs card never calls its route. */
  promsOn: boolean;
  /** S61 answers 5: whether care pathways are on at the hospital. With either switch on, the
   * Pathway card is drawn: with PROMs off it shows the message, task and HQ steps only. */
  pathwayOn: boolean;
  /** S61 answers 1: when the care pathway sends the HQ's invite, while it hasn't gone yet; null
   * for an episode with no HQ step, or one whose invite has already gone. */
  inviteStep: InviteStep;
};

/** The pathway's "Send the HQ" step as the page reads it (S61 answers 1). */
export type InviteStep = {
  /** The day the invite goes at the hospital (YYYY-MM-DD), or null while its date isn't known. */
  day: string | null;
  /** "42 days before the operation", and what it waits for ("Waits for the operation date"), or "". */
  when: string;
  waits: string;
} | null;

/** Loads an episode and its events; `reload` refetches both. */
export function useEpisode(base: string, episodeId: string) {
  const [data, setData] = useState<EpisodeDetail | null>(null);
  const [error, setError] = useState("");
  const reload = useCallback(
    () =>
      api<EpisodeDetail>(`${base}/episodes/${episodeId}`)
        .then(setData)
        .catch((e: Error) => setError(e.message)),
    [base, episodeId],
  );
  useEffect(() => {
    reload();
  }, [reload]);
  return { data, error, reload };
}

export function EpisodePage({ base, episodeId }: { base: string; episodeId: string }) {
  const editable = useEditable(); // S65: Preopsis support reads the episode and changes nothing
  const { data, error, reload } = useEpisode(base, episodeId);
  const [editing, setEditing] = useState(false);
  const path = `${base}/episodes/${episodeId}`;
  // Read once for the cards that use them (S47: the assessments pre-fill from the HQ and the hospital
  // BMI), as every read is an audit row.
  const hq = useEpisodeHQ(base, episodeId);
  const obs = useObservations(path, data?.observationsOn);
  const assessments = useAssessments(path, data?.assessmentsOn);
  const files = useFiles(path, data?.filesOn);
  // S61 answers 5: the card is the episode's pathway, so either switch brings it.
  const cardOn = data ? pathwayCardOn(data) : undefined;
  const proms = usePromsPanel(path, cardOn);
  const promsLoad = proms.load;
  // Anything that can move the pathway's own dates — a change of procedure or of the dates, a status
  // move, the information items, and the invite the pathway was waiting to send — refetches the card
  // as well as the episode, or it keeps showing the day it was going to happen on (test report 1,
  // F2; test report 2, "found while exploring" 2, which was this one path short).
  const reloadAll = useCallback(() => { reload(); if (cardOn) promsLoad(); }, [reload, cardOn, promsLoad]);
  if (!data) return error ? <Alert color="red">{error}</Alert> : <Center h="40vh"><Loader /></Center>;
  const e = data.episode;
  const cancelled = e.status === "cancelled";
  const archived = e.status === "archived"; // S22: read-only, every control off
  const archivedBy = data.statusHistory.findLast((h) => h.move === "archive");
  // The reason as recorded, with any details (S20): the latest cancel in the history.
  const cancelledWhy = data.statusHistory.findLast((h) => h.move === "cancel")?.reason;
  // The invite's and reminders' failures go with the invite card; the status messages' (S21) with the status.
  const inviteFailed = inviteUndelivered(data.undelivered);
  const statusFailed = statusUndelivered(data.undelivered);

  return (
    <Stack maw={960} mx="auto">
      <Anchor component={Link} to={`${base}/episodes`} size="sm">
        <Group gap={4}><IconArrowLeft size={14} /> Episodes</Group>
      </Anchor>
      <Group justify="space-between">
        <Group gap="sm">
          <Title order={3}>
            <Anchor component={Link} to={`${base}/patients/${e.patientId}`} inherit>{patientName(e)}</Anchor>
          </Title>
          <StatusBadge status={e.status} />
          {notResponding(e) && (
            // EPI-02 (S16): the HQ wasn't sent by the hospital's "not responding" day; hidden once archived (S27).
            <Badge color="red" variant="light" data-testid="not-responding">Not responding</Badge>
          )}
          {e.promsFollowUp && (
            // S58 (PRM-03, question 1): no `recovery` status; a discharged episode waiting for a
            // PROMs follow-up is marked, and is on the PROMs follow-up worklist.
            <Badge color="blue" variant="light" data-testid="proms-follow-up">PROMs follow-up</Badge>
          )}
          {standingFlagNames((data.flags ?? []).filter((f) => !isAmberFlag(f))).map((name) => <FlagBadge key={name} name={name} />)}
          {standingFlagNames((data.flags ?? []).filter(isAmberFlag)).map((name) => <FlagBadge key={name} name={name} amber />)}
          {inviteFailed.length > 0 && !e.patientSubmittedAt && (
            // OPS-05 (S17): a text or email of the latest invite, or a later reminder, didn't reach the patient.
            <Badge color="red" variant="light" data-testid="undelivered-badge">Invite not delivered</Badge>
          )}
        </Group>
        <Group gap="xs">
          <DocumentsButton base={base} path={path} />
          <Button component={Link} to={`${path}/poa`} variant="default">POA Summary</Button>
        </Group>
      </Group>
      {cancelled && (
        <Alert color="gray" title="This episode is cancelled" data-testid="cancelled">
          {cancelledWhy ? `Reason: ${cancelledWhy}. ` : ""}Cancelling is final: the patient&apos;s link no longer works, and their home shows the
          questionnaire as cancelled by the hospital.
        </Alert>
      )}
      {archived && (
        <Alert color="gray" title="This episode is archived" data-testid="archived">
          Archived from {e.archivedFrom ? STATUS_LABELS[e.archivedFrom] : "—"}
          {archivedBy ? ` on ${formatDateTime(archivedBy.createdAt)} by ${historyWho(archivedBy)}` : ""}
          {archivedBy?.reason ? `. Reason: ${archivedBy.reason}` : ""}. It can&apos;t be changed: a super clinician can un-archive it.
        </Alert>
      )}

      {e.triagedAt && <AutoTriage path={path} episode={e} history={data.statusHistory} hq={hq.hq} onChecked={reload} />}

      {(data.flags ?? []).length > 0 && <RuleFlags path={path} episode={e} flags={data.flags} onChanged={reload} />}

      <Card withBorder>
        <SimpleGrid cols={{ base: 1, sm: 2 }} spacing="xs">
          <Detail label="Hospital number" value={e.hospitalNumber} />
          <Detail label="Procedure" value={e.procedure} />
          <Detail label={nationalIdLabel()} value={e.nationalId ?? ""} />
          <Detail label="Anaesthetic" value={e.anaesthetic} />
          <Detail label="Date of birth" value={`${formatDate(e.dateOfBirth)} (age ${ageFrom(e.dateOfBirth)})`} />
          <Detail label="Consultant" value={e.consultant} />
          <Detail label="Mobile" value={e.mobile} />
          <Detail label="Health questionnaire" value={`${e.questionnaireName} v${e.versionNo}`} />
          <Detail label="Email" value={e.email} />
          <Detail label="Created" value={formatDateTime(e.createdAt)} />
          <Detail label="Planned procedure date" value={e.plannedDate ? formatOptionalDate(e.plannedDate) : ""} />
          <Detail label="POA appointment date" value={e.poaDate ? formatOptionalDate(e.poaDate) : ""} />
          {e.admittedAt && <Detail label="Admission date" value={formatOptionalDate(e.admittedAt)} />}
          {e.dischargedAt && <Detail label="Discharge date" value={formatOptionalDate(e.dischargedAt)} />}
        </SimpleGrid>
        {/* The procedure can be changed until the HQ review is complete (S19), its dates until admission (S62). */}
        {editButton(e) && editable && !editing && (
          <Group justify="flex-end" mt="xs">
            <Button size="xs" variant="default" onClick={() => setEditing(true)}>{editButton(e)}</Button>
          </Group>
        )}
      </Card>
      {editing && (
        <EditProcedure path={path} episode={e} onCancel={() => setEditing(false)}
          onSaved={() => { setEditing(false); reloadAll(); }} />
      )}

      {e.status === "hq_not_complete" && (
        <Invite path={path} episode={e} invite={data.invite} inviteStep={data.inviteStep} undelivered={inviteFailed} onSent={reloadAll} />
      )}

      <QuestionSets base={base} episode={e} hq={hq} onReviewed={reload} />

      <Card withBorder>
        {/* A discharge schedules the PROMs follow-ups, and its undo removes them, so the PROMs
            card is read again too (test report 1, "found while exploring" 1). */}
        {editable ? <StatusControl path={path} detail={data} onChanged={reloadAll} />
          : <Title order={4}>Episode status</Title>}
        {statusFailed.length > 0 && (
          // S21 (EPI-08): a message about a status change that didn't reach the patient.
          <Alert color="red" mt="sm" title="Message not delivered" data-testid="status-undelivered">
            {statusFailed.map((u) => (
              <Text size="sm" key={`${u.sentAt}-${u.status}-${u.channel}`}>
                {undeliveredText(u)} (Sent {formatDateTime(u.sentAt)}.)
              </Text>
            ))}
            <Text size="sm" mt={4}>Check the patient&apos;s mobile number and email address, and tell them another way.</Text>
          </Alert>
        )}
      </Card>

      <TasksPanel path={path} episode={e} onChanged={reload} />

      <ObservationsPanel path={path} episode={e} obs={obs} />

      <AssessmentsPanel path={path} episode={e} assessments={assessments} hq={hq.hq}
        readings={obs.view && obs.view !== "off" ? obs.view.readings : undefined} inputs={inputsState(hq, obs)} />

      <PromsPanel path={path} episode={e} proms={proms} onChanged={reload} />

      <FilesPanel path={path} episode={e} files={files} onChanged={reload} />

      {/* Adding or removing an item changes the pathway's steps too (S60: a removed step goes off
          the episode), so the Pathway card is read again (test report 1, F11). */}
      <EpisodeInformation path={path} episode={e} onChanged={reloadAll} />

      <Card withBorder>
        <Title order={4} mb="xs">Status history</Title>
        <StatusHistory events={data.statusHistory} />
      </Card>

      <Card withBorder>
        <Title order={4} mb="xs">General notes</Title>
        <GeneralNotes path={path} events={data.events} onAdded={reload} readOnly={archived || !editable} />
      </Card>
    </Stack>
  );
}

/**
 * The patient's invite while they haven't sent their answers (S14): when it was sent (the
 * General notes say how), whether five wrong dates of birth locked it, Resend, and filling in the
 * HQ on the patient's behalf (PAT-09).
 */
function Invite({ path, episode, invite, inviteStep, undelivered, onSent }: {
  path: string; episode: Episode; invite: EpisodeInvite; inviteStep: InviteStep; undelivered: Undelivered[]; onSent: () => void;
}) {
  const editable = useEditable(); // S65
  const [sending, setSending] = useState(false);
  const [result, setResult] = useState<{ ok: boolean; text: string } | null>(null);
  // S61 answers 1: while the care pathway is still to send the invite, Send invite now is the
  // pathway's own first send, so the reminders count from it as they would have.
  const waiting = inviteStep != null && !episode.invitedAt;
  const resend = async () => {
    setSending(true);
    try {
      const { message } = await api<{ message: string }>(`${path}/${waiting ? "send-invite" : "resend-invite"}`, { method: "POST" });
      setResult({ ok: true, text: message });
      onSent();
    } catch (err) {
      setResult({ ok: false, text: (err as Error).message });
      onSent(); // a failed send is in the General notes too
    } finally {
      setSending(false);
    }
  };
  return (
    <Card withBorder data-testid="invite">
      <Text fw={600} mb={4}>Patient&apos;s invite</Text>
      {waiting && (
        <Alert color="blue" mb="xs" data-testid="invite-step">
          {inviteWhenText(inviteStep, formatDayOf)} Send it now if the patient needs it sooner.
        </Alert>
      )}
      <Text size="sm" c="dimmed" mb="xs">
        {invite
          ? `Last sent ${formatDateTime(invite.sentAt)}. The patient opens the link in their text message or email, then confirms their date of birth. The General notes say how it was sent.`
          : episode.invitedAt
            // Every link was stopped since one reached the patient: they closed their account (S22 test report 1).
            ? "The patient's link no longer works: the General notes say why (for example, they closed their account). Send a new invite if they still need it."
            : "No invite has been sent. The General notes say why."}
      </Text>
      {episode.invitedAt && (
        <Text size="sm" c="dimmed" mb="xs" data-testid="reminders">
          Reminders go on the hospital&apos;s reminder days after the first invite, until the patient starts answering. The General
          notes list each one.
        </Text>
      )}
      {invite?.lockedAt && (
        <Alert color="red" mb="xs" title="The link is locked">
          The date of birth was entered wrongly 5 times ({formatDateTime(invite.lockedAt)}), so every link sent to the patient for this
          episode is locked, and no reminders go. Resend the invite to send them a new link.
        </Alert>
      )}
      {undelivered.length > 0 && (
        // S17 (OPS-05): AWS reported these undelivered, or they couldn't be sent at all.
        <Alert color="red" mb="xs" title="Not delivered" data-testid="undelivered">
          {undelivered.map((u) => (
            <Text size="sm" key={`${u.sentAt}-${u.kind}-${u.channel}`}>
              {undeliveredText(u)} (Sent {formatDateTime(u.sentAt)}.)
            </Text>
          ))}
          <Text size="sm" mt={4}>Check the patient&apos;s mobile number and email address, then resend the invite.</Text>
        </Alert>
      )}
      {result && <Alert color={result.ok ? "green" : "red"} mb="xs">{result.text}</Alert>}
      <Group gap="xs">
        {/* S65: Preopsis support reads this card — it is where an invite problem shows — and sends
            nothing. The patient's form itself is a read, so it stays, under its own words. */}
        {editable && (
          <Button variant="default" onClick={resend} loading={sending} disabled={!episode.mobile && !episode.email}>
            {waiting ? "Send invite now" : invite ? "Resend invite" : "Send invite"}
          </Button>
        )}
        <Button variant="default" component={Link} to={`${path}/patient-form`}>
          {editable ? "Fill in for the patient" : "View the patient's form"}
        </Button>
      </Group>
    </Card>
  );
}

/**
 * The HQ's rules moved the episode on when the patient sent it (S42): which rule, to where, when,
 * and the quick human check. Any clinician at the hospital clicks Checked (S42 answers 1), which
 * takes it off the Auto-triaged worklist; if the HQ holds the patient's message for it, it goes then.
 */
function AutoTriage({ path, episode: e, history, hq, onChecked }: {
  path: string; episode: Episode; history: StatusEvent[]; hq: EpisodeHQ | null; onChecked: () => void;
}) {
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const editable = useEditable(); // S65
  const move = history.findLast((h) => h.move === "auto_triage");
  const waiting = awaitingCheck(e);
  // S67 (S62's leftover): the card said why the episode moved on, never what the patient answered.
  // Nobody validated these answers, so it is their own: the patient's Question Sets, their answers.
  // Worked out once per load, like the Question Sets card's own line, not on every render.
  const answered = useMemo(
    () => triageAnswers(hq ? hqSuggestedAsa(hq.chapters.filter((c) => c.audience === "patient"), hq.patient, "patient", hqPatient(e)) : undefined),
    [hq, e],
  );
  const check = async () => {
    setSaving(true);
    try {
      await api(`${path}/triage-checked`, { method: "POST", body: JSON.stringify({ revision: e.revision }) });
      setError("");
      onChecked();
    } catch (err) {
      setError((err as Error).message);
      if (isStale(err)) onChecked(); // someone changed it meanwhile: show what it is now
    } finally {
      setSaving(false);
    }
  };
  return (
    <Alert color={waiting ? "teal" : "gray"} title={`Auto-triaged by the rule “${e.triageRule}”`} data-testid="auto-triage">
      <Text size="sm">
        {move ? `Moved to ${STATUS_LABELS[move.toStatus]} automatically` : "Moved on automatically"} when{" "}
        {/* Test report 1, E-1: staff may have sent it for the patient. */}
        {e.patientSubmittedByName ? `${e.patientSubmittedByName} sent the HQ on the patient's behalf` : "the patient sent the HQ"}
        {" "}({e.triageSummary}), on {formatDateTime(e.triagedAt ?? "")}. No clinician validated the answers: the POA Summary shows the
        patient&apos;s own.
      </Text>
      {hq && (
        <Stack gap={2} mt={6} data-testid="triage-answers">
          <Text size="sm" fw={600}>{answered.heading}</Text>
          {answered.lines.length > 0 && (
            <List size="sm">{answered.lines.map((l) => <List.Item key={l}>{l}</List.Item>)}</List>
          )}
        </Stack>
      )}
      {/* Shown whichever way the episode is now: a Checked refused because someone else checked it first
          reloads to "Checked by…", and still says so (test report 1, F-1). */}
      {error && <Alert color="red" p="xs" mt="xs" data-testid="triage-check-error"><Text size="sm">{error}</Text></Alert>}
      {e.triageCheckedAt ? (
        <Text size="sm" mt={4} data-testid="triage-checked">Checked by {e.triageCheckedByName} on {formatDateTime(e.triageCheckedAt)}.</Text>
      ) : waiting && (
        <Stack gap={6} mt="xs">
          <Text size="sm">
            Not yet checked by a clinician.{e.triageMessagePending ? " The patient's message goes when you click Checked." : ""}
          </Text>
          {/* S65: Preopsis support reads it; the check is the hospital's own clinician's. */}
          {editable && <Button size="xs" w="fit-content" onClick={check} loading={saving}>Checked</Button>}
        </Stack>
      )}
    </Alert>
  );
}

/**
 * The flags the HQ's rules added when the patient sent it (S43), e.g. "Anaesthetic review". Any
 * clinician at the hospital clears one with a short reason (S43 answers 1); who, when and why stay
 * with it. A later send that fires the rule again adds it again. A cancelled or archived episode's
 * flags are shown, not cleared (the API refuses).
 */
function RuleFlags({ path, episode: e, flags, onChanged }: { path: string; episode: Episode; flags: EpisodeFlag[]; onChanged: () => void }) {
  const [clearing, setClearing] = useState<string | null>(null); // the flag whose form is open
  const [reason, setReason] = useState("");
  const [error, setError] = useState("");
  const [stale, setStale] = useState(false);
  const [saving, setSaving] = useState(false);
  const readOnly = useReadOnly(e.status); // cancelled or archived (S22), or Preopsis support (S65)
  // After a reload (e.g. Reload on a stale refusal), a form whose flag is no longer standing closes:
  // someone else cleared it (test report 1, F-1).
  const formFlag = flags.find((f) => f.id === clearing);
  useEffect(() => {
    if (clearing && (!formFlag || formFlag.clearedAt || readOnly)) {
      setClearing(null);
      setError("");
      setStale(false);
    }
  }, [clearing, formFlag, readOnly]);
  const open = (id: string) => {
    setClearing(id);
    setReason("");
    setError("");
    setStale(false);
  };
  const send = async (ev?: FormEvent) => {
    ev?.preventDefault(); // Enter in the reason sends the form
    if (!clearing || saving) return;
    if (!reason.trim()) {
      setError("Say why the flag is cleared.");
      setStale(false);
      return;
    }
    setSaving(true);
    try {
      await api(`${path}/flags/${clearing}/clear`, { method: "POST", body: JSON.stringify({ reason: reason.trim(), revision: e.revision }) });
      setClearing(null);
      setError("");
      onChanged();
    } catch (err) {
      setError((err as Error).message);
      setStale(isStale(err));
    } finally {
      setSaving(false);
    }
  };
  return (
    <Card withBorder data-testid="flags">
      <Title order={4} mb="xs">Flags</Title>
      <Stack gap="xs">
        {flags.map((f) => (
          <div key={f.id} data-testid="flag" data-cleared={f.clearedAt ? "true" : "false"}>
            <Group justify="space-between" wrap="nowrap" align="flex-start">
              <div>
                <Group gap="xs">
                  {/* S61 test report 1, F3: a care pathway's flag is amber here too, as it is in the
                      badges beside the patient's name and on the list rows — on this card the two
                      kinds were the same red. */}
                  <Badge color={f.clearedAt ? "gray" : isAmberFlag(f) ? "orange" : "red"} variant={f.clearedAt ? "outline" : "filled"}
                    data-amber={!f.clearedAt && isAmberFlag(f) ? "true" : undefined}>{f.name}</Badge>
                  {f.clearedAt && <Text size="xs" c="dimmed">Cleared</Text>}
                </Group>
                <Text size="xs" c="dimmed" mt={2}>{flagAddedBy(f)} on {formatDateTime(f.createdAt)}</Text>
                {f.clearedAt && (
                  <Text size="xs" c="dimmed" data-testid="flag-cleared">
                    Cleared by {f.clearedByName ?? "someone"} on {formatDateTime(f.clearedAt)}: {f.clearedReason}
                  </Text>
                )}
              </div>
              {!f.clearedAt && !readOnly && clearing !== f.id && (
                <Button size="xs" variant="light" onClick={() => open(f.id)} aria-label={`Clear the flag ${f.name}`}>Clear</Button>
              )}
            </Group>
            {clearing === f.id && (
              <Card withBorder component="form" onSubmit={send} noValidate mt="xs" bg="gray.0" data-testid="flag-form">
                <Stack gap="sm">
                  {/* Focused on open, so typing goes into it (test report 1, exploring note 3). */}
                  <TextInput label="Why is it cleared?" maxLength={1000} value={reason} onChange={(ev) => setReason(ev.currentTarget.value)} autoFocus />
                  <SaveError error={error} stale={stale} onReload={() => { setError(""); setStale(false); onChanged(); }} />
                  <Group gap="xs">
                    <Button type="submit" loading={saving}>Clear flag</Button>
                    <Button variant="default" onClick={() => setClearing(null)}>Back</Button>
                  </Group>
                </Stack>
              </Card>
            )}
          </div>
        ))}
      </Stack>
    </Card>
  );
}

function Detail({ label, value }: { label: string; value: string }) {
  return (
    <Group gap="xs" wrap="nowrap" align="baseline">
      <Text size="sm" fw={600} w={170}>{label}</Text>
      <Text size="sm">{value || "—"}</Text>
    </Group>
  );
}

/** The Question Sets shown for this patient, each with its validation state, and "Complete HQ review". */
function QuestionSets({ base, episode, hq: { hq, error, reload }, onReviewed }: {
  base: string; episode: Episode; hq: { hq: EpisodeHQ | null; error: string; reload: () => void }; onReviewed: () => void;
}) {
  const [completing, setCompleting] = useState(false);
  const [completeError, setCompleteError] = useState("");
  // S39: from the answers that count now (the clinician's where they've started, else the patient's);
  // worked out once per load, and only once the patient has sent (S44a: by the send itself, so an
  // episode cancelled before sending shows none).
  const sent = !!episode.patientSubmittedAt;
  const asa = useMemo(
    () => (hq && sent ? hqSuggestedAsa(hq.chapters, allCurrentAnswers(hq), "clinician", hqPatient(episode)) : undefined),
    [hq, episode, sent],
  );
  if (error) return <Alert color="red">{error}</Alert>;
  if (!hq) return null;

  const sets = shownSets(hq.chapters, allCurrentAnswers(hq), "clinician", hqPatient(episode));
  const waiting = episode.status === "hq_not_complete";
  const reviewing = episode.status === "ready_for_review";
  const allValidated = sets.every((s) => hq.clinician[s.id]?.validatedAt);
  const stamp = triageStamp(episode);

  const complete = async () => {
    setCompleting(true);
    try {
      await api(`${base}/episodes/${episode.id}/complete-review`, { method: "POST" });
      setCompleteError("");
      onReviewed();
      reload();
    } catch (e) {
      setCompleteError((e as Error).message);
      // Refused because the episode moved on meanwhile (e.g. another tab completed it): show it as
      // it is now, keeping the message (S44a test report 1, E4; a refused Checked does the same).
      if (e instanceof ApiError && e.status === 409) {
        onReviewed();
        reload();
      }
    } finally {
      setCompleting(false);
    }
  };

  return (
    <Card withBorder>
      <Group justify="space-between" mb="xs">
        <Title order={4}>Health questionnaire</Title>
        {reviewing && (
          <Button onClick={complete} loading={completing} disabled={!allValidated}>Complete HQ review</Button>
        )}
      </Group>
      {waiting && <Text size="sm" c="dimmed" mb="xs">Waiting for the patient to send their answers. Validation starts once they have.</Text>}
      {sent && <SuggestedAsaLine asa={asa} />}
      {reviewing && !allValidated && <Text size="sm" c="dimmed" mb="xs">Validate every Question Set to complete the HQ review.</Text>}
      {episode.patientSubmittedByName && (
        <Text size="sm" mb="xs">Sent by {episode.patientSubmittedByName} on the patient&apos;s behalf on {formatDateTime(episode.patientSubmittedAt ?? "")}.</Text>
      )}
      {episode.reviewCompletedAt && (
        <Text size="sm" mb="xs">HQ review completed by {episode.reviewCompletedByName} on {formatDateTime(episode.reviewCompletedAt)}.</Text>
      )}
      {completeError && <Alert color="red" mb="xs">{completeError}</Alert>}
      <Table verticalSpacing="xs">
        <Table.Tbody>
          {sets.map((s) => {
            const row = hq.clinician[s.id];
            return (
              <Table.Tr key={s.id} data-testid={`hq-set-${s.name}`}>
                <Table.Td>
                  <Text fw={600}>{s.name}</Text>
                </Table.Td>
                <Table.Td>
                  <Badge variant="outline" color={s.audience === "patient" ? "gray" : "violet"} size="sm">{AUDIENCE_LABELS[s.audience]}</Badge>
                </Table.Td>
                <Table.Td>
                  {row?.validatedAt ? (
                    <Text size="sm" c="green">Validated by {row.updatedByName} on {formatDateTime(row.validatedAt)}</Text>
                  ) : stamp ? (
                    // S42: the HQ's rules moved it on, so nobody validates the sets.
                    <Text size="sm" c="teal" data-testid="triage-stamp">{stamp}</Text>
                  ) : (
                    <Text size="sm" c="dimmed">{waiting ? "Waiting for the patient" : row ? "In progress" : "Not started"}</Text>
                  )}
                  {hq.enteredBy[s.id] && <Text size="xs" c="orange">Patient&apos;s answers entered by {hq.enteredBy[s.id]}</Text>}
                </Table.Td>
                <Table.Td ta="right">
                  {!waiting && (
                    <Button size="xs" variant={reviewing && !row?.validatedAt ? "filled" : "default"} component={Link} to={`${base}/episodes/${episode.id}/sets/${s.id}`}>
                      {reviewing ? (row?.validatedAt ? "Review" : "Validate") : "View"}
                    </Button>
                  )}
                </Table.Td>
              </Table.Tr>
            );
          })}
        </Table.Tbody>
      </Table>
    </Card>
  );
}
