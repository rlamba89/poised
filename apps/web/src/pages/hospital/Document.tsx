import { useParams } from "react-router";
import { useHospital } from "@/lib/auth";
import { DocumentPage } from "@/features/documents/DocumentPage";

export function Document() {
  const { eid, tid } = useParams() as { eid: string; tid: string };
  const { base } = useHospital();
  return <DocumentPage key={`${eid}/${tid}`} base={base} episodeId={eid} templateId={tid} />;
}
