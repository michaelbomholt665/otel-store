package database_test

import (
	"database/sql"
	"path/filepath"
	"slices"
	"testing"

	collectortrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	trace "go.opentelemetry.io/proto/otlp/trace/v1"
	"google.golang.org/protobuf/proto"

	"otel-store/internal/database"
)

const (
	a = "0000000000000000000000000000000a"
	b = "0000000000000000000000000000000b"
	c = "0000000000000000000000000000000c"
)

func fixture(t *testing.T) (*sql.DB, database.Filter) {
	t.Helper()
	db := open(t, filepath.Join(t.TempDir(), "store.duckdb"))
	fail, checkout, second, third := span(10, 1, 10), span(10, 2, 20), span(11, 1, 10), span(12, 1, 20)
	fail.Status = &trace.Status{Code: trace.Status_STATUS_CODE_ERROR}
	for _, s := range []*trace.Span{checkout, second, third} {
		s.Status = &trace.Status{Code: trace.Status_STATUS_CODE_OK}
	}
	req := export("pay", fail, second, third)
	req.ResourceSpans = append(req.ResourceSpans, export("checkout", checkout).ResourceSpans...)
	check(t, database.Save(t.Context(), db, req))
	return db, database.Filter{Page: database.Page{Limit: 100}, FromNS: 10, ToNS: 20}
}

func TestWholeTrace(t *testing.T) {
	db, f := fixture(t)
	f.Service, f.Error = "checkout", new(true)
	rows, err := database.Traces(t.Context(), db, f)
	check(t, err)
	if len(rows) != 1 || rows[0].TraceID != a || rows[0].StartNS != 10 || rows[0].SpanCount != 2 || !rows[0].Error ||
		!slices.Equal(rows[0].Services, []string{"checkout", "pay"}) {
		t.Fatal(rows)
	}
	f.Service, f.Error = "pay", new(false)
	rows, err = database.Traces(t.Context(), db, f)
	check(t, err)
	if len(rows) != 1 || rows[0].TraceID != b {
		t.Fatal(rows)
	}

	details, err := database.Spans(t.Context(), db, a, f.Page)
	check(t, err)
	if len(details) != 2 || details[0].Status != "STATUS_CODE_ERROR" || details[0].DurationNS != 3 ||
		details[0].ParentID != "" ||
		details[1].Service != "checkout" {
		t.Fatal(details)
	}
	got := new(collectortrace.ExportTraceServiceRequest)
	check(t, proto.Unmarshal(details[0].Payload, got))
	want := span(10, 1, 10)
	want.Status = &trace.Status{Code: trace.Status_STATUS_CODE_ERROR}
	if !proto.Equal(got, export("pay", want)) {
		t.Fatal(got)
	}
}

func TestKeysets(t *testing.T) {
	db, f := fixture(t)
	f.Limit = 1
	first, err := database.Traces(t.Context(), db, f)
	check(t, err)
	if len(first) != 2 || first[0].TraceID != a {
		t.Fatal(first)
	}
	f.AfterNS, f.AfterID = first[0].StartNS, first[0].TraceID
	second, err := database.Traces(t.Context(), db, f)
	check(t, err)
	if len(second) != 1 || second[0].TraceID != b {
		t.Fatal(first, second)
	}
	f.ToNS, f.AfterNS, f.AfterID = 21, 20, c
	older, err := database.Traces(t.Context(), db, f)
	check(t, err)
	if len(older) != 2 || older[0].TraceID != a {
		t.Fatal(older)
	}
}

func TestBounds(t *testing.T) {
	db, f := fixture(t)
	all, err := database.Traces(t.Context(), db, f)
	check(t, err)
	if len(all) != 2 || all[0].TraceID != a || all[1].TraceID != b {
		t.Fatal(all)
	}
}

func TestLateChild(t *testing.T) {
	db, f := fixture(t)
	f.Service = "checkout"
	for _, sid := range []uint64{4, 3} {
		child := span(10, sid, 5)
		child.ParentSpanId = span(10, 9, 1).SpanId
		check(t, database.Save(t.Context(), db, export("pay", child)))
	}
	oldWindow, err := database.Traces(t.Context(), db, f)
	check(t, err)
	p := database.Page{Limit: 1}
	page1, err := database.Spans(t.Context(), db, a, p)
	check(t, err)
	if len(page1) != 2 || page1[0].StartNS != 5 || page1[0].ParentID != "0000000000000009" {
		t.Fatal(page1)
	}
	p.AfterNS, p.AfterID = page1[0].StartNS, page1[0].SpanID
	page2, err := database.Spans(t.Context(), db, a, p)
	check(t, err)
	if len(oldWindow) != 0 || len(page2) != 2 || page1[0].SpanID >= page2[0].SpanID || page2[0].StartNS != 5 ||
		page2[1].StartNS != 10 {
		t.Fatal(oldWindow, page1, page2)
	}
}

func TestScopedEvidence(t *testing.T) {
	db, _ := fixture(t)
	f := database.Scope{Service: "checkout", ToNS: 100, Limit: 10}
	rows, err := database.Evidence(t.Context(), db, "traces", f)
	check(t, err)
	for _, r := range rows {
		if r.TraceID == a {
			if !r.Partial || r.Error || r.SpanCount != 1 || r.StartNS != 20 {
				t.Fatalf("unscoped: %+v", r)
			}
			f.TraceID = a
			spans, err := database.Evidence(t.Context(), db, "spans", f)
			check(t, err)
			if len(spans) != 1 || !spans[0].Partial || spans[0].Service != "checkout" {
				t.Fatal(spans)
			}
			return
		}
	}
	t.Fatal("missing trace")
}
