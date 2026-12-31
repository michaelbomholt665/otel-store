-- internal/database/queries/discover.sql
-- Count spans by project or service in the requested window.

SELECT
    project,
    CASE WHEN $3 THEN service ELSE '' END AS service_key,
    count(*) AS span_count
FROM scoped
WHERE start_ns >= $4 AND start_ns < $5
GROUP BY project, service_key
HAVING NOT $6 OR (project, service_key) > ($7, $8)
ORDER BY project, service_key
LIMIT $9;
