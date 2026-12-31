-- internal/database/queries/insert.sql
-- Insert a span unless its primary key is already stored.

INSERT INTO
    spans (
        trace_id, span_id, parent_id, service, name, start_ns, end_ns,
        status, payload, project, version, instance, environment
    )
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
ON CONFLICT (trace_id, span_id) DO NOTHING;
