package server

import (
	"bufio"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/afterhours-dev-lab/svsk.skirace/internal/store"
	"github.com/afterhours-dev-lab/svsk.skirace/web"
)

func TestLiveStream(t *testing.T) {
	s, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(New(s, web.Files))
	defer srv.Close()
	res, err := http.Get(srv.URL + "/api/live")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	lines := bufio.NewScanner(res.Body)
	expect := func(name string) {
		t.Helper()
		for lines.Scan() {
			if data, ok := strings.CutPrefix(lines.Text(), "data: "); ok {
				if !strings.Contains(data, `"name":"`+name+`"`) {
					t.Errorf("got %s, want race %q", data, name)
				}
				return
			}
		}
		t.Fatal("stream ended")
	}
	expect("Neues Rennen")
	s.Create("Nightrace")
	expect("Nightrace")
}

func TestRequests(t *testing.T) {
	s, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	h := New(s, web.Files)
	tests := []struct {
		name, method, path, host, origin, body string
		want                                   int
	}{
		{"page", "GET", "/verwaltung", "localhost:1", "", "", 200},
		{"live page", "GET", "/live", "localhost:1", "", "", 200},
		{"reveal without ranking", "POST", "/api/reveal/start", "localhost:1", "", "", 422},
		{"asset", "GET", "/static/verwaltung.js", "127.0.0.1:1", "", "", 200},
		{"root", "GET", "/", "localhost:1", "", "", 302},
		{"state", "GET", "/api/state", "localhost:1", "", "", 200},
		{"foreign host", "GET", "/api/state", "evil.example", "", "", 403},
		{"foreign origin", "POST", "/api/races", "localhost:1", "http://evil.example", `{"name":"x"}`, 403},
		{"same origin", "POST", "/api/races", "localhost:1", "http://localhost:1", `{"name":"x"}`, 200},
		{"bad import", "POST", "/api/import", "localhost:1", "", "{", 422},
		{"outdated change", "PUT", "/api/race", "localhost:1", "", `{"rev":1,"race":{}}`, 409},
		{"unknown race", "DELETE", "/api/races/nope", "localhost:1", "", "", 404},
		{"too large", "POST", "/api/import", "localhost:1", "", strings.Repeat(" ", maxBody+1), 413},
	}
	for _, tt := range tests {
		r := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
		r.Host = tt.host
		if tt.origin != "" {
			r.Header.Set("Origin", tt.origin)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tt.want {
			t.Errorf("%s: status %d, want %d: %s", tt.name, w.Code, tt.want, w.Body)
		}
		if w.Code != http.StatusForbidden && w.Header().Get(AppHeader) == "" {
			t.Errorf("%s: header missing", tt.name)
		}
	}
}
