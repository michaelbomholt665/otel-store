// internal/server/query.go
// Serve trace queries over HTTP.

package server

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"otel-store/internal/database"
)

var (
	errBadQuery      = errors.New("invalid query")
	errTraceNotFound = errors.New("trace not found")
	utcStamp         = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]{1,9})?Z$`)
)

func query(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		p, err := requestPage(db, r)
		enc := json.NewEncoder(w)
		if err != nil {
			code, msg := pageError(err)
			w.WriteHeader(code)
			_ = enc.Encode(map[string]string{"error": msg}) //nolint:errcheck // Status is committed.
			return
		}
		if r.PathValue("trace_id") == "" {
			_ = enc.Encode(struct { //nolint:errcheck // A write failure cannot be recovered here.
				Traces []database.Summary `json:"traces"`
				Next   string             `json:"next,omitempty"`
			}{p.Traces, p.Next})
		} else {
			_ = enc.Encode(struct { //nolint:errcheck // A write failure cannot be recovered here.
				Spans []Span `json:"spans"`
				Next  string `json:"next,omitempty"`
			}{p.Spans, p.Next})
		}
	}
}

func pageError(err error) (int, string) {
	switch {
	case errors.Is(err, errBadQuery):
		return 400, err.Error()
	case errors.Is(err, errTraceNotFound):
		return 404, err.Error()
	default:
		return 500, "could not read traces"
	}
}

func requestPage(db *sql.DB, r *http.Request) (Page, error) {
	q, err := url.ParseQuery(r.URL.RawQuery)
	// A browser form submits empty optional fields even when left untouched.
	if r.URL.Path == "/" {
		for _, key := range []string{"from", "to", "error"} {
			if len(q[key]) == 1 && q.Get(key) == "" {
				q.Del(key)
			}
		}
	}
	if err != nil {
		return Page{}, errBadQuery
	}
	return readPage(r.Context(), db, r.PathValue("trace_id"), q, time.Now().UTC())
}

func validID(s string, width int) bool {
	if len(s) != width || s == strings.Repeat("0", width) {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}

type cursor struct {
	ID      string `json:"id"`
	StartNS uint64 `json:"start_ns"`
}

// Keep the legacy field order independent of the in-memory layout.
func (c cursor) encodeCursor() []byte {
	id, err := json.Marshal(c.ID)
	if err != nil {
		return nil
	}
	return fmt.Appendf(nil, `{"start_ns":%d,"id":%s}`, c.StartNS, id)
}

func next(q url.Values, limit int, c cursor) string {
	data := c.encodeCursor()
	q.Set("limit", strconv.Itoa(limit))
	q.Set("cursor", base64.RawURLEncoding.EncodeToString(data))
	return q.Encode()
}

func paging(q url.Values, detail bool) (database.Page, error) {
	p := database.Page{Limit: 50}
	for key, values := range q {
		if len(values) != 1 {
			return p, errBadQuery
		}
		switch key {
		case "service", "from", "to", "error":
			if detail {
				return p, errBadQuery
			}
		case "limit":
			n, err := strconv.Atoi(values[0])
			if err != nil || n < 1 || n > 100 {
				return p, errBadQuery
			}
			p.Limit = n
		case "cursor":
			raw, err := base64.RawURLEncoding.Strict().DecodeString(values[0])
			if err != nil {
				return p, errBadQuery
			}
			var c cursor
			if json.Unmarshal(raw, &c) != nil {
				return p, errBadQuery
			}
			// Require exactly the cursor emitted by next, including a zero start_ns.
			canonical := c.encodeCursor()
			width := 32
			if detail {
				width = 16
			}
			if c.StartNS > math.MaxInt64 || string(canonical) != string(raw) || !validID(c.ID, width) {
				return p, errBadQuery
			}
			p.AfterNS, p.AfterID = c.StartNS, strings.ToLower(c.ID)
		default:
			return p, errBadQuery
		}
	}
	return p, nil
}

func bound(q url.Values, key string, fallback time.Time) (time.Time, error) {
	if !q.Has(key) {
		return fallback, nil
	}
	s := q.Get(key)
	if !utcStamp.MatchString(s) {
		return time.Time{}, errBadQuery
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return time.Time{}, errBadQuery
	}
	return t, nil
}

func readPage(ctx context.Context, db *sql.DB, id string, q url.Values, now time.Time) (Page, error) {
	var result Page
	pg, err := paging(q, id != "")
	if err != nil {
		return result, err
	}
	if id != "" {
		if !validID(id, 32) {
			return result, errBadQuery
		}
		id = strings.ToLower(id)
		rows, err := database.Spans(ctx, db, id, pg)
		if err != nil {
			return result, fmt.Errorf("read trace spans: %w", err)
		}
		if len(rows) == 0 {
			if pg.AfterID != "" {
				found, err := database.HasTrace(ctx, db, id)
				if err != nil {
					return result, fmt.Errorf("check trace exists: %w", err)
				}
				if found {
					return Page{Spans: []Span{}}, nil
				}
			}
			return result, errTraceNotFound
		}
		if len(rows) > pg.Limit {
			rows = rows[:pg.Limit]
			last := rows[len(rows)-1]
			result.Next = next(q, pg.Limit, cursor{StartNS: last.StartNS, ID: last.SpanID})
		}
		for _, row := range rows {
			data, err := envelope(row.Payload)
			if err != nil {
				return Page{}, err
			}
			row.Payload = nil
			result.Spans = append(result.Spans, Span{Detail: row, OTLP: data})
		}
		return result, nil
	}
	to, err := bound(q, "to", now.UTC())
	if err != nil || to.After(time.Unix(0, math.MaxInt64)) {
		return result, errBadQuery
	}
	from, err := bound(q, "from", to.Add(-time.Hour))
	if err != nil || from.Before(time.Unix(0, 0)) || !from.Before(to) {
		return result, errBadQuery
	}
	f := database.Filter{
		Page:    pg,
		FromNS:  uint64(from.UnixNano()),
		ToNS:    uint64(to.UnixNano()),
		Service: q.Get("service"),
	}
	if q.Has("error") {
		v := q.Get("error")
		if v != "true" && v != "false" {
			return result, errBadQuery
		}
		flag := v == "true"
		f.Error = &flag
	}
	if pg.AfterID != "" && (pg.AfterNS < f.FromNS || pg.AfterNS >= f.ToNS) {
		return result, errBadQuery
	}
	rows, err := database.Traces(ctx, db, f)
	if err != nil {
		return result, fmt.Errorf("read trace summaries: %w", err)
	}
	if len(rows) > pg.Limit {
		rows = rows[:pg.Limit]
		last := rows[len(rows)-1]
		q.Set("from", from.Format(time.RFC3339Nano))
		q.Set("to", to.Format(time.RFC3339Nano))
		result.Next = next(q, pg.Limit, cursor{StartNS: last.StartNS, ID: last.TraceID})
	}
	if rows == nil {
		rows = []database.Summary{}
	}
	result.Traces = rows
	return result, nil
}
