// Preopsis's ready-made document templates (S54, DOC-03), in the platform admin's console.
import { useParams } from "react-router";
import { TemplatesPage } from "@/features/documents/TemplatesPage";
import { TemplateEditor } from "@/features/documents/TemplateEditor";

const API = "/admin/document-templates";

export function DocumentTemplates() {
  return <TemplatesPage apiPath={API} pagePath={API} platform />;
}

export function DocumentTemplate() {
  const { tid } = useParams() as { tid: string };
  return <TemplateEditor key={tid} apiPath={API} pagePath={API} templateId={tid} />;
}
