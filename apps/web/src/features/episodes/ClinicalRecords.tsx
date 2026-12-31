// The episode page's Clinical records card (plan C7, session S46; plan C11, session S73;
// OBS-01–04): what the hospital measures or finds, a box at a time (Vital signs, Blood results).
//
//   - Each box is a table: a row per line with its unit, a column per entry oldest to newest, and
//     a Change column between the last two values that count on that line. A value outside the
//     usual range says High or Low in words, never by colour alone (WCAG 2.2 AA, S67).
//   - Add an entry: the date and time (the time of Save unless it's changed) and every line at
//     once. Blank lines aren't saved; one request saves all or nothing. Outside the usual range,
//     one "Save anyway?" names each value; outside the hard limits Go refuses it with its reason.
//   - Nothing edits or deletes a value: a cell opens its history, with Correct (a new value, with
//     a reason; the old one stays) and Entered in error. A whole entry can be marked in error too
//     (the wrong patient's results); it then leaves the table and stays in the history. A column's
//     … names every entry the column holds and marks each on its own, because entries of one day
//     share a column while no line repeats (S73 verification 1, F-1). One value of an entry whose
//     others still count leaves an empty cell that still opens what was marked, with who marked it
//     and why (S74 test report 1, F-1).
//   - A cancelled or archived episode's records are shown, not changed. With clinical records off
//     at the hospital (403) the card isn't shown.
import { useCallback, useEffect, useRef, useState, type FormEvent } from "react";
import { Alert, Badge, Button, Card, Group, NativeSelect, Stack, Table, Text, Textarea, TextInput, Title } from "@mantine/core";
import { DOC_COLUMNS, type Box, type RecordCell, type RecordTable, type Reading } from "@poised/clinical";
import { api, ApiError } from "@/lib/api";
import { formatDateTime, formatDay } from "@/lib/format";
import { toLocalInput } from "@/lib/localTime";
import { useReadOnly } from "./readOnly";
import type { Episode } from "./types";
import {
  cellText, changeText, columnEntries, columnHeading, correctionRequest, emptyEntry, entryActionNames, entryActionsNote, entryActionsTitle, entryCountNote, entryRequest, entryWarnings, errorLine,
  formLines, historyLine, hospitalBmiText, kindOf, lineLabel, lineRetired, measuredAt, parseNumber, recordDocTables, tableName, tablesOf, unitOf, unmarkedLines, valueText,
  warningText, type ColumnEntry, type EntryInputs, type ObservationsView,
} from "./observations";

/**
 * The readings of one episode, loaded again after each change; null while loading, "off" with
 * clinical records off. `on` is the episode's observationsOn (undefined until it's loaded): off,
 * the route isn't called, as a refused call would write an audit row on each page open.
 */
export function useObservations(path: string, on: boolean | undefined) {
  const [view, setView] = useState<ObservationsView | null | "off">(null);
  const [error, setError] = useState("");
  // Only the newest load's answer is kept: after two quick saves, the first one's reload coming
  // back last took the second entry off the screen (31 Dec).
  const asked = useRef(0);
  const load = useCallback(
    () => {
      const mine = ++asked.current;
      return api<ObservationsView>(`${path}/observations`)
        .then((v) => {
          if (mine !== asked.current) return;
          setView(v);
          setError("");
        })
        .catch((e: Error) => {
          if (mine !== asked.current) return;
          if (e instanceof ApiError && e.status === 403) setView("off");
          else setError(e.message);
        });
    },
    [path],
  );
  useEffect(() => {
    if (on) load();
  }, [load, on]);
  return { view: on === false ? ("off" as const) : view, error, load };
}

/** Every box of the episode as a table: the day a time falls on is the country's own (A-20). */
export const boxTables = (view: ObservationsView, sex: string) => tablesOf(view, sex, formatDay);

