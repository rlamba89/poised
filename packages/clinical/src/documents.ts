// Document templates (plan C9, session S54; DOC-01, DOC-03): a template is an ordered list of
// blocks from a fixed list, each with its own options. This file holds the list, the shape check
// (the same rules Go applies from internal/document/list.json, which scripts/documents.mjs writes
// from here) and documentBlocks: what each block shows for one episode. No React and no SurveyJS:
// the caller hands over what the POA Summary already worked out (poa.ts's sets, the observations'
// and assessments' lines…), with dates already formatted.
import type { PoaSet } from "./poa";

export type BlockKind =
  | "header" | "patientDetails" | "statusAsa" | "observations" | "assessments" | "tasks" | "generalNotes" | "questionSet" | "corrections"
  | "files" | "proms";

/** A block as a template stores it: its kind, then its options by name. */
export type TemplateBlock = { kind: BlockKind } & Record<string, unknown>;

type Choice = { value: string; label: string };
/**
 * One option of a block:
 * - list: several of `values` (at least one, none twice); left out means `whenMissing`, or all of them;
 * - choice: one of `values`; left out means `default`;
 * - text: free text up to `max` characters; left out means "".
 */
export type OptionSpec =
  | { type: "list"; label: string; values: Choice[]; whenMissing?: string[] }
  | { type: "choice"; label: string; values: Choice[]; default: string }
  | { type: "text"; label: string; max: number; help: string };

export type BlockDef = { kind: BlockKind; label: string; description: string; options: Record<string, OptionSpec> };

/** The patient details a template may show, in the order they're shown. `nationalId`'s label comes from the country's config. */
export const DETAIL_FIELDS = [
  { key: "name", label: "Patient name" },
  { key: "hospitalNumber", label: "Hospital number" },
  { key: "nationalId", label: "National identifier" },
  { key: "dateOfBirth", label: "Date of birth" },
  { key: "age", label: "Age" },
  { key: "mobile", label: "Mobile" },
  { key: "consultant", label: "Consultant" },
  { key: "procedure", label: "Procedure" },
  { key: "plannedDate", label: "Planned procedure date" },
  { key: "poaDate", label: "POA appointment date" },
  { key: "anaesthetic", label: "Anaesthetic" },
  { key: "reportedBmi", label: "Patient reported BMI" },
] as const;
export type DetailField = (typeof DETAIL_FIELDS)[number]["key"];

/**
 * Preopsis's clinical record boxes, which every document may show (S73). A trust's own boxes (S74)
 * are added to this list by whatever is editing or checking the template: they come from the trust,
 * so the editor passes them in (`extraBoxes`), and Go does the same (internal/document's CheckWith).
 */
export const RECORD_BOXES: Choice[] = [
  { value: "vitals", label: "Vital signs" },
  { value: "bloods", label: "Blood results" },
];

/** The Clinical records block, and the option whose values a trust's own boxes join. */
export const RECORDS_BLOCK = "observations";
export const RECORD_BOXES_OPTION = "boxes";

/** How many entries of a box a document shows: the last three columns, which fit on paper (S73). */
export const DOC_COLUMNS = 3;

/** Which answers a Question Set block shows (S54 answers 3). */
export const ANSWER_CHOICES: Choice[] = [
  { value: "validated", label: "Validated answers" },
  { value: "patient", label: "The patient's answers" },
  { value: "both", label: "Both" },
];

export const MAX_BLOCKS = 40;
export const MAX_SET_NAME = 200;

