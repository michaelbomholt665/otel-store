package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"otel-store/internal/config"
)

func Execute(args []string, stdout, stderr io.Writer) error {
	var ai bool
	var format string
	root := &cobra.Command{
		Use:           "ots",
		Short:         "Local OpenTelemetry trace store",
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			format = strings.ToLower(format)
			if !cmd.Flags().Changed("fmt") && ai {
				format = "ndjson"
			}
			switch format {
			case "text", "json", "ndjson":
				return nil
			default:
				return fmt.Errorf("invalid --fmt %q: use text, JSON or NDJSON", format)
			}
		},
	}
	flags := root.PersistentFlags()
	flags.BoolVar(&ai, "ai", false, "Use NDJSON for automation")
	flags.Bool("user", false, "Use human-readable text (default)")
	root.MarkFlagsMutuallyExclusive("ai", "user")
	flags.StringVar(&format, "fmt", "text", "Override output: text, JSON or NDJSON")
	flags.Lookup("fmt").NoOptDefVal = "json"

	root.AddCommand(&cobra.Command{
		Use:   "init",
		Short: "Create or validate ots.json without overwriting it",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			dir, err := config.Dir()
			if err != nil {
				return fmt.Errorf("locate settings: %w", err)
			}
			created, err := config.Init(dir)
			if err != nil {
				return fmt.Errorf("initialize settings: %w", err)
			}
			path := filepath.Join(dir, config.Filename)
			if format != "text" {
				return encode(stdout, format, map[string]any{"created": created, "path": path})
			}
			status := "Already initialized:"
			if created {
				status = "Created"
			}
			if _, err := fmt.Fprintln(stdout, status, path); err != nil {
				return fmt.Errorf("write status: %w", err)
			}
			return nil
		},
	})
	root.AddCommand(newServe(&format), newQuery(&format))
	addDiagnostics(root, &format)
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.SetArgs(formatArgs(args))
	err := root.Execute()
	if err == nil {
		return nil
	}
	var writeErr error
	if ai && !flags.Changed("fmt") || strings.EqualFold(format, "ndjson") || strings.EqualFold(format, "json") {
		writeErr = encode(stderr, strings.ToLower(format), map[string]string{"error": err.Error()})
	} else {
		_, writeErr = fmt.Fprintln(stderr, "Error:", err)
	}
	return errors.Join(err, writeErr)
}

// Cobra accepts optional values only with '='. Also accept --fmt JSON.
func formatArgs(args []string) []string {
	result := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		if args[i] == "--" {
			return append(result, args[i:]...)
		}
		if args[i] == "--fmt" && i+1 < len(args) {
			switch strings.ToLower(args[i+1]) {
			case "json", "ndjson", "text":
				i++
				result = append(result, "--fmt="+args[i])
				continue
			}
		}
		result = append(result, args[i])
	}
	return result
}

func encode(w io.Writer, format string, value any) error {
	encoder := json.NewEncoder(w)
	if format == "json" {
		encoder.SetIndent("", "  ")
	}
	if err := encoder.Encode(value); err != nil {
		return fmt.Errorf("write JSON: %w", err)
	}
	return nil
}
