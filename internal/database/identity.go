package database

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"

	collectortrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	trace "go.opentelemetry.io/proto/otlp/trace/v1"
	"google.golang.org/protobuf/proto"
)

//go:embed migrations/002_identity.sql
var identitySQL string

type identity struct{ project, service, version, instance, environment string }

func resourceIdentity(rs *trace.ResourceSpans) identity {
	var id identity
	for _, a := range rs.GetResource().GetAttributes() {
		v := a.GetValue().GetStringValue()
		switch a.GetKey() {
		case "service.namespace":
			id.project = v
		case "service.name":
			if id.service == "" {
				id.service = v
			}
		case "service.version":
			id.version = v
		case "service.instance.id":
			id.instance = v
		case "deployment.environment.name":
			id.environment = v
		case "deployment.environment":
			if id.environment == "" {
				id.environment = v
			}
		}
	}
	return id
}

func migrateIdentity(ctx context.Context, db *sql.DB) error {
	var done bool
	err := db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema=current_schema() AND table_name='spans' AND column_name='project')").Scan(&done)
	if err != nil || done {
		return err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, identitySQL); err != nil {
		return err
	}
	for {
		rows, err := tx.QueryContext(ctx, "SELECT trace_id,span_id,payload FROM spans WHERE project IS NULL LIMIT 256")
		if err != nil {
			return err
		}
		type record struct {
			traceID, spanID string
			identity
		}
		var batch []record
		for rows.Next() {
			var r record
			var data []byte
			if err := rows.Scan(&r.traceID, &r.spanID, &data); err != nil {
				rows.Close()
				return err
			}
			var req collectortrace.ExportTraceServiceRequest
			if proto.Unmarshal(data, &req) != nil || len(req.ResourceSpans) != 1 {
				rows.Close()
				return errors.New("cannot recover span resource during identity migration")
			}
			r.identity = resourceIdentity(req.ResourceSpans[0])
			batch = append(batch, r)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if len(batch) == 0 {
			return tx.Commit()
		}
		for _, r := range batch {
			if _, err := tx.ExecContext(ctx, "UPDATE spans SET project=?,version=?,instance=?,environment=? WHERE trace_id=? AND span_id=?", r.project, r.version, r.instance, r.environment, r.traceID, r.spanID); err != nil {
				return err
			}
		}
	}
}
