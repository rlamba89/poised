// The trust's procedure list (plan C3, S19; PRC-01), for its whole-trust super clinicians and
// admins (S19 answers 1); the API (/api/o/{trust}/procedures) refuses changes from anyone else.
// Add, edit, retire and bring back. A procedure is never deleted: a retired one isn't offered for
// new episodes, but stays on the episodes that have it (answers 5).
//
// The form is inline, not a modal: testers' browser tabs can hide Mantine's modals (decisions.md §4).
//
// Information for patients (S36, INF-04): each procedure has a list of videos and leaflets from the
// content library (Preopsis's and the trust's own active items). A new episode for the procedure
// gets a copy of the list (S36 answers 2); episodes already made keep theirs.
//
// The PROMs plan (S57, PRM-01): its lines (an instrument or a check-in, before the operation or N
// days after discharge) and how the baseline is asked: with the HQ, as its last sections, or
// separately once the HQ is sent (S57 answers 4). Each line says the hospitals that won't use it
// (answers 3). Shown while PROMs are on for the trust (its PROMs page data loads); Go checks it.
import { useCallback, useEffect, useRef, useState } from "react";
import { Alert, Button, Card, Group, NumberInput, Radio, Select, SimpleGrid, Stack, Table, Text, TextInput, Title } from "@mantine/core";
import { IconFileText, IconMovie, IconPlus } from "@tabler/icons-react";
import { lineTimeWords, newPlanLine, withTime, type PlanLine, type PlanTime } from "@poised/clinical";
import type { PromsPageData } from "@/features/proms/proms";
import { lineFrom, lineName, lineValue, notAt, questionnaireChoices } from "./promsPlan";
import { addable, infoSummary, kindLabel, type LibraryItem, type ProcedureInfoItem } from "@/features/information/info";
import { api } from "@/lib/api";
import { WholeBadge } from "@/lib/WholeBadge";
import { canManageProcedures, useHospital } from "@/lib/auth";
import { changedFields, type Procedure, type PublishedHQ } from "./procedures";

const EVERY = "every"; // the hospital Select's value for "every hospital of the trust"
const NONE = "none"; // the default HQ Select's value for "no default HQ"

type Form = { name: string; code: string; specialty: string; hospital: string; defaultHQ: string; info: string[]; plan: PlanLine[]; withHQ: boolean };
const EMPTY: Form = { name: "", code: "", specialty: "", hospital: EVERY, defaultHQ: NONE, info: [], plan: [], withHQ: true };

const formOf = (p: Procedure): Form => ({
  name: p.name, code: p.code, specialty: p.specialty, hospital: p.hospitalId ?? EVERY, defaultHQ: p.defaultQuestionnaireId ?? NONE,
  info: p.infoContent ?? [],
  plan: p.promsPlan ?? [],
  withHQ: p.promsWithHq ?? true,
});

/** The POST or PATCH body for a form: every field, with null for "every hospital" and "no default HQ". */
const bodyOf = (f: Form) => ({
  name: f.name, code: f.code, specialty: f.specialty,
  hospitalId: f.hospital === EVERY ? null : f.hospital,
  defaultQuestionnaireId: f.defaultHQ === NONE ? null : f.defaultHQ,
  infoContent: f.info,
  promsPlan: f.plan,
  promsWithHq: f.withHQ,
});

