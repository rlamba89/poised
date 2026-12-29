-- +goose Up
-- Preopsis support (plan C10, session S65; OPS-06, Rahul 29 Dec 2026). A platform admin with no
-- membership of a trust may now view every trust's data, view only, and every view is in that
-- trust's own audit log. The row still names the person (users.name), with this flag saying it was
-- Preopsis support rather than the trust's own staff, so a trust reading its log can tell them
-- apart and filter by them.
ALTER TABLE audit_log ADD COLUMN support boolean NOT NULL DEFAULT false;

-- Only staff can be support: a patient's link never is.
ALTER TABLE audit_log ADD CONSTRAINT audit_log_support_check CHECK (NOT support OR actor = 'staff');

-- The log's own screen filters by it ("Preopsis support"), newest first, like every other filter.
CREATE INDEX audit_log_support_idx ON audit_log (org_id, at DESC, id DESC) WHERE support;

-- +goose Down
DROP INDEX audit_log_support_idx;
ALTER TABLE audit_log DROP CONSTRAINT audit_log_support_check;
ALTER TABLE audit_log DROP COLUMN support;
