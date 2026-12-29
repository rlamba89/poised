// Whether an episode's cards may be changed. One check for every card, so there is one place to
// add a reason to.
import { canEdit, useHospital } from "@/lib/auth";
import type { EpisodeStatus } from "./types";

/**
 * useReadOnly: the episode's cards are read-only when it is cancelled or archived (S22, S27), or
 * when the page is Preopsis support's (S65, OPS-06), who may look at any trust and change nothing.
 * Must be called inside the hospital layout, like every card on the episode page.
 */
export function useReadOnly(status: EpisodeStatus): boolean {
  return !canEdit(useHospital()) || status === "cancelled" || status === "archived";
}

/** useEditable: whether this page may change anything here at all (S65), whatever the status. */
export function useEditable(): boolean {
  return canEdit(useHospital());
}