/** The whole card: the hospital BMI, then a section per box. `obs` is the page's useObservations. */
export function ClinicalRecords({ path, episode, obs }: { path: string; episode: Episode; obs: ReturnType<typeof useObservations> }) {
  const { view, error, load } = obs;
  const readOnly = useReadOnly(episode.status); // cancelled or archived (S22), or Preopsis support (S65)
  if (view === "off") return null;
  return (
    <Card withBorder data-testid="observations">
      <Title order={4}>Clinical records</Title>
      {error && <Alert color="red" mt="xs">{error}</Alert>}
      {view && (
        <Stack gap="lg" mt="xs">
          <Text size="sm">
            <Text span fw={600}>Hospital BMI: </Text>
            <span data-testid="hospital-bmi">{hospitalBmiText(view.readings)}</span>
          </Text>
          {boxTables(view, episode.sex).map((table) => (
            <BoxSection key={table.box.key} table={table} view={view} path={path} onChanged={load} readOnly={readOnly} sex={episode.sex} />
          ))}
        </Stack>
      )}
    </Card>
  );
}

/** One box: Add an entry, the table, the lines never filled in, and the entries marked in error. */
function BoxSection({ table, view, path, onChanged, readOnly, sex }: {
  table: RecordTable; view: ObservationsView; path: string; onChanged: () => void; readOnly: boolean; sex: string;
}) {
  const [adding, setAdding] = useState(false);
  const [open, setOpen] = useState<OpenPanel | null>(null);
  const box = table.box;
  // A retired box, or one whose every line is retired, takes no new entry (S74): it is shown here
  // because this patient has results in it, and the server refuses an entry anyway.
  const canAdd = !readOnly && !box.retired && formLines(view, box).length > 0;
  return (
    <Stack gap="xs" data-testid={`box-${box.key}`}>
      <Group justify="space-between">
        <Group gap="xs">
          <Title order={5}>{box.label}</Title>
          {box.retired && <Badge size="sm" color="gray" variant="light">Retired</Badge>}
        </Group>
        {canAdd && !adding && <Button size="xs" onClick={() => setAdding(true)}>Add an entry</Button>}
      </Group>
      {adding && (
        <AddEntry path={path} view={view} box={box} sex={sex} onDone={() => setAdding(false)} onSaved={onChanged} />
      )}
      {table.columns.length === 0 ? (
        <Text size="sm" c="dimmed">No entries yet.</Text>
      ) : (
        <RecordsTable table={table} view={view} readOnly={readOnly} open={open} setOpen={setOpen} />
      )}
      {open && "cell" in open && (
        // The key gives each value its own panel: another value opened from here starts with no form,
        // never the last one's half-filled correction. A save that comes back after that closes only
        // the panel it was sent from.
        <ValueHistory key={open.cell.reading.id} value={open} view={view} path={path} readOnly={readOnly} onChanged={onChanged}
          onClose={() => setOpen((now) => (now === open ? null : now))} sex={sex} />
      )}
      {open && "errors" in open && (
        <InErrorValues kind={open.kind} readings={open.errors} view={view} onClose={() => setOpen(null)} />
      )}
      {open && "entryIds" in open && (
        <EntryActions entryIds={open.entryIds} table={table} view={view} path={path} readOnly={readOnly} onChanged={onChanged}
          onClose={() => setOpen(null)} />
      )}
      <InErrorEntries table={table} view={view} />
    </Stack>
  );
}

/**
 * What the panel under the table is open on: one value's history, the values of one line a
 * clinician marked entered in error (the cell is then empty), or what can be done with a column's
 * entries.
 */
type OpenPanel = { kind: string; cell: RecordCell } | { kind: string; errors: Reading[]; at: string } | { entryIds: string[] };