export function ProceduresPage() {
  const { trust, base } = useHospital();
  const allowed = canManageProcedures(trust);
  const path = `/o/${trust.id}/procedures`;
  const [list, setList] = useState<Procedure[] | null>(null);
  const [hqs, setHqs] = useState<PublishedHQ[]>([]);
  const [library, setLibrary] = useState<LibraryItem[]>([]);
  // The trust's PROMs (S57): the instruments, check-ins and hospitals a plan line can use; null
  // while loading, or when PROMs are off for the trust (the page then says so).
  const [proms, setProms] = useState<PromsPageData | null>(null);
  const [promsOff, setPromsOff] = useState("");
  const [editing, setEditing] = useState<Procedure | "new" | null>(null);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  // Bring a new message into view, after the list has reloaded too: Retire or Bring back on a row
  // further down leaves the page scrolled away from it (S19 test reports 2 and 3). The message is
  // at the top of the page, under the fixed header, so scroll to the top. Instant, since the
  // reload's change to the page cancels a smooth scroll part-way.
  useEffect(() => {
    if (notice) window.scrollTo({ top: 0 });
  }, [notice, list]);

  const load = useCallback(() => {
    api<Procedure[]>(path).then(setList).catch((e: Error) => setError(e.message));
  }, [path]);
  useEffect(() => {
    if (!allowed) return;
    load();
    // The trust's published questionnaires, from this hospital (they're the trust's, so every hospital has them).
    api<PublishedHQ[]>(`${base}/published-hqs`).then(setHqs).catch((e: Error) => setError(e.message));
    // What the Information list can take (S36): the content library's active items.
    api<LibraryItem[]>(`/o/${trust.id}/content/search`).then(setLibrary).catch((e: Error) => setError(e.message));
    api<PromsPageData>(`/o/${trust.id}/proms`).then(setProms).catch((e: Error) => setPromsOff(e.message));
  }, [allowed, load, base, trust.id]);

  if (!allowed) return <Alert color="red" title="Only super clinicians and admins of the whole trust can manage its procedures" />;
  if (!list) return error ? <Alert color="red">{error}</Alert> : null;

  const saved = (text: string) => {
    setEditing(null);
    setError("");
    setNotice(text);
    load();
  };
  const setRetired = async (p: Procedure, retired: boolean) => {
    setNotice("");
    try {
      await api(`${path}/${p.id}`, { method: "PATCH", body: JSON.stringify({ retired }) });
      saved(retired ? `${p.name} is retired: it isn't offered for new episodes.` : `${p.name} is offered again.`);
    } catch (e) {
      setError((e as Error).message);
    }
  };

  return (
    <Stack maw={1100}>
      <Group justify="space-between" align="flex-start">
        <div>
          <Title order={3}>Procedures</Title>
          <Text size="sm" c="dimmed">
            {trust.name}&apos;s procedures. Picking one on a new episode chooses its default HQ; without one, the hospital&apos;s default
            HQ. A retired procedure isn&apos;t offered for new episodes, but stays on the episodes that have it.
          </Text>
        </div>
        {editing === null && (
          <Button leftSection={<IconPlus size={16} />} onClick={() => { setEditing("new"); setNotice(""); }}>Add procedure</Button>
        )}
      </Group>
      {notice && <Alert color="green">{notice}</Alert>}
      {error && editing === null && <Alert color="red">{error}</Alert>}
      {editing !== null && (
        <ProcedureForm
          key={editing === "new" ? "new" : editing.id}
          path={path}
          procedure={editing === "new" ? null : editing}
          hospitals={trust.hospitals}
          hqs={hqs}
          library={library}
          proms={proms}
          promsOff={promsOff}
          onSaved={saved}
          onCancel={() => setEditing(null)}
        />
      )}
      {list.length === 0 ? (
        <Text c="dimmed">No procedures yet.</Text>
      ) : (
        <Table verticalSpacing="sm" aria-label="Procedures">
          <Table.Thead>
            <Table.Tr>
              <Table.Th>Name</Table.Th>
              <Table.Th>Code</Table.Th>
              <Table.Th>Specialty</Table.Th>
              <Table.Th>Offered at</Table.Th>
              <Table.Th>Default HQ</Table.Th>
              <Table.Th>Information</Table.Th>
              <Table.Th>PROMs</Table.Th>
              <Table.Th />
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {list.map((p) => (
              <Table.Tr key={p.id} data-testid={`procedure-${p.name}`} c={p.retired ? "dimmed" : undefined}>
                <Table.Td>
                  <Group gap="xs">
                    <Text fw={600} size="sm">{p.name}</Text>
                    {p.retired && <WholeBadge color="gray" variant="light">Retired</WholeBadge>}
                  </Group>
                </Table.Td>
                <Table.Td>{p.code || "—"}</Table.Td>
                <Table.Td>{p.specialty || "—"}</Table.Td>
                <Table.Td>{p.hospitalName ?? "Every hospital"}</Table.Td>
                <Table.Td>{p.defaultQuestionnaireName ?? "The hospital's default"}</Table.Td>
                <Table.Td data-testid="procedure-info-summary">{infoSummary(p.infoItems ?? []) || "—"}</Table.Td>
                <Table.Td data-testid="procedure-proms-summary">{plural(p.promsPlan?.length ?? 0) || "—"}</Table.Td>
                <Table.Td ta="right">
                  <Group gap="xs" justify="flex-end" wrap="nowrap">
                    <Button size="xs" variant="default" disabled={editing !== null} onClick={() => { setEditing(p); setNotice(""); }}>Edit</Button>
                    <Button size="xs" variant="default" color={p.retired ? undefined : "red"} disabled={editing !== null}
                      onClick={() => setRetired(p, !p.retired)}>
                      {p.retired ? "Bring back" : "Retire"}
                    </Button>
                  </Group>
                </Table.Td>
              </Table.Tr>
            ))}
          </Table.Tbody>
        </Table>
      )}
    </Stack>
  );
}

