package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"ultramedia/api/internal/page"
	"ultramedia/media-core/db"
	"ultramedia/media-core/domain"
	"ultramedia/media-core/storage"
	"ultramedia/media-core/store"

	jobcontracts "ultramedia/job-contracts"
)

// The catalog reads only the database; storage only makes public URLs, so
// these tests need PostgreSQL and no storage.
func catalogEnv(t *testing.T) (*store.Store, http.Handler, *pgxpool.Pool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		url = "postgres://ultramedia:ultramedia@localhost:5432/ultramedia?sslmode=disable"
	}
	pool, err := db.Connect(ctx, url)
	if err != nil {
		t.Skipf("database not available: %v", err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, "SELECT 1 FROM catalog_entries LIMIT 1"); err != nil {
		t.Skipf("database not migrated: %v", err)
	}
	st := store.New(pool)
	files := storage.New(storage.Config{Endpoint: "http://storage:9000", Region: "us-east-1", Bucket: "ultramedia", PublicURL: "http://cdn.test"})
	return st, NewRouter(Deps{DB: pool, Store: st, Storage: files}), pool
}

// readyTitle makes a ready asset of a kind with its listening file, and
// adds it to the catalog under category.
func readyTitle(t *testing.T, st *store.Store, kind, category string) string {
	t.Helper()
	ctx := context.Background()
	id := domain.NewID()
	if err := st.CreateAsset(ctx, domain.Asset{ID: id, Filename: "x", Kind: kind, Status: domain.AssetUploading}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.DeleteAsset(context.Background(), id) })
	job := domain.Job{ID: domain.NewID(), AssetID: id, Type: jobcontracts.JobTypePackageAudio, InputJSON: []byte("{}"), Status: domain.JobPending, CreatedAt: time.Now()}
	var script *domain.Script
	if kind == jobcontracts.KindText {
		script = &domain.Script{AssetID: id, Mode: "full", Minutes: 12, Language: "pt", Provider: "elevenlabs", Gender: "female"}
	}
	entry := &domain.CatalogEntry{AssetID: id, Title: "Título " + kind, Author: "Autora", Category: category, Format: domain.FormatPodcast}
	if err := st.CompleteUploadWith(ctx, domain.Source{ID: domain.NewID(), AssetID: id, StorageKey: "k", MimeType: "m", SizeBytes: 1, Checksum: "c"},
		[]domain.Job{job}, entry, script); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateArtifact(ctx, domain.Artifact{ID: domain.NewID(), AssetID: id, JobID: job.ID, Type: domain.ArtifactListen,
		StorageKey: storage.ListenKey(id), MetadataJSON: []byte(`{"durationSeconds": 125.5}`)}); err != nil {
		t.Fatal(err)
	}
	if err := st.SetAssetStatus(ctx, id, domain.AssetReady); err != nil {
		t.Fatal(err)
	}
	return id
}

func get(t *testing.T, h http.Handler, path string, v any) int {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	if v != nil && rec.Code == http.StatusOK {
		if err := json.Unmarshal(rec.Body.Bytes(), v); err != nil {
			t.Fatalf("%s: %v: %s", path, err, rec.Body)
		}
	}
	return rec.Code
}

func TestCatalogListsReadyTitles(t *testing.T) {
	st, h, _ := catalogEnv(t)
	category := "Teste " + domain.NewID()
	text := readyTitle(t, st, jobcontracts.KindText, category)
	audio := readyTitle(t, st, jobcontracts.KindAudio, category)

	// Not ready yet: not listed.
	pending := readyTitle(t, st, jobcontracts.KindVideo, category)
	st.SetAssetStatus(context.Background(), pending, domain.AssetProcessing)

	var list struct {
		Titles     []titleDTO
		Categories []struct {
			Name   string
			Titles int
		}
	}
	if code := get(t, h, "/catalog?category="+strings.ReplaceAll(category, " ", "%20"), &list); code != http.StatusOK {
		t.Fatalf("status %d", code)
	}
	if len(list.Titles) != 2 || list.Titles[0].ID != audio || list.Titles[1].ID != text {
		t.Fatalf("titles %+v", list.Titles)
	}
	got := list.Titles[0]
	if got.AudioURL != "http://cdn.test/ultramedia/assets/"+audio+"/listen/audio.m4a" || got.DurationSeconds != 125.5 || got.Kind != "audio" || got.Author != "Autora" {
		t.Fatalf("title %+v", got)
	}
	found := false
	for _, c := range list.Categories {
		found = found || (c.Name == category && c.Titles == 2)
	}
	if !found {
		t.Fatalf("categories %+v", list.Categories)
	}
	if code := get(t, h, "/catalog?format=radio", nil); code != http.StatusBadRequest {
		t.Fatalf("unknown format: %d", code)
	}
	if code := get(t, h, "/catalog/"+pending, nil); code != http.StatusNotFound {
		t.Fatalf("a title not ready: %d", code)
	}
}

