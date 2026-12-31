// The trust's Clinical record boxes (plan C11, session S74), for its whole-trust admins — the same
// people who set the clinical record ranges, which this page is linked from. The API
// (/api/o/{trust}/record-boxes) refuses a change from anyone else, and Preopsis support reads it
// and changes nothing (S65).
//
// A box has a name and lines; a clinician adds an entry to a box on the episode page. Preopsis's
// two boxes (Vital signs, Blood results) come first and can't be renamed or retired, but a trust
// may add lines of its own to them (answers 1: CRP comes back on the same lab report as sodium).
// Then come the trust's own boxes, for every hospital or for one, as document templates are.
//
// Once a clinician has used a line, its name, type and unit are fixed and it can't be taken away,
// only retired (answers 2): an old result must always say what it said when it was typed. The page
// says why beside each locked line, and Go refuses a locked change again (409, naming the line).
//
// The forms are inline, not modals: testers' browser tabs can hide Mantine's modals (decisions.md §4).
import { useCallback, useEffect, useState } from "react";
import { Link } from "react-router";
import {
  Alert, Anchor, Badge, Button, Card, Checkbox, Group, NativeSelect, NumberInput, Stack, Table, Text, TextInput, Title,
} from "@mantine/core";
import { IconArrowDown, IconArrowUp, IconPlus } from "@tabler/icons-react";
import { api } from "@/lib/api";
import { WholeBadge } from "@/lib/WholeBadge";
import { canEdit, canManageSettings, useHospital } from "@/lib/auth";
import { isStale } from "@/features/episodes/StatusControl";
import {
  forLabel, LINE_TYPES, lineProblems, linesForSave, lockedBecause, moveLine, newLine, ownLines, typeLabel,
  type BoxLine, type LineType, type RecordBox, type RecordBoxesView,
} from "./recordBoxes";