/** "1 line", "4 lines", or "" for none. */
const plural = (n: number) => (n === 0 ? "" : `${n} ${n === 1 ? "line" : "lines"}`);

function ProcedureForm({ path, procedure, hospitals, hqs, library, proms, promsOff, onSaved, onCancel }: {
  path: string;
  procedure: Procedure | null; // null: a new one
  hospitals: { id: string; name: string }[];
  hqs: PublishedHQ[];
  library: LibraryItem[];
  proms: PromsPageData | null;
  promsOff: string;
  onSaved: (notice: string) => void;
  onCancel: () => void;
}) {
  const [form, setForm] = useState<Form>(procedure ? formOf(procedure) : EMPTY);
  const [saving, setSaving] = useState(false);
  // Edit on a row further down opens the form at the top: bring it into view (S19 test report 1).
  // Its start, not "nearest": since S36's Information list the form can be taller than a short
  // window, and "nearest" would then show its end, with the Name off screen. The margin keeps its
  // title clear of the fixed header.
  const card = useRef<HTMLFormElement>(null);
  useEffect(() => {
    card.current?.scrollIntoView?.({ block: "start", behavior: "smooth" });
  }, []);
  const [error, setError] = useState("");
  const text = (key: "name" | "code" | "specialty") => ({
    value: form[key],
    onChange: (e: React.ChangeEvent<HTMLInputElement>) => setForm({ ...form, [key]: e.currentTarget.value }),
  });
  // The default HQ it has may no longer be published: keep it shown so saving doesn't drop it.
  const hqChoices = hqs.map((h) => ({ value: h.questionnaireId, label: h.name }));
  if (procedure?.defaultQuestionnaireId && !hqChoices.some((c) => c.value === procedure.defaultQuestionnaireId)) {
    hqChoices.push({ value: procedure.defaultQuestionnaireId, label: `${procedure.defaultQuestionnaireName} (not published now)` });
  }
  const hospitalChoices = [{ value: EVERY, label: "Every hospital of the trust" }, ...hospitals.map((h) => ({ value: h.id, label: `${h.name} only` }))];
  if (procedure?.hospitalId && !hospitals.some((h) => h.id === procedure.hospitalId)) {
    hospitalChoices.push({ value: procedure.hospitalId, label: `${procedure.hospitalName} only` });
  }

  const save = async (e?: React.FormEvent) => {
    e?.preventDefault(); // Enter in a field sends the form
    if (saving) return;
    setError(""); // a new attempt replaces the last message
    setSaving(true);
    try {
      const body = bodyOf(form);
      if (procedure) {
        // Send only what changed, so a default HQ that's no longer published isn't checked again.
        const changed = changedFields(bodyOf(formOf(procedure)), body);
        if (Object.keys(changed).length === 0) {
          onCancel();
          return;
        }
        await api(`${path}/${procedure.id}`, { method: "PATCH", body: JSON.stringify(changed) });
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
    <Card withBorder data-testid="procedure-form" ref={card} component="form" onSubmit={save} noValidate style={{ scrollMarginTop: 72 }}>
      <Title order={4} mb="sm">{procedure ? `Edit ${procedure.name}` : "Add a procedure"}</Title>
      <SimpleGrid cols={{ base: 1, sm: 2 }}>
        <TextInput label="Name" required {...text("name")} />
        <TextInput label="Code" description="Optional" {...text("code")} />
        <TextInput label="Specialty" description="Optional" {...text("specialty")} />
        <Select label="Offered at" data={hospitalChoices} value={form.hospital} allowDeselect={false}
          onChange={(v) => setForm({ ...form, hospital: v ?? EVERY })} />
        <Select
          label="Default HQ"
          description="Chosen first when this procedure is picked on a new episode. Without one, the hospital's default HQ is."
          data={[{ value: NONE, label: "None: use the hospital's default HQ" }, ...hqChoices]}
          value={form.defaultHQ}
          allowDeselect={false}
          onChange={(v) => setForm({ ...form, defaultHQ: v ?? NONE })}
        />
      </SimpleGrid>
      <InformationList value={form.info} known={procedure?.infoItems ?? []} library={library} onChange={(info) => setForm({ ...form, info })} />
      <PromsPlan form={form} proms={proms} off={promsOff} onChange={(plan, withHQ) => setForm({ ...form, plan, withHQ })} />
      {error && <Alert color="red" mt="sm">{error}</Alert>}
      <Group justify="flex-end" mt="md">
        <Button variant="default" onClick={onCancel}>Cancel</Button>
        <Button type="submit" loading={saving}>{procedure ? "Save changes" : "Add procedure"}</Button>
      </Group>
    </Card>
  );
}

/**
 * The procedure's Information for patients (S36): its videos and leaflets in order, each with
 * Remove, and a picker of the library's active items not in the list. An item retired since it was
 * added stays, marked: patients don't see it while it's retired.
 */
function InformationList({ value, known, library, onChange }: {
  value: string[];
  known: ProcedureInfoItem[];
  library: LibraryItem[];
  onChange: (ids: string[]) => void;
}) {
  const find = (id: string) => known.find((k) => k.id === id) ?? library.find((l) => l.id === id);
  const choices = addable(library, value).map((l) => ({ value: l.id, label: `${l.title} (${kindLabel(l.kind)})` }));
  // The picker is emptied after each pick, ready for the next.
  const [search, setSearch] = useState("");
  return (
    <Stack gap="xs" mt="md" data-testid="procedure-info">
      <div>
        <Text fw={500} size="sm">Information for patients</Text>
        <Text size="xs" c="dimmed">
          Videos and leaflets from the content library, shown on the patient&apos;s home. A new episode for this procedure gets a copy of this
          list; episodes already made keep theirs.
        </Text>
      </div>
      {value.length === 0 && <Text size="sm" c="dimmed">None yet.</Text>}
      {value.map((id) => {
        const item = find(id);
        const Icon = item?.kind === "video" ? IconMovie : IconFileText;
        return (
          <Group key={id} justify="space-between" wrap="nowrap" data-testid={`procedure-info-${item?.title ?? id}`}>
            <Group gap="xs" wrap="nowrap" style={{ minWidth: 0 }}>
              <Icon size={16} style={{ flexShrink: 0 }} aria-label={item ? kindLabel(item.kind) : undefined} />
              <Text size="sm" style={{ overflowWrap: "anywhere" }}>{item?.title ?? "An item no longer in the library"}</Text>
              {item && "status" in item && item.status === "retired" && (
                <WholeBadge color="gray" variant="light" title="Patients don't see it while it's retired">Retired</WholeBadge>
              )}
            </Group>
            <Button size="compact-xs" variant="subtle" color="red" onClick={() => onChange(value.filter((v) => v !== id))}
              aria-label={`Remove ${item?.title ?? "item"}`}>
              Remove
            </Button>
          </Group>
        );
      })}
      <Select
        aria-label="Add a video or leaflet"
        placeholder={choices.length ? "Add a video or leaflet…" : "Nothing else in the content library"}
        data={choices}
        value={null}
        onChange={(v) => {
          if (v) onChange([...value, v]);
          setSearch("");
        }}
        searchable
        searchValue={search}
        onSearchChange={setSearch}
        disabled={choices.length === 0}
        maw={420}
        nothingFoundMessage="Nothing matches"
      />
    </Stack>
  );
}

/**
 * The procedure's PROMs plan (S57): how the baseline is asked, then its lines, each with its
 * questionnaire, its time point (and after discharge its days and window), the hospitals that
 * won't use it, and Remove.
 */
function PromsPlan({ form, proms, off, onChange }: {
  form: Form;
  proms: PromsPageData | null;
  off: string;
  onChange: (plan: PlanLine[], withHQ: boolean) => void;
}) {
  const heading = (
    <div>
      <Text fw={500} size="sm">PROMs plan</Text>
      <Text size="xs" c="dimmed">
        The questionnaires about how the patient is, before the operation and after it. A new episode for this procedure gets a copy of this
        plan; episodes already made keep theirs.
      </Text>
    </div>
  );
  if (!proms) {
    return (
      <Stack gap="xs" mt="md" data-testid="procedure-proms">
        {heading}
        <Text size="sm" c="dimmed">{off || "Loading…"}</Text>
      </Stack>
    );
  }
  const { plan, withHQ } = form;
  const setLine = (i: number, line: PlanLine) => onChange(plan.map((l, j) => (j === i ? line : l)), withHQ);
  const choices = questionnaireChoices(proms);
  const timeChoices = (l: PlanLine) => [
    ...(l.checkIn ? [] : [{ value: "baseline", label: "Before the operation" }]),
    { value: "after_discharge", label: "After discharge" },
  ];
  return (
    <Stack gap="xs" mt="md" data-testid="procedure-proms">
      {heading}
      <Radio.Group label="Before the operation, ask them" value={withHQ ? "with" : "after"} onChange={(v) => onChange(plan, v === "with")}>
        <Stack gap={4} mt={4}>
          <Radio value="with" label="With the HQ, as its last sections (one Send)" />
          <Radio value="after" label="Separately, once the HQ is sent" />
        </Stack>
      </Radio.Group>
      {plan.length === 0 && <Text size="sm" c="dimmed">No PROMs yet.</Text>}
      {plan.map((l, i) => {
        const name = lineName(l, proms);
        const notHere = notAt(l, proms);
        return (
          <Card key={i} withBorder p="xs" data-testid={`proms-line-${i + 1}`} aria-label={`${name}, ${lineTimeWords(l)}`}>
            <Group align="flex-end" gap="xs" wrap="wrap">
              <Select label="Questionnaire" data={choices.some((c) => c.value === lineValue(l)) ? choices : [...choices, { value: lineValue(l), label: name }]}
                value={lineValue(l)} allowDeselect={false} onChange={(v) => v && setLine(i, lineFrom(v, l))} w={260} />
              <Select label="When" data={timeChoices(l)} value={l.at} allowDeselect={false}
                onChange={(v) => v && setLine(i, withTime(l, v as PlanTime))} w={200} />
              {l.at === "after_discharge" && (
                <>
                  <NumberInput label="Days after discharge" min={1} max={730} clampBehavior="none" allowDecimal={false} value={l.days ?? ""} w={150}
                    onChange={(v) => setLine(i, { ...l, days: typeof v === "number" ? v : undefined })} />
                  <NumberInput label="Open for (days)" min={1} max={90} clampBehavior="none" allowDecimal={false} value={l.window ?? ""} w={130}
                    onChange={(v) => setLine(i, { ...l, window: typeof v === "number" ? v : undefined })} />
                </>
              )}
              <Button variant="subtle" color="red" size="compact-sm" mb={6} aria-label={`Remove ${name}, ${lineTimeWords(l)}`}
                onClick={() => onChange(plan.filter((_, j) => j !== i), withHQ)}>
                Remove
              </Button>
            </Group>
            {notHere.length > 0 && (
              <Text size="xs" c="orange.8" mt={4} data-testid="proms-not-at">
                Not at {notHere.join(", ")}: {notHere.length === 1 ? "it hasn't" : "they haven't"} opted in, so their patients aren&apos;t asked.
              </Text>
            )}
          </Card>
        );
      })}
      <Button variant="default" size="xs" w="fit-content" leftSection={<IconPlus size={14} />}
        onClick={() => onChange([...plan, newPlanLine(proms.instruments[0]?.id ?? "eq5d5l")], withHQ)}>
        Add a line
      </Button>
    </Stack>
  );
}
