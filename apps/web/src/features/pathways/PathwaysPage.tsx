// The trust's care pathways (session S60; PB-741), for its whole-trust super clinicians and admins
// (the same people who manage the procedures, S19 answers 1); the API
// (/api/o/{trust}/pathways) refuses changes from anyone else.
//
// A pathway is a **library** of timed steps (S60 answers 2): a procedure points at one, and an
// episode copies the steps when it's made, so a change reaches new episodes only and the episodes
// already booked keep theirs. A pathway is never deleted: it's retired, and a retired one stays on
// the procedures using it but isn't offered for another.
//
// A step is anchor + offset + kind: "14 days before the operation: Information — 'Getting fit for
// surgery'". The list reads forwards through time, so a clinician can read the whole pathway down
// the page. S57's PROMs plan editor is here now, as the questionnaire steps.
//
// The form is inline, not a modal: testers' browser tabs can hide Mantine's modals (decisions.md §4).
import { useCallback, useEffect, useRef, useState } from "react";
import { Alert, Badge, Button, Card, Checkbox, Group, NumberInput, Radio, Select, Stack, Table, Text, TextInput, Textarea, Title } from "@mantine/core";
import { IconPlus } from "@tabler/icons-react";
import {
  ANCHORS,
  DEFAULT_WINDOW,
  MAX_DAYS,
  MAX_EMAIL,
  MAX_SMS,
  MAX_SUBJECT,
  MAX_WINDOW,
  MESSAGE_PRIVACY,
  PLACEHOLDER_HELP,
  TEAMS,
  anchorWords,
  beforeOperation,
  fillMessage,
  hqAnchors,
  inOrder,
  kindWords,
  newFormStep,
  newHqStep,
  newInfoStep,
  newMessageStep,
  newTaskStep,
  pastOperation,
  teamWords,
  timeWords,
  withAnchor,
  withDays,
  type Anchor,
  type Step,
  type StepKind,
} from "@poised/clinical";
import { api } from "@/lib/api";
import { WholeBadge } from "@/lib/WholeBadge";
import { canEdit, canManageProcedures, useHospital } from "@/lib/auth";
import { addable, kindLabel, type LibraryItem } from "@/features/information/info";
import type { PromsPageData } from "@/features/proms/proms";
import { formFrom, formName, formValue, notAt, numberShown, questionnaireChoices, stepCount, stepName, typedNumber, type Pathway } from "./pathways";

type Form = { name: string; steps: Step[]; withHQ: boolean };
const EMPTY: Form = { name: "", steps: [], withHQ: true };

