// internal/server/diagnostics.go
// Serve scoped diagnostic query requests.

package server

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"otel-store/internal/database"
)

type Diagnostics struct {
	Rows     []json.RawMessage `json:"rows"`
	Complete Completion        `json:"complete"`
}

type Completion struct {
	Project   *string `json:"project"`
	Next      *string `json:"next_cursor"`
	Type      string  `json:"type"`
	Kind      string  `json:"kind"`
	Service   string  `json:"service,omitempty"`
	TraceID   string  `json:"trace_id,omitempty"`
	Since     string  `json:"since,omitempty"`
	Until     string  `json:"until,omitempty"`
	Limit     int     `json:"limit"`
	Returned  int     `json:"returned"`
	Truncated bool    `json:"truncated"`
}

type continuation struct {
	Kind      string
	Selection string
	After     database.Position
}

func window(q url.Values, now time.Time) (time.Time, time.Time, error) {
	if q.Has("since") || q.Has("until") {
		since, e1 := bound(q, "since", time.Time{})
		until, e2 := bound(q, "until", time.Time{})
		if q.Has("last") || e1 != nil || e2 != nil || since.Before(time.Unix(0, 0)) || !since.Before(until) ||
			until.After(time.Unix(0, math.MaxInt64)) {
			return time.Time{}, time.Time{}, errBadQuery
		}
		return since, until, nil
	}
	d := 15 * time.Minute
	if q.Has("last") {
		s := q.Get("last")
		if len(s) < 2 {
			return time.Time{}, time.Time{}, errBadQuery
		}
		unit := map[byte]time.Duration{'s': time.Second, 'm': time.Minute, 'h': time.Hour, 'd': 24 * time.Hour}[s[len(s)-1]]
		n, err := strconv.ParseUint(s[:len(s)-1], 10, 64)
		if err != nil || n == 0 || unit == 0 || n > uint64(now.UnixNano()/int64(unit)) {
			return time.Time{}, time.Time{}, errBadQuery
		}
		d = time.Duration(n) * unit
	}
	return now.Add(-d), now, nil
}

func selection(r *http.Request, kind string) (database.Scope, continuation, error) {
	f := database.Scope{Limit: 50, TraceID: strings.ToLower(r.PathValue("trace_id"))}
	c := continuation{Kind: kind}
	q, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return f, c, errBadQuery
	}
	for k, v := range q {
		if len(v) != 1 || v[0] == "" {
			return f, c, errBadQuery
		}
		switch k {
		case "project", "service", "since", "until", "last", "cursor":
		case "unassigned":
			if v[0] != "true" || q.Has("project") {
				return f, c, errBadQuery
			}
		case "limit":
			f.Limit, err = strconv.Atoi(v[0])
			if err != nil || f.Limit < 1 || f.Limit > 100 {
				return f, c, errBadQuery
			}
		default:
			return f, c, errBadQuery
		}
	}
	if kind == "spans" && (!validID(f.TraceID, 32) || q.Has("last") || q.Has("since") || q.Has("until")) {
		return f, c, errBadQuery
	}
	if q.Has("project") || q.Has("unassigned") {
		project := q.Get("project")
		f.Project = &project
	}
	f.Service = q.Get("service")
	q.Set("limit", strconv.Itoa(f.Limit))
	q.Set("trace_id", f.TraceID)
	if q.Has("cursor") {
		raw, err := base64.RawURLEncoding.Strict().DecodeString(q.Get("cursor"))
		if err != nil || json.Unmarshal(raw, &c) != nil || c.Kind != kind || q.Has("last") {
			return f, c, errBadQuery
		}
		q.Del("cursor")
		saved, err := url.ParseQuery(c.Selection)
		if err != nil {
			return f, c, errBadQuery
		}
		if kind != "spans" && !q.Has("since") && !q.Has("until") {
			q.Set("since", saved.Get("since"))
			q.Set("until", saved.Get("until"))
		}
		if q.Encode() != c.Selection {
			return f, c, errBadQuery
		}
		f.After = &c.After
	}
	if kind != "spans" {
		since, until, err := window(q, time.Now().UTC())
		if err != nil {
			return f, c, err
		}
		f.FromNS, f.ToNS = uint64(since.UnixNano()), uint64(until.UnixNano())
		q.Del("last")
		q.Set("since", UTCStart(f.FromNS))
		q.Set("until", UTCStart(f.ToNS))
	}
	c.Selection = q.Encode()
	return f, c, nil
}

