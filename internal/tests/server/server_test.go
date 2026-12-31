package server_test

import (
	"context"
	"database/sql"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"go.opentelemetry.io/otel"
	sdk "go.opentelemetry.io/otel/sdk/trace"

	"otel-store/internal/database"
	"otel-store/internal/server"
)

const export = `{"resourceSpans":[{"scopeSpans":[{"spans":[{"traceId":"12341234123412341234123412341234","spanId":"1234123412341234"}]}]}]}`

func store(t *testing.T) *sql.DB {
	t.Helper()
	db, err := database.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	return db
}

func TestHost(t *testing.T) {
	db := store(t)
	h := server.Handler(db, 24750)
	for _, host := range []string{"foreign.example:24750", "127.0.0.1:24751", "localhost", "[::1]:24750"} {
		r := httptest.NewRequestWithContext(t.Context(), "POST", "http://"+host+"/v1/traces", strings.NewReader(export))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", "https://foreign.example")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		var n int
		if err := db.QueryRowContext(t.Context(), "SELECT count(*) FROM spans").Scan(&n); err != nil {
			t.Fatal(err)
		}
		if w.Code != 403 || n != 0 || w.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Fatal(w.Code, n, w.Header())
		}
	}
}

type counter struct{ exported atomic.Int32 }

func (c *counter) ExportSpans(_ context.Context, spans []sdk.ReadOnlySpan) error {
	c.exported.Add(int32(len(spans)))
	return nil
}
func (*counter) Shutdown(context.Context) error { return nil }

func TestIsolatedInstrumentation(t *testing.T) {
	prev := otel.GetTracerProvider()
	c := new(counter)
	tp := sdk.NewTracerProvider(sdk.WithSyncer(c))
	otel.SetTracerProvider(tp)
	t.Cleanup(func() {
		otel.SetTracerProvider(prev)
		if err := tp.Shutdown(context.Background()); err != nil {
			t.Error(err)
		}
	})
	h := server.Handler(store(t), 24750)
	for body, code := range map[string]int{export: 200, "{": 400} {
		r := httptest.NewRequestWithContext(
			t.Context(),
			"POST",
			"http://localhost:24750/v1/traces",
			strings.NewReader(body),
		)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != code || c.exported.Load() != 0 {
			t.Fatal(w.Code, c.exported.Load())
		}
	}
}
