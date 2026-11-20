-- +goose Up
-- Document templates (plan C9, session S54; DOC-01, DOC-03): a POA document's layout, as an
-- ordered list of blocks from a fixed list, each with its own options. Go checks the shape
-- (internal/document); the browser works out what a document shows (packages/clinical).
--   - org_id NULL: Preopsis's ready-made ones, managed by platform admins
--     (/api/admin/document-templates); a hospital with no template of its own is offered them.
--   - org_id set: the trust's; hospital_id NULL is for every hospital of the trust, otherwise for
--     that hospital only (as procedures, S19).
--   - A template is never deleted, only retired: a retired one isn't offered any more.
--   - revision counts the saves: a save sends the one its page loaded, and a stale one is refused.
-- No patient data.
CREATE TABLE document_templates (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id      uuid REFERENCES orgs ON DELETE CASCADE,
    hospital_id uuid,
    name        text NOT NULL CHECK (name <> ''),
    blocks      jsonb NOT NULL CHECK (jsonb_typeof(blocks) = 'array'),
    revision    integer NOT NULL DEFAULT 1,
    retired     boolean NOT NULL DEFAULT false,
    created_by  uuid REFERENCES users,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_by  uuid REFERENCES users,
    updated_at  timestamptz NOT NULL DEFAULT now(),
    -- Preopsis's own belong to no hospital.
    CHECK (org_id IS NOT NULL OR hospital_id IS NULL),
    CONSTRAINT document_templates_hospital_fkey FOREIGN KEY (org_id, hospital_id) REFERENCES hospitals (org_id, id) ON DELETE CASCADE
);
-- Names are unique within a trust, and within Preopsis's own, in any case, retired ones included.
CREATE UNIQUE INDEX document_templates_name_key
    ON document_templates (coalesce(org_id, '00000000-0000-0000-0000-000000000000'), lower(name));

-- +goose Down
DROP TABLE document_templates;
