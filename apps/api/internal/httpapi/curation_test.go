package httpapi

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestSplitSentences(t *testing.T) {
	got := splitSentences(`Uma noite destas, vindo da cidade para o Engenho Novo, encontrei no trem da Central um rapaz aqui do bairro. O Dr. Bacamarte sorriu! "Vá-se embora", disse ele. E então… nada?`)
	want := []string{
		"Uma noite destas, vindo da cidade para o Engenho Novo, encontrei no trem da Central um rapaz aqui do bairro.",
		"O Dr. Bacamarte sorriu!",
		`"Vá-se embora", disse ele.`,
		"E então… nada?",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q", got)
	}
}

func TestSentencesShareTime(t *testing.T) {
	s := sentencesOf([]passageDTO{{Start: 10, End: 20, Text: "Abc. Abc.", Chapter: 2}})
	if len(s) != 2 || s[0].Start != 10 || s[0].End != 15 || s[1].End != 20 || s[1].Chapter != 2 {
		t.Fatalf("got %+v", s)
	}
}

func TestLabel(t *testing.T) {
	for _, c := range [][3]string{{"microbook", "romance", "resumo"}, {"audiobook", "conto", "conto"}, {"audiobook", "novela", "audiolivro"}, {"documentary", "", "documentário"}} {
		if got := label(c[0], c[1]); got != c[2] {
			t.Errorf("label(%s,%s) = %s", c[0], c[1], got)
		}
	}
}

func TestFilesProxy(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("X-Path", r.URL.Path)
		w.Header().Set("X-Range", r.Header.Get("Range"))
		w.Header().Set("X-Auth", r.Header.Get("Authorization"))
		w.WriteHeader(http.StatusPartialContent)
	}))
	defer up.Close()
	h := cors("*", filesProxy(up.URL))
	r := httptest.NewRequest("GET", "/files/ultramedia/assets/x/listen/audio.m4a", nil)
	r.Header.Set("Range", "bytes=0-99")
	r.Header.Set("Authorization", "Bearer x")
	r.Header.Set("Origin", "https://a.figma.site")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 206 || w.Header().Get("X-Path") != "/ultramedia/assets/x/listen/audio.m4a" || w.Header().Get("X-Range") != "bytes=0-99" || w.Header().Get("X-Auth") != "" {
		t.Fatalf("got %d %v", w.Code, w.Header())
	}
	if got := w.Header().Values("Access-Control-Allow-Origin"); len(got) != 1 || got[0] != "https://a.figma.site" {
		t.Fatalf("CORS %v", got)
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("PUT", "/files/ultramedia/x", nil))
	if w.Code != 405 {
		t.Fatalf("PUT got %d", w.Code)
	}
}