/** DOC-01's fixed list, in the order the editor offers it. */
export const DOCUMENT_BLOCKS: BlockDef[] = [
  { kind: "header", label: "Header", description: "The hospital's name and the template's name.", options: {} },
  {
    kind: "patientDetails", label: "Patient details", description: "The patient and the episode: the fields you choose.",
    options: { fields: { type: "list", label: "Fields", values: DETAIL_FIELDS.map((f) => ({ value: f.key, label: f.label })) } },
  },
  { kind: "statusAsa", label: "Status and ASA", description: "The episode's status, the suggested ASA and the nurse's and anaesthetist's grades.", options: {} },
  {
    // S73: a block saved before clinical records has no "boxes", and shows Vital signs only, as it did.
    kind: "observations", label: "Clinical records",
    description: `Each box you choose as a table: its last ${DOC_COLUMNS} entries with their dates, High or Low, and the hospital BMI.`,
    options: { boxes: { type: "list", label: "Boxes", values: RECORD_BOXES, whenMissing: ["vitals"] } },
  },
  { kind: "assessments", label: "Assessments and scores", description: "Each assessment's result, as confirmed.", options: {} },
  { kind: "tasks", label: "Tasks", description: "The episode's tasks, open ones first.", options: {} },
  { kind: "generalNotes", label: "General notes", description: "The episode's history and clinicians' comments.", options: {} },
  {
    kind: "questionSet", label: "Question Set summary", description: "What the answers to the health questionnaire produce: every Question Set, or one you name.",
    options: {
      answers: { type: "choice", label: "Answers", values: ANSWER_CHOICES, default: "validated" },
      set: { type: "text", label: "Question Set", max: MAX_SET_NAME, help: "Leave empty for every Question Set, or type one's name, for example “Your heart”." },
    },
  },
  { kind: "corrections", label: "Corrections", description: "Every answer a clinician changed: what the patient said, and the answer now.", options: {} },
  { kind: "files", label: "Files list", description: "The episode's files, by name.", options: {} },
  // S59 (PRM-05, answers 5): not in Preopsis's templates, which are pre-operative; a letter written
  // after the operation (a GP letter of its own) is where the results belong.
  { kind: "proms", label: "PROMs", description: "Each PROMs questionnaire's score at every time point, and the change from baseline.", options: {} },
];

export const blockDef = (kind: string): BlockDef | undefined => DOCUMENT_BLOCKS.find((b) => b.kind === kind);

/**
 * A list option's values: what the template stored, else what the option says it means left out
 * (every value, or, for the clinical records' boxes, Vital signs only, so a template saved before
 * S73 keeps showing what it did). The editor and the document read it the same way.
 */
export const listValues = (spec: Extract<OptionSpec, { type: "list" }>, value: unknown): string[] =>
  (Array.isArray(value) ? (value as string[]) : (spec.whenMissing ?? spec.values.map((v) => v.value)));

/** The same, for a block's option by name. */
export function listOption(kind: string, name: string, value: unknown): string[] {
  const o = blockDef(kind)?.options[name];
  return !o || o.type !== "list" ? [] : listValues(o, value);
}

/** A block as the editor adds it: every option at its default, written out. */
export function newBlock(kind: BlockKind): TemplateBlock {
  const block: TemplateBlock = { kind };
  for (const [name, o] of Object.entries(blockDef(kind)?.options ?? {})) {
    block[name] = o.type === "list" ? o.values.map((v) => v.value) : o.type === "choice" ? o.default : "";
  }
  return block;
}

/** The list as Go checks it (internal/document/list.json): the kinds, their options and each option's allowed values. */
export function goBlockList() {
  return {
    maxBlocks: MAX_BLOCKS,
    blocks: DOCUMENT_BLOCKS.map((b) => ({
      kind: b.kind,
      label: b.label,
      options: Object.fromEntries(Object.entries(b.options).map(([name, o]) => [
        name,
        o.type === "text" ? { type: o.type, label: o.label, max: o.max } : { type: o.type, label: o.label, values: o.values.map((v) => v.value) },
      ])),
    })),
  };
}

/**
 * What's wrong with a template's blocks, in plain words; none if it can be saved. Go applies the
 * same rules (internal/document; the shared cases are its testdata/cases.json). `extraBoxes` are the
 * trust's own clinical record boxes this template may name (S74).
 */
