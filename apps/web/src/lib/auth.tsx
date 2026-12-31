// The signed-in user, their trusts and the hospitals they can work in, loaded once from /api/me.
import { createContext, useContext, useEffect, useState } from "react";
import { Center, Loader } from "@mantine/core";
import { StaffSessionGuard } from "@/features/session/StaffSessionGuard";
import { api } from "./api";

/** The role ladder (A-5): each role can do everything the one before it can. */
export type Role = "clinician" | "super_clinician" | "admin";
/** A hospital the user can work in, with their role there. */
export type Hospital = { id: string; name: string; timeZone: string; role: Role };
/** A trust, its hospitals the user can work in, and their trust-wide role (null: some hospitals only). */
export type Trust = {
  id: string; name: string; code: string; role: Role | null; hospitals: Hospital[];
  /** PROMs are on for the trust or one of its hospitals, and the user may see its PROMs page (S56); false otherwise. */
  promsOn?: boolean;
  /** Preopsis support (S65): a platform admin viewing a trust they aren't a member of. Never from /api/me. */
  support?: boolean;
};
export type Me = { user: { id: string; name: string; email: string }; platformAdmin: boolean; trusts: Trust[] };

const rank: Record<Role, number> = { clinician: 1, super_clinician: 2, admin: 3 };

/** Whether a role can do what `need` can, e.g. atLeast(role, "super_clinician") to publish. */
export const atLeast = (role: Role | null | undefined, need: Role) => !!role && rank[role] >= rank[need];

export const roleLabel: Record<Role, string> = { clinician: "Clinician", super_clinician: "Super clinician", admin: "Admin" };

/** The start of every URL in a hospital, for pages and API calls alike: /o/<trust>/h/<hospital>. */
export const hospitalBase = (trustId: string, hospitalId: string) => `/o/${trustId}/h/${hospitalId}`;

/** Where a user starts in a hospital: Episodes for clinicians, Questionnaires for the roles that author. */
export function homePath(t: Trust, h: Hospital): string {
  return `${hospitalBase(t.id, h.id)}/${atLeast(h.role, "super_clinician") ? "questionnaires" : "episodes"}`;
}

/**
 * Where switching to hospital `h` of trust `t` from the header goes, from the page at `pathname`.
 * It keeps the section: Episodes stays Episodes, Questionnaires (and the editor or preview) stays
 * Questionnaires (S08), and Staff, Settings or Audit stays so where the user manages that trust (S09–S11);
 * anything else goes to the role's start page.
 */
export function switchPath(pathname: string, t: Trust, h: Hospital): string {
  const base = hospitalBase(t.id, h.id);
  if (pathname.endsWith("/staff") && canManageStaff(t)) return `${base}/staff`;
  if (pathname.endsWith("/settings") && canManageSettings(t)) return `${base}/settings`;
  if (pathname.endsWith("/audit") && canSeeAudit(t)) return `${base}/audit`;
  if (pathname.endsWith("/retention") && canSeeAudit(t)) return `${base}/retention`; // S64: the same people
  if (pathname.endsWith("/procedures") && canManageProcedures(t)) return `${base}/procedures`;
  if (pathname.endsWith("/pathways") && canManageProcedures(t)) return `${base}/pathways`; // S60: the same people
  if (pathname.endsWith("/record-boxes") && canManageSettings(t)) return `${base}/record-boxes`; // S74: the settings' people
  if (pathname.endsWith("/content") && canSeeContent(t)) return `${base}/content`;
  if (/\/document-templates(\/|$)/.test(pathname) && canSeeTemplates(h)) return `${base}/document-templates`;
  if (/\/(episodes|patients)/.test(pathname)) return `${base}/episodes`; // a patient's page is under Episodes
  if (/\/(questionnaires|chapters)/.test(pathname)) return `${base}/questionnaires`;
  return homePath(t, h);
}

/** Every hospital the user can work in, with its trust, in the order /api/me gives them. */
export function allHospitals(me: Me): { trust: Trust; hospital: Hospital }[] {
  return me.trusts.flatMap((trust) => trust.hospitals.map((hospital) => ({ trust, hospital })));
}

/**
 * Where to go after sign-in: straight in with one hospital, else the hospital picker (STF-03). A
 * platform admin with no hospital of their own goes to the admin console (S10).
 */
export function startPath(me: Me): string {
  const all = allHospitals(me);
  if (all.length === 1) return homePath(all[0].trust, all[0].hospital);
  return all.length === 0 && me.platformAdmin ? "/admin" : "/";
}