func TestCatalogTitleOfANarratedText(t *testing.T) {
	st, h, pool := catalogEnv(t)
	id := readyTitle(t, st, jobcontracts.KindText, "")
	narration := `[{"title": "Um", "start": 0.4, "end": 30, "paragraphs": [{"start": 2, "end": 10, "text": "Primeiro."}, {"start": 10.5, "end": 30, "text": "Segundo."}]},
	               {"title": "Dois", "start": 31.3, "end": 120, "paragraphs": [{"start": 33, "end": 120, "text": "Terceiro."}]}]`
	if _, err := pool.Exec(context.Background(), `UPDATE scripts SET narration = $2, narrator = 'google/voz' WHERE asset_id = $1`, id, narration); err != nil {
		t.Fatal(err)
	}
	var d titleDetailDTO
	if code := get(t, h, "/catalog/"+id, &d); code != http.StatusOK {
		t.Fatalf("status %d", code)
	}
	if len(d.Chapters) != 2 || d.Chapters[1].Start != 31.3 || d.Chapters[0].End != 31.3 || d.Chapters[1].End != 125.5 {
		t.Fatalf("chapters %+v", d.Chapters)
	}
	if len(d.Passages) != 3 || d.Passages[2].Text != "Terceiro." || d.Passages[2].Chapter != 1 || d.Narrator != "google/voz" {
		t.Fatalf("passages %+v, narrator %q", d.Passages, d.Narrator)
	}

	var script map[string]any
	if code := get(t, h, "/assets/"+id+"/script", &script); code != http.StatusOK || script["mode"] != "full" ||
		script["provider"] != "elevenlabs" || script["gender"] != "female" {
		t.Fatalf("script %d %+v", code, script)
	}
	var asset map[string]any
	if code := get(t, h, "/assets/"+id, &asset); code != http.StatusOK || asset["kind"] != "text" ||
		asset["listen"].(map[string]any)["durationSeconds"] != 125.5 || asset["catalog"].(map[string]any)["title"] != "Título text" {
		t.Fatalf("asset %d %+v", code, asset)
	}
}

func TestCatalogEntryCanBeChangedAndRemoved(t *testing.T) {
	st, h, _ := catalogEnv(t)
	id := readyTitle(t, st, jobcontracts.KindVideo, "")
	put := func(body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/assets/"+id+"/catalog", strings.NewReader(body)))
		return rec
	}
	if rec := put(`{"title": "Documentário UOL", "category": "Política"}`); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"format":"documentary"`) {
		t.Fatalf("put: %d %s", rec.Code, rec.Body)
	}
	var detail struct {
		SourceURL *string `json:"sourceUrl"`
	}
	if rec := put(`{"title": "Matéria", "format": "article", "sourceUrl": "https://noticias.uol.com.br/x.htm"}`); rec.Code != http.StatusOK ||
		get(t, h, "/catalog/"+id, &detail) != http.StatusOK || detail.SourceURL == nil || *detail.SourceURL != "https://noticias.uol.com.br/x.htm" {
		t.Fatalf("sourceUrl: %d %s, %v", rec.Code, rec.Body, detail.SourceURL)
	}
	if rec := put(`{"title": "x", "sourceUrl": "javascript:alert(1)"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("bad sourceUrl: %d", rec.Code)
	}
	if rec := put(`{"title": ""}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("no title: %d", rec.Code)
	}
	if rec := put(`{"title": "x", "color": "red"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown field: %d", rec.Code)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/assets/"+id+"/catalog", nil))
	if rec.Code != http.StatusNoContent || get(t, h, "/catalog/"+id, nil) != http.StatusNotFound {
		t.Fatalf("delete: %d", rec.Code)
	}
}

func TestCreateTextRejectsBadRequests(t *testing.T) {
	_, h, _ := catalogEnv(t)
	for body, want := range map[string]int{
		`{"title": "x"}`:                      http.StatusBadRequest, // no text
		`{"title": "x", "text": "y", "a": 1}`: http.StatusBadRequest, // unknown field
		`not json`:                            http.StatusBadRequest,
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/texts", strings.NewReader(body)))
		if rec.Code != want {
			t.Errorf("%s: %d %s", body, rec.Code, rec.Body)
		}
	}
}

func TestCreateTextFromAnotherSiteIsRefused(t *testing.T) {
	st, _, pool := catalogEnv(t)
	files := storage.New(storage.Config{Endpoint: "http://storage:9000", Region: "us-east-1", Bucket: "ultramedia", PublicURL: "http://cdn.test"})
	h := NewRouter(Deps{DB: pool, Store: st, Storage: files, Pages: page.New("")})
	for body, want := range map[string]string{
		`{"url": "https://example.com/noticia.htm"}`:              "only pages of uol.com.br can be read",
		`{"url": "http://169.254.169.254/latest/meta-data"}`:      "only pages of uol.com.br can be read",
		`{"url": "https://www.uol.com.br/x", "text": "um texto"}`: "send text or url, not both",
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/texts", strings.NewReader(body)))
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), want) {
			t.Errorf("%s: %d %s", body, rec.Code, rec.Body)
		}
	}
}
