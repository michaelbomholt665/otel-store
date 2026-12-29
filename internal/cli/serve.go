package cli

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/spf13/cobra"

	"otel-store/internal/config"
	"otel-store/internal/server"
)

func newServe(format *string) *cobra.Command {
	var port int
	var path string
	cmd := &cobra.Command{
		Use: "serve", Short: "Receive OTLP traces on loopback", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := config.Runtime()
			if err != nil {
				return err
			}
			if cmd.Flags().Changed("port") {
				cfg.Port = port
			}
			if cmd.Flags().Changed("database") {
				cfg.DatabasePath = path
			}
			if cfg.Port < 1 || cfg.Port > 65535 {
				return errors.New("--port must be between 1 and 65535")
			}
			if strings.TrimSpace(cfg.DatabasePath) == "" {
				return errors.New("--database must not be empty")
			}
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			return server.Run(ctx, cfg, func(url string) error {
				out := cmd.OutOrStdout()
				if *format != "text" {
					return encode(out, *format, map[string]string{"url": url})
				}
				_, err := fmt.Fprintln(out, "Listening on", url)
				return err
			})
		},
	}
	cmd.Flags().IntVar(&port, "port", 0, "Override the loopback port (1–65535)")
	cmd.Flags().StringVar(&path, "database", "", "Override the DuckDB file path")
	return cmd
}
