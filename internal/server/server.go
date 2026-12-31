// internal/server/server.go
// Start and stop the HTTP server on IPv4 loopback.

package server

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"time"

	sdk "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
	collectortrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"

	"otel-store/internal/config"
	"otel-store/internal/database"
	"otel-store/internal/otlp"
)

// Handler creates a local-only handler with no telemetry exporters.
func Handler(db *sql.DB, port int) http.Handler {
	return handler(db, port, sdk.NewTracerProvider())
}

func handler(db *sql.DB, port int, provider *sdk.TracerProvider) http.Handler {
	tracer := provider.Tracer("otel-store/server")
	mux := http.NewServeMux()
	web := browser(db)
	mux.HandleFunc("GET /{$}", web)
	mux.HandleFunc("GET /traces/{trace_id}", web)
	mux.HandleFunc("GET /api/traces", query(db))
	for _, kind := range []string{"projects", "services", "traces"} {
		mux.HandleFunc("GET /api/diagnostics/"+kind, diagnostics(db, kind))
	}
	mux.HandleFunc("GET /api/diagnostics/traces/{trace_id}", diagnostics(db, "spans"))
	mux.HandleFunc("GET /api/traces/{trace_id}", query(db))
	mux.Handle(
		"POST /v1/traces",
		otlp.Receiver(func(ctx context.Context, req *collectortrace.ExportTraceServiceRequest) error {
			return database.Save(ctx, db, req)
		}),
	)
	suffix := ":" + strconv.Itoa(port)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "127.0.0.1"+suffix && r.Host != "localhost"+suffix {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		ctx, span := tracer.Start(r.Context(), "HTTP request", trace.WithSpanKind(trace.SpanKindServer))
		defer span.End()
		mux.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Run reports readiness after the store opens and the loopback socket binds.
func Run(ctx context.Context, cfg config.Settings, ready func(string) error) (err error) {
	db, err := database.Open(ctx, cfg.DatabasePath)
	if err != nil {
		return fmt.Errorf("open server store: %w", err)
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	var listener net.ListenConfig
	ln, err := listener.Listen(ctx, "tcp4", "127.0.0.1:"+strconv.Itoa(cfg.Port))
	if err != nil {
		return fmt.Errorf("listen on loopback: %w", err)
	}
	addr, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		return errors.Join(errors.New("unexpected loopback listener address"), ln.Close())
	}
	port := addr.Port
	provider := sdk.NewTracerProvider()
	defer func() { err = errors.Join(err, provider.Shutdown(context.Background())) }()
	srv := &http.Server{
		Handler:           handler(db, port, provider),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second,
	}
	if err := ready("http://" + ln.Addr().String()); err != nil {
		return errors.Join(err, ln.Close())
	}
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ln) }()
	select {
	case err := <-done:
		return errors.Join(err, srv.Close())
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err = srv.Shutdown(shutdown)
		if err != nil {
			err = errors.Join(err, srv.Close())
		}
		if serveErr := <-done; !errors.Is(serveErr, http.ErrServerClosed) {
			err = errors.Join(err, serveErr)
		}
		return err
	}
}
