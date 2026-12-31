package cli_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	sdk "go.opentelemetry.io/otel/sdk/trace"

	"otel-store/internal/cli"
	"otel-store/internal/database"
)

func TestServeFlags(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	for _, args := range [][]string{{"--ai", "serve", "--user"}, {"serve", "--port=0"}, {"serve", "--port=65536"}, {"serve", "--database= "}} {
		var out, diag bytes.Buffer
		if err := cli.Execute(args, &out, &diag); err == nil || out.Len() != 0 || diag.Len() == 0 {
			t.Fatal(args, err, out.String(), diag.String())
		}
	}
}

func build(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "otel-store")
	cmd := exec.CommandContext(t.Context(), "go", "build", "-o", bin, ".")
	cmd.Dir = "../../.."
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	return bin
}

func freePort(t *testing.T) string {
	t.Helper()
	var listener net.ListenConfig
	ln, err := listener.Listen(t.Context(), "tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		t.Fatal("expected TCP address")
	}
	port := addr.Port
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}
	return strconv.Itoa(port)
}

func start(t *testing.T, bin, path, args string) (string, func()) {
	t.Helper()
	home := t.TempDir()
	port := freePort(t)
	url := "http://127.0.0.1:" + port
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, bin, append(strings.Fields(args), "--port", port, "--database", path)...)
	cmd.Dir = home
	cmd.Env = append(os.Environ(), "HOME="+home)
	var diag bytes.Buffer
	cmd.Stderr = &diag
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if cmd.ProcessState == nil {
			cancel()
			_ = cmd.Wait() //nolint:errcheck // The process was killed during cleanup.
		}
		if diag.Len() > 0 {
			t.Error(diag.String())
		}
	})
	reader := bufio.NewReader(pipe)
	switch {
	case strings.Contains(args, "--fmt=json"):
		var obj map[string]string
		if err := json.NewDecoder(reader).Decode(&obj); err != nil || len(obj) != 1 || obj["url"] != url {
			t.Fatal(obj, err)
		}
	default:
		want := "Listening on " + url + "\n"
		if strings.Contains(args, "--ai") {
			want = fmt.Sprintf("{\"url\":%q}\n", url)
		}
		if line, err := reader.ReadString('\n'); err != nil || line != want {
			t.Fatal(line, err)
		}
	}
	return url, func() {
		t.Helper()
		if err := cmd.Process.Signal(os.Interrupt); err != nil {
			t.Fatal(err)
		}
		if err := cmd.Wait(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestServeSDK(t *testing.T) {
	bin := build(t)
	for _, args := range []string{"serve", "--user serve", "serve --user", "--ai serve", "serve --ai", "--ai --fmt=json serve", "serve --ai --fmt=json"} {
		t.Run(args, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "checkout.db")
			url, stop := start(t, bin, path, args)
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			exp, err := otlptracehttp.New(
				ctx,
				otlptracehttp.WithEndpointURL(url+"/v1/traces"),
				otlptracehttp.WithCompression(otlptracehttp.GzipCompression),
			)
			if err != nil {
				t.Fatal(err)
			}
			tp := sdk.NewTracerProvider(
				sdk.WithSyncer(exp),
				sdk.WithResource(resource.NewSchemaless(attribute.String("service.name", "checkout"))),
			)
			_, span := tp.Tracer("test").Start(ctx, "checkout")
			span.End()
			if err := tp.Shutdown(ctx); err != nil {
				t.Fatal(err)
			}
			stop()
			db, err := database.Open(ctx, path)
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := db.Close(); err != nil {
					t.Error(err)
				}
			}()
			var count int
			var name, service string
			if err := db.QueryRowContext(t.Context(), "SELECT count(*), min(name), min(service) FROM spans").Scan(&count, &name, &service); err != nil ||
				count != 1 ||
				name != "checkout" ||
				service != "checkout" {
				t.Fatal(count, name, service, err)
			}
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}
			if args != "serve" {
				return
			}
			url, stop = start(t, bin, path, args)
			defer stop()
			traceID := span.SpanContext().TraceID().String()
			for _, route := range []string{"/api/traces", "/api/traces/" + traceID, "/", "/traces/" + traceID} {
				req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url+route, nil)
				if err != nil {
					t.Fatal(err)
				}
				resp, err := http.DefaultClient.Do(req)
				if err != nil {
					t.Fatal(err)
				}
				body, err := io.ReadAll(resp.Body)
				if err := resp.Body.Close(); err != nil {
					t.Fatal(err)
				}
				if err != nil || resp.StatusCode != 200 || !bytes.Contains(body, []byte(traceID)) ||
					!bytes.Contains(body, []byte("checkout")) {
					t.Fatal(route, err, string(body))
				}
			}
			port := strings.TrimPrefix(url, "http://127.0.0.1:")
			for _, flags := range [][]string{nil, {"--trace-id", traceID}, {"--ai"}, {"--trace-id", traceID, "--fmt=json"}} {
				body := runCLI(t, append([]string{"query", "--port", port}, flags...)...)
				if !strings.Contains(body, traceID) || !strings.Contains(body, "checkout") {
					t.Fatal(body)
				}
			}
		})
	}
}