/** The table itself: the line names stay in view while the columns scroll sideways. */
function RecordsTable({ table, view, readOnly, open, setOpen }: {
  table: RecordTable; view: ObservationsView; readOnly: boolean;
  open: OpenPanel | null;
  setOpen: (v: OpenPanel | null) => void;
}) {
  const [all, setAll] = useState(false);
  const scroller = useRef<HTMLDivElement>(null);
  // The newest entries are the ones in view: the box opens scrolled to its right-hand end.
  useEffect(() => {
    const el = scroller.current;
    if (el) el.scrollLeft = el.scrollWidth;
  }, [table.columns.length]);
  // A retired line (S74) is shown only where this patient has values on it: "Show all lines" offers
  // the lines still in use, not the ones the trust has taken out of the form.
  // A line whose only value here was marked entered in error is in the table too, so the empty cell
  // can be opened and read (S74 test report 1, F-1); a document still prints the lines with values.
  const offered = table.lines.filter((l) => l.filled || l.inError || !lineRetired(view, l.kind));
  const shown = (l: { filled: boolean; inError: boolean }) => l.filled || l.inError;
  const lines = all ? offered : offered.filter(shown);
  const hidden = offered.length - offered.filter(shown).length;
  const unmarked = unmarkedLines(table, view);
  const sticky = { position: "sticky" as const, left: 0, background: "var(--mantine-color-body)", zIndex: 1 };
  return (
    <>
      <div ref={scroller} tabIndex={0} role="region" aria-label={tableName(table)}
        style={{ overflowX: "auto", maxWidth: "100%" }} data-testid={`records-${table.box.key}`}>
        <Table withTableBorder withColumnBorders striped miw={420}>
          <Table.Thead>
            <Table.Tr>
              <Table.Th scope="col" style={{ ...sticky, minWidth: 180 }}>Line</Table.Th>
              {table.columns.map((c) => (
                <Table.Th key={c.entryIds.join("-")} scope="col" style={{ whiteSpace: "nowrap" }}>
                  {columnHeading(c, formatDay, formatDateTime)}
                  {!readOnly && (
                    <Button size="compact-xs" variant="subtle" color="gray" ml={6} onClick={() => setOpen({ entryIds: [...c.entryIds] })}
                      aria-label={`${entryActionsTitle(c.entryIds.length, columnHeading(c, formatDay, formatDateTime))}: what can be done with it`}>
                      …
                    </Button>
                  )}
                </Table.Th>
              ))}
              <Table.Th scope="col">Change</Table.Th>
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {lines.map((line) => (
              <Table.Tr key={line.kind}>
                <Table.Th scope="row" style={sticky}>
                  {lineLabel(view, line.kind)}
                  {lineRetired(view, line.kind) && <Text span size="xs" c="dimmed"> (retired)</Text>}
                </Table.Th>
                {table.columns.map((c) => {
                  const cell = c.cells[line.kind];
                  const marked = c.errors[line.kind];
                  return (
                    <Table.Td key={c.entryIds.join("-")} data-testid={`cell-${line.kind}`}>
                      {cell ? (
                        <Group gap={4} wrap="nowrap">
                          <Button size="compact-xs" variant="subtle" color="gray" fw={cell.level === "usual" ? 400 : 700}
                            onClick={() => setOpen({ kind: line.kind, cell })}
                            aria-label={`${lineLabel(view, line.kind)} ${cellText(cell, view)} on ${formatDay(cell.reading.takenAt)}: its history`}>
                            {cellText(cell, view) || "—"}
                          </Button>
                          {cell.corrected.length > 0 && <Badge size="xs" color="gray" variant="outline">Corrected</Badge>}
                        </Group>
                      ) : marked ? (
                        // Nothing counts on this line in this column, and a clinician said why: the
                        // cell is empty and still opens what was marked (S74 test report 1, F-1).
                        <Button size="compact-xs" variant="subtle" color="gray" onClick={() => setOpen({ kind: line.kind, errors: marked, at: c.at })}
                          aria-label={`${lineLabel(view, line.kind)} entered in error on ${formatDay(c.at)}: its history`}>
                          —
                        </Button>
                      ) : (
                        <Text size="sm" c="dimmed">—</Text>
                      )}
                    </Table.Td>
                  );
                })}
                <Table.Td data-testid={`change-${line.kind}`}>
                  <Text size="sm">{changeText(view, line.kind, table.change[line.kind])}</Text>
                </Table.Td>
              </Table.Tr>
            ))}
          </Table.Tbody>
        </Table>
      </div>
      {unmarked.length > 0 && (
        <Text size="xs" c="dimmed" data-testid="unmarked-lines">
          {unmarked.join(", ")} {unmarked.length === 1 ? "has" : "have"} a different usual range for men and women, so no value on{" "}
          {unmarked.length === 1 ? "it is" : "them is"} marked High or Low for this patient.
        </Text>
      )}
      {hidden > 0 && (
        <Group>
          <Button size="xs" variant="subtle" onClick={() => setAll(!all)} aria-expanded={all}>
            {all ? "Hide the lines with no values" : `Show all lines (${hidden} with no values)`}
          </Button>
        </Group>
      )}
    </>
  );
}

