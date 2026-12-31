package cli_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"otel-store/internal/cli"
)

func TestInitOutput(t *testing.T) {
	for args, format := range map[string]string{
		"init":                     "text",
		"--user init":              "text",
		"init --ai":                "ndjson",
		"--fmt init":               "json",
		"--ai init --fmt text":     "text",
		"--user --fmt=NDJSON init": "ndjson",
		"init --fmt JSON":          "json",
	} {
		t.Run(args, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			var out, stderr bytes.Buffer
			if err := cli.Execute(strings.Fields(args), &out, &stderr); err != nil {
				t.Fatalf("%v: %s", err, &stderr)
			}
			if format == "text" {
				if !strings.HasPrefix(out.String(), "Created ") {
					t.Fatal(out.String())
				}
				return
			}
			var result struct {
				Path    string
				Created bool
			}
			if err := json.Unmarshal(out.Bytes(), &result); err != nil || !result.Created ||
				!strings.HasSuffix(result.Path, "/.config/dashboard/ots.json") {
				t.Fatalf("%s: %v", &out, err)
			}
			if (strings.Count(out.String(), "\n") == 1) != (format == "ndjson") {
				t.Fatal(out.String())
			}
		})
	}
}

func TestInvalidFlags(t *testing.T) {
	for _, args := range []string{"--ai --user init", "init --fmt xml", "init extra"} {
		var out, stderr bytes.Buffer
		if err := cli.Execute(strings.Fields(args), &out, &stderr); err == nil || out.Len() != 0 || stderr.Len() == 0 {
			t.Errorf("%s: %v, stdout=%q stderr=%q", args, err, &out, &stderr)
		}
	}
}
