// internal/database/identity.go
// Extract and migrate span resource identities.

package database

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"

	collectortrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	trace "go.opentelemetry.io/proto/otlp/trace/v1"
	"google.golang.org/protobuf/proto"
)

//go:embed migrations/002_identity.sql
var identitySQL string

//go:embed queries/identity_exists.sql
var identityExistsSQL string

//go:embed queries/identity_batch.sql
var identityBatchSQL string

//go:embed queries/identity_update.sql
var identityUpdateSQL string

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
	err := db.QueryRowContext(ctx, identityExistsSQL).Scan(&done)
	if err != nil {
		return fmt.Errorf("check identity migration: %w", err)
	}
	if done {
		return nil
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin identity migration: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck // Cleanup after failure or commit.
	if _, err = tx.ExecContext(ctx, identitySQL); err != nil {
		return fmt.Errorf("apply identity migration: %w", err)
	}
	for {
		batch, err := readIdentityBatch(ctx, tx)
		if err != nil {
			return err
		}
		if len(batch) == 0 {
			if err := tx.Commit(); err != nil {
				return fmt.Errorf("commit identity migration: %w", err)
			}
			return nil
		}
		for _, r := range batch {
			if _, err := tx.ExecContext(ctx, identityUpdateSQL, r.project, r.version, r.instance, r.environment, r.traceID, r.spanID); err != nil {
				return fmt.Errorf("update span identity: %w", err)
			}
		}
	}
}

type identityRecord struct {
	traceID, spanID string
	identity
}

func readIdentityBatch(ctx context.Context, tx *sql.Tx) ([]identityRecord, error) {
	rows, err := tx.QueryContext(ctx, identityBatchSQL)
	if err != nil {
		return nil, fmt.Errorf("read identity batch: %w", err)
	}
	defer rows.Close() //nolint:errcheck // Iteration checks rows.Err.

	var batch []identityRecord
	for rows.Next() {
		var r identityRecord
		var data []byte
		if err := rows.Scan(&r.traceID, &r.spanID, &data); err != nil {
			return nil, fmt.Errorf("scan identity batch: %w", err)
		}
		var req collectortrace.ExportTraceServiceRequest
		if proto.Unmarshal(data, &req) != nil || len(req.ResourceSpans) != 1 {
			return nil, errors.New("cannot recover span resource during identity migration")
		}
		r.identity = resourceIdentity(req.ResourceSpans[0])
		batch = append(batch, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate identity batch: %w", err)
	}
	return batch, nil
}