/** The trust and hospital of a URL's ids, if the user can work there. */
export function findHospital(me: Me, trustId: string, hospitalId: string): { trust: Trust; hospital: Hospital } | null {
  const trust = me.trusts.find((t) => t.id === trustId);
  const hospital = trust?.hospitals.find((h) => h.id === hospitalId);
  return trust && hospital ? { trust, hospital } : null;
}

const AuthContext = createContext<Me | null>(null);

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [me, setMe] = useState<Me | null>(null);
  useEffect(() => {
    // A 401 needs nothing here: lib/api has already emptied the page and started a real page load
    // of /login (lib/session's staffUnauthorized), which is the one owner of leaving. A second,
    // client-side navigate raced that load and /login, rendered client-side first, used up the one
    // line saying why the person is there — so a fresh page load told them nothing (S63
    // verification 1, F-3). Any other failure leaves the page waiting, as it always has.
    api<Me>("/me").then(setMe).catch(() => undefined);
  }, []);
  if (!me) {
    return (
      <Center h="100vh">
        <Loader />
      </Center>
    );
  }
  return (
    <AuthContext.Provider value={me}>
      {/* Every staff page: the idle warning, and leaving when another tab signs out (S63). */}
      <StaffSessionGuard />
      {children}
    </AuthContext.Provider>
  );
}

export function useMe(): Me {
  const me = useContext(AuthContext);
  if (!me) throw new Error("useMe must be used inside AuthProvider");
  return me;
}

/** The page's trust and hospital, the user's role there, and the URL base, set by the hospital layout. */
export type Here = {
  trust: Trust; hospital: Hospital; role: Role; base: string;
  /** Preopsis support (S65, OPS-06): they see a whole-trust admin's pages and may change nothing. */
  support?: boolean;
};

/**
 * Whether the page may change anything here: no, for Preopsis support (S65). One check for every
 * screen, so a button that changes something is hidden or disabled. The server refuses support
 * every request that isn't a read, in its access check, and that refusal is what counts.
 */
export const canEdit = (here: Pick<Here, "support">) => !here.support;

export const HospitalContext = createContext<Here | null>(null);

/**
 * Whether the user may change content (a questionnaire, an option list) with role `need`. The
 * trust's shared content (ownerHospitalId null) needs a whole-trust role; a hospital's own content
 * needs the role at this hospital (S08 answers, 5: Rahul, 12 Oct). The API checks the same.
 */
export function canChange(here: Here, ownerHospitalId: string | null | undefined, need: Role): boolean {
  if (!canEdit(here)) return false; // S65: Preopsis support changes nothing, here or anywhere
  return ownerHospitalId ? atLeast(here.role, need) : atLeast(here.trust.role, need);
}

/** Whether the user manages the trust's staff (S09): only admins of the whole trust can. The API checks the same. */
export const canManageStaff = (trust: Trust) => atLeast(trust.role, "admin");

/** Whether the user changes the trust's settings (S10): only admins of the whole trust, as for staff. The API checks the same. */
export const canManageSettings = canManageStaff;

/** Whether the user reads the trust's audit log (S11): only admins of the whole trust. The API checks the same. */
export const canSeeAudit = canManageStaff;

/**
 * Whether the user manages the trust's procedure list (S19): super clinicians and admins of the
 * whole trust (S19 answers 1), as for the trust's questionnaires. The API checks the same.
 */
export const canManageProcedures = (trust: Trust) => atLeast(trust.role, "super_clinician");

/**
 * Whether the user opens the trust's content library (S33): super clinicians and admins of the
 * whole trust, who author its questionnaires. Only admins change it (canManageContent). The API
 * checks the same.
 */
export const canSeeContent = (trust: Trust) => atLeast(trust.role, "super_clinician");
export const canManageContent = (trust: Trust) => !trust.support && atLeast(trust.role, "admin");

/**
 * Whether the user opens the document templates here (S54 answers 1): an admin of the whole trust
 * (for every hospital or one) or of this hospital (its own), who build them; and Preopsis support,
 * who only reads them (S65). What may be changed or made comes with the list, from the API.
 */
export const canSeeTemplates = (here: Pick<Here, "role">) => atLeast(here.role, "admin");

/**
 * Whether the user opens the trust's PROMs page and makes check-ins (S56): a super clinician or
 * admin of the whole trust, while PROMs are on for the trust or one of its hospitals. Go works it
 * out (/api/me's promsOn) and checks the same.
 */
export const canSeeProms = (trust: Trust) => atLeast(trust.role, "super_clinician") && !!trust.promsOn;

export function useHospital(): Here {
  const here = useContext(HospitalContext);
  if (!here) throw new Error("useHospital must be used inside the hospital layout");
  return here;
}
