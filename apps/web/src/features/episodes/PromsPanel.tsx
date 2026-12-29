// S59 (PRM-05): under the forms, Results — per instrument, a small table of its time points with
// the score and the change from baseline, a follow-up much worse than baseline marked, and the line
// saying what counts as much worse and who is asked to review it. There is no chart: a line chart
// would need a new library, which the brief rules out, so the table stands on its own.
//
// S58 (PRM-03, PRM-04): under the baselines, the follow-ups after discharge, each with its state
// (Not due, Due, Reminded, Not told, Started, Completed, Missed, Opted out, Closed) and its
// window, and "Stop these questionnaires" / "Start them again", each with a reason (S60: the switch
// stops every questionnaire the pathway asks for, so its words name no point in the care).
//
// S60 (PB-741): the card is the episode's **Pathway**. Above the questionnaires it lists every step
// of the pathway the episode copied, in time order, with its own day at the hospital — or "Waits for
// the operation date" where that date isn't known yet (answers 3). An information step says the day
// it appears on the patient's home from (answers 4), and a task step whether its task has been made.
//
// S61 (PB-741): the card is drawn while **either** switch is on (the episode GET's promsOn or
// pathwayOn, answers 5). With care pathways off it holds the questionnaire steps only, as before;
// with PROMs off the questionnaire steps say they aren't used here. A **message** step says its own
// words and whether they have been sent, and **The HQ** step the day the pathway sends the invite
// (Send invite now is on the Patient's invite card, where every other invite action is).
//
// The episode's PROMs card (S57, PRM-01, PRM-02): each baseline with its state and result (EQ-5D-5L:
// the profile, index and health today; an Oxford score out of 48), a note while one isn't
// completed (it never holds the episode up: S57 answers 5), the plan's lines the hospital can't use
// (answers 3) and those asked after discharge, and Fill in for the patient on each not completed
// (answers 6). GET …/episodes/<id>/proms, read once (and again after a change of procedure, which swaps
// the forms: S57 test report 1, F2): every read is an audit row. Gone while PROMs are
// off at the hospital (the episode GET's promsOn, or a 403).
import { useCallback, useEffect, useState } from "react";
import { Alert, Badge, Button, Card, Group, Stack, Table, Text, Textarea, Title } from "@mantine/core";
import { Link } from "react-router";
import { EQ5D5L_VALUE_SETS, inOrder, kindWords } from "@poised/clinical";
import { ApiError, api } from "@/lib/api";
import { useEditable } from "./readOnly";
import { eq5d5lValueSet } from "@/lib/config";
import { formatDay, formatDayOf } from "@/lib/format";
import { resultLines } from "@/features/proms/proms";
import { changeCell, pointTime, promsSeries, scoreCell, thresholdNote } from "./promsResults";
import { baselineNote, baselineText, canFillIn, followupColor, followupDatesText, followupStateText, formTimeWords, laterText, messageText, notUsedText, panelStepWords, stateText, stepWhen, stoppedBanner, waitingFollowUps, type PanelForm, type PanelStep, type PromsPanelData } from "./promsWords";
import type { Episode } from "./types";

export function usePromsPanel(path: string, on: boolean | undefined) {
  const [view, setView] = useState<PromsPanelData | null | "off">(null);
  const [error, setError] = useState("");
  const load = useCallback(
    () =>
      api<PromsPanelData>(`${path}/proms`)
        .then((v) => {
          setView(v);
          setError("");
        })
        .catch((e: Error) => {
          if (e instanceof ApiError && e.status === 403) setView("off");
          else setError(e.message);
        }),
    [path],
  );
  useEffect(() => {
    if (on) load();
  }, [load, on]);
  return { view: on === false ? ("off" as const) : view, error, load };
}

