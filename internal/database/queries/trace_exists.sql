-- internal/database/queries/trace_exists.sql
-- Check whether the store has any span for a trace.

SELECT EXISTS(
    SELECT 1 FROM spans
    WHERE trace_id = $1
);
