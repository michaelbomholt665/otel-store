package database

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/hex"

	_ "github.com/duckdb/duckdb-go/v2"
	collectortrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	trace "go.opentelemetry.io/proto/otlp/trace/v1"
	"google.golang.org/protobuf/proto"
)

//go:embed migrations/001_spans.sql
var schema string

//go:embed queries/insert.sql
var insertSQL string

// Open initializes a persistent trace store.
func Open(ctx context.Context, path string) (*sql.DB, error) {
	db, err := sql.Open("duckdb", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.ExecContext(ctx, schema); err != nil {
		db.Close()
		return nil, err
	}
	if err := migrateIdentity(ctx, db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// Save commits one export, keeping the first copy of each span.
func Save(ctx context.Context, db *sql.DB, req *collectortrace.ExportTraceServiceRequest) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmt, err := tx.PrepareContext(ctx, insertSQL)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, rs := range req.GetResourceSpans() {
		id := resourceIdentity(rs)
		for _, ss := range rs.GetScopeSpans() {
			for _, s := range ss.GetSpans() {
				payload, err := marshalSpan(rs, ss, s)
				if err != nil {
					return err
				}
				_, err = stmt.ExecContext(ctx, hex.EncodeToString(s.GetTraceId()),
					hex.EncodeToString(s.GetSpanId()), hex.EncodeToString(s.GetParentSpanId()),
					id.service, s.GetName(), s.GetStartTimeUnixNano(), s.GetEndTimeUnixNano(),
					int32(s.GetStatus().GetCode()), payload, id.project, id.version, id.instance, id.environment)
				if err != nil {
					return err
				}
			}
		}
	}
	return tx.Commit()
}

func marshalSpan(rs *trace.ResourceSpans, ss *trace.ScopeSpans, s *trace.Span) ([]byte, error) {
	return proto.Marshal(&collectortrace.ExportTraceServiceRequest{
		ResourceSpans: []*trace.ResourceSpans{{
			Resource: rs.Resource, SchemaUrl: rs.SchemaUrl,
			ScopeSpans: []*trace.ScopeSpans{{
				Scope: ss.Scope, SchemaUrl: ss.SchemaUrl, Spans: []*trace.Span{s},
			}},
		}},
	})
}