export function PromsPanel({ path, episode, proms, onChanged }: {
  path: string; episode: Episode; proms: ReturnType<typeof usePromsPanel>; onChanged: () => void;
}) {
  const editable = useEditable(); // S65: Preopsis support reads the card and changes nothing
  if (proms.view === "off") return null;
  if (!proms.view) return proms.error ? <Alert color="red">{proms.error}</Alert> : null;
  const v = proms.view;
  if (v.steps.length === 0 && v.forms.length === 0) return null; // no pathway: nothing to show
  const valueSet = EQ5D5L_VALUE_SETS[eq5d5lValueSet()]?.name;
  const note = baselineNote(v.forms);
  const notUsed = notUsedText(v.steps, v.hospital);
  const later = laterText(v.steps);
  const canFill = editable && episode.status !== "cancelled" && episode.status !== "archived";
  const baselines = v.forms.filter((f) => f.at === "baseline");
  const followUps = v.forms.filter((f) => f.at !== "baseline");
  const row = (f: PanelForm) => (
    <Card key={f.id} withBorder p="sm" data-testid={`proms-form-${f.name}`}>
      <Group justify="space-between" wrap="wrap" gap="xs">
        <div style={{ minWidth: 0 }}>
          <Text fw={600}>{f.name}</Text>
          <Text size="sm" c="dimmed">{formTimeWords(f)}</Text>
          {followupDatesText(f, formatDay, formatDayOf) && (
            <Text size="sm" c="dimmed" data-testid="proms-when">{followupDatesText(f, formatDay, formatDayOf)}</Text>
          )}
        </div>
        <Group gap="xs">
          <Badge color={followupColor(f.state)} variant="light">{followupStateText(f, formatDay)}</Badge>
          {canFillIn(f, new Date()) && canFill && (
            <Button size="compact-sm" variant="default" component={Link} to={`${path}/patient-form/proms/${f.id}`}>Fill in for the patient</Button>
          )}
        </Group>
      </Group>
      {f.state === "completed" && (
        <Stack gap={0} mt="xs" data-testid="proms-result">
          {f.result
            ? resultLines(f.result, valueSet).map((line) => <Text key={line} size="sm">{line}</Text>)
            : <Text size="sm" c="orange.8">The score couldn&apos;t be worked out. The answers are kept.</Text>}
        </Stack>
      )}
    </Card>
  );
  return (
    <Card withBorder data-testid="proms-panel">
      <Title order={4}>Pathway</Title>
      <Steps steps={v.steps} who={{ firstName: episode.firstName, hospital: v.hospital }} />
      {baselineText(v.forms, v.withHq) && (
        <Text size="sm" c="dimmed" mb="xs" data-testid="proms-baseline-how">{baselineText(v.forms, v.withHq)}</Text>
      )}
      <Stack gap="sm">
        {baselines.map(row)}
        {note && <Text size="sm" c="orange.8" data-testid="proms-baseline-note">{note}</Text>}
        {followUps.length > 0 && (
          <>
            <Title order={5} mt="xs">Questionnaires with a date</Title>
            {followUps.map(row)}
          </>
        )}
        <Results v={v} />
        {notUsed && <Text size="sm" data-testid="proms-not-used">{notUsed}</Text>}
        {later && followUps.length === 0 && <Text size="sm" c="dimmed" data-testid="proms-later">{later}</Text>}
        {/* Stopping them is offered only while something is still waiting, or to start them again
            once they're stopped (test report 1, "found while exploring" 3). */}
        {(waitingFollowUps(v.forms).length > 0 || v.optedOut) && canFill && (
          <OptOut path={path} v={v} onDone={() => { proms.load(); onChanged(); }} />
        )}
      </Stack>
    </Card>
  );
}

/**
 * The pathway's steps (S60): every step the episode copied, in time order, with the day it falls on
 * at the hospital — or what it is waiting for, where the anchor date isn't known yet (answers 3).
 * An information step says "Shown from 3 Mar" (answers 4) and a task step whether it has been made.
 */
const stepColour = (kind: PanelStep["kind"]) =>
  ({ form: "blue", information: "teal", task: "grape", message: "orange", hq: "indigo" })[kind];

function Steps({ steps, who }: { steps: PanelStep[]; who: { firstName: string; hospital: string } }) {
  if (steps.length === 0) return null;
  return (
    <Stack gap={4} mb="sm" data-testid="pathway-steps">
      {inOrder(steps).map((s, i) => (
        <Group key={s.id ?? i} gap="xs" wrap="nowrap" align="baseline" data-testid={`pathway-step-${i + 1}`}>
          <Badge variant="light" color={stepColour(s.kind)}>{kindWords(s.kind)}</Badge>
          <div style={{ minWidth: 0 }}>
            <Text size="sm" style={{ overflowWrap: "anywhere" }}>
              {panelStepWords(s, who)}
              {stepWhen(s, formatDayOf) && <Text span size="sm" c="dimmed"> {stepWhen(s, formatDayOf)}</Text>}
            </Text>
            {/* S61 answers 2: a message is in the pathway's own words, so staff can read what the
                patient was sent. */}
            {messageText(s, who) && (
              <Text size="xs" c="dimmed" style={{ overflowWrap: "anywhere" }} data-testid="pathway-step-message">{messageText(s, who)}</Text>
            )}
          </div>
        </Group>
      ))}
    </Stack>
  );
}

