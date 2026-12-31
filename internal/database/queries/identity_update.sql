-- internal/database/queries/identity_update.sql
-- Store the recovered resource identity for a span.

UPDATE spans
SET
    project = $1,
    version = $2,
    instance = $3,
    environment = $4
WHERE trace_id = $5 AND span_id = $6;
