// The Clinical record boxes page's own rules (plan C11, session S74): the types the API sends, the
// words for each kind of line, and a box's lines turned into the body of a save. Go checks
// everything again (internal/observation's CheckLines), and its refusal names the line.
//
// A line a clinician has already used is locked: its name, type and unit are fixed and it can't be
// taken away, only retired (answers 2). A choice it already has keeps its words; new choices may be
// added, and any choice may be marked Abnormal (answers 3).

/** One choice of a choice or yes/no line. An id is Go's: a new choice has none yet. */
export type BoxOption = { id?: string; label: string; abnormal?: boolean };

/** The kinds of line a box may hold. */
export type LineType = "number" | "text" | "choice" | "yesno" | "date";

/** One line as the page holds it. A line the box already has keeps its id; a new one has none. */
export type BoxLine = {
  id?: string;
  label: string;
  type: LineType;
  unit?: string;
  decimals?: number;
  hardMin?: number;
  hardMax?: number;
  usual?: { min: number; max: number };
  male?: { min: number; max: number };
  female?: { min: number; max: number };
  options?: BoxOption[];
  retired?: boolean;
  /** Set by the API: a clinician has used it, so it's locked; or it is one of Preopsis's own. */
  used?: boolean;
  platform?: boolean;
};

/** One box as GET /api/o/{oid}/record-boxes lists it. */
export type RecordBox = {
  /** Null for one of Preopsis's boxes the trust hasn't added a line to yet. */
  id: string | null;
  /** The box of Preopsis's this row adds lines to, or "" for a box of the trust's own. */
  platform: string;
  name: string;
  hospitalId: string | null;
  hospitalName: string;
  lines: BoxLine[];
  onSummary: boolean;
  revision: number;
  retired: boolean;
};

export type RecordBoxesView = {
  boxes: RecordBox[];
  hospitals: { id: string; name: string }[];
  canChange: boolean;
  maxLines: number;
  maxOptions: number;
  maxNote: number;
};

/** What each kind of line is called, in the order the editor offers them. */
export const LINE_TYPES: { value: LineType; label: string; help: string }[] = [
  { value: "number", label: "Number", help: "A measurement, with a unit and limits." },
  { value: "choice", label: "Choice", help: "One of a list, such as Negative or Positive." },
  { value: "yesno", label: "Yes or no", help: "Two buttons, with neither picked to start with." },
  { value: "text", label: "Text", help: "A few words a clinician types." },
  { value: "date", label: "Date", help: "A calendar date, with no time." },
];

export const typeLabel = (type: string) => LINE_TYPES.find((t) => t.value === type)?.label ?? type;

/** Whom a box is for: every hospital of the trust, or one by name. */
export const forLabel = (b: Pick<RecordBox, "platform" | "hospitalId" | "hospitalName">) =>
  b.platform ? "Preopsis's" : b.hospitalId ? `${b.hospitalName} only` : "Every hospital";

/** Why a line can't be changed, or "" when it can. */
export function lockedBecause(line: BoxLine): string {
  if (line.platform) return "One of Preopsis's own lines. Its usual range is on the Settings page.";
  if (line.used) return "A clinician has used this line, so its name, type, unit and decimals are fixed. Retire it and add a new one to change them.";
  return "";
}

/** A new line of the kind chosen, with the fields that kind needs. */
export function newLine(type: LineType): BoxLine {
  const line: BoxLine = { label: "", type };
  if (type === "number") {
    line.unit = "";
    line.decimals = 0;
    line.hardMin = 0;
    line.hardMax = 100;
  }
  if (type === "choice") line.options = [{ label: "" }, { label: "" }];
  if (type === "yesno") line.options = [{ id: "yes", label: "Yes" }, { id: "no", label: "No" }];
  return line;
}

/** The lines the trust owns, in order: Preopsis's own are shown but never sent back. */
export const ownLines = (lines: BoxLine[]) => lines.filter((l) => !l.platform);

/** Move a line up (-1) or down (1) among the trust's own. */
export function moveLine(lines: BoxLine[], i: number, by: number): BoxLine[] {
  const next = [...lines];
  const to = i + by;
  if (to < 0 || to >= next.length) return lines;
  [next[i], next[to]] = [next[to], next[i]];
  return next;
}

/**
 * The lines as the save sends them: Preopsis's own left out, each field only where its kind takes
 * it, and `used`/`platform` dropped (they are the API's, not the trust's).
 */
export function linesForSave(lines: BoxLine[]): Record<string, unknown>[] {
  return ownLines(lines).map((l) => {
    const out: Record<string, unknown> = { label: l.label.trim(), type: l.type };
    if (l.id) out.id = l.id;
    if (l.retired) out.retired = true;
    if (l.type === "number") {
      out.unit = (l.unit ?? "").trim();
      out.decimals = l.decimals ?? 0;
      out.hardMin = l.hardMin ?? 0;
      out.hardMax = l.hardMax ?? 0;
      if (l.usual) out.usual = l.usual;
      if (l.male && l.female) {
        out.male = l.male;
        out.female = l.female;
      }
    }
    if (l.type === "choice" || l.type === "yesno") {
      out.options = (l.options ?? []).map((o) => ({ ...(o.id ? { id: o.id } : {}), label: o.label.trim(), abnormal: !!o.abnormal }));
    }
    return out;
  });
}

/** What's wrong with the lines, in plain words, before the save is sent. Go says the same again. */
export function lineProblems(lines: BoxLine[], maxOptions: number): string[] {
  const out: string[] = [];
  const seen = new Map<string, string>();
  for (const l of ownLines(lines)) {
    const name = l.label.trim();
    if (!name) {
      out.push("Every line needs a name.");
      continue;
    }
    const first = seen.get(name.toLowerCase());
    if (first) out.push(`There are two lines called “${first}”.`);
    seen.set(name.toLowerCase(), name);
    if (l.type === "number") {
      const lo = l.hardMin ?? 0;
      const hi = l.hardMax ?? 0;
      if (!(lo < hi)) out.push(`${name}: give the hard limits, lowest first.`);
      for (const band of [l.usual, l.male, l.female]) {
        if (band && !(lo <= band.min && band.min <= band.max && band.max <= hi)) {
          out.push(`${name}: the usual range must be inside its hard limits, lowest first.`);
          break;
        }
      }
      if ((l.male === undefined) !== (l.female === undefined)) out.push(`${name}: give a usual range for men and one for women.`);
    }
    if (l.type === "choice") {
      const words = (l.options ?? []).map((o) => o.label.trim()).filter(Boolean);
      if (words.length < 2 || words.length > maxOptions) out.push(`${name}: give 2 to ${maxOptions} choices.`);
      if (new Set(words.map((w) => w.toLowerCase())).size !== words.length) out.push(`${name}: two choices read the same.`);
    }
  }
  return [...new Set(out)];
}
