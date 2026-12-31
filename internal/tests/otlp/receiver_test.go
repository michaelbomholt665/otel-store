package otlp_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"otel-store/internal/otlp"

	collector "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	common "go.opentelemetry.io/proto/otlp/common/v1"
	trace "go.opentelemetry.io/proto/otlp/trace/v1"
	"google.golang.org/genproto/googleapis/rpc/status"
	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

type request = collector.ExportTraceServiceRequest

const (
	pb      = "application/x-protobuf"
	js      = "application/json"
	fixture = `{"resourceSpans":[{"scopeSpans":[{"spans":[{
 "traceId":"AbCd0123456789efAbCd0123456789ef","spanId":"AbCd0123456789ef","parentSpanId":"Ef0123456789abCd",
 "links":[{"traceId":"Ef0123456789abCdEf0123456789abCd","spanId":"Ef0123456789abCd"}],
 "kind":2,"startTimeUnixNano":"1700000000000000001","endTimeUnixNano":"1700000000000000002",
 "attributes":[{"key":"raw","value":{"bytesValue":"AQI="}}],"future":{"spanId":"ignored"}
 }]}]}]}`
)

func valid() *request {
	a := []byte{0xab, 0xcd, 0x01, 0x23, 0x45, 0x67, 0x89, 0xef}
	b := []byte{0xef, 0x01, 0x23, 0x45, 0x67, 0x89, 0xab, 0xcd}
	s := &trace.Span{
		TraceId:           bytes.Repeat(a, 2),
		SpanId:            a,
		ParentSpanId:      b,
		Kind:              2,
		StartTimeUnixNano: 1700000000000000001,
		EndTimeUnixNano:   1700000000000000002,
		Links:             []*trace.Span_Link{{TraceId: bytes.Repeat(b, 2), SpanId: b}},
		Attributes: []*common.KeyValue{
			{Key: "raw", Value: &common.AnyValue{Value: &common.AnyValue_BytesValue{BytesValue: []byte{1, 2}}}},
		},
	}
	return &request{ResourceSpans: []*trace.ResourceSpans{{ScopeSpans: []*trace.ScopeSpans{{Spans: []*trace.Span{s}}}}}}
}