/**
 * The results (S59, PRM-05): one small table per instrument — the time point, its score, and the
 * change from baseline — with "Much worse" on a follow-up that asked for a review task. Nothing is
 * drawn while no instrument has been completed.
 */
function Results({ v }: { v: PromsPanelData }) {
  const series = promsSeries(v);
  if (series.length === 0) return null;
  return (
    <Stack gap="sm" mt="xs" data-testid="proms-results-tables">
      <Title order={5}>Results</Title>
      {series.map((s) => (
        <div key={s.instrument} data-testid={`proms-results-${s.instrument}`}>
          <Text fw={600} size="sm">{s.name}</Text>
          <Table withTableBorder withColumnBorders={false} verticalSpacing={4} horizontalSpacing="sm">
            <Table.Thead>
              <Table.Tr>
                <Table.Th>Time point</Table.Th>
                <Table.Th>{s.measure?.label ?? "Result"}</Table.Th>
                <Table.Th>Change</Table.Th>
              </Table.Tr>
            </Table.Thead>
            <Table.Tbody>
              {s.points.map((p) => (
                <Table.Tr key={p.formId}>
                  <Table.Td>{pointTime(p)}</Table.Td>
                  <Table.Td>{scoreCell(s, p)}</Table.Td>
                  <Table.Td>
                    <Group gap="xs" wrap="nowrap">
                      <Text size="sm">{changeCell(s, p) || "—"}</Text>
                      {p.muchWorse && <Badge color="red" variant="light" data-testid="proms-much-worse">Much worse</Badge>}
                    </Group>
                  </Table.Td>
                </Table.Tr>
              ))}
            </Table.Tbody>
          </Table>
          {thresholdNote(s, v.reviewTeam) && (
            <Text size="xs" c="dimmed" data-testid="proms-threshold">{thresholdNote(s, v.reviewTeam)}</Text>
          )}
        </div>
      ))}
    </Stack>
  );
}

/**
 * Stopping an episode's follow-ups on the patient's behalf, and starting them again at their
 * request (PRM-04, S58 question 4). A reason is required either way, and goes in the General notes.
 */
function OptOut({ path, v, onDone }: { path: string; v: PromsPanelData; onDone: () => void }) {
  const [open, setOpen] = useState(false);
  const [reason, setReason] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const stopped = v.optedOut != null;
  const send = async () => {
    setBusy(true);
    setError("");
    try {
      await api(`${path}/proms/${stopped ? "resume" : "opt-out"}`, { method: "POST", body: JSON.stringify({ reason }) });
      setOpen(false);
      setReason("");
      onDone();
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  };
  return (
    <div data-testid="proms-opt-out">
      {stopped && (
        <Alert color="gray" p="xs" mb="xs">{stoppedBanner(v.optedOut, formatDay)}</Alert>
      )}
      {!open ? (
        <Button size="compact-sm" variant="default" onClick={() => setOpen(true)}>
          {stopped ? "Start these questionnaires again" : "Stop these questionnaires"}
        </Button>
      ) : (
        <Stack gap="xs">
          <Textarea label="Reason" autosize minRows={2} value={reason} onChange={(e) => setReason(e.currentTarget.value)}
            description={stopped ? "Why they're being started again (the patient's request)." : "Why they're being stopped."} />
          {error && <Alert color="red" p="xs">{error}</Alert>}
          <Group gap="xs">
            <Button size="sm" onClick={send} loading={busy}>{stopped ? "Start them again" : "Stop them"}</Button>
            <Button size="sm" variant="subtle" onClick={() => { setOpen(false); setError(""); }} disabled={busy}>Cancel</Button>
          </Group>
        </Stack>
      )}
    </div>
  );
}
