// The trust's settings (plan C1, S10; ORG-04), for its whole-trust admins only; the API
// (/api/o/{trust}/settings) refuses everyone else. Pick "the whole trust" to set the defaults every
// hospital follows, or a hospital to give it its own values where a hospital may override.
// Trust-only settings and the opt-ins (set by Preopsis's platform admin, PRM-08) are shown, not edited.
//
// Every setting's label, group, kind and limits come from the API (Go's settings.Defs), so this
// page draws one field per kind and has no list of settings of its own.
import { useCallback, useEffect, useState } from "react";
import { Link } from "react-router";
import {
  Alert, Anchor, Badge, Button, Checkbox, Group, NumberInput, Paper, Select, Stack, Switch, Text, TextInput, Textarea, Title,
} from "@mantine/core";
import { PROMS_MEASURES } from "@poised/clinical";
import { api } from "@/lib/api";
import { isStale, SaveError } from "@/features/episodes/StatusControl";
import { canEdit, canManageSettings, useHospital } from "@/lib/auth";
import type { SettingDef } from "@/features/admin/types";
import { documentChoices, documentName, type DocumentTemplateChoice } from "./documentChoices";
import { limitsOf, rangesDraft, rangesForSave, sameRanges, withLimit, type Limit, type RangesValue } from "./obsRanges";
import { isPlatformThresholds, sameThresholds, thresholdsDraft, thresholdsForSave, withThreshold, type ThresholdsValue } from "./promsThresholds";

type Values = Record<string, unknown>;
type HospitalSettings = { id: string; name: string; status: "active" | "suspended"; values: Values; effective: Values };
/** GET /api/o/{trust}/settings (Go: settingsView in internal/httpapi/trust_settings.go). */
type View = {
  defs: SettingDef[];
  trust: Values; // set for the trust
  effective: Values; // the trust's, with Preopsis's defaults
  hospitals: HospitalSettings[];
  questionnaires: { id: string; name: string }[];
  /** The default document's choices (S55): active templates, Preopsis's and the trust's. */
  documentTemplates: DocumentTemplateChoice[];
};

/** What a field offers to choose from: the trust's questionnaires, and the templates the trust's or one hospital's default may name. */
type Choices = { questionnaires: View["questionnaires"]; documents: DocumentTemplateChoice[]; hospitalId: string | null };

const TRUST = "trust";
const NOTHING = "Nothing has changed.";

export function SettingsPage() {
  const { trust } = useHospital();
  const allowed = canManageSettings(trust);
  const path = `/o/${trust.id}/settings`;
  const [view, setView] = useState<View | null>(null);
  const [scope, setScope] = useState(TRUST);
  const [saved, setSaved] = useState(0); // bumped after a save, so the form starts from what was saved
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");

  const load = useCallback(() => {
    api<View>(path).then(setView).catch((e: Error) => setError(e.message));
  }, [path]);
  // After a stale refusal (a table setting someone else changed): read the settings again and
  // start the form afresh from them, so Reload does what the refusal asks for (S59 report 1, F-1).
  const reload = useCallback(() => {
    setNotice("");
    api<View>(path).then((v) => {
      setView(v);
      setSaved((n) => n + 1);
    }).catch((e: Error) => setError(e.message));
  }, [path]);
  useEffect(() => {
    if (allowed) load();
  }, [allowed, load]);

  if (!allowed) return <Alert color="red" title="Only the trust's admins can change its settings" />;
  if (!view) return error ? <Alert color="red">{error}</Alert> : null;
  const hospital = view.hospitals.find((h) => h.id === scope);

  return (
    <Stack maw={900}>
      <div>
        <Title order={3}>Settings</Title>
        <Text size="sm" c="dimmed">
          {trust.name}'s settings. Every hospital follows the trust's, except where you give a hospital its own.
        </Text>
      </div>
      <Select label="Settings for" allowDeselect={false} w={360} value={scope}
        onChange={(v) => {
          setScope(v ?? TRUST);
          setNotice("");
        }}
        data={[
          { value: TRUST, label: "The whole trust (every hospital's default)" },
          ...view.hospitals.map((h) => ({ value: h.id, label: h.status === "suspended" ? `${h.name} (suspended)` : h.name })),
        ]} />
      <SettingsForm key={`${scope}:${saved}`} view={view} hospital={hospital} path={path} notice={notice} setNotice={setNotice} onReload={reload}
        onSaved={(v) => {
          setView(v);
          setSaved((n) => n + 1);
          setNotice(`${hospital ? hospital.name : trust.name}'s settings were saved.`);
        }} />
    </Stack>
  );
}

