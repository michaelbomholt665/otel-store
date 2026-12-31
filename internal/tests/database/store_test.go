package database_test

import (
	"bytes"
	"database/sql"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	collectortrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	common "go.opentelemetry.io/proto/otlp/common/v1"
	resource "go.opentelemetry.io/proto/otlp/resource/v1"
	trace "go.opentelemetry.io/proto/otlp/trace/v1"
	"google.golang.org/protobuf/proto"

	"otel-store/internal/database"
)

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func open(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := database.Open(t.Context(), path)
	check(t, err)
	t.Cleanup(func() { check(t, db.Close()) })
	return db
}

func span(id, sid, start uint64) *trace.Span {
	return &trace.Span{
		TraceId: binary.BigEndian.AppendUint64(make([]byte, 8), id),
		SpanId:  binary.BigEndian.AppendUint64(nil, sid),
		Name:    "gen_ai.client.inference", StartTimeUnixNano: start, EndTimeUnixNano: start + 3,
	}
}

func attr(key, value string) *common.KeyValue {
	return &common.KeyValue{Key: key, Value: &common.AnyValue{Value: &common.AnyValue_StringValue{StringValue: value}}}
}

func export(service string, spans ...*trace.Span) *collectortrace.ExportTraceServiceRequest {
	return &collectortrace.ExportTraceServiceRequest{ResourceSpans: []*trace.ResourceSpans{{
		Resource:  &resource.Resource{Attributes: []*common.KeyValue{attr("service.name", service)}},
		SchemaUrl: "https://example.org/resource",
		ScopeSpans: []*trace.ScopeSpans{{
			Scope: &common.InstrumentationScope{
				Name:       "test",
				Version:    "1",
				Attributes: []*common.KeyValue{attr("env", "dev")},
			},
			SchemaUrl: "https://example.org/scope", Spans: spans,
		}},
	}}}
}

func TestReopenAndRetry(t *testing.T) {
	path := filepath.Join(t.TempDir(), "store.duckdb")
	db := open(t, path)
	s := span(10, 11, 10)
	s.ParentSpanId = binary.BigEndian.AppendUint64(nil, 12)
	s.Attributes = []*common.KeyValue{attr("model", "demo")}
	s.Events = []*trace.Span_Event{{Name: "exception"}}
	s.Links = []*trace.Span_Link{{TraceId: s.TraceId, SpanId: s.ParentSpanId}}
	s.TraceState, s.Flags = "vendor=value", 1
	original := export("pay", s)
	req := proto.CloneOf(original)
	check(t, database.Save(t.Context(), db, req))
	if !proto.Equal(req, original) {
		t.Fatal("Save changed the request")
	}
	req.ResourceSpans[0].ScopeSpans[0].Spans[0].Name = "retry"
	check(t, database.Save(t.Context(), db, req))
	check(t, db.Close())
	db = open(t, path)
	var version string
	var count int
	var payload []byte
	check(
		t,
		db.QueryRowContext(t.Context(), "SELECT version(), count(*), first(payload) FROM spans").
			Scan(&version, &count, &payload),
	)
	got := new(collectortrace.ExportTraceServiceRequest)
	check(t, proto.Unmarshal(payload, got))
	if version != "v2.0.1" || count != 1 || !proto.Equal(got, original) {
		t.Fatal(version, count, got)
	}
}

func TestRollback(t *testing.T) {
	db := open(t, filepath.Join(t.TempDir(), "store.duckdb"))
	bad := span(1, 2, 20)
	bad.EndTimeUnixNano = 19
	err := database.Save(t.Context(), db, export("pay", span(1, 1, 10), bad))
	var added int
	check(t, db.QueryRowContext(t.Context(), "SELECT count(*) FROM spans").Scan(&added))
	if err == nil || added != 0 {
		t.Fatal(err, added)
	}
}

func TestIdentityMigration(t *testing.T) {
	for _, broken := range []bool{false, true} {
		path := filepath.Join(t.TempDir(), "legacy.db")
		db, err := sql.Open("duckdb", path)
		check(t, err)
		schema, err := os.ReadFile("../../database/migrations/001_spans.sql")
		check(t, err)
		_, err = db.ExecContext(t.Context(), string(schema))
		check(t, err)
		req := export("api", span(10, 1, 1))
		r := req.ResourceSpans[0].Resource
		r.Attributes = append(
			r.Attributes,
			attr("service.namespace", "shop"),
			attr("service.version", "2"),
			attr("service.instance.id", "node"),
			attr("deployment.environment", "dev"),
		)
		payload, err := proto.Marshal(req)
		check(t, err)
		if broken {
			payload = []byte{255}
		}
		_, err = db.ExecContext(
			t.Context(),
			"INSERT INTO spans VALUES (?,?,'','api','test',1,4,0,?)",
			a,
			"0000000000000001",
			payload,
		)
		check(t, err)
		check(t, db.Close())
		if broken {
			db, err = database.Open(t.Context(), path)
			if err == nil {
				check(t, db.Close())
				t.Fatal("accepted corrupt envelope")
			}
			db, err = sql.Open("duckdb", path)
			check(t, err)
			var count int
			check(
				t,
				db.QueryRowContext(t.Context(), "SELECT count(*) FROM information_schema.columns WHERE table_name='spans' AND column_name='project'").
					Scan(&count),
			)
			if count != 0 {
				t.Fatal("partial migration")
			}
			check(t, db.Close())
			continue
		}
		for range 2 {
			db = open(t, path)
			check(t, database.Save(t.Context(), db, req))
			var got []byte
			check(
				t,
				db.QueryRowContext(t.Context(), "SELECT payload FROM spans WHERE project='shop' AND version='2' AND instance='node' AND environment='dev' AND (SELECT count(*) FROM spans)=1").
					Scan(&got),
			)
			if !bytes.Equal(payload, got) {
				t.Fatal("changed payload")
			}
			check(t, db.Close())
		}
	}
}
