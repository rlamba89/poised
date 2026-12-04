import { useParams } from "react-router";
import { useHospital } from "@/lib/auth";
import { PatientFormPage } from "@/features/episodes/PatientFormPage";

// Staff filling in the patient's HQ for them (PAT-09, S14).
export function PatientForm() {
  const { eid } = useParams() as { eid: string };
  const { base } = useHospital();
  return <PatientFormPage key={eid} base={base} episodeId={eid} />;
}

// Staff filling in one of the patient's PROMs forms for them (S57 answers 6).
export function PatientPromsForm() {
  const { eid, pfid } = useParams() as { eid: string; pfid: string };
  const { base } = useHospital();
  return <PatientFormPage key={pfid} base={base} episodeId={eid} promsForm={pfid} />;
}
