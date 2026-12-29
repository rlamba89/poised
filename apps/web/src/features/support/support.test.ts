// Preopsis support's own rules in the browser (S65, OPS-06): when a page is a support visit, what
// the page's place looks like, and that nothing on it may be changed. The server decides for real.
import { describe, expect, it } from "vitest";
import { canChange, canEdit, canManageContent, canSeeTemplates, switchPath, type Here, type Me } from "@/lib/auth";
import type { AdminTrust } from "@/features/admin/types";
import { consoleTrustPath, onBehalfIntro, onBehalfWords, supportHere, supportNeeded } from "./support";
import { supportWords } from "./SupportBanner";

const me = (platformAdmin: boolean, trustIds: string[]): Me => ({
  user: { id: "u1", name: "Sam Superadmin", email: "sam@preopsis.example" },
  platformAdmin,
  trusts: trustIds.map((id) => ({ id, name: `Trust ${id}`, code: id, role: "admin", hospitals: [] })),
});

const trust = (hospitals: { id: string; proms?: boolean }[]): AdminTrust => ({
  id: "t1", name: "Trust A", code: "TA", status: "active",
  contactName: "", contactEmail: "", contactPhone: "", logoUrl: "", createdAt: "2026-12-01T00:00:00Z",
  optIns: {}, effectiveOptIns: {}, admins: [], optInDefs: [], licences: {}, effectiveLicences: {}, licenceDefs: [],
  hospitals: hospitals.map((h) => ({
    id: h.id, name: `Hospital ${h.id}`, address: "", timeZone: "Europe/London", ownTimeZone: null, status: "active",
    phone: "", email: "", logoUrl: "", optIns: {}, effectiveOptIns: { "feature.proms": !!h.proms },
    licences: {}, effectiveLicences: {},
  })),
});

describe("supportNeeded", () => {
  it("is a support visit only for a platform admin with no membership reaching this hospital", () => {
    expect(supportNeeded(me(true, []), "t1", "h1")).toBe(true);
    expect(supportNeeded(me(false, []), "t1", "h1")).toBe(false);
    // Their own membership stands where it reaches (the brief); support fills in the rest.
    const member = me(true, ["t1"]);
    member.trusts[0].hospitals = [{ id: "h1", name: "Hospital h1", timeZone: "Europe/London", role: "clinician" }];
    expect(supportNeeded(member, "t1", "h1")).toBe(false);
    expect(supportNeeded(member, "t1", "h2")).toBe(true);
  });
});

describe("supportHere", () => {
  it("gives a whole-trust admin's place, marked support", () => {
    const here = supportHere(trust([{ id: "h1" }, { id: "h2" }]), "h2");
    expect(here).not.toBeNull();
    expect(here!.support).toBe(true);
    expect(here!.trust.support).toBe(true);
    expect(here!.role).toBe("admin");
    expect(here!.trust.role).toBe("admin");
    expect(here!.hospital.name).toBe("Hospital h2");
    expect(here!.base).toBe("/o/t1/h/h2");
    expect(here!.trust.hospitals.map((h) => h.id)).toEqual(["h1", "h2"]); // so the picker can switch
  });
  it("is null for a hospital that isn't the trust's", () => {
    expect(supportHere(trust([{ id: "h1" }]), "somewhere-else")).toBeNull();
  });
  it("offers the PROMs page when PROMs are on at any of its hospitals", () => {
    expect(supportHere(trust([{ id: "h1" }, { id: "h2", proms: true }]), "h1")!.trust.promsOn).toBe(true);
    expect(supportHere(trust([{ id: "h1" }]), "h1")!.trust.promsOn).toBe(false);
  });
});

describe("what support may change", () => {
  const here = supportHere(trust([{ id: "h1" }]), "h1")!;
  const member: Here = { ...here, support: false, trust: { ...here.trust, support: false } };

  it("is nothing", () => {
    expect(canEdit(here)).toBe(false);
    expect(canChange(here, null, "super_clinician")).toBe(false); // the trust's shared questionnaires
    expect(canChange(here, "h1", "super_clinician")).toBe(false); // the hospital's own
    expect(canManageContent(here.trust)).toBe(false);
  });
  it("but it reads the trust's document templates (test report 1, finding 4)", () => {
    expect(canSeeTemplates(here)).toBe(true);
    expect(canSeeTemplates({ role: "admin" })).toBe(true);
    expect(canSeeTemplates({ role: "super_clinician" })).toBe(false);
    expect(switchPath("/o/t/h/h1/document-templates", here.trust, here.hospital)).toMatch(/\/document-templates$/);
  });
  it("while the trust's own admin is unchanged", () => {
    expect(canEdit(member)).toBe(true);
    expect(canChange(member, null, "super_clinician")).toBe(true);
    expect(canManageContent(member.trust)).toBe(true);
  });
});

describe("the words over the patient's own form", () => {
  it("say support is reading it, not filling it in", () => {
    expect(onBehalfWords("Pat Patient", "health questionnaire", true)).toBe(
      "Preopsis support can read Pat Patient's health questionnaire but not change it. Nothing typed here is saved.",
    );
  });
  it("while the trust's own staff are filling it in for the patient (S14)", () => {
    expect(onBehalfWords("Pat Patient", "health questionnaire", false)).toBe(
      "You're filling in Pat Patient's health questionnaire for them. The answers are saved as theirs, marked as entered by you.",
    );
  });
});

describe("the line under the form's title", () => {
  it("doesn't tell support that answers are saved", () => {
    expect(onBehalfIntro("Pat Patient", true)).toBe("For Pat Patient.");
    expect(onBehalfIntro("Pat Patient", false)).toBe(
      "For Pat Patient. Complete each section with them. Answers are saved as you go.",
    );
  });
});

describe("the banner", () => {
  it("names the trust and says it is view only", () => {
    expect(supportWords("Trust A")).toBe("Preopsis support: viewing Trust A. You can look but not change anything");
  });
  it("links back to the trust's page in the console", () => {
    expect(consoleTrustPath("t1")).toBe("/admin/trusts/t1");
  });
});
