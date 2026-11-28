import { useParams } from "react-router";
import { PromsPage } from "@/features/proms/PromsPage";
import { PromsPreviewPage } from "@/features/proms/PromsPreviewPage";

export function Proms() {
  return <PromsPage />;
}

export function PromsPreview() {
  const { pid } = useParams() as { pid: string };
  return <PromsPreviewPage key={pid} instrument={pid} />;
}
