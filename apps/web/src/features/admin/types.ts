// What the platform admin's API (/api/admin/…, S10) returns. Go builds these in
// apps/api/internal/httpapi/admin.go; the names match its JSON.

/** A setting's definition (Go: settings.Def). The opt-ins are the ones with optIn true. */
export type SettingDef = {
  key: string;
  label: string;
  help?: string;
  group: string;
  level: "trust" | "hospital";
  kind: "bool" | "int" | "dayList" | "text" | "url" | "email" | "phone" | "questionnaire" | "template" | "obsRanges" | "documentTemplate" | "licence"
    | "promsThresholds" | "team";
  optIn: boolean;
  default: unknown;
  min?: number;
  max?: number;
  /** An obsRanges setting's measures (S46), for its editor; bySex: a usual range per sex (S73). */
  measures?: { key: string; label: string; unit: string; decimals: number; bySex?: boolean }[];
  /** A licence note's instrument opt-in (S56), e.g. "instrument.eq5d5l". */
  for?: string;
  /** A team setting's choices (S59): the three task teams. */
  choices?: { value: string; label: string }[];
};

/** A licence note (S56 answers 4): who holds an instrument's licence and until when (YYYY-MM-DD); expired only warns. */
export type LicenceNote = { holder: string; until: string; expired: boolean };

/** Licence notes by key, e.g. { "licence.eq5d5l": {…} }. */
export type Licences = Record<string, LicenceNote>;

/** A trust in the list. */
export type TrustRow = { id: string; name: string; code: string; status: Status; hospitalCount: number; createdAt: string };

export type Status = "active" | "suspended";

/** On/off per opt-in key, e.g. { "feature.proms": true }. */
export type OptIns = Record<string, boolean>;

export type AdminHospital = {
  id: string;
  name: string;
  address: string;
  timeZone: string; // its own, or the deployment's
  ownTimeZone: string | null; // null: the deployment's
  status: Status;
  phone: string; // its own; "" follows the trust
  email: string;
  logoUrl: string;
  optIns: OptIns; // set for this hospital; a missing key follows the trust
  effectiveOptIns: OptIns;
  licences: Licences; // set for this hospital; a missing key follows the trust
  effectiveLicences: Licences;
};

export type AdminTrust = {
  id: string;
  name: string;
  code: string;
  status: Status;
  contactName: string;
  contactEmail: string;
  contactPhone: string;
  logoUrl: string;
  createdAt: string;
  optIns: OptIns; // set for the trust; a missing key uses the platform's default
  effectiveOptIns: OptIns;
  hospitals: AdminHospital[];
  admins: { userId: string; name: string; email: string; status: "active" | "invited" | "expired"; inviteExpiresAt: string | null }[];
  optInDefs: SettingDef[];
  licences: Licences; // set for the trust: its hospitals' default
  effectiveLicences: Licences;
  licenceDefs: SettingDef[];
  existingAccount?: boolean; // after inviting an admin: they already had an account
};
