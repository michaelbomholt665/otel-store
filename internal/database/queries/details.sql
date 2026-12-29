SELECT trace_id, span_id, parent_id, service, name, start_ns, end_ns - start_ns, status, payload,
       project, version, instance, environment,
       EXISTS (SELECT 1 FROM spans WHERE trace_id = $3 AND NOT (($1 IS NULL OR project = $1) AND ($2 = '' OR service = $2)))
FROM scoped
WHERE trace_id = $3 AND ($4 = '' OR (start_ns, span_id) > ($5, $4))
ORDER BY start_ns, span_id
LIMIT $6;
