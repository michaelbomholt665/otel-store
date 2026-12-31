-- internal/database/queries/details.sql
-- Read one page of spans from a scoped trace.

SELECT -- noqa: ST06
    trace_id,
    span_id,
    parent_id,
    service,
    name,
    start_ns,
    end_ns - start_ns AS duration_ns,
    status,
    payload,
    project,
    version,
    instance,
    environment,
    EXISTS(
        SELECT 1 FROM spans
        WHERE
            spans.trace_id = $3
            AND NOT (($1 IS NULL OR spans.project = $1) AND ($2 = '' OR spans.service = $2)) -- noqa: ST10
    ) AS is_partial
FROM scoped
WHERE trace_id = $3 AND ($4 = '' OR (start_ns, span_id) > ($5, $4)) -- noqa: ST10
ORDER BY start_ns, span_id
LIMIT $6;
