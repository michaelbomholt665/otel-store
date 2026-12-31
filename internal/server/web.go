// internal/server/web.go
// Render browser pages for the trace store.

package server

import (
	"bytes"
	"database/sql"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strings"
	"time"
)

//go:embed traces.html spans.html
var files embed.FS

var views = template.Must(template.New("").Funcs(template.FuncMap{
	"utc": UTCStart, "join": strings.Join,
}).ParseFS(files, "*.html"))

func UTCStart(ns uint64) string {
	return time.Unix(int64(ns/1e9), int64(ns%1e9)).UTC().Format(time.RFC3339Nano)
}

func (s Span) Duration() string   { return fmt.Sprintf("%g ms", float64(s.DurationNS)/1e6) }
func (s Span) StatusName() string { return strings.TrimPrefix(s.Status, "STATUS_CODE_") }
func (s Span) Attributes() string {
	var buf bytes.Buffer
	if json.Indent(&buf, s.OTLP, "", "  ") != nil {
		return ""
	}
	return buf.String()
}

func browser(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, err := requestPage(db, r)
		if err != nil {
			code, msg := pageError(err)
			http.Error(w, msg, code)
			return
		}
		name := "traces.html"
		id := strings.ToLower(r.PathValue("trace_id"))
		if id != "" {
			name = "spans.html"
		}
		data := struct {
			Page
			ID      string
			Filters url.Values
		}{p, id, r.URL.Query()}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := views.ExecuteTemplate(w, name, data); err != nil {
			return // The template may have already written to the response.
		}
	}
}