/** OBS-03's warning: outside the usual range, the entry can still be saved. */
function SaveAnyway({ warnings, saving, onSave, onChange }: { warnings: string[]; saving: boolean; onSave: () => void; onChange: () => void }) {
  return (
    <Alert color="yellow" data-testid="observation-warning">
      {warnings.map((w) => <Text key={w} size="sm">{w}</Text>)}
      <Text size="sm" mt={4}>Save it anyway?</Text>
      <Group gap="xs" mt="xs">
        <Button size="xs" color="yellow" loading={saving} onClick={onSave}>Save anyway</Button>
        <Button size="xs" variant="default" onClick={onChange}>Change it</Button>
      </Group>
    </Alert>
  );
}

/**
 * One line's boxes in the form: a number (one box per measure, two for a blood pressure), a text
 * box, a menu of choices, Yes and No with neither picked, or a date box (S74). Every control carries
 * its own label, so it reads on its own to a screen reader (S67).
 */
function LineBoxes({ view, kind, inputs, setInputs }: {
  view: ObservationsView; kind: string; inputs: EntryInputs; setInputs: (v: EntryInputs) => void;
}) {
  const k = kindOf(view, kind);
  if (!k) return null;
  const label = lineLabel(view, kind);
  const pick = (choice: string) => setInputs({ ...inputs, choices: { ...inputs.choices, [kind]: choice } });
  if (k.type === "text") {
    return (
      <Textarea label={k.trust ? label : `${k.label} note`} autosize minRows={2} w={320} value={inputs.notes[kind] ?? ""}
        onChange={(e) => setInputs({ ...inputs, notes: { ...inputs.notes, [kind]: e.currentTarget.value } })} />
    );
  }
  if (k.type === "choice") {
    return (
      <NativeSelect label={label} w={220} value={inputs.choices[kind] ?? ""} onChange={(e) => pick(e.currentTarget.value)}
        data={[{ value: "", label: "—" }, ...(k.options ?? []).map((o) => ({ value: o.id, label: o.label }))]} />
    );
  }
  if (k.type === "yesno") {
    const chosen = inputs.choices[kind] ?? "";
    return (
      <Stack gap={4}>
        <Text size="sm" fw={500} id={`yn-${kind}`}>{label}</Text>
        <Group gap={4} role="group" aria-labelledby={`yn-${kind}`}>
          {(k.options ?? []).map((o) => (
            // Neither is picked to start with; pressing the one chosen again takes it back off.
            <Button key={o.id} size="xs" variant={chosen === o.id ? "filled" : "default"} aria-pressed={chosen === o.id}
              onClick={() => pick(chosen === o.id ? "" : o.id)}>{o.label}</Button>
          ))}
        </Group>
      </Stack>
    );
  }
  if (k.type === "date") {
    return (
      <TextInput label={label} type="date" w={190} value={inputs.dates[kind] ?? ""}
        onChange={(e) => setInputs({ ...inputs, dates: { ...inputs.dates, [kind]: e.currentTarget.value } })} />
    );
  }
  return (
    <>
      {k.measures.map((m, i) => {
        const def = view.measures.find((x) => x.key === m);
        const label = k.measures.length === 1 ? lineLabel(view, kind) : `${def?.label ?? m} (${unitOf(m, def?.unit ?? "")})`;
        return (
          <TextInput key={m} label={label} inputMode="decimal" w={170} value={inputs.values[kind]?.[i] ?? ""}
            onChange={(e) => {
              const next = [...(inputs.values[kind] ?? [])];
              next[i] = e.currentTarget.value;
              setInputs({ ...inputs, values: { ...inputs.values, [kind]: next } });
            }} />
        );
      })}
    </>
  );
}

