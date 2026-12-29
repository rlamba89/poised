// The trust's document templates (S54): the list, and one template's editor. For admins of the
// whole trust (every hospital's or one's) and admins of this hospital (its own).
// Preopsis support reads them and changes nothing (S65).
import { useParams } from "react-router";
import { Alert } from "@mantine/core";
import { canSeeTemplates, useHospital } from "@/lib/auth";
import { TemplatesPage } from "@/features/documents/TemplatesPage";
import { TemplateEditor } from "@/features/documents/TemplateEditor";

const REFUSED = "Only admins can build document templates.";

export function DocumentTemplates() {
  const here = useHospital();
  if (!canSeeTemplates(here)) return <Alert color="orange">{REFUSED}</Alert>;
  return <TemplatesPage key={here.trust.id} apiPath={`/o/${here.trust.id}/document-templates`} pagePath={`${here.base}/document-templates`} platform={false} support={here.support} />;
}

export function DocumentTemplate() {
  const { tid } = useParams() as { tid: string };
  const here = useHospital();
  if (!canSeeTemplates(here)) return <Alert color="orange">{REFUSED}</Alert>;
  return <TemplateEditor key={tid} apiPath={`/o/${here.trust.id}/document-templates`} pagePath={`${here.base}/document-templates`} templateId={tid} support={here.support} />;
}
