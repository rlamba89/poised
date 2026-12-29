// Staff filling in the patient's HQ on their behalf, e.g. on the phone (PAT-09, S14): the
// patient's own form, through …/episodes/<id>/patient-form. The answers are the patient's, marked
// "entered by" the staff member on the episode, the validation screens and the POA Summary. The
// form draws its own "← Episode" link, which saves the answer just typed before leaving.
// Preopsis support opening it is a read: every save is refused, so the banner says so (S65).
import { Stack } from "@mantine/core";
import PatientHQ from "@/features/patient/PatientHQ";

export function PatientFormPage({ base, episodeId, promsForm, support }: { base: string; episodeId: string; promsForm?: string; support?: boolean }) {
  const back = `${base}/episodes/${episodeId}`;
  // S57: one of its PROMs forms (…/patient-form/proms/<form>), or the HQ with any asked with it.
  const path = promsForm ? `${back}/patient-form/proms/${promsForm}` : `${back}/patient-form`;
  return (
    <Stack maw={960} mx="auto">
      <PatientHQ path={path} onBehalf={{ back, support }} promsForm={!!promsForm} />
    </Stack>
  );
}