export function RecordBoxesPage() {
  const here = useHospital();
  const { trust, base } = here;
  const allowed = canManageSettings(trust);
  const editable = canEdit(here);
  const path = `/o/${trust.id}/record-boxes`;
  const [view, setView] = useState<RecordBoxesView | null>(null);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [editing, setEditing] = useState<RecordBox | "new" | null>(null);

  const load = useCallback(() => {
    api<RecordBoxesView>(path)
      .then((v) => { setView(v); setError(""); })
      .catch((e: Error) => setError(e.message));
  }, [path]);
  useEffect(load, [load]);

  const change = async (box: RecordBox, body: Record<string, unknown>, said: string) => {
    setError("");
    try {
      await api(`${path}/${box.id}`, { method: "PATCH", body: JSON.stringify({ ...body, revision: box.revision }) });
      setNotice(said);
      load();
    } catch (e) {
      setError((e as Error).message);
    }
  };

  if (!allowed) {
    return (
      <Stack>
        <Title order={2}>Clinical record boxes</Title>
        <Alert color="gray">Only admins of the whole trust can see the trust&apos;s clinical record boxes.</Alert>
        <Button variant="default" component="a" href={base} w="fit-content">Back</Button>
      </Stack>
    );
  }
  if (!view) return error ? <Alert color="red">{error}</Alert> : <Text c="dimmed">Loading…</Text>;
  return (
    <Stack>
      <Group justify="space-between">
        <Title order={2}>Clinical record boxes</Title>
        {editable && (
          <Button leftSection={<IconPlus size={16} />} disabled={editing !== null} onClick={() => { setEditing("new"); setNotice(""); }}>
            Add a box
          </Button>
        )}
      </Group>
      <Text size="sm" c="dimmed">
        What a clinician records on an episode, beside the health questionnaire. Preopsis&apos;s two boxes come first; you can add lines of your own
        to them, and make boxes of your own. A box and a line are retired, never deleted, so a patient keeps the results they already have.{" "}
        <Anchor component={Link} to={`${base}/settings`} size="sm">The usual ranges for Preopsis&apos;s lines are in Settings</Anchor>.
      </Text>
      {notice && <Alert color="green">{notice}</Alert>}
      {error && editing === null && <Alert color="red">{error}</Alert>}
      {editing !== null && (
        <BoxForm key={editing === "new" ? "new" : editing.id} path={path} view={view} box={editing === "new" ? null : editing}
          onSaved={(said) => { setEditing(null); setNotice(said); load(); }} onCancel={() => setEditing(null)} />
      )}
      <Table verticalSpacing="sm" aria-label="Clinical record boxes">
        <Table.Thead>
          <Table.Tr>
            <Table.Th scope="col">Box</Table.Th>
            <Table.Th scope="col">For</Table.Th>
            <Table.Th scope="col">Lines</Table.Th>
            <Table.Th scope="col">On the POA Summary</Table.Th>
            <Table.Th scope="col" />
          </Table.Tr>
        </Table.Thead>
        <Table.Tbody>
          {view.boxes.map((b) => (
            <Table.Tr key={b.id ?? b.platform} data-testid={`box-row-${b.name}`} c={b.retired ? "dimmed" : undefined}>
              <Table.Th scope="row">
                <Group gap="xs">
                  <Text fw={600} size="sm">{b.name}</Text>
                  {b.retired && <WholeBadge color="gray" variant="light">Retired</WholeBadge>}
                  {b.platform && <WholeBadge color="gray" variant="outline">Preopsis&apos;s</WholeBadge>}
                </Group>
              </Table.Th>
              <Table.Td>{forLabel(b)}</Table.Td>
              <Table.Td data-testid="box-lines">{lineSummary(b)}</Table.Td>
              <Table.Td>{b.onSummary ? "Yes" : "No"}</Table.Td>
              <Table.Td ta="right">
                {editable && (
                  <Group gap="xs" justify="flex-end" wrap="nowrap">
                    <Button size="xs" variant="default" disabled={editing !== null} onClick={() => { setEditing(b); setNotice(""); }}>
                      {b.platform ? "Add lines" : "Edit"}
                    </Button>
                    {!b.platform && b.id && (
                      <Button size="xs" variant="default" color={b.retired ? undefined : "red"} disabled={editing !== null}
                        onClick={() => change(b, { retired: !b.retired }, `${b.name} is ${b.retired ? "back" : "retired"}.`)}>
                        {b.retired ? "Bring back" : "Retire"}
                      </Button>
                    )}
                  </Group>
                )}
              </Table.Td>
            </Table.Tr>
          ))}
        </Table.Tbody>
      </Table>
    </Stack>
  );
}

/** "3 lines (1 retired)", or the trust's added lines on one of Preopsis's boxes. */
function lineSummary(b: RecordBox): string {
  const own = ownLines(b.lines);
  const retired = own.filter((l) => l.retired).length;
  const n = b.platform ? `${b.lines.length - own.length} of Preopsis's, ${own.length} of yours` : `${own.length}`;
  return retired > 0 ? `${n} (${retired} retired)` : n;
}

