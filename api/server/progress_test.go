package server

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"riichi-pro-trainer/api/auth"
	"riichi-pro-trainer/api/store"
)

func progressServer(t *testing.T, st store.Store) http.Handler {
	t.Helper()
	s, err := New("../../data")
	if err != nil {
		t.Fatal(err)
	}
	if st != nil {
		s.UseProgress(st, auth.ClientID{})
	}
	return s.Handler()
}

func call(h http.Handler, method, body, id string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/api/progress", strings.NewReader(body))
	if id != "" {
		req.Header.Set(auth.ClientIDHeader, id)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

const (
	idA = "browser-aaaaaaaaaaaa"
	idB = "browser-bbbbbbbbbbbb"
	doc = `{"version":2,"lessons":{},"questions":{},"marked":{},"drills":{}}`
)

func TestProgressOffByDefault(t *testing.T) {
	h := progressServer(t, nil)
	for _, m := range []string{"GET", "PUT", "DELETE"} {
		if c := call(h, m, doc, idA).Code; c != 404 {
			t.Errorf("%s with the store off: %d, want 404", m, c)
		}
	}
	var health struct{ Progress map[string]string }
	get(t, h, "/api/health", &health)
	if health.Progress["store"] != "off" {
		t.Errorf("health: %v", health.Progress)
	}
}

func TestProgressRoundTripAndIsolation(t *testing.T) {
	h := progressServer(t, store.NewMemory())
	if c := call(h, "GET", "", idA).Code; c != 204 {
		t.Errorf("nothing saved yet: %d", c)
	}
	if c := call(h, "PUT", doc, idA).Code; c != 204 {
		t.Fatalf("save: %d", c)
	}
	rec := call(h, "GET", "", idA)
	if rec.Code != 200 || rec.Body.String() != doc || rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("load: %d %q %q", rec.Code, rec.Body.String(), rec.Header().Get("Cache-Control"))
	}
	if c := call(h, "GET", "", idB).Code; c != 204 {
		t.Errorf("another browser must not see A's progress: %d", c)
	}
	if c := call(h, "DELETE", "", idA).Code; c != 204 {
		t.Errorf("delete: %d", c)
	}
	if c := call(h, "GET", "", idA).Code; c != 204 {
		t.Errorf("after delete: %d", c)
	}
	var health struct{ Progress map[string]string }
	get(t, h, "/api/health", &health)
	if health.Progress["store"] != "memory" || health.Progress["auth"] != "client-id" {
		t.Errorf("health: %v", health.Progress)
	}
}

func TestProgressRejectsBadRequests(t *testing.T) {
	h := progressServer(t, store.NewMemory())
	cases := []struct {
		name, method, body, id string
		want                   int
	}{
		{"no id", "GET", "", "", 401},
		{"short id", "GET", "", "abc", 401},
		{"id with path characters", "PUT", doc, "../../../etc/passwd", 401},
		{"not json", "PUT", "hello", idA, 400},
		{"no version", "PUT", `{"a":1}`, idA, 400},
		{"too big", "PUT", `{"version":2,"x":"` + strings.Repeat("a", store.MaxProgressBytes) + `"}`, idA, 413},
	}
	for _, c := range cases {
		if got := call(h, c.method, c.body, c.id).Code; got != c.want {
			t.Errorf("%s: %d, want %d", c.name, got, c.want)
		}
	}
}

func TestProgressStoreOutageIsA502NotALeak(t *testing.T) {
	h := progressServer(t, &store.Mock{Err: errors.New("password=hunter2 host=db.internal")})
	rec := call(h, "GET", "", idA)
	if rec.Code != 502 {
		t.Errorf("status %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "hunter2") || strings.Contains(rec.Body.String(), "db.internal") {
		t.Errorf("error detail leaked to the client: %s", rec.Body.String())
	}
}