/** One form per box: the date and time, and every line (S73). */
function AddEntry({ path, view, box, sex, onDone, onSaved }: {
  path: string; view: ObservationsView; box: Box; sex: string; onDone: () => void; onSaved: () => void;
}) {
  const [inputs, setInputs] = useState<EntryInputs>(emptyEntry);
  const [when, setWhen] = useState(() => toLocalInput(new Date()));
  const [whenTouched, setWhenTouched] = useState(false); // untouched: the time of Save (S46 test report 1)
  const [warnings, setWarnings] = useState<string[]>([]);
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);
  const change = (v: EntryInputs) => {
    setInputs(v);
    setWarnings([]);
  };
  const save = async (ev?: FormEvent, anyway = false) => {
    ev?.preventDefault();
    if (saving) return; // a second press while it saves does nothing
    const req = entryRequest(view, box.key, inputs, measuredAt(whenTouched, when, new Date()));
    if ("error" in req) {
      setError(req.error);
      return;
    }
    const soft = entryWarnings(view, box.key, inputs, sex);
    if (soft.length > 0 && !anyway) {
      setWarnings(soft); // OBS-03: a warning only; Save anyway sends it
      setError("");
      return;
    }
    setSaving(true);
    try {
      await api(`${path}/observations`, { method: "POST", body: JSON.stringify(req.body) });
      onSaved();
      onDone();
    } catch (err) {
      setError((err as Error).message); // what was typed stays
      setWarnings([]);
    } finally {
      setSaving(false);
    }
  };
  return (
    <Card withBorder component="form" onSubmit={save} noValidate bg="gray.0" data-testid="observation-add">
      <Stack gap="sm">
        <Text size="sm" fw={600}>Add an entry to {box.label}</Text>
        <Group align="flex-end">
          <TextInput label="Measured at" type="datetime-local" value={when} w={220}
            description={whenTouched ? undefined : "The time you save it, unless you change it."}
            onChange={(e) => { setWhen(e.currentTarget.value); setWhenTouched(true); }} />
        </Group>
        <Group align="flex-end" gap="sm">
          {formLines(view, box).map((kind) => <LineBoxes key={kind} view={view} kind={kind} inputs={inputs} setInputs={change} />)}
        </Group>
        <Text size="xs" c="dimmed">Fill in the lines you have. A line left empty isn&apos;t saved.</Text>
        {warnings.length > 0 && (
          <SaveAnyway warnings={warnings} saving={saving} onSave={() => save(undefined, true)} onChange={() => setWarnings([])} />
        )}
        {error && <Text size="sm" c="red" role="alert">{error}</Text>}
        {warnings.length === 0 && (
          <Group gap="xs">
            <Button type="submit" loading={saving}>Save entry</Button>
            <Button variant="default" onClick={onDone}>Back</Button>
          </Group>
        )}
      </Stack>
    </Card>
  );
}

/**
 * A panel that opens under the table takes the focus, so a keyboard or screen-reader user lands on
 * it rather than carrying on through the table (S67's rule for a form that opens in the page).
 */
function useOpened() {
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => ref.current?.focus(), []);
  return ref;
}