/** One setting being edited: following the level above, or its own value. */
type Draft = { follow: boolean; value: unknown };

const same = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b);

/** "2, 5" for [2, 5], and back; anything that isn't a list of numbers is sent as typed, for the API to refuse. */
const daysText = (v: unknown) => (Array.isArray(v) ? v.join(", ") : String(v ?? ""));
const parseDays = (s: string): unknown =>
  /^\s*(\d+\s*(,\s*\d+\s*)*)?$/.test(s) ? s.split(",").map((x) => x.trim()).filter(Boolean).map(Number) : s;

/**
 * One level's settings. `notice` (the result of the last Save) is shown beside the Save button, where
 * the user is looking (S10 test report 1, F2); it's kept in SettingsPage because the form starts
 * afresh after each save.
 */
function SettingsForm({ view, hospital, path, notice, setNotice, onReload, onSaved }: {
  view: View; hospital?: HospitalSettings; path: string; notice: string; setNotice: (s: string) => void;
  onReload: () => void; onSaved: (v: View) => void;
}) {
  // What this level has set, what applies here, and what it follows when it sets nothing.
  const own = hospital ? hospital.values : view.trust;
  const effective = hospital ? hospital.effective : view.effective;
  const parent = (d: SettingDef) => (hospital ? view.effective[d.key] : d.default);
  const editable = (d: SettingDef) => !d.optIn && (!hospital || d.level === "hospital");
  const choices: Choices = { questionnaires: view.questionnaires, documents: view.documentTemplates ?? [], hospitalId: hospital?.id ?? null };
  const here = useHospital(); // the link to what's due for deletion (S64), and S65's read-only check
  const { base } = here;

  const [drafts, setDrafts] = useState<Record<string, Draft>>(() =>
    Object.fromEntries(view.defs.map((d) => [d.key, { follow: !(d.key in own), value: initial(d, effective[d.key]) }])),
  );
  const [error, setError] = useState("");
  const [stale, setStale] = useState(false);
  const [saving, setSaving] = useState(false);
  const set = (key: string, d: Partial<Draft>) => setDrafts({ ...drafts, [key]: { ...drafts[key], ...d } });

  const save = async () => {
    setError("");
    setStale(false);
    setNotice("");
    const values: Values = {};
    for (const d of view.defs.filter(editable)) {
      const draft = drafts[d.key];
      const value = d.kind === "dayList" ? parseDays(String(draft.value))
        : d.kind === "obsRanges" ? rangesForSave(draft.value as RangesValue, d.default)
          : d.kind === "promsThresholds" ? thresholdsForSave(draft.value as ThresholdsValue)
            : draft.value;
      const unchanged = d.kind === "obsRanges" ? sameRanges(draft.value as RangesValue, own[d.key], d.default)
        : d.kind === "promsThresholds" ? sameThresholds(draft.value as ThresholdsValue, own[d.key])
          : same(value, own[d.key]);
      if (draft.follow) {
        if (d.key in own) values[d.key] = null; // back to following
      } else if (!(d.key in own) || !unchanged) {
        values[d.key] = value;
      }
    }
    if (Object.keys(values).length === 0) {
      setNotice(NOTHING);
      return;
    }
    setSaving(true);
    try {
      // A table setting as this page loaded it (the observation ranges, the PROMs thresholds): Go
      // refuses the save if someone has changed it since, so one page left open can't put a whole
      // table back as it last read it.
      const loaded = Object.fromEntries(view.defs.filter((d) => isTable(d) && d.key in values).map((d) => [d.key, own[d.key] ?? null]));
      const v = await api<View>(path, { method: "PATCH", body: JSON.stringify({ hospitalId: hospital?.id ?? null, values, loaded }) });
      onSaved(v);
    } catch (e) {
      setError((e as Error).message);
      setStale(isStale(e));
      setSaving(false);
    }
  };

  const groups = [...new Set(view.defs.map((d) => d.group))];
  const followLabel = hospital ? "Use the trust's setting" : "Use Preopsis's default";
  return (
    <Stack>
      {hospital && (
        <Alert color="blue">
          {hospital.name} follows the trust's settings unless you untick "Use the trust's setting" and give it its own.
        </Alert>
      )}
      {groups.map((g) => {
        // At a hospital, trust-only settings are shown too, as "Set for the whole trust" (S10 test report 1, F1).
        const defs = view.defs.filter((d) => d.group === g);
        return (
          <Paper key={g} withBorder p="md" component="section" aria-label={g}>
            <Title order={5} mb="sm">{g}</Title>
            <Stack gap="md">
              {defs.map((d) => (
                <div key={d.key}>
                  {editable(d) ? (
                    <Stack gap={4}>
                      <Field def={d} value={drafts[d.key].follow ? initial(d, parent(d)) : drafts[d.key].value}
                        disabled={drafts[d.key].follow} choices={choices} onChange={(value) => set(d.key, { value })} />
                      <Checkbox size="xs" label={followLabel} aria-label={`${followLabel}: ${d.label}`} checked={drafts[d.key].follow}
                        onChange={(e) => {
                          const follow = e.currentTarget.checked;
                          // Starting its own value from what applies now.
                          set(d.key, { follow, value: follow ? drafts[d.key].value : initial(d, parent(d)) });
                        }} />
                    </Stack>
                  ) : (
                    <ReadOnly def={d} value={effective[d.key]} hospital={!!hospital} choices={choices} />
                  )}
                  {/* S64 (EPI-06): the deletion itself is automatic; this is where an admin sees
                      what is due in the next 90 days and keeps a record past it. */}
                  {d.key === "retentionYears" && (
                    <Anchor component={Link} to={`${base}/retention`} size="sm">See what&apos;s due for deletion</Anchor>
                  )}
                  {/* S74: the trust's own boxes and lines sit beside the ranges of Preopsis's lines. */}
                  {d.key === "observations.ranges" && (
                    <Anchor component={Link} to={`${base}/record-boxes`} size="sm">Clinical record boxes</Anchor>
                  )}
                </div>
              ))}
            </Stack>
          </Paper>
        );
      })}
      {notice && (
        <Alert color={notice === NOTHING ? "blue" : "green"} withCloseButton onClose={() => setNotice("")} role="status">{notice}</Alert>
      )}
      <SaveError error={error} stale={stale} onReload={onReload} />
      {/* S65: Preopsis support reads the settings and saves nothing; the API refuses it too. */}
      {canEdit(here) && (
        <Group justify="flex-end">
          <Button onClick={save} loading={saving}>Save {hospital ? hospital.name : "the trust"}'s settings</Button>
        </Group>
      )}
    </Stack>
  );
}