export function PathwaysPage() {
  const here = useHospital();
  const { trust, base } = here;
  const allowed = canManageProcedures(trust);
  const editable = canEdit(here); // S65: Preopsis support reads the pathways and changes nothing
  const path = `/o/${trust.id}/pathways`;
  const [list, setList] = useState<Pathway[] | null>(null);
  const [library, setLibrary] = useState<LibraryItem[]>([]);
  // The trust's PROMs (S57): the instruments, check-ins and hospitals a questionnaire step can use;
  // null while loading, or when PROMs are off for the trust (the editor then says so).
  const [proms, setProms] = useState<PromsPageData | null>(null);
  const [promsOff, setPromsOff] = useState("");
  const [editing, setEditing] = useState<Pathway | "new" | null>(null);
  const [notice, setNotice] = useState("");
  const [error, setError] = useState("");

  const load = useCallback(() => {
    api<Pathway[]>(path)
      .then(setList)
      .catch((e: Error) => setError(e.message));
    api<LibraryItem[]>(`/o/${trust.id}/content/search`)
      .then((items) => setLibrary(items ?? []))
      .catch(() => setLibrary([]));
    api<PromsPageData>(`/o/${trust.id}/proms`)
      .then(setProms)
      .catch((e: Error) => setPromsOff(e.message));
  }, [path, trust.id]);
  useEffect(load, [load]);

  const saved = (text: string) => {
    setEditing(null);
    setNotice(text);
    load();
  };
  const setRetired = async (w: Pathway, retired: boolean) => {
    setError("");
    try {
      await api(`${path}/${w.id}`, { method: "PATCH", body: JSON.stringify({ retired, revision: w.revision }) });
      setNotice(`${w.name} is ${retired ? "retired" : "back"}.`);
      load();
    } catch (e) {
      setError((e as Error).message);
    }
  };

  if (!allowed) {
    return (
      <Stack>
        <Title order={2}>Care pathways</Title>
        <Alert color="gray">Only super clinicians and admins of the whole trust can see the trust&apos;s care pathways.</Alert>
        <Button variant="default" component="a" href={base} w="fit-content">Back</Button>
      </Stack>
    );
  }
  if (!list) return error ? <Alert color="red">{error}</Alert> : <Text c="dimmed">Loading…</Text>;
  return (
    <Stack>
      <Group justify="space-between">
        <Title order={2}>Care pathways</Title>
        {editable && (
          <Button leftSection={<IconPlus size={16} />} disabled={editing !== null} onClick={() => { setEditing("new"); setNotice(""); }}>
            Add a pathway
          </Button>
        )}
      </Group>
      <Text size="sm" c="dimmed">
        What happens, and when, for the patients on a procedure. A procedure points at one pathway; an episode copies its steps when it&apos;s
        made, so a change reaches new episodes only.
      </Text>
      {notice && <Alert color="green">{notice}</Alert>}
      {error && editing === null && <Alert color="red">{error}</Alert>}
      {editing !== null && (
        <PathwayForm
          key={editing === "new" ? "new" : editing.id}
          path={path}
          pathway={editing === "new" ? null : editing}
          library={library}
          proms={proms}
          promsOff={promsOff}
          onSaved={saved}
          onCancel={() => setEditing(null)}
        />
      )}
      {list.length === 0 ? (
        <Text c="dimmed">No care pathways yet.</Text>
      ) : (
        <Table verticalSpacing="sm" aria-label="Care pathways">
          <Table.Thead>
            <Table.Tr>
              <Table.Th>Name</Table.Th>
              <Table.Th>Steps</Table.Th>
              <Table.Th>Used by</Table.Th>
              <Table.Th />
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {list.map((w) => (
              <Table.Tr key={w.id} data-testid={`pathway-${w.name}`} c={w.retired ? "dimmed" : undefined}>
                <Table.Td>
                  <Group gap="xs">
                    <Text fw={600} size="sm">{w.name}</Text>
                    {w.retired && <WholeBadge color="gray" variant="light">Retired</WholeBadge>}
                  </Group>
                </Table.Td>
                <Table.Td data-testid="pathway-steps-summary">{stepCount(w.steps?.length ?? 0) || "—"}</Table.Td>
                <Table.Td>{w.procedureNames?.length ? w.procedureNames.join(", ") : "—"}</Table.Td>
                <Table.Td ta="right">
                  {editable && (
                    <Group gap="xs" justify="flex-end" wrap="nowrap">
                      <Button size="xs" variant="default" disabled={editing !== null} onClick={() => { setEditing(w); setNotice(""); }}>Edit</Button>
                      <Button size="xs" variant="default" color={w.retired ? undefined : "red"} disabled={editing !== null}
                        onClick={() => setRetired(w, !w.retired)}>
                        {w.retired ? "Bring back" : "Retire"}
                      </Button>
                    </Group>
                  )}
                </Table.Td>
              </Table.Tr>
            ))}
          </Table.Tbody>
        </Table>
      )}
    </Stack>
  );
}

function PathwayForm({ path, pathway, library, proms, promsOff, onSaved, onCancel }: {
  path: string;
  pathway: Pathway | null; // null: a new one
  library: LibraryItem[];
  proms: PromsPageData | null;
  promsOff: string;
  onSaved: (notice: string) => void;
  onCancel: () => void;
}) {
  const [form, setForm] = useState<Form>(pathway ? { name: pathway.name, steps: inOrder(pathway.steps ?? []), withHQ: pathway.promsWithHq } : EMPTY);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  // Edit on a row further down opens the form at the top: bring it into view (S19 test report 1).
  const card = useRef<HTMLFormElement>(null);
  useEffect(() => {
    card.current?.scrollIntoView?.({ block: "start", behavior: "smooth" });
  }, []);

  const save = async (e?: React.FormEvent) => {
    e?.preventDefault(); // Enter in a field sends the form
    if (saving) return;
    setError("");
    setSaving(true);
    try {
      // The steps are sent in the order the cards are drawn, so a problem naming "step 2" names the
      // second card a clinician is looking at (S60 test report 1, F10).
      const body = { name: form.name, steps: form.steps, promsWithHq: form.withHQ };
      if (pathway) {
        await api(`${path}/${pathway.id}`, { method: "PATCH", body: JSON.stringify({ ...body, revision: pathway.revision }) });
        onSaved(`${form.name.trim()} is saved.`);
      } else {
        await api(path, { method: "POST", body: JSON.stringify(body) });
        onSaved(`${form.name.trim()} is added.`);
      }
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setSaving(false);
    }
  };

  // noValidate: the API's own messages, not the browser's "Please fill in this field." (S19 test report 2).
  return (
    <Card withBorder data-testid="pathway-form" ref={card} component="form" onSubmit={save} noValidate style={{ scrollMarginTop: 72 }}>
      <Title order={4} mb="sm">{pathway ? `Edit ${pathway.name}` : "Add a care pathway"}</Title>
      <TextInput label="Name" required maw={420} value={form.name} onChange={(e) => setForm({ ...form, name: e.currentTarget.value })} />
      <Steps form={form} library={library} proms={proms} promsOff={promsOff} onChange={(f) => setForm(f)} />
      {error && <Alert color="red" mt="sm">{error}</Alert>}
      <Group justify="flex-end" mt="md">
        <Button variant="default" onClick={onCancel}>Cancel</Button>
        <Button type="submit" loading={saving}>{pathway ? "Save changes" : "Add pathway"}</Button>
      </Group>
    </Card>
  );
}

