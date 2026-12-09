package page

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"ultramedia/api/internal/app"
)

// serve answers every request with the routes' pages, whatever the host the
// reader asks for: the reader checks the host, the server only serves.
func serve(t *testing.T, routes map[string]func(http.ResponseWriter, *http.Request)) *Reader {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if h, ok := routes[r.URL.Path]; ok {
			h(w, r)
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)
	target, _ := url.Parse(srv.URL)
	transport := roundTrip(func(r *http.Request) (*http.Response, error) {
		to := r.Clone(r.Context())
		to.URL.Scheme, to.URL.Host = target.Scheme, target.Host
		resp, err := http.DefaultTransport.RoundTrip(to)
		if resp != nil {
			resp.Request = r // the address asked for, as a real site answers
		}
		return resp, err
	})
	r := New("")
	r.Client = &http.Client{Transport: transport}
	return r
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func file(t *testing.T, name, contentType string) func(http.ResponseWriter, *http.Request) {
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" || !strings.Contains(r.Header.Get("Accept-Language"), "pt-BR") {
			http.Error(w, "no browser headers", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", contentType)
		w.Write(b)
	}
}

func TestReadsANewsArticle(t *testing.T) {
	r := serve(t, map[string]func(http.ResponseWriter, *http.Request){
		"/cotidiano/onibus.htm": file(t, "noticia.html", "text/html; charset=utf-8"),
	})
	p, err := r.Read(context.Background(), "https://noticias.uol.com.br/cotidiano/onibus.htm")
	if err != nil {
		t.Fatal(err)
	}
	if p.Title != "Cidade testa ônibus elétricos em linhas noturnas" || p.Author != "Ana Souza e Beto Lima" ||
		p.Section != "Cotidiano" || p.ImageURL != "https://conteudo.imguol.com.br/onibus-grande.jpg" ||
		p.Description != "Teste de seis meses avalia custo e autonomia das baterias." ||
		p.URL != "https://noticias.uol.com.br/cotidiano/onibus.htm" {
		t.Errorf("metadata = %+v", p)
	}
	paragraphs := strings.Split(p.Text, "\n\n")
	if len(paragraphs) != 6 {
		t.Fatalf("got %d paragraphs:\n%s", len(paragraphs), p.Text)
	}
	if !strings.HasPrefix(paragraphs[0], "A prefeitura começou") || paragraphs[2] != "## O que muda para os passageiros" ||
		!strings.HasPrefix(paragraphs[4], "“Queremos saber") || !strings.HasPrefix(paragraphs[5], "Se o resultado") {
		t.Errorf("paragraphs:\n%s", p.Text)
	}
	for _, junk := range []string{"Publicidade", "Leia também", "Leia mais", "Veja mais", "Compartilhe", "mais lidas",
		"Copyright", "repórter de cidades", "garagem da zona norte", "Esporte", "não é texto"} {
		if strings.Contains(p.Text, junk) {
			t.Errorf("the text has %q:\n%s", junk, p.Text)
		}
	}
}

func TestReadsTheJSONLDBodyOfAPageBuiltByScript(t *testing.T) {
	r := serve(t, map[string]func(http.ResponseWriter, *http.Request){
		"/esporte/selecao.htm": file(t, "so-json-ld.html", "text/html; charset=iso-8859-1"),
	})
	p, err := r.Read(context.Background(), "https://www.uol.com.br/esporte/selecao.htm")
	if err != nil {
		t.Fatal(err)
	}
	if p.Title != "Seleção treina com portões fechados" || p.Author != "Carla Dias" || p.Section != "Esporte" ||
		p.ImageURL != "https://conteudo.imguol.com.br/selecao.jpg" {
		t.Errorf("metadata = %+v", p)
	}
	paragraphs := strings.Split(p.Text, "\n\n")
	if len(paragraphs) < 2 || !strings.HasPrefix(paragraphs[0], "A seleção treinou") || strings.Contains(p.Text, "Carregando") {
		t.Errorf("text:\n%s", p.Text)
	}
	if !strings.Contains(p.Text, "Ação, emoção e decisão") {
		t.Errorf("the ISO-8859-1 page was not decoded:\n%s", p.Text)
	}
}

func TestAPageWithoutTheArticleIsRefused(t *testing.T) {
	r := serve(t, map[string]func(http.ResponseWriter, *http.Request){
		"/exclusivo.htm": file(t, "assinantes.html", "text/html"),
		"/foto.jpg":      func(w http.ResponseWriter, _ *http.Request) { w.Header().Set("Content-Type", "image/jpeg") },
	})
	for _, address := range []string{"https://www.uol.com.br/exclusivo.htm", "https://www.uol.com.br/nada.htm", "https://www.uol.com.br/foto.jpg"} {
		if _, err := r.Read(context.Background(), address); !errors.Is(err, app.ErrPageNoArticle) {
			t.Errorf("%s: err = %v, want ErrPageNoArticle", address, err)
		}
	}
}

func TestOnlyTheAllowedSitesAreRead(t *testing.T) {
	r := New("uol.com.br, folha.uol.com.br")
	for address, ok := range map[string]bool{
		"https://www.uol.com.br/esporte/x.htm":    true,
		"http://noticias.uol.com.br/x":            true,
		"https://uol.com.br/":                     true,
		"https://WWW.UOL.COM.BR./x":               true,
		"https://www.uol.com.br:443/x":            true,
		"https://evil-uol.com.br/x":               false,
		"https://uol.com.br.example.com/x":        false,
		"https://example.com/?u=www.uol.com.br":   false,
		"ftp://www.uol.com.br/x":                  false,
		"https://user:pass@www.uol.com.br/x":      false,
		"https://www.uol.com.br:8080/x":           false,
		"file:///etc/passwd":                      false,
		"www.uol.com.br/sem-protocolo":            false,
		"http://169.254.169.254/latest/meta-data": false,
	} {
		err := r.Allowed(address)
		if (err == nil) != ok {
			t.Errorf("%s: allowed = %v, want %v", address, err == nil, ok)
		}
		if err != nil && !errors.Is(err, app.ErrPageNotAllowed) {
			t.Errorf("%s: err = %v, want ErrPageNotAllowed", address, err)
		}
	}
	if len(New("").Hosts) != 1 || New("").Hosts[0] != "uol.com.br" {
		t.Errorf("default hosts = %v", New("").Hosts)
	}
}

func TestARedirectToAnotherSiteIsNotFollowed(t *testing.T) {
	r := serve(t, map[string]func(http.ResponseWriter, *http.Request){
		"/vai": func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "http://169.254.169.254/latest/meta-data", http.StatusFound)
		},
		"/volta": func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "https://noticias.uol.com.br/cotidiano/onibus.htm", http.StatusMovedPermanently)
		},
		"/cotidiano/onibus.htm": file(t, "noticia.html", "text/html; charset=utf-8"),
	})
	if _, err := r.Read(context.Background(), "https://www.uol.com.br/vai"); !errors.Is(err, app.ErrPageNotAllowed) {
		t.Errorf("err = %v, want ErrPageNotAllowed", err)
	}
	p, err := r.Read(context.Background(), "https://www.uol.com.br/volta")
	if err != nil || p.URL != "https://noticias.uol.com.br/cotidiano/onibus.htm" {
		t.Errorf("a redirect inside UOL: %v, %q", err, p.URL)
	}
}

func TestTitlesLoseTheSiteName(t *testing.T) {
	for in, want := range map[string]string{
		"Cidade testa ônibus - UOL Notícias":   "Cidade testa ônibus",
		"Seleção treina | UOL Esporte":         "Seleção treina",
		"Juros sobem — Economia UOL":           "Juros sobem",
		"Guerra e paz - um debate":             "Guerra e paz - um debate",
		"Folha de S.Paulo: entrevista - Folha": "Folha de S.Paulo: entrevista",
	} {
		if got := cleanTitle(in); got != want {
			t.Errorf("cleanTitle(%q) = %q, want %q", in, got, want)
		}
	}
}
