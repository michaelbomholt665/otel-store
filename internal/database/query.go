package database

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"

	"github.com/duckdb/duckdb-go/v2"
	trace "go.opentelemetry.io/proto/otlp/trace/v1"
)

//go:embed queries/traces.sql
var tracesSQL string

//go:embed queries/spans.sql
var spansSQL string

// Page starts after the given pair, or at the beginning when AfterID is empty.
type Page struct {
	Limit   int
	AfterNS uint64
	AfterID string
}

type Filter struct {
	Page
	Service      string
	FromNS, ToNS uint64
	Error        *bool
}

type Summary struct {
	TraceID   string   `json:"trace_id"`
	StartNS   uint64   `json:"start_ns"`
	Services  []string `json:"services"`
	SpanCount int64    `json:"span_count"`
	Error     bool     `json:"error"`
}

type Detail struct {
	TraceID    string `json:"trace_id"`
	SpanID     string `json:"span_id"`
	ParentID   string `json:"parent_id"`
	Service    string `json:"service"`
	Name       string `json:"name"`
	StartNS    uint64 `json:"start_ns"`
	DurationNS uint64 `json:"duration_ns"`
	Status     string `json:"status"`
	Payload    []byte `json:"-"`
}

var errLimit = errors.New("page limit must be between 1 and 100")

// Traces returns whole traces in [FromNS, ToNS), including one lookahead row.
func Traces(ctx context.Context, db *sql.DB, f Filter) ([]Summary, error) {
	if f.Limit < 1 || f.Limit > 100 {
		return nil, errLimit
	}
	rows, err := db.QueryContext(ctx, tracesSQL, f.FromNS, f.ToNS, f.Service, f.Error, f.AfterID, f.AfterNS, f.Limit+1)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []Summary
	for rows.Next() {
		var s Summary
		var services duckdb.Composite[[]string]
		if err := rows.Scan(&s.TraceID, &s.StartNS, &services, &s.SpanCount, &s.Error); err != nil {
			return nil, err
		}
		s.Services = services.Get()
		result = append(result, s)
	}
	return result, rows.Err()
}

// HasTrace distinguishes an exhausted span page from an unknown trace.
func HasTrace(ctx context.Context, db *sql.DB, id string) (bool, error) {
	var found bool
	err := db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM spans WHERE trace_id = ?)", id).Scan(&found)
	return found, err
}

// Spans returns spans in start order, including one lookahead row.
func Spans(ctx context.Context, db *sql.DB, id string, p Page) ([]Detail, error) {
	if p.Limit < 1 || p.Limit > 100 {
		return nil, errLimit
	}
	rows, err := db.QueryContext(ctx, spansSQL, id, p.AfterID, p.AfterNS, p.Limit+1)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []Detail
	for rows.Next() {
		var d Detail
		var status trace.Status_StatusCode
		if err := rows.Scan(&d.TraceID, &d.SpanID, &d.ParentID, &d.Service, &d.Name,
			&d.StartNS, &d.DurationNS, &status, &d.Payload); err != nil {
			return nil, err
		}
		d.Status = status.String()
		result = append(result, d)
	}
	return result, rows.Err()
}
