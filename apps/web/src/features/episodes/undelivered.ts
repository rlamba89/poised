// The texts and emails that didn't reach the patient (S17, OPS-05): GET …/episodes/{eid} lists
// them as "undelivered", since the latest invite or Resend. The reason (failure) comes from the
// API in words for staff. S21 adds the status messages (EPI-08), kind "status", with the status
// they were sent for. S51 adds the "file shared" message, kind "file", shown with the status
// messages, and S58 the PROMs follow-up messages, kind "proms", shown there too.
import { STATUS_LABELS, type EpisodeStatus } from "./types";

export type Undelivered = {
  kind: "invite" | "reminder" | "status" | "file" | "proms";
  /** For a status message, the status it was about; "" otherwise. */
  status: EpisodeStatus | "";
  channel: "sms" | "email";
  sentAt: string;
  failedAt: string;
  failure: string;
};

/** One line for staff, e.g. "The invite's text message wasn't delivered: the mobile number isn't valid." */
export function undeliveredText(u: Undelivered): string {
  const what = u.channel === "sms" ? "text message" : "email";
  if (u.kind === "file") return `The "file shared" ${what} wasn't delivered: ${u.failure}.`;
  if (u.kind === "proms") return `A PROMs follow-up ${what} wasn't delivered: ${u.failure}.`;
  if (u.kind === "status") return `The ${u.status ? STATUS_LABELS[u.status] : "status"} ${what} wasn't delivered: ${u.failure}.`;
  const which = u.kind === "reminder" ? "A reminder's" : "The invite's";
  return `${which} ${what} wasn't delivered: ${u.failure}.`;
}

/** The invite's and reminders' (the invite card's). */
export const inviteUndelivered = (all: Undelivered[]) => all.filter((u) => u.kind === "invite" || u.kind === "reminder");

/** The other messages' (S21's status messages, S51's "file shared", S58's follow-ups): the status card's. */
export const statusUndelivered = (all: Undelivered[]) =>
  all.filter((u) => u.kind === "status" || u.kind === "file" || u.kind === "proms");
