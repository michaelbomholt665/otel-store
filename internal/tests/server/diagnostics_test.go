package server_test

import (
	"encoding/json"
	"testing"
	"time"

	"otel-store/internal/server"
)

func TestDiagnosticScope(t *testing.T) {
	h := server.Handler(store(t), 24750)
	seed(t, h, 3, time.Now().Add(-time.Minute))
	const base = "/api/diagnostics/"
	var p struct {
		Rows []struct {
			ID string `json:"trace_id"`
		}
		Complete struct {
			Next string `json:"next_cursor"`
		}
	}
	const query = "traces?limit=1&unassigned=true"
	data := get(t, h, base+query)
	if json.Unmarshal([]byte(data), &p) != nil || len(p.Rows) != 1 || p.Complete.Next == "" {
		t.Fatal(data)
	}
	cursor := "&cursor=" + p.Complete.Next
	first := p.Rows[0].ID
	data = get(t, h, base+query+cursor)
	if json.Unmarshal([]byte(data), &p) != nil || len(p.Rows) != 1 || first == p.Rows[0].ID {
		t.Fatal(data)
	}
	for _, q := range []string{"services?limit=1&unassigned=true" + cursor, "traces?limit=1&project=other" + cursor, query + "&service=other" + cursor, query + "&last=5m" + cursor, "traces?limit=2&unassigned=true" + cursor, "projects?project=a&unassigned=true", "traces/bad", "traces?limit=101", "traces?since=bad", "services?last=0m"} {
		if w := request(h, "GET", base+q, ""); w.Code != 400 {
			t.Fatal(q, w.Code, w.Body)
		}
	}
	if w := request(h, "GET", base+"traces/"+id+"?project=other", ""); w.Code != 404 {
		t.Fatal(w.Code, w.Body)
	}
	for _, q := range []string{"projects?last=1h", "services?last=1d", "traces?project=other", "traces/" + id + "?unassigned=true"} {
		get(t, h, base+q)
	}
}