export function checkTemplate(blocks: unknown, extraBoxes: Choice[] = []): string[] {
  if (!Array.isArray(blocks)) return ["The template's blocks couldn't be read."];
  if (blocks.length === 0) return ["Add at least one block."];
  if (blocks.length > MAX_BLOCKS) return [`A template holds ${MAX_BLOCKS} blocks at most.`];
  const out: string[] = [];
  blocks.forEach((b, i) => {
    const n = `Block ${i + 1}`;
    if (!b || typeof b !== "object" || Array.isArray(b)) return void out.push(`${n} couldn't be read.`);
    const kind = (b as Record<string, unknown>).kind;
    const def = typeof kind === "string" ? blockDef(kind) : undefined;
    if (!def) return void out.push(`${n}: “${typeof kind === "string" ? kind : ""}” isn't a block a document can hold.`);
    const at = `${n} (${def.label})`;
    for (const [name, value] of Object.entries(b as Record<string, unknown>)) {
      if (name === "kind") continue;
      const o = optionOf(def, name, extraBoxes);
      if (!o) out.push(`${at}: “${name}” isn't one of its options.`);
      else out.push(...optionProblems(o, value).map((p) => `${at}: ${p}`));
    }
  });
  return out;
}

/** One option of a block, with the trust's own boxes added to the Clinical records block's (S74). */
function optionOf(def: BlockDef, name: string, extraBoxes: Choice[]): OptionSpec | undefined {
  const o = def.options[name];
  if (!o || o.type !== "list" || def.kind !== RECORDS_BLOCK || name !== RECORD_BOXES_OPTION) return o;
  return { ...o, values: [...o.values, ...extraBoxes] };
}

function optionProblems(o: OptionSpec, value: unknown): string[] {
  const unreadable = [`“${o.label}” couldn't be read.`];
  if (o.type === "text") {
    if (typeof value !== "string") return unreadable;
    return [...value].length > o.max ? [`“${o.label}” is too long (${o.max} characters at most).`] : [];
  }
  const allowed = new Set(o.values.map((v) => v.value));
  if (o.type === "choice") {
    if (typeof value !== "string") return unreadable;
    return allowed.has(value) ? [] : [`“${value}” isn't one of “${o.label}”.`];
  }
  if (!Array.isArray(value) || value.some((v) => typeof v !== "string")) return unreadable;
  if (value.length === 0) return [`choose at least one of “${o.label}”.`];
  const out: string[] = [];
  const seen = new Set<string>();
  for (const v of value as string[]) {
    if (!allowed.has(v)) out.push(`“${v}” isn't one of “${o.label}”.`);
    else if (seen.has(v)) out.push(`“${v}” is in “${o.label}” twice.`);
    seen.add(v);
  }
  return out;
}

// --- What a document shows ---

export type DocRow = { label: string; value: string };
/**
 * One box as a document shows it (S73): its name, the column headings (the line, then each entry's
 * date) and a row per line that has a value. `empty` says why it has no rows.
 */
export type DocTable = { key: string; name: string; columns: string[]; rows: string[][]; empty?: string };
/** A line with a smaller one under it: a task and who added it, a note and who wrote it, a file and its size. */
export type DocItem = { text: string; detail: string };
/**
 * One Question Set of the episode's HQ, in the HQ's order: the POA Summary's two documents of it
 * (poa.ts), either left out when it has nothing to show. `clinician` is from the answers as they
 * stand (the validated copy once there is one); `patient` from the patient's own.
 */
export type DocSet = {
  id: string; name: string; validated: boolean; clinician?: PoaSet; patient?: PoaSet;
  /** Who and when, under each summary: "Validated by Cara Clinician on …", "Patient on …". */
  clinicianBy?: string; patientBy?: string;
};