/**
 * A value as its field holds it: a day list as text, the observation ranges (S46) and the PROMs
 * thresholds (S59) as a full table.
 */
function initial(d: SettingDef, value: unknown): unknown {
  if (d.kind === "dayList") return daysText(value);
  if (d.kind === "obsRanges") return rangesDraft(value, d.default);
  if (d.kind === "promsThresholds") return thresholdsDraft(value);
  return value;
}

/** A setting that is a whole table in one value, so a save must say what the page loaded (Go: Def.Table). */
const isTable = (d: SettingDef) => d.kind === "obsRanges" || d.kind === "promsThresholds";

/** A setting shown but not editable here: an opt-in (Preopsis sets it), or a trust-only one at a hospital. */
function ReadOnly({ def, value, hospital, choices }: { def: SettingDef; value: unknown; hospital: boolean; choices: Choices }) {
  const why = def.optIn ? "Set by Preopsis's platform admin" : hospital ? "Set for the whole trust" : "";
  return (
    <Group justify="space-between" wrap="nowrap" aria-label={def.label}>
      <div>
        <Text size="sm" fw={500}>{def.label}</Text>
        <Text size="xs" c="dimmed">{why}</Text>
      </div>
      <Badge variant="light" color={value === false ? "gray" : "blue"}>{show(def, value, choices)}</Badge>
    </Group>
  );
}

