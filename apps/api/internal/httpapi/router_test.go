package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Tests in this file need no database or storage.

type fakeDB struct{ err error }

func (f fakeDB) Ping(context.Context) error { return f.err }

func TestRoutesWithoutServices(t *testing.T) {
	cases := []struct {
		name       string
		db         Pinger
		method     string
		path       string
		body       string
		wantStatus int
		wantBody   string
	}{
		{"health ok", fakeDB{}, "GET", "/healthz", "", 200, `{"status":"ok"}`},
		{"health db down", fakeDB{errors.New("down")}, "GET", "/healthz", "", 503, `"status":"error"`},
		{"malformed asset id", fakeDB{}, "GET", "/assets/not-a-uuid", "", 404, `{"error":"not found"}`},
		{"malformed job id", fakeDB{}, "GET", "/jobs/123/logs", "", 404, `{"error":"not found"}`},
		{"bad status filter", fakeDB{}, "GET", "/assets?status=weird", "", 400, `unknown status`},
		{"re-run with malformed id", fakeDB{}, "POST", "/assets/nope/jobs", `{"type": "transcode-hls"}`, 404, `not found`},
		{"re-run without a body", fakeDB{}, "POST", "/assets/nope/jobs", "", 400, `expected a JSON body`},
		{"upload without multipart", fakeDB{}, "POST", "/assets/upload", "", 400, `multipart/form-data`},
		{"wrong method", fakeDB{}, "DELETE", "/assets", "", 405, ``},
		{"search without words", fakeDB{}, "GET", "/search?q=%20%20", "", 400, `type what to search for`},
		{"search too long", fakeDB{}, "GET", "/search?q=" + strings.Repeat("a", 201), "", 400, `up to 200 characters`},
		{"search with a bad offset", fakeDB{}, "GET", "/search?q=x&offset=-1", "", 400, `offset must be`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			NewRouter(Deps{DB: tc.db}).ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body)))

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, tc.wantStatus, rec.Body)
			}
			if !strings.Contains(rec.Body.String(), tc.wantBody) {
				t.Fatalf("body = %q, want it to contain %q", rec.Body.String(), tc.wantBody)
			}
		})
	}
}

func TestCORS(t *testing.T) {
	h := NewRouter(Deps{DB: fakeDB{}, AllowedOrigin: "http://localhost:5173"})

	req := httptest.NewRequest(http.MethodOptions, "/assets/upload", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", "POST")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent || rec.Header().Get("Access-Control-Allow-Origin") != "http://localhost:5173" {
		t.Fatalf("preflight: status %d, headers %v", rec.Code, rec.Header())
	}

	req = httptest.NewRequest(http.MethodGet, "/healthz", nil)
	req.Header.Set("Origin", "http://evil.test")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("other origin got Access-Control-Allow-Origin %q", got)
	}

	// Several origins: the dashboard and the listening app.
	h = NewRouter(Deps{DB: fakeDB{}, AllowedOrigin: "http://localhost:5173, http://localhost:5174/"})
	for origin, want := range map[string]string{
		"http://localhost:5173": "http://localhost:5173",
		"http://localhost:5174": "http://localhost:5174",
		"http://localhost:5175": "",
	} {
		req = httptest.NewRequest(http.MethodGet, "/healthz", nil)
		req.Header.Set("Origin", origin)
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != want {
			t.Errorf("%s: Access-Control-Allow-Origin %q, want %q", origin, got, want)
		}
	}
}

func TestClipFilename(t *testing.T) {
	for name, want := range map[string]string{
		"My Talk (final).mp4": "My-Talk-final-clip-2-vertical.mp4",
		"😀.mp4":               "video-clip-2-vertical.mp4",
		"aula_01-intro.MP4":   "aula_01-intro-clip-2-vertical.mp4",
	} {
		if got := clipFilename(name, 2, "vertical", false, "pt"); got != want {
			t.Errorf("clipFilename(%q) = %q, want %q", name, got, want)
		}
	}
	if got := clipFilename("aula.mp4", 1, "original", true, "en"); got != "aula-clip-1-original-en.mp4" {
		t.Errorf("with translated captions: %q", got)
	}
}