/** Everything a document can show for one episode; the caller formats dates and builds the lines. */
export type DocInput = {
  templateName: string;
  hospital: string;
  /** The country's name for its identifier ("NHS number"), from the config. */
  nationalIdLabel: string;
  /** Whether the patient has sent their answers: before, theirs are headed "so far (not sent yet)". */
  patientSent: boolean;
  details: Partial<Record<DetailField, string>>;
  /** Status, the suggested ASA, and the nurse's and anaesthetist's grades. */
  status: DocRow[];
  /** Each clinical record box as a table (S73); null: not turned on at the hospital. */
  observations: DocTable[] | null;
  assessments: DocRow[] | null;
  tasks: DocItem[];
  notes: DocItem[];
  sets: DocSet[];
  files: DocItem[] | null;
  /** S59: each PROMs time point's score and change from baseline; null: PROMs aren't on there. */
  proms: DocRow[] | null;
};

/** One Question Set as a block shows it: whose answers (the heading), and whether to list the clinician's changes. */
export type DocSection = { setId: string; name: string; heading: string; by: string; validated: boolean; set: PoaSet };
export type DocChange = { set: string; question: string; patient: string; clinician: string };

/** A block ready to draw. `empty` is set when it has nothing to show: the block says so, and isn't dropped. */
export type DocBlock = { title: string; empty?: string } & (
  | { kind: "header"; hospital: string; templateName: string }
  | { kind: "patientDetails" | "statusAsa" | "assessments" | "proms"; rows: DocRow[] }
  | { kind: "observations"; tables: DocTable[] }
  | { kind: "tasks" | "generalNotes" | "files"; items: DocItem[] }
  | { kind: "questionSet"; sections: DocSection[] }
  | { kind: "corrections"; changes: DocChange[] }
);

const none = (rows: unknown[] | null, nothing: string, off = ""): { empty?: string } =>
  rows === null ? { empty: off } : rows.length === 0 ? { empty: nothing } : {};

/** What each of the template's blocks shows for the episode, in the template's order. */
export function documentBlocks(blocks: TemplateBlock[], input: DocInput): DocBlock[] {
  const out: DocBlock[] = [];
  for (const b of blocks) {
    const def = blockDef(b.kind);
    if (!def) continue; // a kind this page doesn't know: skipped, never guessed
    const title = def.label;
    switch (b.kind) {
      case "header":
        out.push({ kind: b.kind, title, hospital: input.hospital, templateName: input.templateName });
        break;
      case "patientDetails": {
        const chosen = new Set(listOption(b.kind, "fields", b.fields)); // left out: every field
        const rows = DETAIL_FIELDS.filter((f) => chosen.has(f.key)).map((f) => ({
          label: f.key === "nationalId" ? input.nationalIdLabel : f.label, value: input.details[f.key] || "—",
        }));
        out.push({ kind: b.kind, title, rows, ...none(rows, "No patient details chosen.") });
        break;
      }
      case "statusAsa":
        out.push({ kind: b.kind, title, rows: input.status, ...none(input.status, "No status.") });
        break;
      case "observations": {
        // Left out means Vital signs only, so a template saved before S73 keeps showing what it did.
        const chosen = listOption(b.kind, "boxes", b.boxes);
        const tables = (input.observations ?? []).filter((t) => chosen.includes(t.key));
        const anything = input.observations === null ? null : tables.filter((t) => t.rows.length > 0);
        out.push({ kind: b.kind, title, tables, ...none(anything, "No clinical records entered.", "Clinical records aren't turned on at this hospital.") });
        break;
      }
      case "assessments":
        out.push({ kind: b.kind, title, rows: input.assessments ?? [], ...none(input.assessments, "No assessments added.", "Assessments aren't turned on at this hospital.") });
        break;
      case "proms":
        out.push({ kind: b.kind, title, rows: input.proms ?? [], ...none(input.proms, "No PROMs questionnaires have been completed.", "PROMs aren't turned on at this hospital.") });
        break;
      case "tasks":
        out.push({ kind: b.kind, title, items: input.tasks, ...none(input.tasks, "No tasks.") });
        break;
      case "generalNotes":
        out.push({ kind: b.kind, title, items: input.notes, ...none(input.notes, "No general notes.") });
        break;
      case "files":
        out.push({ kind: b.kind, title, items: input.files ?? [], ...none(input.files, "No files.", "Files aren't turned on at this hospital.") });
        break;
      case "questionSet": {
        const named = typeof b.set === "string" ? b.set.trim() : "";
        const sets = named ? input.sets.filter((s) => s.name.trim().toLowerCase() === named.toLowerCase()) : input.sets;
        const sections = sets.flatMap((s) => setSections(s, typeof b.answers === "string" ? b.answers : "validated", input.patientSent));
        const nothing = named ? `Nothing to show for “${named}”.` : "No answers produce anything for the summary yet.";
        out.push({ kind: b.kind, title: named ? (sets[0]?.name ?? named) : title, sections, ...none(sections, nothing) });
        break;
      }
      case "corrections": {
        // A validated set's only, as the POA Summary: a set the clinician started but hasn't
        // validated holds a draft, not a correction (verification 1, F1).
        const changes = input.sets.filter((s) => s.validated).flatMap((s) => (s.clinician?.pages ?? []).flatMap((p) => p.changes.map((c) => ({
          set: s.name, question: c.title, patient: c.patient, clinician: c.clinician,
        }))));
        out.push({ kind: b.kind, title, changes, ...none(changes, "No answers were changed by a clinician.") });
        break;
      }
    }
  }
  return out;
}

