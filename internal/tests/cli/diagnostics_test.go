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

func TestDiagnosticCLI(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/api/diagnostics/projects" {
			t.Error(r.URL)
		}
		switch r.URL.Query().Get("service") {
		case "broken":
			_, _ = fmt.Fprint(w, `{"rows":[{}]}`) //nolint:errcheck // The client asserts the response.
		case "failure":
			w.WriteHeader(500)
		default:
			_, _ = fmt.Fprint( //nolint:errcheck // The client asserts the response.
				w,
				`{"rows":[{"project":"shop","span_count":2}],"complete":{"type":"complete","kind":"projects","returned":1,"limit":50,"since":"2026-01-01T00:00:00Z","until":"2026-01-01T00:01:00Z"}}`,
			)
		}
	}))
	defer srv.Close()
	args := []string{"projects", "list", "--port", strings.TrimPrefix(srv.URL, "http://127.0.0.1:")}
	if out := runCLI(t, args...); !strings.Contains(out, "shop") || json.Valid([]byte(out)) {
		t.Fatal(out)
	}
	if out := runCLI(t, append([]string{"--ai"}, args...)...); strings.Count(out, "\n") != 2 ||
		!strings.Contains(out, `"type":"complete"`) {
		t.Fatal(out)
	}
	if out := runCLI(t, append(args, "--ai", "--fmt=json")...); !json.Valid([]byte(out)) {
		t.Fatal(out)
	}
	for _, s := range []string{"wrong-scope", "broken", "failure", "offline"} {
		if s == "offline" {
			srv.Close()
		}
		var out, diag bytes.Buffer
		if err := cli.Execute(append(args, "--ai", "--service", s), &out, &diag); err == nil || out.Len() != 0 ||
			diag.Len() == 0 {
			t.Fatal(s, out.String(), diag.String())
		}
	}
}
