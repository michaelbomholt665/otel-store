package server_test

import (
	"html"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"otel-store/internal/server"
)

func TestBrowser(t *testing.T) {
	h := server.Handler(store(t), 24750)
	seed(t, h, 1, time.Now().Add(-time.Minute))
	list := get(t, h, "/?service=checkout&from=&to=&error=")
	detail := get(t, h, "/traces/"+id+"?limit=1")
	for _, s := range []string{id, "checkout", "124 ms", "ERROR", missing, "alert(1)", "Next"} {
		if !strings.Contains(detail, s) {
			t.Fatal(s, detail)
		}
	}
	if strings.Contains(detail, "<script>") || !strings.Contains(list, "/traces/"+id) {
		t.Fatal(detail, list)
	}
}

func TestBrowserNext(t *testing.T) {
	h := server.Handler(store(t), 24750)
	seed(t, h, 2, time.Now().Add(-time.Minute))
	list := get(t, h, "/?service=checkout&error=true&limit=1")
	match := regexp.MustCompile(`href="([^"]+)">Next`).FindStringSubmatch(list)
	if match == nil {
		t.Fatal(list)
	}
	u, err := url.Parse(html.UnescapeString(match[1]))
	if err != nil {
		t.Fatal(err)
	}
	if u.Query().Get("service") != "checkout" || u.Query().Get("error") != "true" {
		t.Fatal(u)
	}
	base := url.URL{Path: "/"}
	second := get(t, h, base.ResolveReference(u).RequestURI())
	apiSecond := page(t, h, api+"?"+u.RawQuery)
	if len(apiSecond.Traces) != 1 || !strings.Contains(second, "/traces/"+apiSecond.Traces[0].TraceID) {
		t.Fatal(second)
	}
}
