-- internal/database/queries/identity_batch.sql
-- Read a batch of spans that still need resource identities.

SELECT
    trace_id,
    span_id,
    payload
FROM spans
WHERE project IS NULL
LIMIT 256; -- noqa: AM09