/** The box's own form: its name, whom it's for, whether it's on the Summary, and its lines. */
function BoxForm({ path, view, box, onSaved, onCancel }: {
  path: string; view: RecordBoxesView; box: RecordBox | null; onSaved: (said: string) => void; onCancel: () => void;
}) {
  const platform = box?.platform ?? "";
  const [name, setName] = useState(box?.name ?? "");
  const [hospitalId, setHospitalId] = useState(box?.hospitalId ?? "");
  const [onSummary, setOnSummary] = useState(box?.onSummary ?? true);
  const [lines, setLines] = useState<BoxLine[]>(box?.lines ?? []);
  const [adding, setAdding] = useState<LineType>("number");
  const [error, setError] = useState("");
  const [stale, setStale] = useState(false);
  const [saving, setSaving] = useState(false);
  // "Enter the box's name." is for a name that was there and has been taken out, not for a form
  // that has only just opened (S74 test report 1, found while exploring 2).
  const [named, setNamed] = useState(false);
  const own = ownLines(lines);
  const problems = lineProblems(lines, view.maxOptions);
  const mine = (i: number) => lines.indexOf(own[i]);
  // A refusal from the server is about what was sent: as soon as the form changes it no longer
  // applies, so it goes, rather than accusing a name that has since been changed (test report 1,
  // found while exploring 1). The stale mark stays: only a reload can put that right.
  useEffect(() => setError(""), [name, hospitalId, onSummary, lines]);

  const save = async () => {
    setError("");
    setStale(false);
    setSaving(true);
    try {
      const body: Record<string, unknown> = { lines: linesForSave(lines) };
      if (!platform) {
        body.name = name.trim();
        body.onSummary = onSummary;
      }
      if (box?.id) {
        await api(`${path}/${box.id}`, { method: "PATCH", body: JSON.stringify({ ...body, revision: box.revision }) });
      } else {
        if (platform) body.platformBox = platform;
        else if (hospitalId) body.hospitalId = hospitalId;
        await api(path, { method: "POST", body: JSON.stringify(body) });
      }
      onSaved(`${platform ? box?.name : name.trim()} saved.`);
    } catch (e) {
      // Both are shown: with the message left out, a stale save was refused in silence and the
      // admin went on believing their change had saved (test report 1, F-2).
      setError((e as Error).message);
      setStale(isStale(e));
    } finally {
      setSaving(false);
    }
  };

  return (
    <Card withBorder data-testid="box-form">
      <Stack gap="sm">
        <Title order={4}>{box ? (platform ? `Lines you add to ${box.name}` : `Edit ${box.name}`) : "A new clinical record box"}</Title>
        {!platform && (
          <Group align="flex-end" gap="sm">
            {/*
              * The message is drawn in a darker red of our own: Mantine's error colour (red.6,
              * #fa5252) on white at 12 px is 3.28:1, under WCAG 2.2 AA's 4.5:1 (axe, S74). red.8
              * is about 5.9:1. Anything else on this page that shows an error does it in an Alert,
              * whose own colours pass.
              */}
            <TextInput label="Name" w={280} value={name} maxLength={200}
              onChange={(e) => { setName(e.currentTarget.value); setNamed(true); }} onBlur={() => setNamed(true)}
              error={!named || name.trim() ? undefined : <Text span size="xs" c="red.8">Enter the box&apos;s name.</Text>} />
            {!box && (
              <NativeSelect label="For" w={240} value={hospitalId} onChange={(e) => setHospitalId(e.currentTarget.value)}
                data={[{ value: "", label: "Every hospital of the trust" }, ...view.hospitals.map((h) => ({ value: h.id, label: `${h.name} only` }))]} />
            )}
            <Checkbox label="Show on the POA Summary" checked={onSummary} onChange={(e) => setOnSummary(e.currentTarget.checked)} />
          </Group>
        )}
        {platform && (
          <Text size="sm" c="dimmed">
            Preopsis&apos;s own lines can&apos;t be renamed, changed or removed, because scores and assessments read them. Your lines come after them.
          </Text>
        )}
        {problems.length > 0 && (
          <Alert color="orange" data-testid="box-problems">
            {problems.map((p) => <Text key={p} size="sm">{p}</Text>)}
          </Alert>
        )}
        <Text fw={600} size="sm">Lines, in the order the table shows them</Text>
        {lines.filter((l) => l.platform).length > 0 && (
          <Text size="xs" c="dimmed" data-testid="platform-lines">
            Preopsis&apos;s: {lines.filter((l) => l.platform).map((l) => l.label).join(", ")}
          </Text>
        )}
        {own.length === 0 && <Text size="sm" c="dimmed">No lines of your own yet.</Text>}
        {own.map((line, i) => (
          <LineForm key={line.id ?? `new-${i}`} line={line} maxOptions={view.maxOptions} first={i === 0} last={i === own.length - 1}
            onChange={(next) => setLines(lines.map((l, j) => (j === mine(i) ? next : l)))}
            onMove={(by) => setLines(moveLine(lines, mine(i), by))}
            onRemove={() => setLines(lines.filter((_, j) => j !== mine(i)))} />
        ))}
        <Group align="flex-end" gap="xs">
          <NativeSelect label="Add a line" value={adding} onChange={(e) => setAdding(e.currentTarget.value as LineType)}
            data={LINE_TYPES.map((t) => ({ value: t.value, label: t.label }))} w={200}
            description={LINE_TYPES.find((t) => t.value === adding)?.help} />
          <Button variant="default" disabled={own.length >= view.maxLines} onClick={() => setLines([...lines, newLine(adding)])}>Add</Button>
        </Group>
        <Preview lines={own} name={platform ? (box?.name ?? "") : name.trim() || "This box"} />
        {error && (
          <Alert color="red" role="alert">
            <Group justify="space-between" gap="xs">
              <Text size="sm">{error}</Text>
              {stale && <Button size="xs" variant="white" color="red" onClick={() => window.location.reload()}>Reload</Button>}
            </Group>
          </Alert>
        )}
        <Group gap="xs">
          <Button loading={saving} disabled={problems.length > 0 || (!platform && !name.trim())} onClick={save}>Save</Button>
          <Button variant="default" onClick={onCancel}>Cancel</Button>
        </Group>
      </Stack>
    </Card>
  );
}

