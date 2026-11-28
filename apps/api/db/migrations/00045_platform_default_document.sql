-- +goose Up
-- Preopsis's default document (S55 verification 1, V-2): the template a hospital's Print opens
-- until an admin chooses one. It was found by the name "Full POA", which a platform admin may
-- change; now it's marked. Only one of Preopsis's own templates may be marked. The seed marks
-- "Full POA" when none is (cmd/seed); this marks the one already there. No patient data.
ALTER TABLE document_templates ADD COLUMN platform_default boolean NOT NULL DEFAULT false;
ALTER TABLE document_templates ADD CONSTRAINT document_templates_platform_default_check CHECK (NOT platform_default OR org_id IS NULL);
CREATE UNIQUE INDEX document_templates_one_platform_default ON document_templates ((true)) WHERE platform_default;
UPDATE document_templates SET platform_default = true WHERE org_id IS NULL AND lower(name) = 'full poa';

-- +goose Down
DROP INDEX document_templates_one_platform_default;
ALTER TABLE document_templates DROP COLUMN platform_default;