/** A value in words, for read-only settings. */
function show(def: SettingDef, value: unknown, { questionnaires, documents }: Choices): string {
  if (def.kind === "bool") return value ? "On" : "Off";
  if (def.kind === "dayList") return daysText(value) || "None";
  if (def.kind === "questionnaire") return questionnaires.find((q) => q.id === value)?.name ?? "None";
  if (def.kind === "documentTemplate") return documentName(documents, value);
  if (def.kind === "obsRanges") return same(rangesDraft(value, def.default), rangesDraft(def.default, def.default)) ? "Preopsis's defaults" : "The trust's own";
  if (def.kind === "promsThresholds") return isPlatformThresholds(value) ? "Preopsis's figures" : "The trust's own";
  if (def.kind === "team") return def.choices?.find((c) => c.value === value)?.label ?? (String(value ?? "") || "Not set");
  return String(value ?? "") || "Not set";
}

/** The input for one setting, by its kind. */
function Field({ def, value, disabled, choices: { questionnaires, documents, hospitalId }, onChange }: {
  def: SettingDef; value: unknown; disabled: boolean; choices: Choices; onChange: (v: unknown) => void;
}) {
  // A disabled field shows what it follows; "Not set" when that's empty.
  const common = { label: def.label, description: def.help, disabled, placeholder: disabled ? "Not set" : undefined };
  switch (def.kind) {
    case "bool":
      return <Switch {...common} checked={!!value} onChange={(e) => onChange(e.currentTarget.checked)} />;
    case "int":
      // clampBehavior "none": a number out of range stays as typed, and Save shows the API's refusal
      // ("…: enter a whole number from 1 to 365."), rather than quietly saving the nearest allowed
      // one (S22 test report 1, F-1). Every number setting uses this box. Decimals are allowed in the
      // box so "7.5" isn't read as 75 or 7; the API refuses anything but a whole number (test report 2).
      return <NumberInput {...common} w={200} min={def.min} max={def.max} clampBehavior="none" value={value as number}
        onChange={(v) => onChange(typeof v === "number" ? v : v === "" ? "" : Number(v))} />;
    case "dayList":
      return <TextInput {...common} w={300} placeholder={disabled ? "None" : "e.g. 2, 5"} value={String(value ?? "")}
        description={`Days after the invite, separated by commas (up to 5, each ${def.min} to ${def.max}).`}
        onChange={(e) => onChange(e.currentTarget.value)} />;
    case "text":
    case "template":
      return <Textarea {...common} autosize minRows={2} maxRows={8} value={String(value ?? "")} onChange={(e) => onChange(e.currentTarget.value)} />;
    case "obsRanges":
      return <ObsRangesField def={def} value={value as RangesValue} disabled={disabled} onChange={onChange} />;
    case "promsThresholds": // S59 (PRM-05): "much worse than baseline", per instrument
      return <ThresholdsField def={def} value={value as ThresholdsValue} disabled={disabled} onChange={onChange} />;
    case "team": // S59 (answers 2): who a PROMs review task goes to
      return <Select {...common} w={260} allowDeselect={false} data={def.choices ?? []} value={String(value ?? "")}
        onChange={(v) => onChange(v ?? "")} />;
    case "questionnaire": {
      const id = String(value ?? "");
      const data = [{ value: "", label: "None" }, ...questionnaires.map((q) => ({ value: q.id, label: q.name }))];
      if (id && !questionnaires.some((q) => q.id === id)) data.push({ value: id, label: "A questionnaire that's no longer published" });
      return <Select {...common} w={360} searchable nothingFoundMessage="No published questionnaire has that name" allowDeselect={false}
        data={data} value={id} onChange={(v) => onChange(v ?? "")} />;
    }
    case "documentTemplate": // S55: the POA Summary's Print opens it
      return <Select {...common} w={360} searchable nothingFoundMessage="No template has that name" allowDeselect={false}
        data={documentChoices(documents, hospitalId, String(value ?? ""))} value={String(value ?? "")} onChange={(v) => onChange(v ?? "")} />;
    default: // url, email, phone
      return <TextInput {...common} value={String(value ?? "")} onChange={(e) => onChange(e.currentTarget.value)} />;
  }
}