func diagnostics(db *sql.DB, kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		p, err := readDiagnostics(db, r, kind)
		if err != nil {
			code, msg := pageError(err)
			w.WriteHeader(code)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": msg}) //nolint:errcheck // Status is committed.
			return
		}
		if err := json.NewEncoder(w).Encode(p); err != nil {
			return // A write failure cannot be recovered here.
		}
	}
}

func readDiagnostics(db *sql.DB, r *http.Request, kind string) (Diagnostics, error) {
	f, c, err := selection(r, kind)
	if err != nil {
		return Diagnostics{}, err
	}
	rows, err := database.Evidence(r.Context(), db, kind, f)
	if err != nil {
		return Diagnostics{}, fmt.Errorf("read diagnostic evidence: %w", err)
	}
	if kind == "spans" && len(rows) == 0 {
		if f.After == nil {
			return Diagnostics{}, errTraceNotFound
		}
		f.After = nil
		f2 := f
		f2.Limit = 1
		found, err := database.Evidence(r.Context(), db, kind, f2)
		if err != nil {
			return Diagnostics{}, fmt.Errorf("check diagnostic trace exists: %w", err)
		}
		if len(found) == 0 {
			return Diagnostics{}, errTraceNotFound
		}
	}
	meta := Completion{
		Type:    "complete",
		Kind:    kind,
		Project: f.Project,
		Service: f.Service,
		TraceID: f.TraceID,
		Limit:   f.Limit,
	}
	if kind != "spans" {
		meta.Since, meta.Until = UTCStart(f.FromNS), UTCStart(f.ToNS)
	}
	if len(rows) > f.Limit {
		rows = rows[:f.Limit]
		c.After = rows[len(rows)-1].Position()
		raw, err := json.Marshal(c)
		if err != nil {
			return Diagnostics{}, fmt.Errorf("encode diagnostic cursor: %w", err)
		}
		token := base64.RawURLEncoding.EncodeToString(raw)
		meta.Next = &token
		meta.Truncated = true
	}
	meta.Returned = len(rows)
	p := Diagnostics{Rows: make([]json.RawMessage, 0, len(rows)), Complete: meta}
	for _, row := range rows {
		data, err := diagnosticRow(kind, row)
		if err != nil {
			return Diagnostics{}, err
		}
		p.Rows = append(p.Rows, data)
	}
	return p, nil
}

func diagnosticRow(kind string, r database.EvidenceRow) (json.RawMessage, error) {
	switch kind {
	case "projects", "services":
		return marshalDiagnosticRow(struct {
			Project    string `json:"project"`
			Unassigned bool   `json:"unassigned"`
			Service    string `json:"service,omitempty"`
			Count      int64  `json:"span_count"`
		}{r.Project, r.Unassigned, r.Service, r.SpanCount})
	case "traces":
		return marshalDiagnosticRow(struct {
			ID      string `json:"trace_id"`
			Start   uint64 `json:"start_ns"`
			Count   int64  `json:"span_count"`
			Error   bool   `json:"error"`
			Partial bool   `json:"partial"`
		}{r.TraceID, r.StartNS, r.SpanCount, r.Error, r.Partial})
	default:
		data, err := envelope(r.Payload)
		if err != nil {
			return nil, err
		}
		return marshalDiagnosticRow(struct {
			database.EvidenceRow
			OTLP json.RawMessage `json:"otlp"`
		}{r, data})
	}
}

func marshalDiagnosticRow[T any](row T) (json.RawMessage, error) {
	data, err := json.Marshal(row)
	if err != nil {
		return nil, fmt.Errorf("encode diagnostic row: %w", err)
	}
	return data, nil
}