func binary(t *testing.T, r *request) []byte {
	t.Helper()
	data, err := proto.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func zip(t *testing.T, data []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	if _, err := w.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func post(h http.Handler, typ, enc string, body io.Reader) *httptest.ResponseRecorder {
	r := httptest.NewRequestWithContext(context.Background(), "POST", "/v1/traces", body)
	r.Header.Set("Content-Type", typ)
	r.Header.Set("Content-Encoding", enc)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func check(t *testing.T, w *httptest.ResponseRecorder, typ string, code int, rpc codes.Code) {
	t.Helper()
	if w.Code != code || w.Header().Get("Content-Type") != typ {
		t.Fatal(w.Code, w.Header())
	}
	var st status.Status
	var msg proto.Message = &st
	if code == 200 {
		msg = &collector.ExportTraceServiceResponse{}
	}
	decode := proto.Unmarshal
	if typ == js {
		decode = protojson.Unmarshal
	}
	if err := decode(w.Body.Bytes(), msg); err != nil {
		t.Fatal(err)
	}
	if code != 200 && (st.Code != int32(rpc) || st.Message == "") {
		t.Fatal(&st)
	}
	if (code == 429 || code == 503) && w.Header().Get("Retry-After") != "1" {
		t.Fatal(w.Header())
	}
}

func TestExport(t *testing.T) {
	want := valid()
	for typ, data := range map[string][]byte{pb: binary(t, want), js: []byte(fixture)} {
		for _, enc := range []string{"", "identity", "gzip"} {
			var saved *request
			calls := 0
			h := otlp.Receiver(func(_ context.Context, r *request) error { calls++; saved = r; return nil })
			body := data
			if enc == "gzip" {
				body = zip(t, data)
			}
			check(t, post(h, typ, enc, bytes.NewReader(body)), typ, 200, codes.OK)
			if calls != 1 || !proto.Equal(saved, want) {
				t.Fatal(calls, saved)
			}
		}
	}
}

func TestReject(t *testing.T) {
	mixed := valid()
	scope := mixed.ResourceSpans[0].ScopeSpans[0]
	scope.Spans = append(scope.Spans, &trace.Span{TraceId: scope.Spans[0].TraceId, SpanId: make([]byte, 8)})
	gz := zip(t, []byte(fixture))
	changed := func(from, to string) []byte { return []byte(strings.Replace(fixture, from, to, 1)) }
	for _, tc := range []struct {
		name, typ, enc string
		data           []byte
		code           int
	}{
		{"mixed", pb, "", binary(t, mixed), 400},
		{"binary", pb, "", []byte{255}, 400},
		{"json", js, "", []byte("{"), 400},
		{"trailing", js, "", []byte(fixture + "{}"), 400},
		{"parent", js, "", changed("Ef0123456789abCd", "00"), 400},
		{"link", js, "", changed("Ef0123456789abCdEf0123456789abCd", strings.Repeat("0", 32)), 400},
		{"hex", js, "", changed("AbCd", "zzzz"), 400},
		{"enum", js, "", changed(`"kind":2`, `"kind":"SPAN_KIND_SERVER"`), 400},
		{"snake", js, "", changed("resourceSpans", "resource_spans"), 400},
		{"time", js, "", changed("000002", "000000"), 400},
		{"truncated", js, "gzip", gz[:len(gz)-1], 400},
		{"gzip", pb, "gzip", []byte("bad"), 400},
		{"wire", pb, "", make([]byte, 4<<20+1), 413},
		{"inflated", js, "gzip", zip(t, make([]byte, 16<<20+1)), 413},
		{"media", "text/plain", "", nil, 415},
		{"encoding", js, "br", nil, 415},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			h := otlp.Receiver(func(context.Context, *request) error { calls++; return nil })
			typ := pb
			if tc.typ == js {
				typ = js
			}
			rpc := codes.InvalidArgument
			if tc.code == 413 {
				rpc = codes.ResourceExhausted
			}
			check(t, post(h, tc.typ, tc.enc, bytes.NewReader(tc.data)), typ, tc.code, rpc)
			if calls != 0 {
				t.Fatal(calls)
			}
		})
	}
}

type counted struct{ reads int }

func (c *counted) Read([]byte) (int, error) { c.reads++; return 0, io.EOF }
func TestOverload(t *testing.T) {
	var calls atomic.Int32
	entered := make(chan struct{}, 4)
	release := make(chan struct{})
	done := make(chan *httptest.ResponseRecorder, 4)
	h := otlp.Receiver(
		func(context.Context, *request) error { calls.Add(1); entered <- struct{}{}; <-release; return nil },
	)
	send := func() *httptest.ResponseRecorder { return post(h, js, "", strings.NewReader(fixture)) }
	for range 4 {
		go func() { done <- send() }()
	}
	for range 4 {
		select {
		case <-entered:
		case w := <-done:
			t.Fatal(w.Code)
		}
	}
	body := new(counted)
	w := post(h, js, "", body)
	close(release)
	check(t, w, js, 429, codes.ResourceExhausted)
	if body.reads != 0 {
		t.Fatal(body.reads)
	}
	for range 4 {
		check(t, <-done, js, 200, codes.OK)
	}
	check(t, send(), js, 200, codes.OK)
	if calls.Load() != 5 {
		t.Fatal(calls.Load())
	}
}

func TestCommitFailure(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	done := make(chan *httptest.ResponseRecorder, 1)
	h := otlp.Receiver(func(context.Context, *request) error { close(entered); <-release; return errors.New("secret") })
	go func() { done <- post(h, js, "", strings.NewReader(fixture)) }()
	select {
	case <-entered:
	case <-done:
		t.Fatal("early response")
	}
	select {
	case <-done:
		t.Fatal("early acknowledgement")
	default:
	}
	close(release)
	w := <-done
	check(t, w, js, 503, codes.Unavailable)
	if strings.Contains(w.Body.String(), "secret") {
		t.Fatal(w.Body)
	}
}
