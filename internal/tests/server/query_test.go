package server_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"otel-store/internal/server"
)

const (
	api     = "/api/traces"
	id      = "abcdefabcdefabcdefabcdefabcdef01"
	missing = "0123456789abcdef"
)

func request(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequestWithContext(
		context.Background(),
		method,
		"http://localhost:24750"+path,
		strings.NewReader(body),
	)
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func seed(t *testing.T, h http.Handler, n int, start time.Time) {
	t.Helper()
	var spans []string
	for i := 1; i <= n; i++ {
		tid := fmt.Sprintf("%032x", i)
		if i == 1 {
			tid = id
		}
		spans = append(
			spans,
			fmt.Sprintf(
				`{"traceId":"%s","spanId":"1234567890abcdef","parentSpanId":"%s","name":"submit","startTimeUnixNano":"%d","endTimeUnixNano":"%d","status":{"code":2},"attributes":[{"key":"test","value":{"stringValue":"<script>alert(1)</script>"}}],"links":[{"traceId":"%s","spanId":"%s"}]}`,
				tid,
				missing,
				start.UnixNano(),
				start.Add(124*time.Millisecond).UnixNano(),
				id,
				missing,
			),
		)
	}
	spans = append(
		spans,
		fmt.Sprintf(
			`{"traceId":"%s","spanId":"ffffffffffffffff","startTimeUnixNano":"%d","endTimeUnixNano":"%d"}`,
			id,
			start.UnixNano()+1,
			start.UnixNano()+2,
		),
	)
	body := `{"resourceSpans":[{"resource":{"attributes":[{"key":"service.name","value":{"stringValue":"checkout"}}]},"scopeSpans":[{"spans":[` + strings.Join(
		spans,
		",",
	) + `]}]}]}`
	if w := request(h, "POST", "/v1/traces", body); w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
}

func get(t *testing.T, h http.Handler, path string) string {
	t.Helper()
	w := request(h, "GET", path, "")
	if w.Code != 200 {
		t.Fatal(path, w.Code, w.Body)
	}
	return w.Body.String()
}

func page(t *testing.T, h http.Handler, path string) server.Page {
	t.Helper()
	var p server.Page
	if err := json.Unmarshal([]byte(get(t, h, path)), &p); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestListWindow(t *testing.T) {
	h := server.Handler(store(t), 24750)
	seed(t, h, 101, time.Now().Add(-30*time.Minute))
	first := page(t, h, api)
	q, err := url.ParseQuery(first.Next)
	if err != nil {
		t.Fatal(err)
	}
	to, err := time.Parse(time.RFC3339Nano, q.Get("to"))
	if err != nil {
		t.Fatal(err)
	}
	if q.Get("from") != to.Add(-time.Hour).Format(time.RFC3339Nano) {
		t.Fatal(q)
	}
	body := fmt.Sprintf(
		`{"resourceSpans":[{"scopeSpans":[{"spans":[{"traceId":"ffffffffffffffffffffffffffffffff","spanId":"1111111111111111","startTimeUnixNano":"%d","endTimeUnixNano":"%d"}]}]}]}`,
		to.UnixNano(),
		to.UnixNano(),
	)
	if w := request(h, "POST", "/v1/traces", body); w.Code != 200 {
		t.Fatal(w.Body)
	}
	second := page(t, h, api+"?"+first.Next)
	q2, err := url.ParseQuery(second.Next)
	if err != nil || q2.Get("to") != q.Get("to") || q2.Get("from") != q.Get("from") {
		t.Fatal(q2, err)
	}
	last := page(t, h, api+"?"+second.Next)
	q.Del("cursor")
	q.Set("limit", "100")
	maxPage := page(t, h, api+"?"+q.Encode())
	if len(first.Traces) != 50 || len(second.Traces) != 50 || len(maxPage.Traces) != 100 || len(last.Traces) != 1 ||
		last.Traces[0].TraceID != id ||
		last.Next != "" {
		t.Fatal(first.Next, second.Next, last)
	}
	if got := get(t, h, api+"?error=false&service=checkout"); strings.TrimSpace(got) != `{"traces":[]}` {
		t.Fatal(got)
	}
}

func TestBadQuery(t *testing.T) {
	h := server.Handler(store(t), 24750)
	for _, suffix := range []string{"/abc", "/" + strings.Repeat("0", 32), "/" + strings.Repeat("z", 32), "/" + id + "?service=x", "?limit=0", "?limit=101", "?limit=1&limit=2", "?cursor=!", "?cursor=" + base64.RawURLEncoding.EncodeToString([]byte(`{"id":"`+id+`"}`)), "?error=1", "?from=2020", "?from=1969-12-31T23:59:59Z", "?to=2300-01-01T00:00:00Z", "?from=2020-01-01T00:00:00Z&to=2020-01-01T00:00:00Z", "?x=y", "?service=%zz"} {
		w := request(h, "GET", api+suffix, "")
		var e map[string]string
		if w.Code != 400 || json.Unmarshal(w.Body.Bytes(), &e) != nil || e["error"] == "" {
			t.Fatal(suffix, w.Code, w.Body)
		}
	}
	if w := request(h, "GET", api+"/"+id, ""); w.Code != 404 {
		t.Fatal(w.Code)
	}
}

func TestExhaustedDetail(t *testing.T) {
	h := server.Handler(store(t), 24750)
	seed(t, h, 1, time.Now().Add(-time.Minute))
	overflow := base64.RawURLEncoding.EncodeToString(
		[]byte(`{"start_ns":18446744073709551615,"id":"ffffffffffffffff"}`),
	)
	if w := request(h, "GET", api+"/"+id+"?cursor="+overflow, ""); w.Code != 400 {
		t.Errorf("overflow: %d", w.Code)
	}
	cursor := base64.RawURLEncoding.EncodeToString([]byte(`{"start_ns":9223372036854775807,"id":"ffffffffffffffff"}`))
	if got := get(t, h, api+"/"+id+"?cursor="+cursor); strings.TrimSpace(got) != `{"spans":[]}` {
		t.Fatal(got)
	}
	if w := request(h, "GET", api+"/"+strings.Repeat("a", 32)+"?cursor="+cursor, ""); w.Code != 404 {
		t.Fatal(w.Code)
	}
}

func TestDetail(t *testing.T) {
	h := server.Handler(store(t), 24750)
	seed(t, h, 1, time.Now().Add(-time.Minute))
	path := api + "/" + strings.ToUpper(id)
	p := page(t, h, path+"?limit=1")
	if len(p.Spans) != 1 || p.Spans[0].ParentID != missing || p.Next == "" || !json.Valid(p.Spans[0].OTLP) {
		t.Fatal(p)
	}
	raw := string(p.Spans[0].OTLP)
	if !strings.Contains(raw, id) || !strings.Contains(raw, `"spanId":"`+missing+`"`) ||
		!strings.Contains(raw, `"code":2`) {
		t.Fatal(raw)
	}
	if next := page(t, h, path+"?"+p.Next); len(next.Spans) != 1 || next.Next != "" ||
		next.Spans[0].SpanID != "ffffffffffffffff" {
		t.Fatal(next)
	}
}
