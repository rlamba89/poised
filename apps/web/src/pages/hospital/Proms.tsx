import { useParams } from "react-router";
import { PromsPage } from "@/features/proms/PromsPage";
import { PromsPreviewPage } from "@/features/proms/PromsPreviewPage";
import { PromsReportPage } from "@/features/proms/PromsReportPage";

export function Proms() {
  return <PromsPage />;
}

export function PromsReport() {
  return <PromsReportPage />;
}

export function PromsPreview() {
  const { pid } = useParams() as { pid: string };
  return <PromsPreviewPage key={pid} instrument={pid} />;
}