/** One line's own form. A used line's name, type and unit are read-only, with a line saying why. */
function LineForm({ line, maxOptions, first, last, onChange, onMove, onRemove }: {
  line: BoxLine; maxOptions: number; first: boolean; last: boolean;
  onChange: (l: BoxLine) => void; onMove: (by: number) => void; onRemove: () => void;
}) {
  const locked = lockedBecause(line);
  const num = (label: string, value: number | undefined, set: (v: number | undefined) => void, disabled = false) => (
    <NumberInput label={label} w={130} size="xs" value={value ?? ""} disabled={disabled}
      onChange={(v) => set(v === "" ? undefined : Number(v))} />
  );
  const band = (what: "usual" | "male" | "female") => {
    const b = line[what];
    return (
      <Group gap={4} align="flex-end">
        {num(`${what === "usual" ? "Usual" : what === "male" ? "Men" : "Women"} from`, b?.min,
          (v) => onChange({ ...line, [what]: { min: v ?? 0, max: b?.max ?? 0 } }))}
        {num("to", b?.max, (v) => onChange({ ...line, [what]: { min: b?.min ?? 0, max: v ?? 0 } }))}
      </Group>
    );
  };
  return (
    <Card withBorder padding="sm" bg="gray.0" data-testid="box-line" data-line={line.label}>
      <Stack gap="xs">
        <Group align="flex-end" gap="sm" wrap="wrap">
          <TextInput label="Name" w={220} size="xs" value={line.label} maxLength={100} disabled={!!locked}
            onChange={(e) => onChange({ ...line, label: e.currentTarget.value })} />
          {locked ? (
            <TextInput label="Type" w={140} size="xs" value={typeLabel(line.type)} disabled />
          ) : (
            <NativeSelect label="Type" w={140} size="xs" value={line.type}
              onChange={(e) => onChange({ ...newLine(e.currentTarget.value as LineType), id: line.id, label: line.label, retired: line.retired })}
              data={LINE_TYPES.map((t) => ({ value: t.value, label: t.label }))} />
          )}
          {line.type === "number" && (
            <>
              <TextInput label="Unit" w={110} size="xs" value={line.unit ?? ""} maxLength={20} disabled={!!locked}
                onChange={(e) => onChange({ ...line, unit: e.currentTarget.value })} />
              {num("Decimals", line.decimals, (v) => onChange({ ...line, decimals: v ?? 0 }))}
              {num("Refuse below", line.hardMin, (v) => onChange({ ...line, hardMin: v }))}
              {num("Refuse above", line.hardMax, (v) => onChange({ ...line, hardMax: v }))}
            </>
          )}
          <Group gap="xs" align="flex-end">
            <Checkbox label="Retired" checked={!!line.retired} onChange={(e) => onChange({ ...line, retired: e.currentTarget.checked })} />
            <Button size="compact-xs" variant="default" aria-label={`Move ${line.label || "the line"} up`} disabled={first} onClick={() => onMove(-1)}>
              <IconArrowUp size={14} />
            </Button>
            <Button size="compact-xs" variant="default" aria-label={`Move ${line.label || "the line"} down`} disabled={last} onClick={() => onMove(1)}>
              <IconArrowDown size={14} />
            </Button>
            {!line.used && (
              <Button size="compact-xs" variant="default" color="red" onClick={onRemove}>Remove</Button>
            )}
          </Group>
        </Group>
        {locked && <Text size="xs" c="dimmed" data-testid="line-locked">{locked}</Text>}
        {line.type === "number" && (
          <Group gap="md" align="flex-end" wrap="wrap">
            {line.male || line.female ? (
              <>
                {band("male")}
                {band("female")}
                <Button size="compact-xs" variant="subtle" onClick={() => onChange({ ...line, male: undefined, female: undefined })}>
                  One usual range for everyone
                </Button>
              </>
            ) : (
              <>
                {band("usual")}
                <Button size="compact-xs" variant="subtle"
                  onClick={() => onChange({ ...line, usual: undefined, male: { min: 0, max: 0 }, female: { min: 0, max: 0 } })}>
                  A usual range per sex
                </Button>
                {line.usual && (
                  <Button size="compact-xs" variant="subtle" onClick={() => onChange({ ...line, usual: undefined })}>No usual range</Button>
                )}
              </>
            )}
          </Group>
        )}
        {(line.type === "choice" || line.type === "yesno") && (
          <Stack gap={4}>
            <Text size="xs" fw={500}>Choices{line.type === "yesno" ? " (Yes and No; tick the one that is abnormal)" : ""}</Text>
            {(line.options ?? []).map((o, i) => (
              <Group key={o.id ?? `new-${i}`} gap="xs" align="flex-end">
                <TextInput aria-label={`Choice ${i + 1}`} w={220} size="xs" value={o.label} maxLength={100}
                  disabled={line.type === "yesno" || (!!line.used && !!o.id)}
                  onChange={(e) => onChange({ ...line, options: (line.options ?? []).map((x, j) => (j === i ? { ...x, label: e.currentTarget.value } : x)) })} />
                <Checkbox label="Abnormal" checked={!!o.abnormal}
                  onChange={(e) => onChange({ ...line, options: (line.options ?? []).map((x, j) => (j === i ? { ...x, abnormal: e.currentTarget.checked } : x)) })} />
                {line.type === "choice" && !o.id && (
                  <Button size="compact-xs" variant="default" color="red"
                    onClick={() => onChange({ ...line, options: (line.options ?? []).filter((_, j) => j !== i) })}>Remove</Button>
                )}
              </Group>
            ))}
            {line.type === "choice" && (
              <Group>
                <Button size="compact-xs" variant="default" disabled={(line.options ?? []).length >= maxOptions}
                  onClick={() => onChange({ ...line, options: [...(line.options ?? []), { label: "" }] })}>Add a choice</Button>
              </Group>
            )}
          </Stack>
        )}
      </Stack>
    </Card>
  );
}