/**
 * The pathway's steps, in time order when the form opens; they keep their places while being edited
 * and a new one goes last, so a card never moves while its days are typed (S62). Each with its kind, what it does, the date it counts from and
 * how many days before or after, and Remove. A questionnaire step also has its window and the
 * hospitals that won't use it (S57 answers 3); how a baseline is asked is one choice for the whole
 * pathway (answers 4).
 */
function Steps({ form, library, proms, promsOff, onChange }: {
  form: Form;
  library: LibraryItem[];
  proms: PromsPageData | null;
  promsOff: string;
  onChange: (f: Form) => void;
}) {
  const { steps, withHQ } = form;
  const set = (i: number, step: Step) => onChange({ ...form, steps: steps.map((s, j) => (j === i ? step : s)) });
  const add = (step: Step) => onChange({ ...form, steps: [...steps, step] });
  const used = steps.filter((s) => s.kind === "information").map((s) => s.content ?? "");
  const addableItems = addable(library, used);
  const hasBaseline = steps.some((s) => s.kind === "form" && s.anchor === "baseline");
  const hasHQ = steps.some((s) => s.kind === "hq"); // a pathway sends the HQ once only (S61 answers 1)
  return (
    <Stack gap="xs" mt="md" data-testid="pathway-step-list">
      <div>
        <Text fw={500} size="sm">Steps</Text>
        <Text size="xs" c="dimmed">
          Each step counts from one date: listing, the POA date, the operation or discharge. A step whose date isn&apos;t known yet waits.
        </Text>
      </div>
      {hasBaseline && (
        <Radio.Group label="Before the operation, ask the questionnaires" value={withHQ ? "with" : "after"}
          onChange={(v) => onChange({ ...form, withHQ: v === "with" })}>
          <Stack gap={4} mt={4}>
            <Radio value="with" label="With the HQ, as its last sections (one Send)" />
            <Radio value="after" label="Separately, once the HQ is sent" />
          </Stack>
        </Radio.Group>
      )}
      {steps.length === 0 && <Text size="sm" c="dimmed">No steps yet.</Text>}
      {steps.map((s, i) => (
        <StepCard key={s.id ?? `new-${i}`} step={s} index={i} library={library} proms={proms} promsOff={promsOff}
          onChange={(next) => set(i, next)} onRemove={() => onChange({ ...form, steps: steps.filter((_, j) => j !== i) })} />
      ))}
      <Group gap="xs">
        <Button variant="default" size="xs" leftSection={<IconPlus size={14} />} disabled={!proms}
          title={proms ? undefined : promsOff || "Loading…"}
          onClick={() => add(newFormStep(proms?.instruments[0]?.id ?? "eq5d5l"))}>
          Add a questionnaire
        </Button>
        <Button variant="default" size="xs" leftSection={<IconPlus size={14} />} disabled={addableItems.length === 0}
          title={addableItems.length ? undefined : "Nothing else in the content library"}
          onClick={() => add(newInfoStep(addableItems[0].id))}>
          Add information
        </Button>
        <Button variant="default" size="xs" leftSection={<IconPlus size={14} />} onClick={() => add(newTaskStep())}>
          Add a task
        </Button>
        <Button variant="default" size="xs" leftSection={<IconPlus size={14} />} onClick={() => add(newMessageStep())}>
          Add a message
        </Button>
        <Button variant="default" size="xs" leftSection={<IconPlus size={14} />} disabled={hasHQ}
          title={hasHQ ? "A pathway sends the HQ once only" : undefined} onClick={() => add(newHqStep())}>
          Add the HQ
        </Button>
      </Group>
    </Stack>
  );
}

