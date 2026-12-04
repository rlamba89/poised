import { useParams } from "react-router";
import PatientHQ from "@/features/patient/PatientHQ";

// One of the signed-in patient's episodes: their questionnaire (S14). S15 adds their home, /home.
export function PatientEpisode() {
  const { eid } = useParams() as { eid: string };
  return <PatientHQ key={eid} path={`/p/episodes/${eid}`} />;
}

// A baseline PROMs form on its own (S57): the same form screens, on the form's own routes.
export function PatientProms() {
  const { eid, pfid } = useParams() as { eid: string; pfid: string };
  return <PatientHQ key={pfid} path={`/p/episodes/${eid}/proms/${pfid}`} promsForm />;
}
