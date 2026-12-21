// Episodes as the Go API returns them (apps/api/db/queries/episodes.sql).
export type EpisodeStatus =
  | "hq_not_complete" | "ready_for_review" | "ready_for_poa" | "poa_complete" | "on_hold" | "not_ready" | "ready_for_admission"
  | "admitted" | "discharged" | "cancelled" // S20
  | "archived"; // S22

export type EpisodeRow = {
  id: string;
  status: EpisodeStatus;
  /** The procedure's name from the trust's list (S19), or "" for none. */
  procedure: string;
  /** The planned procedure date and the POA appointment date (EPI-01): YYYY-MM-DD, or null. */
  plannedDate: string | null;
  poaDate: string | null;
  createdAt: string;
  firstName: string;
  lastName: string;
  hospitalNumber: string;
  questionnaireName: string;
  versionNo: number;
};

export type Episode = EpisodeRow & {
  /** The procedure in the trust's list, or null; it may since have been retired. */
  procedureId: string | null;
  anaesthetic: string;
  consultant: string;
  nurseAsa: number | null;
  /** S44b: the anaesthetist's grade that counts (the latest not entered in error), or null; the history is EpisodeDetail's anaesthetistAsaGrades. */
  anaesthetistAsa: number | null;
  patientSubmittedAt: string | null;
  /** The hospital's time zone (S44a), or null: the deployment's. The age on the day of sending is worked out there. */
  hospitalTimeZone?: string | null;
  /** Who sent the HQ on the patient's behalf (PAT-09), or null: the patient did. */
  patientSubmittedByName: string | null;
  reviewCompletedAt: string | null;
  reviewCompletedByName: string | null;
  versionId: string;
  patientId: string;
  dateOfBirth: string;
  sex: string;
  nationalId: string | null;
  nationalIdType: string | null;
  mobile: string;
  email: string;
  /** The follow-up (S16): when the first invite reached the patient (null: none has), how many reminder days have been dealt with, and when it was marked "not responding". */
  invitedAt: string | null;
  remindersSent: number;
  notRespondingAt: string | null;
  /** S20: counts the changes staff make; every write sends the one the page loaded (a stale one gets 409). */
  revision: number;
  /** The admission and discharge dates (YYYY-MM-DD), or null. */
  admittedAt: string | null;
  dischargedAt: string | null;
  /** The cancel reason's key (cancelReasons in status.ts), or null. */
  cancelReason: string | null;
  /** S22: the status it was archived from, which un-archive restores; null unless archived. */
  archivedFrom: EpisodeStatus | null;
  /** S58 (PRM-03): a PROMs follow-up is still open, so the episode is marked and on that worklist. */
  promsFollowUp?: boolean;
  /** S58 (PRM-04): when the follow-ups were stopped, or null. */
  promsOptedOutAt?: string | null;
  /**
   * S42: the auto-triage while it stands (null when the HQ's rules didn't move it on, or a re-open
   * ended it): the rule, the stamp's words, when; whether the patient's message waits for Checked;
   * and who clicked Checked, when.
   */
  triageRule: string | null;
  triageSummary: string | null;
  triagedAt: string | null;
  triageMessagePending: boolean;
  triageCheckedAt: string | null;
  triageCheckedByName: string | null;
  /** S43: the rule requiring the anaesthetist's ASA grade before Ready for admission (null: none); met while an anaesthetist's grade counts. */
  anaesthetistAsaRequiredBy: string | null;
  /** S43: the statuses the latest send's rules suggest; shown only. */
  ruleSuggestions: RuleSuggestion[];
};

/** A status a rule suggests (S43; Go: triage.Suggestion). */
export type RuleSuggestion = { rule: string; status: EpisodeStatus };

/**
 * A flag on the episode (S43; Go: ListEpisodeFlags): standing until a clinician clears it with a
 * reason. It comes from one of the HQ's rules, or, with pathwayStep, from a care pathway's
 * questionnaire before the operation that wasn't answered (S61 answers 4), which is shown amber.
 */
export type EpisodeFlag = {
  id: string;
  name: string;
  rule: string | null;
  pathwayStep: string | null;
  createdAt: string;
  clearedAt: string | null;
  clearedByName: string | null;
  clearedReason: string | null;
};

/** The patient's working invite (S14), or null before one is sent: when, and whether five wrong dates of birth locked it. */
export type EpisodeInvite = { sentAt: string; lockedAt: string | null } | null;

/** A General notes entry. userName is null for the patient's and the automatic ones (reminders, "not responding": S16). */
export type EpisodeEvent = { id: string; kind: "event" | "comment"; text: string; createdAt: string; userName: string | null; automatic: boolean };

/** A search result, or a possible duplicate shown on the New episode page: one of this hospital's patients. */
export type FoundPatient = {
  id: string;
  firstName: string;
  lastName: string;
  dateOfBirth: string;
  nationalId: string | null;
  hospitalNumber: string; // their latest here, or ""
};

/** The trust's record of one of this hospital's patients (GET …/patients/:id). */
export type PatientRecord = {
  id: string;
  firstName: string;
  lastName: string;
  dateOfBirth: string;
  sex: string;
  nationalId: string | null;
  nationalIdType: string | null;
  mobile: string;
  email: string;
};

export const SEXES = [
  { value: "female", label: "Female" },
  { value: "male", label: "Male" },
  { value: "other", label: "Other" },
  { value: "unknown", label: "Not known" },
];

// The incumbent's Full HQ states with readable keys (apps/api/internal/episode).
export const STATUS_LABELS: Record<EpisodeStatus, string> = {
  hq_not_complete: "HQ not complete",
  ready_for_review: "Ready for review",
  ready_for_poa: "Ready for POA",
  poa_complete: "POA complete",
  on_hold: "On hold",
  not_ready: "Not ready for admission",
  ready_for_admission: "Ready for admission",
  admitted: "Admitted",
  discharged: "Discharged",
  cancelled: "Cancelled",
  archived: "Archived",
};

export const STATUS_COLORS: Record<EpisodeStatus, string> = {
  hq_not_complete: "gray",
  ready_for_review: "orange",
  ready_for_poa: "blue",
  poa_complete: "teal",
  on_hold: "yellow",
  not_ready: "red",
  ready_for_admission: "green",
  admitted: "indigo",
  discharged: "dark",
  cancelled: "gray",
  archived: "gray",
};

export const patientName = (p: { firstName: string; lastName: string }) => `${p.firstName} ${p.lastName}`;