/**
 * The anchors a step can count from: a questionnaire may be asked with the HQ, nothing else may, and
 * the HQ step itself is only ever before the operation (S61 answers 1).
 */
const anchorChoices = (kind: StepKind) =>
  (kind === "hq" ? hqAnchors() : ANCHORS.filter((a) => a !== "baseline" || kind === "form")).map((a) => ({
    value: a,
    label: a === "baseline" ? "With the HQ (before the operation)" : anchorWords(a),
  }));

/** The colour of a step's kind badge. */
const kindColour = (kind: StepKind) =>
  ({ form: "blue", information: "teal", task: "grape", message: "orange", hq: "indigo" })[kind];

function StepCard({ step, index, library, proms, promsOff, onChange, onRemove }: {
  step: Step;
  index: number;
  library: LibraryItem[];
  proms: PromsPageData | null;
  promsOff: string;
  onChange: (step: Step) => void;
  onRemove: () => void;
}) {
  const name = stepName(step, proms, library);
  const when = timeWords(step.anchor, step.days);
  const notHere = notAt(step, proms);
  const choices = questionnaireChoices(proms ?? ({ instruments: [], checkIns: [], hospitals: [] } as unknown as PromsPageData));
  const itemChoices = library.map((l) => ({ value: l.id, label: `${l.title} (${kindLabel(l.kind)})` }));
  if (step.content && !itemChoices.some((c) => c.value === step.content)) {
    itemChoices.push({ value: step.content, label: "An item no longer in the library" });
  }
  return (
    <Card withBorder p="xs" data-testid={`pathway-step-${index + 1}`} aria-label={`${kindWords(step.kind)}: ${name}, ${when}`}>
      <Group align="flex-end" gap="xs" wrap="wrap">
        <Badge variant="light" mb={10} color={kindColour(step.kind)}>
          {kindWords(step.kind)}
        </Badge>
        {step.kind === "form" && (
          <Select label="Questionnaire" w={250} allowDeselect={false}
            data={choices.some((c) => c.value === formValue(step)) ? choices : [...choices, { value: formValue(step), label: formName(step, proms) }]}
            value={formValue(step)} onChange={(v) => v && onChange(formFrom(v, step))} />
        )}
        {step.kind === "information" && (
          <Select label="Video or leaflet" w={280} allowDeselect={false} searchable data={itemChoices}
            value={step.content ?? null} onChange={(v) => v && onChange({ ...step, content: v })} nothingFoundMessage="Nothing matches" />
        )}
        {step.kind === "task" && (
          <>
            <Select label="Team" w={160} allowDeselect={false} data={TEAMS.map((t) => ({ value: t, label: teamWords(t) }))}
              value={step.team ?? "nurse"} onChange={(v) => v && onChange({ ...step, team: v as (typeof TEAMS)[number] })} />
            <TextInput label="Task" w={260} value={step.title ?? ""} onChange={(e) => onChange({ ...step, title: e.currentTarget.value })} />
          </>
        )}
        <Select label="Counted from" w={180} allowDeselect={false} data={anchorChoices(step.kind)} value={step.anchor}
          onChange={(v) => v && onChange(withAnchor(step, v as Anchor))} />
        {step.anchor !== "baseline" && (
          // The HQ is sent before the operation, so its own step never counts forwards from it.
          <StepNumber label="Days (− before)" min={-MAX_DAYS} max={step.kind === "hq" && step.anchor === "operation" ? 0 : MAX_DAYS}
            fallback={0} value={step.days} onChange={(n) => onChange(withDays(step, n))} />
        )}
        {step.kind === "form" && step.anchor !== "baseline" && (
          <StepNumber label="Open for (days)" min={1} max={MAX_WINDOW} fallback={DEFAULT_WINDOW} value={step.window}
            onChange={(n) => onChange({ ...step, window: n })} />
        )}
        <Button variant="subtle" color="red" size="compact-sm" mb={6} aria-label={`Remove ${name}, ${when}`} onClick={onRemove}>
          Remove
        </Button>
      </Group>
      {step.kind === "message" && <MessageWords step={step} onChange={onChange} />}
      {/* S61 answers 4: only a questionnaire before the operation can be flagged when it isn't
          answered — after discharge the PROMs follow-up worklist and Missed already cover it. */}
      {pastOperation(step) > 0 && (
        <Text size="xs" c="orange.8" mt={4} data-testid="pathway-step-past-operation">
          Stays open until {pastOperation(step)} {pastOperation(step) === 1 ? "day" : "days"} after the operation, so an answer, or the flag
          for no answer, may come too late.
        </Text>
      )}
      {step.kind === "form" && beforeOperation(step.anchor, step.days) && (
        <Checkbox mt="xs" size="sm" label="Flag if not answered" checked={step.flagIfMissed ?? false}
          description="When the window closes with no answer, the episode gets an amber flag for a clinician to clear."
          onChange={(e) => onChange({ ...step, flagIfMissed: e.currentTarget.checked || undefined })} />
      )}
      {step.kind === "hq" && (
        <Text size="xs" c="dimmed" mt={4}>
          The patient is invited to fill in the HQ on this day, in the hospital&apos;s own invitation wording. Without this step the
          invite goes as soon as the episode is made.
        </Text>
      )}
      <Text size="xs" c="dimmed" mt={4} data-testid="pathway-step-when">{when}</Text>
      {step.kind === "form" && !proms && <Text size="xs" c="dimmed">{promsOff || "Loading the trust's PROMs…"}</Text>}
      {notHere.length > 0 && (
        <Text size="xs" c="orange.8" mt={4} data-testid="pathway-step-not-at">
          Not at {notHere.join(", ")}: {notHere.length === 1 ? "it hasn't" : "they haven't"} opted in, so their patients aren&apos;t asked.
        </Text>
      )}
    </Card>
  );
}

