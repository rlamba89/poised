-- +goose Up
-- The sign-off block is gone from the document block list (S55 test report 1; Rahul, 21 Nov: the
-- app already records who did what, and the PDF's footer says who made it and when). Go's shape
-- check now refuses it, so it's taken out of every saved template here, Preopsis's included,
-- keeping the other blocks in their order with their options. A changed template's revision goes
-- up, so a page that loaded it before gets "stale" on save. A template that held nothing else is
-- retired (it would show nothing). No patient data.
UPDATE document_templates t
SET blocks   = kept.blocks,
    revision = t.revision + 1,
    retired  = t.retired OR kept.blocks = '[]'::jsonb
FROM (
    SELECT id, coalesce(
        (SELECT jsonb_agg(b ORDER BY n) FROM jsonb_array_elements(blocks) WITH ORDINALITY AS e(b, n)
         WHERE b ->> 'kind' IS DISTINCT FROM 'signOff'),
        '[]'::jsonb) AS blocks
    FROM document_templates
    WHERE blocks @> '[{"kind": "signOff"}]'
) kept
WHERE t.id = kept.id;

-- +goose Down
-- Nothing to undo: the removed blocks can't be put back.
SELECT 1;