/** One value's history, with Correct and Entered in error. */
function ValueHistory({ value, view, path, readOnly, onChanged, onClose, sex }: {
  value: { kind: string; cell: RecordCell }; view: ObservationsView; path: string; readOnly: boolean;
  onChanged: () => void; onClose: () => void; sex: string;
}) {
  const r = value.cell.reading;
  const opened = useOpened();
  const [form, setForm] = useState<"" | "correct" | "error">("");
  const [inputs, setInputs] = useState<EntryInputs>(emptyEntry);
  const [reason, setReason] = useState("");
  const [warning, setWarning] = useState("");
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);
  const label = lineLabel(view, value.kind);
  const start = (what: "correct" | "error") => {
    setForm(what);
    setInputs(emptyEntry());
    setReason("");
    setWarning("");
    setError("");
  };
  const send = async (ev?: FormEvent, anyway = false) => {
    ev?.preventDefault();
    if (saving) return;
    let url: string;
    let body: unknown;
    if (form === "correct") {
      const req = correctionRequest(view, r.kind, inputs, reason);
      if ("error" in req) return setError(req.error);
      const soft = warningText(view, r.kind, (inputs.values[r.kind] ?? []).map(parseNumber), sex);
      if (soft && !anyway) {
        setWarning(soft);
        setError("");
        return;
      }
      url = `${path}/observations/${r.id}/correct`;
      body = req.body;
    } else {
      if (!reason.trim()) return setError("Say why the reading was entered in error.");
      url = `${path}/observations/${r.id}/entered-in-error`;
      body = { reason: reason.trim() };
    }
    setSaving(true);
    try {
      await api(url, { method: "POST", body: JSON.stringify(body) });
      onChanged();
      onClose();
    } catch (err) {
      setError((err as Error).message);
      setWarning("");
      if (err instanceof ApiError && err.status === 409) onChanged(); // another tab got there first
    } finally {
      setSaving(false);
    }
  };
  return (
    <Card withBorder bg="gray.0" data-testid="value-history" ref={opened} tabIndex={-1}>
      <Stack gap="xs">
        <Group justify="space-between">
          <Text size="sm" fw={600}>{label}: {valueText(r, view)}</Text>
          <Button size="xs" variant="default" onClick={onClose}>Close</Button>
        </Group>
        <Text size="xs" c="dimmed">{historyLine(r)}</Text>
        {value.cell.corrected.map((was) => (
          <div key={was.id}>
            <Text size="xs" c="dimmed" td="line-through">{label}: {valueText(was, view)}</Text>
            <Text size="xs" c="dimmed">{historyLine(was)}</Text>
          </div>
        ))}
        {!readOnly && !form && (
          <Group gap={4}>
            <Button size="xs" variant="subtle" color="gray" onClick={() => start("correct")}>Correct</Button>
            <Button size="xs" variant="subtle" color="gray" onClick={() => start("error")}>Entered in error</Button>
          </Group>
        )}
        {form && (
          <Card withBorder component="form" onSubmit={send} noValidate bg="white"
            data-testid={form === "correct" ? "observation-correct" : "observation-error-form"}>
            <Stack gap="sm">
              {form === "correct" && (
                <Group align="flex-end">
                  <LineBoxes view={view} kind={r.kind} inputs={inputs} setInputs={(v) => { setInputs(v); setWarning(""); }} />
                </Group>
              )}
              <TextInput label={form === "correct" ? "Why is it corrected?" : "Why was it entered in error?"} maxLength={1000}
                value={reason} onChange={(e) => setReason(e.currentTarget.value)} autoFocus />
              {form === "correct" && <Text size="xs" c="dimmed">The value keeps its time and its column. The old value stays in the history.</Text>}
              {warning && <SaveAnyway warnings={[warning]} saving={saving} onSave={() => send(undefined, true)} onChange={() => setWarning("")} />}
              {error && <Text size="sm" c="red" role="alert">{error}</Text>}
              {!warning && (
                <Group gap="xs">
                  <Button type="submit" color={form === "error" ? "red" : undefined} variant={form === "error" ? "light" : "filled"} loading={saving}>
                    {form === "correct" ? "Save correction" : "Mark entered in error"}
                  </Button>
                  <Button variant="default" onClick={() => setForm("")}>Back</Button>
                </Group>
              )}
            </Stack>
          </Card>
        )}
      </Stack>
    </Card>
  );
}

/**
 * What can be done with the entries a column holds (S73). A column holds more than one entry where
 * they share a day and no line repeats, so the panel names each entry with its own values and marks
 * each on its own: "the entry" took only the first away and left the rest under the same heading,
 * with no way to reach them (S73 verification 1, F-1). Each marking is one reason, one request,
 * every value of that entry that still counts.
 */
