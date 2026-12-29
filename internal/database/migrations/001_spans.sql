CREATE TABLE IF NOT EXISTS spans (
    trace_id VARCHAR NOT NULL,
    span_id VARCHAR NOT NULL,
    parent_id VARCHAR NOT NULL,
    service VARCHAR NOT NULL,
    name VARCHAR NOT NULL,
    start_ns UBIGINT NOT NULL,
    end_ns UBIGINT NOT NULL,
    status INTEGER NOT NULL,
    payload BLOB NOT NULL,
    CHECK (end_ns >= start_ns),
    PRIMARY KEY (trace_id, span_id)
);
