-- internal/database/queries/spans.sql
-- Read one page of spans for a trace.

SELECT -- noqa: ST06
    trace_id,
    span_id,
    parent_id,
    service,
    name,
    start_ns,
    end_ns - start_ns AS duration_ns,
    status,
    payload
FROM spans
WHERE
    trace_id = $1
    AND ($2 = '' OR start_ns > $3 OR (start_ns = $3 AND span_id > $2)) -- noqa: ST10
ORDER BY start_ns ASC, span_id ASC
LIMIT $4;