/**
 * The PROMs thresholds (S59 answers 1): a box per instrument, in the library's order, with the
 * figure's own units and where Preopsis's figure comes from. A text box, as the ranges use, so what
 * is typed stays as typed and Go's refusal names the instrument and its limits.
 */
function ThresholdsField({ def, value, disabled, onChange }: { def: SettingDef; value: ThresholdsValue; disabled: boolean; onChange: (v: unknown) => void }) {
  return (
    <Stack gap={6} role="group" aria-label={def.label}>
      <Text size="sm" fw={500}>{def.label}</Text>
      {def.help && <Text size="xs" c="dimmed">{def.help}</Text>}
      {PROMS_MEASURES.map((m) => (
        <Group key={m.instrument} gap="xs" align="flex-start" wrap="wrap">
          <TextInput label={m.name} aria-label={`${m.name}: much worse than baseline`} w={300} size="xs" disabled={disabled}
            inputMode="decimal" value={String(value[m.instrument] ?? "")}
            description={`A fall of this much or more in the ${m.label.toLowerCase()}, from ${m.min} to ${m.max}. Preopsis's figure is ${m.default}.`}
            onChange={(e) => onChange(withThreshold(value, m.instrument, e.currentTarget.value))} />
        </Group>
      ))}
    </Stack>
  );
}

const LIMIT_LABELS: Record<Limit, string> = {
  softMin: "Usual from", softMax: "Usual to", hardMin: "Refused below", hardMax: "Refused above",
  // S73 answers 2: a line whose usual range differs by sex has one for men and one for women.
  maleMin: "Men: usual from", maleMax: "Men: usual to", femaleMin: "Women: usual from", femaleMax: "Women: usual to",
};

/** The observation ranges (S46 answers 1): each measure's usual range and hard limits, in its stored unit. */
function ObsRangesField({ def, value, disabled, onChange }: { def: SettingDef; value: RangesValue; disabled: boolean; onChange: (v: unknown) => void }) {
  return (
    <Stack gap={6} role="group" aria-label={def.label}>
      <Text size="sm" fw={500}>{def.label}</Text>
      {def.help && <Text size="xs" c="dimmed">{def.help}</Text>}
      {(def.measures ?? []).map((m) => (
        <Group key={m.key} gap="xs" align="flex-end" wrap="wrap">
          <Text size="sm" w={170} pb={8}>{m.label} ({m.unit})</Text>
          {limitsOf(m.bySex).map((l) => (
            // A text box, not NumberInput: it keeps exactly what's typed, a minus sign included (F-3), and Go refuses
            // what it must ("a limit can't be below 0").
            <TextInput key={l} label={LIMIT_LABELS[l]} aria-label={`${m.label}: ${LIMIT_LABELS[l]}`} w={120} size="xs" disabled={disabled}
              inputMode="decimal" value={String(value[m.key]?.[l] ?? "")}
              onChange={(e) => onChange(withLimit(value, m.key, l, e.currentTarget.value))} />
          ))}
        </Group>
      ))}
    </Stack>
  );
}