function EntryActions({ entryIds, table, view, path, readOnly, onChanged, onClose }: {
  entryIds: string[]; table: RecordTable; view: ObservationsView; path: string; readOnly: boolean; onChanged: () => void; onClose: () => void;
}) {
  // Found by any of the ids the … was pressed on: marking one entry of a column leaves the rest
  // where they were, so the panel stays open on them until nothing of the column is left.
  const column = table.columns.find((c) => c.entryIds.some((id) => entryIds.includes(id)));
  const opened = useOpened();
  const [chosen, setChosen] = useState("");
  if (!column) return null;
  const entries = columnEntries(table, column, view);
  const when = columnHeading(column, formatDay, formatDateTime);
  const names = entryActionNames(entries, formatDateTime);
  return (
    <Card withBorder bg="gray.0" data-testid="entry-actions" ref={opened} tabIndex={-1}>
      <Stack gap="xs">
        <Group justify="space-between">
          <Text size="sm" fw={600}>{entryActionsTitle(entries.length, when)}</Text>
          <Button size="xs" variant="default" onClick={onClose}>Close</Button>
        </Group>
        {readOnly ? (
          <Text size="xs" c="dimmed">This episode&apos;s records can be read, not changed.</Text>
        ) : (
          <>
            <Text size="xs" c="dimmed">{entryActionsNote(entries.length)}</Text>
            {entries.length > 1 && (
              <Text size="xs" c="dimmed" data-testid="entry-count">
                {entryCountNote(entries.map((e) => formatDateTime(e.at)))}
              </Text>
            )}
            {entries.map((e, i) => (
              // One entry: its reason box is open from the start, as it always was. Several: the
              // clinician picks the one they mean first, so nothing is taken away unseen.
              <EntryAction key={e.entryId} entry={e} several={entries.length > 1} name={names[i]} path={path} chosen={entries.length === 1 || chosen === e.entryId}
                onChoose={() => setChosen(e.entryId)} onChanged={onChanged} onDone={() => setChosen("")} />
            ))}
          </>
        )}
      </Stack>
    </Card>
  );
}

/** One entry of the column: what it holds, and the reason for marking it entered in error. */
function EntryAction({ entry, several, name, path, chosen, onChoose, onChanged, onDone }: {
  entry: ColumnEntry; several: boolean; name?: string; path: string; chosen: boolean; onChoose: () => void; onChanged: () => void; onDone: () => void;
}) {
  const [reason, setReason] = useState("");
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);
  const send = async (ev?: FormEvent) => {
    ev?.preventDefault();
    if (saving || !reason.trim()) {
      if (!saving) setError("Say why the entry was entered in error.");
      return;
    }
    setSaving(true);
    try {
      await api(`${path}/observations/entries/${entry.entryId}/entered-in-error`, { method: "POST", body: JSON.stringify({ reason: reason.trim() }) });
      setReason("");
      setError("");
      onDone();
      onChanged();
    } catch (err) {
      setError((err as Error).message);
      if (err instanceof ApiError && err.status === 409) onChanged();
    } finally {
      setSaving(false);
    }
  };
  return (
    <Card withBorder bg="white" data-testid="column-entry">
      <Stack gap={4}>
        <Text size="xs" fw={600}>Measured {formatDateTime(entry.at)}</Text>
        {entry.values.map((v) => <Text key={v} size="xs" c="dimmed">{v}</Text>)}
        {chosen ? (
          <form onSubmit={send} noValidate>
            <Stack gap="sm" mt={4}>
              <TextInput label="Why was the entry entered in error?" maxLength={1000} value={reason}
                onChange={(e) => setReason(e.currentTarget.value)} autoFocus />
              {error && <Text size="sm" c="red" role="alert">{error}</Text>}
              <Group gap="xs">
                <Button type="submit" color="red" variant="light" loading={saving} aria-label={name}>Mark the entry entered in error</Button>
                {several && <Button variant="default" onClick={onDone}>Back</Button>}
              </Group>
            </Stack>
          </form>
        ) : (
          <Group gap="xs" mt={4}>
            <Button size="xs" variant="subtle" color="gray" onClick={onChoose} aria-label={name}>Mark the entry entered in error</Button>
          </Group>
        )}
      </Stack>
    </Card>
  );
}