/**
 * One set's sections for the answers asked for (S54 answers 3). "validated": the validated copy;
 * a set not validated yet shows the patient's own, marked (or, for a set only clinicians answer,
 * what's saved, marked). "both" adds the patient's own after it, once.
 */
function setSections(s: DocSet, answers: string, sent: boolean): DocSection[] {
  const section = (set: PoaSet, heading: string, validated = false): DocSection => ({
    setId: s.id, name: s.name, heading, validated, set, by: (set === s.patient ? s.patientBy : s.clinicianBy) ?? "",
  });
  // Before the patient sends, their answers are a draft, whichever answers the block asks for
  // (verification 1, F2); nothing can be validated yet either.
  if (!sent && s.patient) return [section(s.patient, "The patient's answers so far (not sent yet)")];
  const patient = s.patient ? [section(s.patient, "The patient's answers")] : [];
  if (answers === "patient") return patient;
  if (!s.validated) {
    if (s.patient) return [section(s.patient, "The patient's answers (not validated yet)")];
    return s.clinician ? [section(s.clinician, "Not validated yet")] : [];
  }
  const validated = s.clinician ? [section(s.clinician, "Validated answers", true)] : [];
  return answers === "both" ? [...validated, ...patient] : validated;
}

// --- The platform's templates (DOC-03; S54 answers 2) ---

const all = (...kinds: BlockKind[]): TemplateBlock[] => kinds.map(newBlock);
const details = (...fields: DetailField[]): TemplateBlock => ({ kind: "patientDetails", fields });

/**
 * Preopsis's ready-made templates, offered to a hospital with none of its own. scripts/documents.mjs
 * writes them for Go's seed (internal/document/defaults.json). What "Anaesthetist summary" and
 * "GP letter" hold is made up until a clinician checks it (a go-live item).
 */
export const PLATFORM_TEMPLATES: { name: string; blocks: TemplateBlock[] }[] = [
  {
    name: "Full POA",
    blocks: all("header", "patientDetails", "statusAsa", "observations", "assessments", "generalNotes", "questionSet", "corrections", "tasks", "files"),
  },
  {
    name: "Anaesthetist summary",
    blocks: [
      newBlock("header"),
      details("name", "hospitalNumber", "nationalId", "dateOfBirth", "age", "procedure", "plannedDate", "anaesthetic"),
      ...all("statusAsa", "observations", "assessments", "questionSet"),
    ],
  },
  {
    name: "GP letter",
    blocks: [
      newBlock("header"),
      details("name", "nationalId", "dateOfBirth", "consultant", "procedure", "plannedDate"),
      ...all("questionSet", "observations"),
    ],
  },
];

// --- The editor's preview: a made-up patient ---

