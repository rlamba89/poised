-- +goose Up
-- Documents on paper (plan C9, session S55; S55 answers 3): each Print or Download PDF of a
-- document writes one audit row (document.print), which must say which template was printed. The
-- log holds IDs only, so the template's id, never its content; its name is read when the log is.
-- Templates are never deleted (S54), so the reference always resolves.
ALTER TABLE audit_log ADD COLUMN document_template_id uuid REFERENCES document_templates;

-- +goose Down
ALTER TABLE audit_log DROP COLUMN document_template_id;