/**
 * A message step's own words (S61 answers 2): the text message, and the email's subject and body,
 * with {{firstName}}, {{hospital}} and an optional {{link}} (the patient's sign-in page). Under them
 * is a preview with made-up names, so the trust can see what the patient will read.
 *
 * The privacy line is a warning, not a check: nothing can tell an operation's name from a word.
 */
function MessageWords({ step, onChange }: { step: Step; onChange: (step: Step) => void }) {
  const vars = { firstName: "Pat", hospital: "Hospital A1", link: "https://example.test/signin" };
  return (
    <Stack gap="xs" mt="xs" data-testid="pathway-message-words">
      <Alert color="yellow" p="xs" data-testid="pathway-message-privacy">{MESSAGE_PRIVACY}</Alert>
      <Textarea label="Text message" autosize minRows={2} maxLength={MAX_SMS} description={PLACEHOLDER_HELP}
        placeholder="For example: Hello {{firstName}}, we have some information to help you get ready. Sign in to read it: {{link}} {{hospital}}"
        value={step.sms ?? ""} onChange={(e) => onChange({ ...step, sms: e.currentTarget.value })} />
      <TextInput label="Email subject" maxLength={MAX_SUBJECT} value={step.subject ?? ""}
        onChange={(e) => onChange({ ...step, subject: e.currentTarget.value })} />
      <Textarea label="Email" autosize minRows={3} maxLength={MAX_EMAIL} description={PLACEHOLDER_HELP}
        placeholder="Write what the patient needs to know. A link on its own looks like a scam."
        value={step.email ?? ""} onChange={(e) => onChange({ ...step, email: e.currentTarget.value })} />
      <div data-testid="pathway-message-preview">
        <Text size="xs" fw={500}>What the patient reads</Text>
        <Text size="xs" c="dimmed" style={{ whiteSpace: "pre-wrap" }}>{fillMessage(step.sms ?? "", vars)}</Text>
        <Text size="xs" c="dimmed" mt={4} fw={500}>{fillMessage(step.subject ?? "", vars)}</Text>
        <Text size="xs" c="dimmed" style={{ whiteSpace: "pre-wrap" }}>{fillMessage(step.email ?? "", vars)}</Text>
      </div>
    </Stack>
  );
}

/**
 * One of a step's number boxes. Mantine's NumberInput reports a **string** while a number is still
 * being typed ("-" on its own, or "" for an empty box), so the half-typed text is held here and the
 * step is changed only when a real number arrives: selecting "-7" and typing "-14" used to leave
 * "014" in the box and save 0 (test report 1, F1). Leaving the box half-typed puts the fallback in,
 * so what is saved is always what is shown.
 */
function StepNumber({ label, min, max, fallback, value, onChange }: {
  label: string;
  min: number;
  max: number;
  fallback: number;
  value: number | undefined;
  onChange: (n: number) => void;
}) {
  const [typing, setTyping] = useState<string | null>(null);
  return (
    <NumberInput label={label} min={min} max={max} clampBehavior="none" allowDecimal={false} w={140}
      value={numberShown(typing, value, fallback)}
      onChange={(v) => {
        const next = typedNumber(v);
        setTyping(next.typing);
        if (next.value !== null) onChange(next.value);
      }}
      onBlur={() => {
        if (typing === null) return;
        setTyping(null);
        onChange(value ?? fallback);
      }} />
  );
}