/**
 * One line's values a clinician marked entered in error, where the entry's other lines still count
 * (S74 test report 1, F-1). Read only: nothing can be done with a value already marked, and a
 * correction of it belongs to the value that counts, which this column has none of.
 */
function InErrorValues({ kind, readings, view, onClose }: {
  kind: string; readings: Reading[]; view: ObservationsView; onClose: () => void;
}) {
  const opened = useOpened();
  const label = lineLabel(view, kind);
  return (
    <Card withBorder bg="gray.0" data-testid="value-in-error" ref={opened} tabIndex={-1}>
      <Stack gap="xs">
        <Group justify="space-between">
          <Text size="sm" fw={600}>{label}: entered in error</Text>
          <Button size="xs" variant="default" onClick={onClose}>Close</Button>
        </Group>
        {readings.map((r) => (
          <div key={r.id}>
            <Text size="xs" c="dimmed" td="line-through">{label}: {valueText(r, view)}</Text>
            <Text size="xs" c="dimmed">{historyLine(r)}</Text>
            {r.errorAt && <Text size="xs" c="dimmed" data-testid="observation-error">{errorLine(r)}</Text>}
          </div>
        ))}
      </Stack>
    </Card>
  );
}

/** The entries whose every value is entered in error: out of the table, kept here. */
function InErrorEntries({ table, view }: { table: RecordTable; view: ObservationsView }) {
  const [open, setOpen] = useState(false);
  if (table.inError.length === 0) return null;
  return (
    <Stack gap={4}>
      <Group>
        <Button size="xs" variant="subtle" color="gray" onClick={() => setOpen(!open)} aria-expanded={open} data-testid="in-error-entries">
          {open ? "Hide" : "Show"} {table.inError.length} {table.inError.length === 1 ? "entry" : "entries"} entered in error
        </Button>
      </Group>
      {open && table.inError.map((e) => (
        <div key={e.entryId}>
          <Text size="xs" fw={600} c="dimmed">{formatDateTime(e.at)}</Text>
          {e.readings.map((r) => (
            <div key={r.id}>
              <Text size="xs" c="dimmed" td="line-through">{lineLabel(view, r.kind)}: {valueText(r, view)}</Text>
              {r.errorAt && <Text size="xs" c="dimmed" data-testid="observation-error">{errorLine(r)}</Text>}
            </div>
          ))}
        </div>
      ))}
    </Stack>
  );
}

/**
 * The POA Summary's Clinical records: each box's last entries, read only. The same tables a
 * document shows, so the Summary and the paper say the same thing.
 */
export function RecordsSummary({ view, sex }: { view: ObservationsView; sex: string }) {
  // Preopsis's boxes always; a trust's own only where "Show on the POA Summary" is on (S74).
  const onSummary = new Set(view.boxes.filter((b) => b.onSummary).map((b) => b.key));
  const tables = recordDocTables(view, sex, formatDay, formatDateTime, DOC_COLUMNS)
    .filter((t) => t.rows.length > 0 && onSummary.has(t.key));
  if (tables.length === 0) return <Text size="sm" c="dimmed">No clinical records entered.</Text>;
  return (
    <Stack gap="md">
      {tables.map((t) => (
        <Stack key={t.key} gap={4} data-testid={`poa-box-${t.key}`}>
          <Text fw={600}>{t.name}</Text>
          <Table withTableBorder withColumnBorders striped>
            <Table.Thead>
              <Table.Tr>{t.columns.map((c) => <Table.Th key={c} scope="col">{c}</Table.Th>)}</Table.Tr>
            </Table.Thead>
            <Table.Tbody>
              {t.rows.map((row) => (
                <Table.Tr key={row[0]}>
                  <Table.Th scope="row">{row[0]}</Table.Th>
                  {row.slice(1).map((cell, i) => <Table.Td key={t.columns[i + 1]}>{cell}</Table.Td>)}
                </Table.Tr>
              ))}
            </Table.Tbody>
          </Table>
        </Stack>
      ))}
    </Stack>
  );
}
