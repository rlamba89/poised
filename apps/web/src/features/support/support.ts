// Preopsis support (S65, OPS-06; Rahul, 29 Dec 2026). A platform admin may open any trust's pages
// to look into a problem, view only. /api/me lists no trust for them, because they are a member of
// none, so the hospital layout asks the console's own route for the trust and builds the same
// `Here` from it, marked support. The server decides: it lets support read every trust route and
// refuses every request that isn't a read, whatever the browser shows.
import { useEffect, useState } from "react";
import { api } from "@/lib/api";
import { findHospital, hospitalBase, type Here, type Me, type Trust } from "@/lib/auth";
import type { AdminTrust } from "@/features/admin/types";

/**
 * The words over the patient's own form when staff open it (S14's "fill in for the patient"), or
 * when support does (test report 1, finding 3): support's saves are all refused and its open
 * pre-fills nothing, so the form must not tell it, or the trust's audit log, that it is filling
 * anything in.
 */
export const onBehalfWords = (patient: string, formName: string, support: boolean) =>
  support
    ? `Preopsis support can read ${patient}'s ${formName} but not change it. Nothing typed here is saved.`
    : `You're filling in ${patient}'s ${formName} for them. The answers are saved as theirs, marked as entered by you.`;

/** The line under the form's title when staff, or support, have it open. */
export const onBehalfIntro = (patient: string, support: boolean) =>
  support ? `For ${patient}.` : `For ${patient}. Complete each section with them. Answers are saved as you go.`;

/** Where the trust page a support visit came from lives, for the way back. */
export const consoleTrustPath = (orgId: string) => `/admin/trusts/${orgId}`;

/**
 * Whether this page is a support visit: a platform admin with no membership that reaches this
 * hospital. Their own memberships come first, so a platform admin who is a clinician at one hospital
 * works there as that clinician and is support at the trust's other hospitals — which is what the
 * server decides too (requireHospital falls back to support only when the roles are empty).
 */
export const supportNeeded = (me: Me, orgId: string, hospitalId: string) =>
  me.platformAdmin && !findHospital(me, orgId, hospitalId);

/** supportHere builds the page's place from the console's own view of the trust; null: no such hospital. */
export function supportHere(trust: AdminTrust, hospitalId: string): Here | null {
  if (!trust.hospitals.some((h) => h.id === hospitalId)) return null;
  const t: Trust = {
    id: trust.id,
    name: trust.name,
    code: trust.code,
    role: "admin", // support sees what a whole-trust admin sees
    support: true,
    // The PROMs page is a whole-trust admin's, while PROMs are on anywhere in the trust (S56).
    promsOn: trust.hospitals.some((h) => !!h.effectiveOptIns["feature.proms"]),
    hospitals: trust.hospitals.map((h) => ({ id: h.id, name: h.name, timeZone: h.timeZone, role: "admin" as const })),
  };
  return { trust: t, hospital: t.hospitals.find((h) => h.id === hospitalId)!, role: "admin", base: hospitalBase(t.id, hospitalId), support: true };
}

/**
 * useSupport loads the trust for a support visit. `needed` false: nothing is asked and nothing is
 * loading, so an ordinary member's page is unchanged.
 */
export function useSupport(orgId: string, hospitalId: string, needed: boolean): { loading: boolean; here: Here | null } {
  const [state, setState] = useState<{ loading: boolean; here: Here | null }>({ loading: needed, here: null });
  useEffect(() => {
    if (!needed) {
      setState({ loading: false, here: null });
      return;
    }
    let left = false;
    setState({ loading: true, here: null });
    api<AdminTrust>(`/admin/orgs/${orgId}`)
      .then((trust) => !left && setState({ loading: false, here: supportHere(trust, hospitalId) }))
      .catch(() => !left && setState({ loading: false, here: null }));
    return () => {
      left = true;
    };
  }, [needed, orgId, hospitalId]);
  return state;
}