func TestBusyStore(t *testing.T) {
	bin := build(t)
	path := filepath.Join(t.TempDir(), "locked.db")
	_, stop := start(t, bin, path, "serve")
	defer stop()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "serve", "--port", freePort(t), "--database", path)
	cmd.Env = append(os.Environ(), "HOME="+t.TempDir())
	var diag bytes.Buffer
	cmd.Stderr = &diag
	if out, err := cmd.Output(); err == nil || ctx.Err() != nil || len(out) != 0 || diag.Len() == 0 {
		t.Fatal(err, string(out), diag.String())
	}
}

func TestScopedRestart(t *testing.T) {
	bin := build(t)
	t.Setenv("HOME", t.TempDir())
	path := filepath.Join(t.TempDir(), "scope.db")
	endpoint, stop := start(t, bin, path, "serve")
	const tid = "abcdefabcdefabcdefabcdefabcdef01"
	now := time.Now().Add(-time.Minute).UnixNano()
	for i, project := range []string{"east", "west", "", "east", "unassigned"} {
		ns := ""
		if project != "" {
			ns = fmt.Sprintf(`,{"key":"service.namespace","value":{"stringValue":"%s"}}`, project)
		}
		body := fmt.Sprintf(
			`{"resourceSpans":[{"resource":{"attributes":[{"key":"service.name","value":{"stringValue":"api"}},{"key":"deployment.environment.name","value":{"stringValue":"prod"}}%s]},"scopeSpans":[{"spans":[{"traceId":"%s","spanId":"%016x","name":"call","startTimeUnixNano":"%d","endTimeUnixNano":"%d"}]}]}]}`,
			ns,
			tid,
			i+1,
			now,
			now,
		)
		req, err := http.NewRequestWithContext(
			t.Context(),
			http.MethodPost,
			endpoint+"/v1/traces",
			strings.NewReader(body),
		)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		if err := resp.Body.Close(); err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != 200 {
			t.Fatal(resp.Status)
		}
	}
	stop()
	endpoint, stop = start(t, bin, path, "serve")
	port := strings.TrimPrefix(endpoint, "http://127.0.0.1:")
	read := func(args ...string) string { return runCLI(t, append(args, "--port", port, "--ai")...) }
	data := read("projects", "list")
	if strings.Count(data, "\n") != 5 || !strings.Contains(data, `"unassigned":true`) ||
		!strings.Contains(data, `"project":"unassigned"`) {
		t.Fatal(data)
	}
	data = read("projects", "list", "--limit=1")
	var next struct {
		Next string `json:"next_cursor"`
	}
	firstPage := strings.Split(strings.TrimSpace(data), "\n")
	if len(firstPage) != 2 || json.Unmarshal([]byte(firstPage[1]), &next) != nil || next.Next == "" ||
		!strings.Contains(firstPage[0], `"unassigned":true`) {
		t.Fatal(data)
	}
	data = read("projects", "list", "--limit=1", "--cursor", next.Next)
	if !strings.Contains(data, `"project":"east"`) {
		t.Fatal(data)
	}
	data = read("services", "list", "--unassigned")
	if !strings.Contains(data, `"span_count":1`) || !strings.Contains(data, `"service":"api"`) {
		t.Fatal(data)
	}
	data = read("traces", "list", "--service=api", "--project=east")
	if !strings.Contains(data, `"span_count":2`) || !strings.Contains(data, `"partial":true`) {
		t.Fatal(data)
	}
	args := []string{"traces", "get", tid, "--project=east", "--limit=1"}
	data = read(args...)
	var meta struct {
		Next string `json:"next_cursor"`
	}
	lines := strings.Split(strings.TrimSpace(data), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], `"span_id":"0000000000000001"`) ||
		!strings.Contains(lines[0], `"environment":"prod"`) ||
		json.Unmarshal([]byte(lines[1]), &meta) != nil ||
		meta.Next == "" {
		t.Fatal(data)
	}
	data = read(append(args, "--cursor", meta.Next)...)
	if !strings.Contains(data, `"span_id":"0000000000000004"`) || strings.Contains(data, "west") {
		t.Fatal(data)
	}
	data = read("traces", "list", "--project=missing")
	if strings.Count(data, "\n") != 1 || !strings.Contains(data, `"returned":0`) {
		t.Fatal(data)
	}
	stop()
	db, err := database.Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	}()
	var count int
	if err := db.QueryRowContext(t.Context(), "SELECT count(*) FROM spans").Scan(&count); err != nil || count != 5 {
		t.Fatal(count, err)
	}
}
