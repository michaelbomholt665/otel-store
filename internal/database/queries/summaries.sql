-- internal/database/queries/summaries.sql
-- Read one page of scoped trace summaries.

SELECT
    trace_id,
    min(start_ns) AS first_ns,
    count(*) AS span_count,
    bool_or(status = 2) AS has_error,
    exists(
        SELECT 1 FROM spans AS x
        WHERE
            x.trace_id = s.trace_id
            AND NOT (($1 IS NULL OR x.project = $1) AND ($2 = '' OR x.service = $2)) -- noqa: ST10
    ) AS is_partial
FROM scoped AS s
GROUP BY trace_id
HAVING
    first_ns >= $3 AND first_ns < $4
    AND ($5 = '' OR first_ns < $6 OR (first_ns = $6 AND trace_id > $5)) -- noqa: ST10
ORDER BY first_ns DESC, trace_id ASC
LIMIT $7;
