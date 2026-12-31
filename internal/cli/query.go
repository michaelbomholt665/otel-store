// internal/cli/query.go
// Request and display stored traces.

package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"go.opentelemetry.io/otel/trace"

	"otel-store/internal/config"
	"otel-store/internal/server"
)

func queryBase(cmd *cobra.Command, port int) (string, error) {
	cfg, err := config.Runtime()
	if err != nil {
		return "", fmt.Errorf("read query settings: %w", err)
	}
	if !cmd.Flags().Changed("port") {
		port = cfg.Port
	}
	if port < 1 || port > 65535 {
		return "", errors.New("--port must be between 1 and 65535")
	}
	return fmt.Sprintf("http://127.0.0.1:%d", port), nil
}

func queryClient() *http.Client {
	return &http.Client{
		Timeout:       30 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func newQuery(format *string) *cobra.Command {
	var port int
	var id string
	cmd := &cobra.Command{
		Use: "query", Short: "List traces or inspect one trace on the local server", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			base, err := queryBase(cmd, port)
			if err != nil {
				return err
			}
			flags := cmd.Flags()
			endpoint := base + "/api/traces"
			detail := flags.Changed("trace-id")
			if detail {
				tid, err := trace.TraceIDFromHex(strings.ToLower(id))
				if err != nil {
					return fmt.Errorf("invalid --trace-id: %w", err)
				}
				endpoint += "/" + tid.String()
			}
			q := url.Values{}
			for _, key := range []string{"service", "from", "to", "error", "limit", "cursor"} {
				if !flags.Changed(key) {
					continue
				}
				if detail && key != "limit" && key != "cursor" {
					return fmt.Errorf("--%s cannot be used with --trace-id", key)
				}
				q.Set(key, flags.Lookup(key).Value.String())
			}
			if len(q) > 0 {
				endpoint += "?" + q.Encode()
			}
			return runQuery(cmd.Context(), queryClient(), endpoint, *format, cmd.OutOrStdout())
		},
	}
	flags := cmd.Flags()
	flags.IntVar(&port, "port", 0, "Override the loopback port (1–65535)")
	flags.StringVar(&id, "trace-id", "", "Show spans for a trace ID")
	flags.String("service", "", "Exact service name")
	flags.String("from", "", "Inclusive UTC start (RFC3339Nano Z)")
	flags.String("to", "", "Exclusive UTC end (RFC3339Nano Z)")
	flags.String("error", "", "Filter by error status (true or false)")
	flags.Int("limit", 50, "Results per page (1–100)")
	flags.String("cursor", "", "Continue after this cursor with the same filters")
	return cmd
}

func runQuery(ctx context.Context, client *http.Client, endpoint, format string, out io.Writer) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fmt.Errorf("create trace request: %w", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("send trace request: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck // The read result determines success.
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("query: %s", resp.Status)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read trace response: %w", err)
	}
	var page server.Page
	if err := json.Unmarshal(data, &page); err != nil {
		return fmt.Errorf("decode page: %w", err)
	}
	detail := req.URL.Path != "/api/traces"
	if (page.Spans != nil) != detail || (page.Traces != nil) == detail {
		return errors.New("unexpected query page")
	}
	for _, row := range page.Traces {
		if row.TraceID == "" {
			return errors.New("missing trace ID")
		}
	}
	for _, row := range page.Spans {
		if row.TraceID == "" || row.SpanID == "" {
			return errors.New("missing trace or span ID")
		}
	}
	switch format {
	case "json":
		return encode(out, format, json.RawMessage(data))
	case "ndjson":
		var raw struct {
			Traces []json.RawMessage `json:"traces"`
			Spans  []json.RawMessage `json:"spans"`
		}
		if err := json.Unmarshal(data, &raw); err != nil {
			return fmt.Errorf("decode trace rows: %w", err)
		}
		rows := raw.Traces
		if detail {
			rows = raw.Spans
		}
		if n := len(rows); n > 0 && page.Next != "" {
			var last map[string]json.RawMessage
			if err := json.Unmarshal(rows[n-1], &last); err != nil {
				return fmt.Errorf("decode last trace row: %w", err)
			}
			last["next"], err = json.Marshal(page.Next)
			if err != nil {
				return fmt.Errorf("encode trace cursor: %w", err)
			}
			rows[n-1], err = json.Marshal(last)
			if err != nil {
				return fmt.Errorf("encode last trace row: %w", err)
			}
		}
		for _, row := range rows {
			if err := encode(out, format, row); err != nil {
				return err
			}
		}
		return nil
	default:
		return printPage(out, page)
	}
}

func printPage(out io.Writer, page server.Page) error {
	var b strings.Builder
	if page.Traces != nil {
		fmt.Fprintln(&b, "Start (UTC)\tServices\tSpans\tError\tTrace ID")
		for _, row := range page.Traces {
			fmt.Fprintf(
				&b,
				"%s\t%q\t%d\t%t\t%s\n",
				server.UTCStart(row.StartNS),
				strings.Join(row.Services, ", "),
				row.SpanCount,
				row.Error,
				row.TraceID,
			)
		}
	} else if len(page.Spans) > 0 {
		fmt.Fprintln(&b, "Trace", page.Spans[0].TraceID)
		fmt.Fprintln(&b, "Start (UTC)\tService\tName\tDuration\tStatus\tParent\tSpan ID")
		for _, row := range page.Spans {
			fmt.Fprintf(&b, "%s\t%q\t%q\t%s\t%s\t%s\t%s\n%s\n", server.UTCStart(row.StartNS), row.Service, row.Name, row.Duration(), row.StatusName(), row.ParentID, row.SpanID, row.Attributes())
		}
	}
	if page.Next != "" {
		fmt.Fprintln(&b, "Next:", page.Next)
	}
	_, err := io.WriteString(out, b.String())
	if err != nil {
		return fmt.Errorf("write trace output: %w", err)
	}
	return nil
}
