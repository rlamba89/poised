// The trust's document templates (S54): the list, and one template's editor. For admins of the
// whole trust (every hospital's or one's) and admins of this hospital (its own).
import { useParams } from "react-router";
import { Alert } from "@mantine/core";
import { canBuildTemplates, useHospital } from "@/lib/auth";
import { TemplatesPage } from "@/features/documents/TemplatesPage";
import { TemplateEditor } from "@/features/documents/TemplateEditor";

const REFUSED = "Only admins can build document templates.";

export function DocumentTemplates() {
  const here = useHospital();
  if (!canBuildTemplates(here)) return <Alert color="orange">{REFUSED}</Alert>;
  return <TemplatesPage key={here.trust.id} apiPath={`/o/${here.trust.id}/document-templates`} pagePath={`${here.base}/document-templates`} platform={false} />;
}

export function DocumentTemplate() {
  const { tid } = useParams() as { tid: string };
  const here = useHospital();
  if (!canBuildTemplates(here)) return <Alert color="orange">{REFUSED}</Alert>;
  return <TemplateEditor key={tid} apiPath={`/o/${here.trust.id}/document-templates`} pagePath={`${here.base}/document-templates`} templateId={tid} />;
}
