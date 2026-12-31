// internal/cli/diagnostics.go
// Define and render diagnostic commands.

package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"otel-store/internal/database"
	"otel-store/internal/server"

	"github.com/spf13/cobra"
	"go.opentelemetry.io/otel/trace"
)

func addDiagnostics(root *cobra.Command, format *string) {
	for _, kind := range []string{"projects", "services", "traces"} {
		group := &cobra.Command{Use: kind, Short: "Read observed " + kind + " from the local server"}
		group.AddCommand(diagnosticCommand(kind, format))
		if kind == "traces" {
			group.AddCommand(diagnosticCommand("spans", format))
		}
		root.AddCommand(group)
	}
}

func diagnosticCommand(kind string, format *string) *cobra.Command {
	var port int
	var unassigned bool
	cmd := &cobra.Command{Use: "list", Short: "List observed " + kind, Args: cobra.NoArgs}
	flags := cmd.Flags()
	if kind == "spans" {
		cmd.Use = "get TRACE_ID"
		cmd.Short = "Read scoped spans for one trace"
		cmd.Args = cobra.ExactArgs(1)
	} else {
		flags.String("last", "", "Look back a positive number of s, m, h or d (default 15m)")
		flags.String("since", "", "Inclusive RFC3339 UTC start (Z)")
		flags.String("until", "", "Exclusive RFC3339 UTC end (Z)")
	}
	flags.IntVar(&port, "port", 0, "Override the loopback port")
	flags.String("project", "", "Exact service namespace")
	flags.BoolVar(&unassigned, "unassigned", false, "Only resources without a namespace")
	flags.String("service", "", "Exact service name")
	flags.Int("limit", 50, "Results per page (1–100)")
	flags.String("cursor", "", "Continue with the same scope and limit; omit --last")
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		path := kind
		var traceID string
		if kind == "spans" {
			id, err := trace.TraceIDFromHex(strings.ToLower(args[0]))
			if err != nil {
				return fmt.Errorf("invalid trace ID: %w", err)
			}
			traceID = id.String()
			path = "traces/" + traceID
		}
		base, err := queryBase(cmd, port)
		if err != nil {
			return err
		}
		q := url.Values{}
		for _, key := range []string{"project", "service", "limit", "cursor", "last", "since", "until"} {
			if flag := flags.Lookup(key); flag != nil && flag.Changed {
				q.Set(key, flag.Value.String())
			}
		}
		if unassigned {
			q.Set("unassigned", "true")
		}
		req, err := http.NewRequestWithContext(
			cmd.Context(),
			http.MethodGet,
			base+"/api/diagnostics/"+path+"?"+q.Encode(),
			nil,
		)
		if err != nil {
			return fmt.Errorf("create diagnostic request: %w", err)
		}
		resp, err := queryClient().Do(req)
		if err != nil {
			return fmt.Errorf("send diagnostic request: %w", err)
		}
		defer resp.Body.Close() //nolint:errcheck // The read result determines success.
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("diagnostic read: HTTP %d", resp.StatusCode)
		}
		var page server.Diagnostics
		dec := json.NewDecoder(resp.Body)
		if err := dec.Decode(&page); err != nil {
			return fmt.Errorf("decode diagnostic page: %w", err)
		}
		m := page.Complete
		if dec.Decode(new(any)) != io.EOF || page.Rows == nil || m.Type != "complete" || m.Kind != kind ||
			m.Returned != len(page.Rows) ||
			m.Limit < 1 ||
			m.Limit > 100 ||
			m.Returned > m.Limit ||
			m.Truncated != (m.Next != nil) {
			return errors.New("invalid diagnostic page")
		}
		if m.Service != q.Get("service") || m.TraceID != traceID ||
			(m.Project != nil) != (unassigned || q.Has("project")) ||
			(m.Project != nil && *m.Project != q.Get("project")) {
			return errors.New("diagnostic scope mismatch")
		}
		return printDiagnostics(cmd.OutOrStdout(), *format, page)
	}
	return cmd
}

func printDiagnostics(out io.Writer, format string, p server.Diagnostics) error {
	var text strings.Builder
	for _, data := range p.Rows {
		var r database.EvidenceRow
		if err := json.Unmarshal(data, &r); err != nil {
			return fmt.Errorf("decode diagnostic row: %w", err)
		}
		m := p.Complete
		if m.Kind != "traces" && m.Project != nil && r.Project != *m.Project ||
			(m.Kind == "services" || m.Kind == "spans") && m.Service != "" && r.Service != m.Service {
			return errors.New("row outside diagnostic scope")
		}
		project := fmt.Sprintf("%q", r.Project)
		if r.Unassigned {
			project = "(unassigned)"
		}
		switch p.Complete.Kind {
		case "projects", "services":
			if r.SpanCount < 1 || r.Unassigned != (r.Project == "") {
				return errors.New("invalid identity row")
			}
			fmt.Fprintf(&text, "%s", project)
			if p.Complete.Kind == "services" {
				fmt.Fprintf(&text, "  %q", r.Service)
			}
			fmt.Fprintf(&text, "  spans=%d\n", r.SpanCount)
		case "traces":
			if _, err := trace.TraceIDFromHex(r.TraceID); err != nil || r.SpanCount < 1 {
				return errors.New("invalid trace row")
			}
			fmt.Fprintf(
				&text,
				"%s  %s  spans=%d error=%t partial=%t\n",
				server.UTCStart(r.StartNS),
				r.TraceID,
				r.SpanCount,
				r.Error,
				r.Partial,
			)
		case "spans":
			if _, err := trace.SpanIDFromHex(r.SpanID); err != nil || r.TraceID != p.Complete.TraceID {
				return errors.New("invalid span row")
			}
			fmt.Fprintf(
				&text,
				"%s  %s  %s  %q  %q  status=%q partial=%t\n",
				server.UTCStart(r.StartNS),
				r.SpanID,
				project,
				r.Service,
				r.Name,
				r.Status,
				r.Partial,
			)
		}
	}
	switch format {
	case "json":
		return encode(out, format, p)
	case "ndjson":
		for _, row := range p.Rows {
			if err := encode(out, format, row); err != nil {
				return err
			}
		}
		return encode(out, format, p.Complete)
	default:
		if len(p.Rows) == 0 {
			text.WriteString("No matches\n")
		}
		if p.Complete.Next != nil {
			fmt.Fprintln(&text, "Next:", *p.Complete.Next)
		}
		_, err := io.WriteString(out, text.String())
		if err != nil {
			return fmt.Errorf("write diagnostic output: %w", err)
		}
		return nil
	}
}
