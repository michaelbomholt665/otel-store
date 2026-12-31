package cli_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"otel-store/internal/cli"
)

func runCLI(t *testing.T, args ...string) string {
	t.Helper()
	var out, diag bytes.Buffer
	if err := cli.Execute(args, &out, &diag); err != nil || diag.Len() != 0 {
		t.Fatal(err, diag.String())
	}
	return out.String()
}

func TestQueryModes(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/traces" || r.URL.Query().Get("service") != "checkout" ||
			r.URL.Query().Get("limit") != "2" {
			t.Error(r.URL)
		}
		_, _ = fmt.Fprint( //nolint:errcheck // The client asserts the response.
			w,
			`{"traces":[{"trace_id":"11111111111111111111111111111111","start_ns":1799999999999999999,"services":["checkout"]},{"trace_id":"22222222222222222222222222222222","services":["checkout"]}],"next":"cursor=abc&limit=2"}`,
		)
	}))
	defer srv.Close()
	run := func(args ...string) string {
		return runCLI(
			t,
			append(
				args,
				"--port",
				strings.TrimPrefix(srv.URL, "http://127.0.0.1:"),
				"--service=checkout",
				"--limit=2",
			)...)
	}
	human := run("query")
	if !strings.Contains(human, "checkout") || !strings.Contains(human, "cursor=abc") ||
		human != run("--user", "query") ||
		human != run("query", "--user") {
		t.Fatal(human)
	}
	ndjson := run("--ai", "query")
	lines := strings.Split(strings.TrimSpace(ndjson), "\n")
	if len(lines) != 2 || ndjson != run("query", "--ai") || !strings.Contains(lines[0], "1799999999999999999") ||
		strings.Contains(lines[0], "next") ||
		!strings.Contains(lines[1], "cursor=abc") {
		t.Fatal(ndjson)
	}
	for _, line := range lines {
		if !json.Valid([]byte(line)) {
			t.Fatal(line)
		}
	}
	for _, doc := range []string{run("--ai", "query", "--fmt=json"), run("query", "--fmt"), run("--fmt", "query")} {
		if !json.Valid([]byte(doc)) || !strings.Contains(doc, "1799999999999999999") {
			t.Fatal(doc)
		}
	}
}

func TestQueryTerminalText(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/traces" {
			_, _ = fmt.Fprint( //nolint:errcheck // The client asserts the response.
				w,
				`{"traces":[{"trace_id":"11111111111111111111111111111111","services":["checkout\u001b[2J"]}]}`,
			)
			return
		}
		_, _ = fmt.Fprint( //nolint:errcheck // The client asserts the response.
			w,
			`{"spans":[{"trace_id":"11111111111111111111111111111111","span_id":"2222222222222222","service":"checkout\u001b[2J","name":"submit\rtest"}]}`,
		)
	}))
	defer srv.Close()
	args := []string{"query", "--port", strings.TrimPrefix(srv.URL, "http://127.0.0.1:")}
	for _, out := range []string{runCLI(t, args...), runCLI(t, append(args, "--trace-id="+strings.Repeat("1", 32))...)} {
		if strings.ContainsAny(out, "\x1b\r") || !strings.Contains(out, "checkout") {
			t.Errorf("%q", out)
		}
	}
}

func TestQueryFailure(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	for _, args := range [][]string{{"--ai", "--user"}, {"--trace-id=../bad"}, {"--trace-id=" + strings.Repeat("a", 32), "--service=test"}, {"--service=status"}, {"--service=redirect"}, {"--service=invalid"}, {"--service=refused"}, {"--service=trailing"}} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Query().Get("service") {
			case "status":
				http.Error(w, "oops", 500)
			case "redirect":
				http.Redirect(w, r, "/ok", http.StatusFound)
			case "invalid":
				_, _ = fmt.Fprint(w, `{"traces":[{},`) //nolint:errcheck // The client asserts the response.
			case "trailing":
				_, _ = fmt.Fprint(w, `{"traces":[]} {}`) //nolint:errcheck // The client asserts the response.
			default:
				_, _ = fmt.Fprint(w, `{"traces":[]}`) //nolint:errcheck // The client asserts the response.
			}
		}))
		if args[0] == "--service=refused" {
			srv.Close()
		}
		var out, diag bytes.Buffer
		err := cli.Execute(
			append([]string{"query", "--port", strings.TrimPrefix(srv.URL, "http://127.0.0.1:")}, args...),
			&out,
			&diag,
		)
		srv.Close()
		if err == nil || out.Len() != 0 || diag.Len() == 0 {
			t.Fatal(args, err, out.String(), diag.String())
		}
	}
}