/** The empty form a clinician will see, so the admin can read the box before saving it. */
function Preview({ lines, name }: { lines: BoxLine[]; name: string }) {
  const shown = lines.filter((l) => !l.retired);
  return (
    <Card withBorder padding="sm" data-testid="box-preview">
      <Text size="xs" c="dimmed">What a clinician sees when they add an entry to {name}.</Text>
      {shown.length === 0 ? (
        <Text size="sm" c="dimmed" mt="xs">Nothing to fill in yet.</Text>
      ) : (
        <Group gap="md" mt="xs" align="flex-end" wrap="wrap">
          {shown.map((l, i) => (
            <Stack key={l.id ?? `new-${i}`} gap={2}>
              <Text size="xs" fw={500}>{l.label || "(no name yet)"}{l.unit ? ` (${l.unit})` : ""}</Text>
              {l.type === "yesno" ? (
                <Group gap={4}>{(l.options ?? []).map((o) => <Badge key={o.id ?? o.label} variant="default">{o.label}</Badge>)}</Group>
              ) : l.type === "choice" ? (
                <Text size="xs" c="dimmed">{(l.options ?? []).map((o) => o.label || "…").join(" · ") || "no choices yet"}</Text>
              ) : (
                <Text size="xs" c="dimmed">{typeLabel(l.type)}</Text>
              )}
            </Stack>
          ))}
        </Group>
      )}
    </Card>
  );
}