const sampleSet = (id: string, name: string, title: string, notes: string[], change?: { title: string; patient: string; clinician: string }): PoaSet => ({
  id, name,
  pages: [{
    name: "page1", title, captures: [], prefilled: [],
    blocks: [{ name: "page1", title: `${title} Summary`, notes: notes.map((text, i) => ({ text, questionId: `q${i + 1}`, corrected: !!change && i === 0 })), comments: "" }],
    changes: change ? [{ questionId: "q1", ...change }] : [],
  }],
});

/** A made-up patient with something in every block, for the editor's live preview. No date is real. */
export const SAMPLE_DOCUMENT: DocInput = {
  templateName: "",
  hospital: "Example Hospital",
  nationalIdLabel: "National identifier",
  patientSent: true,
  details: {
    name: "Sam Sample", hospitalNumber: "EX123456", nationalId: "000 000 0000", dateOfBirth: "1 January 1960", age: "66", mobile: "07000 000000",
    consultant: "Dr Example", procedure: "Total hip replacement", plannedDate: "1 March", poaDate: "1 February", anaesthetic: "General", reportedBmi: "27.1",
  },
  status: [
    { label: "Status", value: "Ready for POA" },
    { label: "Suggested ASA", value: "ASA II" },
    { label: "Nurse ASA grade", value: "ASA II" },
    { label: "Anaesthetist ASA grade", value: "Not recorded" },
  ],
  observations: [
    {
      key: "vitals", name: "Vital signs", columns: ["Line", "1 February", "1 March"],
      rows: [
        ["Blood pressure (mmHg)", "128/82", "132/84"],
        ["Heart rate (beats/min)", "72", "88 High"],
        ["Hospital BMI", "27.4", "27.4"],
      ],
    },
    {
      key: "bloods", name: "Blood results", columns: ["Line", "1 February"],
      rows: [["Haemoglobin (g/L)", "118 Low"], ["Sodium (mmol/L)", "140"]],
    },
  ],
  assessments: [
    { label: "STOP-Bang", value: "3 (Intermediate risk)" },
    { label: "DASI", value: "Not confirmed" },
  ],
  tasks: [
    { text: "Book an ECG", detail: "Nurse · open · added by Nora Nurse" },
    { text: "Check blood results", detail: "Anaesthetist · done by Dr Example" },
  ],
  notes: [
    { text: "Health questionnaire sent to the patient", detail: "Nora Nurse" },
    { text: "Patient prefers a morning appointment.", detail: "Nora Nurse" },
  ],
  sets: [
    {
      id: "sample-about", name: "About you", validated: true,
      clinician: sampleSet("sample-about", "About you", "Lifestyle", ["Ex-smoker, stopped 5 years ago", "Drinks alcohol: 6 units a week"], {
        title: "Do you smoke?", patient: "Yes", clinician: "No, stopped 5 years ago",
      }),
      clinicianBy: "Validated by Nora Nurse", patientBy: "Patient",
      patient: sampleSet("sample-about", "About you", "Lifestyle", ["Smoker", "Drinks alcohol: 6 units a week"]),
    },
    {
      id: "sample-heart", name: "Your heart", validated: false,
      clinician: sampleSet("sample-heart", "Your heart", "Heart", ["High blood pressure, on treatment"]),
      patient: sampleSet("sample-heart", "Your heart", "Heart", ["High blood pressure, on treatment"]),
      patientBy: "Patient",
    },
  ],
  files: [
    { text: "ECG report.pdf", detail: "Hospital only · 120 KB · added by Nora Nurse" },
    { text: "Medication list.jpg", detail: "Uploaded by the patient · 1.2 MB" },
  ],
  proms: [
    { label: "Oxford Hip Score, before the operation", value: "Score 20 out of 48" },
    { label: "Oxford Hip Score, 180 days after discharge", value: "Score 38 out of 48 · 18 better than baseline" },
    { label: "EQ-5D-5L, before the operation", value: "Index 0.512" },
    { label: "EQ-5D-5L, 180 days after discharge", value: "Index 0.692 · 0.180 better than baseline" },
  ],
};
