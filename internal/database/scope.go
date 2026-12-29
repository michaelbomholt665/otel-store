package database

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	trace "go.opentelemetry.io/proto/otlp/trace/v1"
)

type Scope struct {
	Project          *string
	Service, TraceID string
	FromNS, ToNS     uint64
	Limit            int
	After            *Position
}

type Position struct {
	Project, Service, ID string
	StartNS              uint64
}

type EvidenceRow struct {
	Project     string `json:"project,omitempty"`
	Unassigned  bool   `json:"unassigned,omitempty"`
	Version     string `json:"version,omitempty"`
	Instance    string `json:"instance,omitempty"`
	Environment string `json:"environment,omitempty"`
	SpanCount   int64  `json:"span_count,omitempty"`
	Partial     bool   `json:"partial,omitempty"`
	Error       bool   `json:"error,omitempty"`
	Detail
}

func (r EvidenceRow) Position() Position {
	id := r.TraceID
	if r.SpanID != "" {
		id = r.SpanID
	}
	return Position{r.Project, r.Service, id, r.StartNS}
}

const scoped = "WITH scoped AS (SELECT * FROM spans WHERE ($1 IS NULL OR project = $1) AND ($2 = '' OR service = $2)) "

//go:embed queries/discover.sql
var discoverSQL string

//go:embed queries/summaries.sql
var summariesSQL string

//go:embed queries/details.sql
var detailsSQL string

// Evidence returns one lookahead row. An empty project selects unassigned resources; nil selects all.
func Evidence(ctx context.Context, db *sql.DB, kind string, f Scope) ([]EvidenceRow, error) {
	if f.Limit < 1 || f.Limit > 100 {
		return nil, errLimit
	}
	var p Position
	if f.After != nil {
		p = *f.After
	}
	var rows *sql.Rows
	var err error
	switch kind {
	case "projects", "services":
		rows, err = db.QueryContext(ctx, scoped+discoverSQL, f.Project, f.Service, kind == "services", f.FromNS, f.ToNS, f.After != nil, p.Project, p.Service, f.Limit+1)
	case "traces":
		rows, err = db.QueryContext(ctx, scoped+summariesSQL, f.Project, f.Service, f.FromNS, f.ToNS, p.ID, p.StartNS, f.Limit+1)
	case "spans":
		rows, err = db.QueryContext(ctx, scoped+detailsSQL, f.Project, f.Service, f.TraceID, p.ID, p.StartNS, f.Limit+1)
	default:
		return nil, errors.New("unknown evidence kind")
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []EvidenceRow
	for rows.Next() {
		var r EvidenceRow
		switch kind {
		case "projects", "services":
			err = rows.Scan(&r.Project, &r.Service, &r.SpanCount)
		case "traces":
			err = rows.Scan(&r.TraceID, &r.StartNS, &r.SpanCount, &r.Error, &r.Partial)
		case "spans":
			var status trace.Status_StatusCode
			err = rows.Scan(&r.TraceID, &r.SpanID, &r.ParentID, &r.Service, &r.Name, &r.StartNS, &r.DurationNS, &status, &r.Payload, &r.Project, &r.Version, &r.Instance, &r.Environment, &r.Partial)
			r.Status = status.String()
		}
		if err != nil {
			return nil, err
		}
		r.Unassigned = kind != "traces" && r.Project == ""
		result = append(result, r)
	}
	return result, rows.Err()
}
