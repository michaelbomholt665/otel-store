-- internal/database/queries/traces.sql
-- Read one page of trace summaries.

WITH summaries AS (
    SELECT
        trace_id,
        min(start_ns) AS first_ns,
        list(DISTINCT service ORDER BY service) AS services,
        count(*) AS span_count,
        bool_or(status = 2) AS has_error
    FROM spans
    GROUP BY trace_id
)

SELECT
    trace_id,
    first_ns,
    services,
    span_count,
    has_error
FROM summaries
WHERE
    first_ns >= $1 AND first_ns < $2
    AND ($3 = '' OR list_contains(services, $3)) -- noqa: ST10
    AND ($4::BOOLEAN IS NULL OR has_error = $4)
    AND ($5 = '' OR first_ns < $6 OR (first_ns = $6 AND trace_id > $5)) -- noqa: ST10
ORDER BY first_ns DESC, trace_id ASC
LIMIT $7;
