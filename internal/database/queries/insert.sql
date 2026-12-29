INSERT INTO spans (trace_id, span_id, parent_id, service, name, start_ns, end_ns, status, payload, project, version, instance, environment)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (trace_id, span_id) DO NOTHING;
