package httpapi

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/jpeg"
	"image/png"
	"math"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"ultramedia/media-core/db"
	"ultramedia/media-core/domain"
	"ultramedia/media-core/storage"
	"ultramedia/media-core/store"

	jobcontracts "ultramedia/job-contracts"
)

// These tests use the PostgreSQL and storage from `make up && make migrate`
// and are skipped when they are not running.

type env struct {
	t       *testing.T
	db      *pgxpool.Pool
	store   *store.Store
	storage *storage.Client
	handler http.Handler

	// The test's videos, and the last outbox event before the jobs that
	// queued() reports: the API queues jobs through the outbox (docs/adr/0034).
	assets []string
	mark   int64
}

func newEnv(t *testing.T, maxUpload int64) *env {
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

	cfg, err := storage.ConfigFromEnv()
	if err != nil {
		cfg = storage.Config{Endpoint: "http://localhost:9000", Region: "us-east-1", AccessKey: "ultramedia", SecretKey: "ultramedia", Bucket: "ultramedia", PublicURL: "http://localhost:9000"}
	}
	st := storage.New(cfg)
	if err := st.Check(ctx); err != nil {
		t.Skipf("storage not available: %v", err)
	}

	e := &env{t: t, db: pool, store: store.New(pool), storage: st}
	e.handler = NewRouter(Deps{DB: pool, Store: e.store, Storage: st, MaxUploadBytes: maxUpload})
	return e
}

// queued returns the messages of the jobs the test's requests queued since
// the last markQueue, in order: the job.queued events in the outbox, which
// the relay would send to Redis.
func (e *env) queued() []jobcontracts.Message {
	e.t.Helper()
	ctx := context.Background()
	var events []domain.Event
	for _, id := range e.assets {
		list, err := e.store.Events(ctx, id)
		if err != nil {
			e.t.Fatal(err)
		}
		for _, ev := range list {
			if ev.Type == jobcontracts.EventJobQueued && ev.ID > e.mark {
				events = append(events, ev)
			}
		}
	}
	slices.SortFunc(events, func(a, b domain.Event) int { return cmp.Compare(a.ID, b.ID) })
	var msgs []jobcontracts.Message
	for _, ev := range events {
		job, err := e.store.GetJob(ctx, ev.JobID)
		if err != nil {
			e.t.Fatal(err)
		}
		msgs = append(msgs, jobcontracts.Message{JobID: job.ID, Type: job.Type, Payload: job.InputJSON})
	}
	return msgs
}

// markQueue forgets the jobs queued so far.
func (e *env) markQueue() {
	e.t.Helper()
	if err := e.db.QueryRow(context.Background(), `SELECT COALESCE(MAX(id), 0) FROM outbox_events`).Scan(&e.mark); err != nil {
		e.t.Fatal(err)
	}
}

// upload posts content as a multipart file and returns the response.
func (e *env) upload(filename string, content []byte) *httptest.ResponseRecorder {
	return e.uploadWithLength(filename, content, true)
}

// uploadWithLength can hide the request size, as a chunked upload would.
func (e *env) uploadWithLength(filename string, content []byte, knownLength bool) *httptest.ResponseRecorder {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, _ := mw.CreateFormFile("file", filename)
	fw.Write(content)
	mw.Close()

	req := httptest.NewRequest(http.MethodPost, "/assets/upload", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if !knownLength {
		req.ContentLength = -1
	}
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	return rec
}

func (e *env) get(path string, out any) int {
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	if out != nil {
		json.Unmarshal(rec.Body.Bytes(), out)
	}
	return rec.Code
}

// jobOfType returns the asset's newest job of a type.
func (e *env) jobOfType(assetID, jobType string) domain.Job {
	e.t.Helper()
	jobs, err := e.store.ListJobs(context.Background(), assetID)
	if err != nil {
		e.t.Fatal(err)
	}
	for i := len(jobs) - 1; i >= 0; i-- {
		if jobs[i].Type == jobType {
			return jobs[i]
		}
	}
	e.t.Fatalf("asset %s has no %s job", assetID, jobType)
	return domain.Job{}
}

// fakeMP4 starts with an ftyp box, which is all the upload checks.
func fakeMP4(size int) []byte {
	b := bytes.Repeat([]byte{0x42}, size)
	copy(b, "\x00\x00\x00\x20ftypisom")
	return b
}

func (e *env) cleanupAsset(id string) {
	e.assets = append(e.assets, id)
	e.t.Cleanup(func() {
		ctx := context.Background()
		e.storage.Delete(ctx, storage.SourceKey(id))
		e.store.DeleteAsset(ctx, id)
	})
}

func TestUploadCreatesAssetJobsAndEnqueuesFirst(t *testing.T) {
	e := newEnv(t, 0)
	content := fakeMP4(3 << 20)

	rec := e.upload("My Clip.mp4", content)
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload: %d %s", rec.Code, rec.Body)
	}
	var created struct{ AssetID, Status string }
	json.Unmarshal(rec.Body.Bytes(), &created)
	e.cleanupAsset(created.AssetID)
	if created.Status != "processing" || !domain.IsID(created.AssetID) {
		t.Fatalf("response = %+v", created)
	}

	var detail struct {
		Filename string
		Status   string
		Source   struct {
			StorageKey string
			SizeBytes  int64
			Checksum   string
		}
		Jobs []struct {
			ID, Type, Status, Label string
			CanRerun                bool
		}
		Playback *struct{ ManifestURL string }
	}
	if code := e.get("/assets/"+created.AssetID, &detail); code != 200 {
		t.Fatalf("GET asset: %d", code)
	}
	sum := sha256.Sum256(content)
	if detail.Filename != "My Clip.mp4" || detail.Status != "processing" || detail.Playback != nil {
		t.Fatalf("detail = %+v", detail)
	}
	if detail.Source.SizeBytes != int64(len(content)) || detail.Source.Checksum != hex.EncodeToString(sum[:]) {
		t.Fatalf("source = %+v", detail.Source)
	}
	if detail.Source.StorageKey != storage.SourceKey(created.AssetID) {
		t.Fatalf("storage key %q is not generated from the asset ID", detail.Source.StorageKey)
	}
	if ok, _ := e.storage.Exists(context.Background(), detail.Source.StorageKey); !ok {
		t.Fatal("source file not in storage")
	}

	if len(detail.Jobs) != len(jobcontracts.Pipeline) {
		t.Fatalf("jobs = %+v", detail.Jobs)
	}
	for i, typ := range jobcontracts.Pipeline {
		if detail.Jobs[i].Type != typ || detail.Jobs[i].Status != "pending" || detail.Jobs[i].Label != jobcontracts.Label(typ) || !detail.Jobs[i].CanRerun {
			t.Fatalf("job %d = %+v, want pending %s, named and rerunnable", i, detail.Jobs[i], typ)
		}
	}
	if detail.Jobs[2].Label != "Codificação do vídeo" {
		t.Fatalf("HLS job named %q", detail.Jobs[2].Label)
	}

	if len(e.queued()) != 1 || e.queued()[0].JobID != detail.Jobs[0].ID || e.queued()[0].Type != jobcontracts.JobTypeExtractMetadata {
		t.Fatalf("enqueued = %+v, want only the first job", e.queued())
	}
	in, err := jobcontracts.Decode[jobcontracts.ExtractMetadataInput](e.queued()[0])
	if err != nil || in.AssetID != created.AssetID || in.StorageKey != detail.Source.StorageKey {
		t.Fatalf("payload = %+v, %v", in, err)
	}

	var playback map[string]string
	if code := e.get("/assets/"+created.AssetID+"/playback", &playback); code != http.StatusConflict || playback["status"] != "processing" {
		t.Fatalf("playback before ready: %d %v", code, playback)
	}
}

func TestPlaybackOnceReady(t *testing.T) {
	e := newEnv(t, 0)
	rec := e.upload("ready.mp4", fakeMP4(1024))
	var created struct{ AssetID string }
	json.Unmarshal(rec.Body.Bytes(), &created)
	e.cleanupAsset(created.AssetID)

	ctx := context.Background()
	jobs, _ := e.store.ListJobs(ctx, created.AssetID)
	hls := jobs[2]
	e.store.CreateArtifact(ctx, domain.Artifact{ID: domain.NewID(), AssetID: created.AssetID, JobID: hls.ID, Type: domain.ArtifactHLS, StorageKey: storage.HLSManifestKey(created.AssetID)})
	e.store.SetAssetStatus(ctx, created.AssetID, domain.AssetReady)

	var pb struct {
		Type, ManifestURL string
		Renditions        []struct {
			Name          string
			Width, Height int
		}
	}
	if code := e.get("/assets/"+created.AssetID+"/playback", &pb); code != 200 {
		t.Fatalf("playback: %d", code)
	}
	if pb.Type != "hls" || pb.ManifestURL != e.storage.PublicURL(storage.HLSManifestKey(created.AssetID)) || pb.Renditions == nil || len(pb.Renditions) != 0 {
		t.Fatalf("playback of a single-quality encoding = %+v", pb)
	}
	// A newer encoding in several qualities.
	time.Sleep(10 * time.Millisecond)
	e.store.CreateArtifact(ctx, domain.Artifact{ID: domain.NewID(), AssetID: created.AssetID, JobID: hls.ID, Type: domain.ArtifactHLS, StorageKey: storage.HLSManifestKey(created.AssetID),
		MetadataJSON: []byte(`{"segments":6,"renditions":[{"name":"720p","width":1280,"height":720,"maxKbps":2800},{"name":"360p","width":640,"height":360,"maxKbps":800}]}`)})
	e.get("/assets/"+created.AssetID+"/playback", &pb)
	if len(pb.Renditions) != 2 || pb.Renditions[0].Name != "720p" || pb.Renditions[1].Height != 360 {
		t.Fatalf("renditions = %+v", pb.Renditions)
	}

	var job struct{ ID, Type string }
	if code := e.get("/jobs/"+hls.ID, &job); code != 200 || job.Type != "transcode-hls" {
		t.Fatalf("GET job: %d %+v", code, job)
	}
	e.store.AddJobLog(ctx, hls.ID, domain.LogInfo, "hello")
	var logs struct {
		Logs []struct{ Level, Message string }
	}
	if code := e.get("/jobs/"+hls.ID+"/logs", &logs); code != 200 || len(logs.Logs) != 1 || logs.Logs[0].Message != "hello" {
		t.Fatalf("GET logs: %d %+v", code, logs)
	}
	var list struct{ Assets []struct{ ID string } }
	e.get("/assets?status=ready", &list)
	found := false
	for _, a := range list.Assets {
		found = found || a.ID == created.AssetID
	}
	if !found {
		t.Fatal("ready asset missing from GET /assets?status=ready")
	}
}

func TestUploadRejections(t *testing.T) {
	e := newEnv(t, 1<<20) // 1MB limit
	suffix := time.Now().Format("150405.000000")

	cases := []struct {
		name     string
		filename string
		content  []byte
		want     int
	}{
		{"wrong extension", "clip-" + suffix + ".mov", fakeMP4(1024), http.StatusUnsupportedMediaType},
		{"not an mp4", "text-" + suffix + ".mp4", []byte("this is plain text, not video"), http.StatusUnsupportedMediaType},
		{"too large", "big-" + suffix + ".mp4", fakeMP4(2 << 20), http.StatusRequestEntityTooLarge},
	}
	for _, tc := range cases {
		if rec := e.upload(tc.filename, tc.content); rec.Code != tc.want {
			t.Errorf("%s: status %d, want %d (%s)", tc.name, rec.Code, tc.want, rec.Body)
		}
	}
	// Without Content-Length the limit is enforced while streaming to storage.
	streamed := "streamed-" + suffix + ".mp4"
	cases = append(cases, struct {
		name     string
		filename string
		content  []byte
		want     int
	}{"too large, streamed", streamed, nil, 0})
	if rec := e.uploadWithLength(streamed, fakeMP4(1<<20+1), false); rec.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("too large, streamed: status %d, want 413 (%s)", rec.Code, rec.Body)
	}

	// Rejected uploads must not leave assets behind.
	assets, _ := e.store.ListAssets(context.Background(), "")
	for _, a := range assets {
		for _, tc := range cases {
			if a.Filename == tc.filename {
				t.Errorf("%s: asset %s was left behind", tc.name, a.ID)
			}
		}
	}
}

func TestMetadataAndThumbnailInResponses(t *testing.T) {
	e := newEnv(t, 0)
	rec := e.upload("meta.mp4", fakeMP4(1024))
	var created struct{ AssetID string }
	json.Unmarshal(rec.Body.Bytes(), &created)
	e.cleanupAsset(created.AssetID)
	id := created.AssetID

	if code := e.get("/assets/"+id+"/metadata", nil); code != http.StatusNotFound {
		t.Fatalf("metadata before extraction: %d, want 404", code)
	}
	var before struct {
		ThumbnailURL *string
		Metadata     json.RawMessage
	}
	e.get("/assets/"+id, &before)
	if before.ThumbnailURL != nil || string(before.Metadata) != "null" && before.Metadata != nil {
		t.Fatalf("before = %+v, want nulls", before)
	}

	ctx := context.Background()
	jobs, _ := e.store.ListJobs(ctx, id)
	e.store.SaveTechnicalMetadata(ctx, id, []byte(`{"summary":{"durationSeconds":42.5,"width":1920,"height":1080},"ffprobe":{"format":{"filename":"k"}}}`))
	e.store.CreateArtifact(ctx, domain.Artifact{ID: domain.NewID(), AssetID: id, JobID: jobs[1].ID, Type: domain.ArtifactThumbnail, StorageKey: storage.ThumbnailKey(id)})

	type summary struct {
		DurationSeconds float64
		Width, Height   int
	}
	var detail struct {
		ThumbnailURL *string
		Metadata     summary
	}
	e.get("/assets/"+id, &detail)
	wantThumb := e.storage.PublicURL(storage.ThumbnailKey(id))
	if detail.ThumbnailURL == nil || *detail.ThumbnailURL != wantThumb || detail.Metadata.DurationSeconds != 42.5 || detail.Metadata.Width != 1920 {
		t.Fatalf("detail = %+v", detail)
	}

	var list struct {
		Assets []struct {
			ID           string
			ThumbnailURL *string
			Metadata     *summary
		}
	}
	e.get("/assets", &list)
	found := false
	for _, a := range list.Assets {
		if a.ID == id {
			found = a.ThumbnailURL != nil && *a.ThumbnailURL == wantThumb && a.Metadata != nil && a.Metadata.Height == 1080
		}
	}
	if !found {
		t.Fatal("list item is missing the thumbnail or metadata")
	}

	var full struct {
		Summary summary
		FFprobe map[string]any
	}
	if code := e.get("/assets/"+id+"/metadata", &full); code != 200 || full.Summary.DurationSeconds != 42.5 || full.FFprobe["format"] == nil {
		t.Fatalf("GET metadata: %d %+v", code, full)
	}
}

func (e *env) post(path, body string, out any) int {
	return e.send(http.MethodPost, path, body, out)
}

func (e *env) send(method, path, body string, out any) int {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	e.handler.ServeHTTP(rec, req)
	if out != nil {
		json.Unmarshal(rec.Body.Bytes(), out)
	}
	return rec.Code
}

func TestRerunJob(t *testing.T) {
	e := newEnv(t, 0)
	rec := e.upload("rerun.mp4", fakeMP4(1024))
	var created struct{ AssetID string }
	json.Unmarshal(rec.Body.Bytes(), &created)
	e.cleanupAsset(created.AssetID)
	id := created.AssetID
	ctx := context.Background()

	// While the upload's jobs are pending, nothing can be re-run.
	if code := e.post("/assets/"+id+"/jobs", `{"type":"generate-thumbnail"}`, nil); code != http.StatusConflict {
		t.Fatalf("re-run while pending: %d, want 409", code)
	}
	jobs, _ := e.store.ListJobs(ctx, id)
	for _, j := range jobs {
		e.store.StartJob(ctx, j.ID)
		e.store.FinishJob(ctx, j.ID, nil)
	}
	e.store.SetAssetStatus(ctx, id, domain.AssetReady)

	cases := []struct {
		body string
		want int
	}{
		{`{"type":"make-coffee"}`, http.StatusBadRequest},
		{`not json`, http.StatusBadRequest},
	}
	for _, c := range cases {
		if code := e.post("/assets/"+id+"/jobs", c.body, nil); code != c.want {
			t.Errorf("POST %s: %d, want %d", c.body, code, c.want)
		}
	}

	e.markQueue()
	var job struct{ ID, Type, Status string }
	if code := e.post("/assets/"+id+"/jobs", `{"type":"generate-thumbnail"}`, &job); code != http.StatusAccepted {
		t.Fatalf("re-run thumbnail: %d", code)
	}
	if job.Type != "generate-thumbnail" || job.Status != "pending" || len(e.queued()) != 1 || e.queued()[0].JobID != job.ID {
		t.Fatalf("job = %+v, enqueued = %+v", job, e.queued())
	}
	in, _ := jobcontracts.Decode[jobcontracts.GenerateThumbnailInput](e.queued()[0])
	if in.AssetID != id || in.StorageKey != storage.SourceKey(id) || in.AtSecond != 3 {
		t.Fatalf("payload = %+v", in)
	}
	if a, _ := e.store.GetAsset(ctx, id); a.Status != domain.AssetReady {
		t.Fatalf("a thumbnail re-run must not change the asset status, got %s", a.Status)
	}

	// The history keeps both attempts.
	if jobs, _ := e.store.ListJobs(ctx, id); len(jobs) != len(jobcontracts.Pipeline)+1 {
		t.Fatalf("jobs = %d, want one more than the pipeline", len(jobs))
	}

	// Re-running the clip suggestions also tracks faces again, after them.
	e.store.StartJob(ctx, job.ID)
	e.store.FinishJob(ctx, job.ID, nil)
	e.markQueue()
	var clips struct{ ID, Type string }
	if code := e.post("/assets/"+id+"/jobs", `{"type":"suggest-clips"}`, &clips); code != http.StatusAccepted {
		t.Fatalf("re-run clips: %d", code)
	}
	if len(e.queued()) != 1 || e.queued()[0].Type != jobcontracts.JobTypeSuggestClips {
		t.Fatalf("enqueued = %+v, want only suggest-clips", e.queued())
	}
	track, err := e.store.NextPendingJob(ctx, id, jobcontracts.JobTypeTrackFaces)
	if err != nil {
		t.Fatalf("no pending track-faces job after re-running clips: %v", err)
	}
	if in, _ := jobcontracts.Decode[jobcontracts.TrackFacesInput](jobcontracts.Message{Payload: track.InputJSON}); in.AssetID != id || in.StorageKey != storage.SourceKey(id) {
		t.Fatalf("track-faces input = %+v", in)
	}
	for _, j := range []string{clips.ID, track.ID} {
		e.store.StartJob(ctx, j)
		e.store.FinishJob(ctx, j, nil)
	}

	// Re-running HLS makes the asset processing again.
	e.store.StartJob(ctx, job.ID)
	e.store.FinishJob(ctx, job.ID, nil)
	if code := e.post("/assets/"+id+"/jobs", `{"type":"transcode-hls"}`, nil); code != http.StatusAccepted {
		t.Fatalf("re-run HLS: %d", code)
	}
	if a, _ := e.store.GetAsset(ctx, id); a.Status != domain.AssetProcessing {
		t.Fatalf("asset = %s after HLS re-run, want processing", a.Status)
	}
}

func TestTranscriptAndSubtitles(t *testing.T) {
	e := newEnv(t, 0)
	rec := e.upload("speech.mp4", fakeMP4(1024))
	var created struct{ AssetID string }
	json.Unmarshal(rec.Body.Bytes(), &created)
	e.cleanupAsset(created.AssetID)
	id := created.AssetID
	ctx := context.Background()

	if code := e.get("/assets/"+id+"/transcript", nil); code != http.StatusNotFound {
		t.Fatalf("transcript before: %d, want 404", code)
	}
	var before struct{ Subtitles []any }
	e.get("/assets/"+id, &before)
	if before.Subtitles == nil || len(before.Subtitles) != 0 {
		t.Fatalf("subtitles before = %#v, want an empty list", before.Subtitles)
	}

	transcribe := e.jobOfType(id, jobcontracts.JobTypeTranscribeAudio)
	e.store.SaveTranscript(ctx, domain.Transcript{ID: domain.NewID(), AssetID: id, JobID: transcribe.ID, Language: "en",
		Text: "hello world", Segments: []byte(`[{"start":0,"end":1.2,"text":"hello world"}]`), Model: "base"})
	for _, lang := range []string{"en", "en", "pt"} { // two English attempts: the newest wins
		e.store.CreateArtifact(ctx, domain.Artifact{ID: domain.NewID(), AssetID: id, JobID: transcribe.ID, Type: domain.ArtifactSubtitles,
			StorageKey: storage.SubtitlesKey(id, lang), MetadataJSON: []byte(`{"language":"` + lang + `"}`)})
	}

	var tr struct {
		Language, Model, Text string
		Segments              []struct{ Start, End float64 }
	}
	if code := e.get("/assets/"+id+"/transcript", &tr); code != 200 || tr.Text != "hello world" || tr.Language != "en" || len(tr.Segments) != 1 || tr.Segments[0].End != 1.2 {
		t.Fatalf("transcript: %d %+v", code, tr)
	}
	var detail struct {
		Subtitles []struct{ Language, URL string }
	}
	e.get("/assets/"+id, &detail)
	if len(detail.Subtitles) != 2 {
		t.Fatalf("subtitles = %+v, want one per language", detail.Subtitles)
	}
	for _, s := range detail.Subtitles {
		if s.URL != e.storage.PublicURL(storage.SubtitlesKey(id, s.Language)) {
			t.Fatalf("subtitles URL = %q", s.URL)
		}
	}
}

func TestAnalysis(t *testing.T) {
	e := newEnv(t, 0)
	rec := e.upload("talk.mp4", fakeMP4(1024))
	var created struct{ AssetID string }
	json.Unmarshal(rec.Body.Bytes(), &created)
	e.cleanupAsset(created.AssetID)
	id := created.AssetID
	ctx := context.Background()

	if code := e.get("/assets/"+id+"/analysis", nil); code != http.StatusNotFound {
		t.Fatalf("analysis before: %d, want 404", code)
	}
	analyze := e.jobOfType(id, jobcontracts.JobTypeAnalyzeTranscript)
	var input jobcontracts.AnalyzeTranscriptInput
	if err := json.Unmarshal(analyze.InputJSON, &input); err != nil || input.AssetID != id {
		t.Fatalf("analyze input = %s (%v)", analyze.InputJSON, err)
	}

	save := func(summary string, tags []string) {
		t.Helper()
		err := e.store.SaveAnalysis(ctx, domain.Analysis{ID: domain.NewID(), AssetID: id, JobID: analyze.ID, Language: "pt",
			Summary: summary, Tags: tags, Chapters: []byte(`[{"start":0,"title":"Abertura"},{"start":42.5,"title":"Demonstração"}]`),
			Model: "claude-haiku-5-5"})
		if err != nil {
			t.Fatal(err)
		}
	}
	save("primeira versão", []string{"old"})
	save("Um resumo.", []string{"vídeo", "demo"}) // a re-run replaces the analysis

	var got struct {
		Language, Model, Summary string
		Tags                     []string
		Chapters                 []struct {
			Start float64
			Title string
		}
	}
	if code := e.get("/assets/"+id+"/analysis", &got); code != 200 {
		t.Fatalf("analysis: %d", code)
	}
	if got.Summary != "Um resumo." || got.Language != "pt" || got.Model != "claude-haiku-5-5" ||
		strings.Join(got.Tags, ",") != "vídeo,demo" || len(got.Chapters) != 2 || got.Chapters[1].Start != 42.5 {
		t.Fatalf("analysis = %+v", got)
	}

	// No tags or chapters: empty lists, not null.
	e.store.SaveAnalysis(ctx, domain.Analysis{ID: domain.NewID(), AssetID: id, JobID: analyze.ID, Language: "en", Summary: "Short.", Model: "m"})
	var raw map[string]json.RawMessage
	e.get("/assets/"+id+"/analysis", &raw)
	if string(raw["tags"]) != "[]" || string(raw["chapters"]) != "[]" {
		t.Fatalf("empty analysis: tags %s, chapters %s", raw["tags"], raw["chapters"])
	}
}

func TestClips(t *testing.T) {
	e := newEnv(t, 0)
	rec := e.upload("My Talk (final).mp4", fakeMP4(1024))
	var created struct{ AssetID string }
	json.Unmarshal(rec.Body.Bytes(), &created)
	e.cleanupAsset(created.AssetID)
	id := created.AssetID
	ctx := context.Background()

	var list struct {
		WordTimings bool
		Clips       []struct {
			ID, Title, Reason    string
			Start, End, Duration float64
			Score, Rank          int
			Exports              []struct {
				Format, Status, CaptionStyle string
				Ready, Captions              bool
				Width, Height                int
				SizeBytes                    int64
			}
		}
	}
	if code := e.get("/assets/"+id+"/clips", &list); code != 200 || list.Clips == nil || len(list.Clips) != 0 || list.WordTimings {
		t.Fatalf("clips before: %d %+v", code, list)
	}
	suggest := e.jobOfType(id, jobcontracts.JobTypeSuggestClips)
	second, best := domain.NewID(), domain.NewID()
	err := e.store.ReplaceClips(ctx, id, []domain.Clip{
		{ID: second, JobID: suggest.ID, Start: 60, End: 85.5, Title: "Second", Score: 6, Rank: 2, Model: "m"},
		{ID: best, JobID: suggest.ID, Start: 12, End: 47.5, Title: "Best", Reason: "Strong hook.", Score: 9, Rank: 1, Model: "m"},
	})
	if err != nil {
		t.Fatal(err)
	}
	e.get("/assets/"+id+"/clips", &list)
	if len(list.Clips) != 2 || list.Clips[0].ID != best || list.Clips[0].Duration != 35.5 || list.Clips[0].Reason != "Strong hook." || len(list.Clips[0].Exports) != 0 {
		t.Fatalf("clips = %+v", list.Clips)
	}
	var raw struct{ Clips []map[string]json.RawMessage }
	e.get("/assets/"+id+"/clips", &raw)
	if string(raw.Clips[0]["faceCoverage"]) != "null" {
		t.Fatalf("faceCoverage before tracking = %s, want null", raw.Clips[0]["faceCoverage"])
	}
	e.store.SetFaceTrack(ctx, best, []byte(`{"coverage":0.85,"points":[],"width":1280,"height":720}`))
	e.get("/assets/"+id+"/clips", &raw)
	if string(raw.Clips[0]["faceCoverage"]) != "0.85" || string(raw.Clips[0]["faceFollows"]) != `"face"` || string(raw.Clips[0]["facePeople"]) != "null" {
		t.Fatalf("face = %s, %s, %s; want 0.85, face, null (a track from before speakers)",
			raw.Clips[0]["faceCoverage"], raw.Clips[0]["faceFollows"], raw.Clips[0]["facePeople"])
	}
	e.store.SetFaceTrack(ctx, best, []byte(`{"coverage":1,"points":[],"width":1280,"height":720,"follows":"speaker","people":2}`))
	e.get("/assets/"+id+"/clips", &raw)
	if string(raw.Clips[0]["faceFollows"]) != `"speaker"` || string(raw.Clips[0]["facePeople"]) != "2" {
		t.Fatalf("face = %s, %s; want speaker, 2", raw.Clips[0]["faceFollows"], raw.Clips[0]["facePeople"])
	}

	exportPath := "/assets/" + id + "/clips/" + best + "/exports"
	if code := e.post(exportPath, `{"format": "vertical"}`, nil); code != http.StatusConflict {
		t.Fatalf("export while the pipeline runs: %d, want 409", code)
	}
	jobs, _ := e.store.ListJobs(ctx, id)
	for _, j := range jobs {
		e.store.FinishJob(ctx, j.ID, nil)
	}
	if code := e.post(exportPath, `{"format": "square"}`, nil); code != http.StatusBadRequest {
		t.Fatalf("bad format: %d", code)
	}
	if code := e.post(exportPath, `{"format": "vertical", "captionStyle": "comic-sans"}`, nil); code != http.StatusBadRequest {
		t.Fatalf("bad caption style: %d", code)
	}
	for _, body := range []string{`{"format": "vertical", "captionPosition": "left"}`, `{"format": "vertical", "captionColor": "red"}`, `{"format": "vertical", "captionCaps": "yes"}`} {
		if code := e.post(exportPath, body, nil); code != http.StatusBadRequest {
			t.Fatalf("%s: %d, want 400", body, code)
		}
	}
	if code := e.post("/assets/"+id+"/clips/"+domain.NewID()+"/exports", `{"format": "vertical"}`, nil); code != http.StatusNotFound {
		t.Fatalf("unknown clip: %d", code)
	}
	if code := e.post("/assets/"+id+"/clips/not-a-uuid/exports", `{"format": "vertical"}`, nil); code != http.StatusNotFound {
		t.Fatalf("bad clip id: %d", code)
	}

	var job struct{ ID, Type, Status string }
	if code := e.post(exportPath, `{"format": "vertical", "captions": false}`, &job); code != http.StatusAccepted || job.Type != jobcontracts.JobTypeExportClip {
		t.Fatalf("export: %d %+v", code, job)
	}
	msg := e.queued()[len(e.queued())-1]
	in, err := jobcontracts.Decode[jobcontracts.ExportClipInput](msg)
	if err != nil || msg.Stream() != jobcontracts.StreamJobs || in.ClipID != best || in.Format != "vertical" || in.Captions || in.CaptionStyle != "highlight" ||
		in.StorageKey != storage.SourceKey(id) || in.OutputKey != storage.ClipKey(id, best, "vertical") {
		t.Fatalf("queued %+v (%v) on %s", in, err, msg.Stream())
	}
	if in.CaptionPosition != "" || in.CaptionColor != "" || in.CaptionCaps != nil {
		t.Fatalf("caption options without being asked: %+v", in)
	}
	e.get("/assets/"+id+"/clips", &list)
	if ex := list.Clips[0].Exports; len(ex) != 1 || ex[0].Format != "vertical" || ex[0].Status != "pending" || ex[0].Ready {
		t.Fatalf("exports while pending = %+v", ex)
	}
	if code := e.get("/clips/"+best+"/download?format=vertical", nil); code != http.StatusNotFound {
		t.Fatalf("download before the export: %d", code)
	}

	// The worker finishes the export.
	e.store.FinishJob(ctx, job.ID, nil)
	e.store.CreateArtifact(ctx, domain.Artifact{ID: domain.NewID(), AssetID: id, JobID: job.ID, Type: domain.ArtifactClip,
		StorageKey:   storage.ClipKey(id, best, "vertical"),
		MetadataJSON: []byte(`{"clipId":"` + best + `","format":"vertical","captions":true,"captionStyle":"lines","width":1080,"height":1920,"sizeBytes":4096,"start":12,"end":47.5}`)})
	e.store.SaveTranscript(ctx, domain.Transcript{ID: domain.NewID(), AssetID: id, JobID: e.jobOfType(id, jobcontracts.JobTypeTranscribeAudio).ID,
		Language: "en", Text: "hi", Words: []byte(`[{"start":0,"end":0.4,"word":"hi"}]`), Model: "base"})
	e.get("/assets/"+id+"/clips", &list)
	if ex := list.Clips[0].Exports; len(ex) != 1 || ex[0].Status != "done" || !ex[0].Ready || ex[0].Width != 1080 || ex[0].SizeBytes != 4096 || ex[0].CaptionStyle != "lines" {
		t.Fatalf("exports when done = %+v", ex)
	}
	if !list.WordTimings {
		t.Fatal("wordTimings = false with a transcript that has words")
	}

	// Caption options go to the worker as asked, and come back from the file's metadata.
	var withOptions struct{ ID string }
	if code := e.post(exportPath, `{"format": "vertical-blur", "captionStyle": "box", "captionPosition": "top", "captionColor": "green", "captionCaps": true}`, &withOptions); code != http.StatusAccepted {
		t.Fatalf("export with caption options: %d", code)
	}
	opts, _ := jobcontracts.Decode[jobcontracts.ExportClipInput](e.queued()[len(e.queued())-1])
	if opts.CaptionPosition != "top" || opts.CaptionColor != "green" || opts.CaptionCaps == nil || !*opts.CaptionCaps {
		t.Fatalf("queued %+v", opts)
	}
	e.store.FinishJob(ctx, withOptions.ID, nil)
	e.store.CreateArtifact(ctx, domain.Artifact{ID: domain.NewID(), AssetID: id, JobID: withOptions.ID, Type: domain.ArtifactClip,
		StorageKey:   storage.ClipKey(id, best, "vertical-blur"),
		MetadataJSON: []byte(`{"clipId":"` + best + `","format":"vertical-blur","captions":true,"captionStyle":"box","captionPosition":"top","captionColor":"green","captionCaps":true,"start":12,"end":47.5}`)})
	var raw2 struct {
		Clips []struct {
			Exports []map[string]any
		}
	}
	e.get("/assets/"+id+"/clips", &raw2)
	var blur map[string]any
	for _, ex := range raw2.Clips[0].Exports {
		if ex["format"] == "vertical-blur" {
			blur = ex
		}
	}
	if blur["captionPosition"] != "top" || blur["captionColor"] != "green" || blur["captionCaps"] != true {
		t.Fatalf("export with options = %v", blur)
	}

	rec = httptest.NewRecorder()
	e.handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/clips/"+best+"/download?format=vertical", nil))
	loc := rec.Header().Get("Location")
	if rec.Code != http.StatusFound || !strings.Contains(loc, "X-Amz-Signature") ||
		!strings.Contains(loc, "My-Talk-final-clip-1-vertical.mp4") || !strings.Contains(loc, "/clips/"+best+"/vertical.mp4") {
		t.Fatalf("download: %d %s", rec.Code, loc)
	}
	rec = httptest.NewRecorder()
	e.handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/clips/"+best+"/download?format=vertical&inline=1", nil))
	if loc := rec.Header().Get("Location"); rec.Code != http.StatusFound || strings.Contains(loc, "attachment") {
		t.Fatalf("inline: %d %s", rec.Code, loc)
	}
	for _, path := range []string{"/clips/" + best + "/download?format=original", "/clips/" + best + "/download?format=x", "/clips/nope/download?format=vertical"} {
		if code := e.get(path, nil); code != http.StatusNotFound {
			t.Errorf("%s: %d, want 404", path, code)
		}
	}
}

// Captions in another language: the first export into it translates the
// transcript first, later ones use the translation (docs/adr/0029).
func TestExportWithTranslatedCaptions(t *testing.T) {
	e := newEnv(t, 0)
	rec := e.upload("aula.mp4", fakeMP4(1024))
	var created struct{ AssetID string }
	json.Unmarshal(rec.Body.Bytes(), &created)
	e.cleanupAsset(created.AssetID)
	id := created.AssetID
	ctx := context.Background()

	clipID := domain.NewID()
	suggest := e.jobOfType(id, jobcontracts.JobTypeSuggestClips)
	if err := e.store.ReplaceClips(ctx, id, []domain.Clip{
		{ID: clipID, JobID: suggest.ID, Start: 12, End: 47.5, Title: "Best", Score: 9, Rank: 1, Model: "m"},
	}); err != nil {
		t.Fatal(err)
	}
	jobs, _ := e.store.ListJobs(ctx, id)
	for _, j := range jobs {
		e.store.FinishJob(ctx, j.ID, nil)
	}
	exportPath := "/assets/" + id + "/clips/" + clipID + "/exports"
	if code := e.post(exportPath, `{"format": "vertical", "captionLanguage": "en"}`, nil); code != http.StatusConflict {
		t.Fatalf("without a transcript: %d, want 409", code)
	}
	transcribe := e.jobOfType(id, jobcontracts.JobTypeTranscribeAudio)
	e.store.SaveTranscript(ctx, domain.Transcript{ID: domain.NewID(), AssetID: id, JobID: transcribe.ID, Language: "pt", Text: "oi", Model: "base"})
	if code := e.post(exportPath, `{"format": "vertical", "captionLanguage": "ja"}`, nil); code != http.StatusBadRequest {
		t.Fatalf("a language not on offer: %d, want 400", code)
	}

	// The transcript's own language: no translation.
	e.markQueue()
	var job struct{ ID, Type, Status string }
	if code := e.post(exportPath, `{"format": "vertical", "captionLanguage": "pt"}`, &job); code != http.StatusAccepted {
		t.Fatalf("export in the transcript's language: %d", code)
	}
	in, _ := jobcontracts.Decode[jobcontracts.ExportClipInput](e.queued()[0])
	if len(e.queued()) != 1 || e.queued()[0].Type != jobcontracts.JobTypeExportClip || in.CaptionLanguage != "" {
		t.Fatalf("enqueued %+v, caption language %q", e.queued(), in.CaptionLanguage)
	}
	e.store.FinishJob(ctx, job.ID, nil)

	// A new language: the translation is queued, the export waits for it.
	e.markQueue()
	if code := e.post(exportPath, `{"format": "vertical", "captionLanguage": "en", "captionStyle": "karaoke"}`, &job); code != http.StatusAccepted ||
		job.Type != jobcontracts.JobTypeExportClip || job.Status != "pending" {
		t.Fatalf("export in English: %d %+v", code, job)
	}
	if len(e.queued()) != 1 || e.queued()[0].Type != jobcontracts.JobTypeTranslateTranscript || e.queued()[0].Stream() != jobcontracts.StreamAIJobs {
		t.Fatalf("enqueued = %+v, want only the translation, on the AI stream", e.queued())
	}
	tin, _ := jobcontracts.Decode[jobcontracts.TranslateTranscriptInput](e.queued()[0])
	waiting, _ := e.store.GetJob(ctx, job.ID)
	win, _ := jobcontracts.Decode[jobcontracts.ExportClipInput](jobcontracts.Message{Payload: waiting.InputJSON})
	if tin.AssetID != id || tin.Language != "en" || win.CaptionLanguage != "en" || win.CaptionStyle != "karaoke" {
		t.Fatalf("translation %+v, export %+v", tin, win)
	}
	var list struct {
		TranscriptLanguage string
		Translations       []string
		Clips              []struct {
			Exports []struct{ Format, Status, CaptionLanguage, TranslatedFrom string }
		}
	}
	e.get("/assets/"+id+"/clips", &list)
	if ex := list.Clips[0].Exports; list.TranscriptLanguage != "pt" || len(list.Translations) != 0 ||
		len(ex) != 1 || ex[0].Status != "pending" || ex[0].CaptionLanguage != "en" {
		t.Fatalf("while translating: %+v", list)
	}
	if code := e.post(exportPath, `{"format": "original"}`, nil); code != http.StatusConflict {
		t.Fatalf("another export while translating: %d, want 409", code)
	}

	// The workers finish: a translation, its subtitles and the clip.
	e.store.FinishJob(ctx, e.queued()[0].JobID, nil)
	e.store.FinishJob(ctx, job.ID, nil)
	e.store.SaveTranslation(ctx, domain.Translation{ID: domain.NewID(), AssetID: id, JobID: e.queued()[0].JobID, Language: "en", SourceLanguage: "pt", Model: "m"})
	for _, sub := range []struct{ key, meta string }{
		{storage.SubtitlesKey(id, "pt"), `{"language":"pt"}`},
		{storage.SubtitlesKey(id, "en"), `{"language":"en","translatedFrom":"pt"}`},
	} {
		e.store.CreateArtifact(ctx, domain.Artifact{ID: domain.NewID(), AssetID: id, JobID: transcribe.ID, Type: domain.ArtifactSubtitles,
			StorageKey: sub.key, MetadataJSON: []byte(sub.meta)})
	}
	e.store.CreateArtifact(ctx, domain.Artifact{ID: domain.NewID(), AssetID: id, JobID: job.ID, Type: domain.ArtifactClip,
		StorageKey:   storage.ClipKey(id, clipID, "vertical"),
		MetadataJSON: []byte(`{"clipId":"` + clipID + `","format":"vertical","captions":true,"captionStyle":"karaoke","language":"en","translatedFrom":"pt","start":12,"end":47.5}`)})
	e.get("/assets/"+id+"/clips", &list)
	if ex := list.Clips[0].Exports; strings.Join(list.Translations, ",") != "en" || ex[0].CaptionLanguage != "en" || ex[0].TranslatedFrom != "pt" {
		t.Fatalf("when done: %+v", list)
	}
	rec = httptest.NewRecorder()
	e.handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/clips/"+clipID+"/download?format=vertical", nil))
	if loc := rec.Header().Get("Location"); rec.Code != http.StatusFound || !strings.Contains(loc, "aula-clip-1-vertical-en.mp4") {
		t.Fatalf("download: %d %s", rec.Code, loc)
	}
	// The player gets the original subtitles first, then the translation.
	var detail struct {
		Subtitles []struct{ Language, TranslatedFrom string }
	}
	e.get("/assets/"+id, &detail)
	if len(detail.Subtitles) != 2 || detail.Subtitles[0].Language != "pt" || detail.Subtitles[0].TranslatedFrom != "" ||
		detail.Subtitles[1].Language != "en" || detail.Subtitles[1].TranslatedFrom != "pt" {
		t.Fatalf("subtitles = %+v", detail.Subtitles)
	}

	// The translation exists: the export goes straight to the media worker.
	e.markQueue()
	if code := e.post(exportPath, `{"format": "original", "captionLanguage": "en"}`, &job); code != http.StatusAccepted {
		t.Fatalf("second export in English: %d", code)
	}
	in, _ = jobcontracts.Decode[jobcontracts.ExportClipInput](e.queued()[0])
	if len(e.queued()) != 1 || e.queued()[0].Type != jobcontracts.JobTypeExportClip || in.CaptionLanguage != "en" {
		t.Fatalf("enqueued %+v, caption language %q", e.queued(), in.CaptionLanguage)
	}
	e.store.FinishJob(ctx, job.ID, nil)
	// Without captions, the language does not matter.
	e.markQueue()
	e.post(exportPath, `{"format": "original", "captions": false, "captionLanguage": "es"}`, &job)
	in, _ = jobcontracts.Decode[jobcontracts.ExportClipInput](e.queued()[0])
	if len(e.queued()) != 1 || e.queued()[0].Type != jobcontracts.JobTypeExportClip || in.CaptionLanguage != "" {
		t.Fatalf("without captions: enqueued %+v, caption language %q", e.queued(), in.CaptionLanguage)
	}
	e.store.FinishJob(ctx, job.ID, nil)

	// A new transcript: the translation and its subtitles are gone.
	e.store.SaveTranscript(ctx, domain.Transcript{ID: domain.NewID(), AssetID: id, JobID: transcribe.ID, Language: "pt", Text: "oi de novo", Model: "base"})
	e.get("/assets/"+id, &detail)
	e.get("/assets/"+id+"/clips", &list)
	if len(detail.Subtitles) != 1 || detail.Subtitles[0].Language != "pt" || len(list.Translations) != 0 {
		t.Fatalf("after a new transcript: subtitles %+v, translations %v", detail.Subtitles, list.Translations)
	}
}

func TestEditClip(t *testing.T) {
	e := newEnv(t, 0)
	rec := e.upload("talk.mp4", fakeMP4(1024))
	var created struct{ AssetID string }
	json.Unmarshal(rec.Body.Bytes(), &created)
	e.cleanupAsset(created.AssetID)
	id := created.AssetID
	ctx := context.Background()

	clipID := domain.NewID()
	suggest := e.jobOfType(id, jobcontracts.JobTypeSuggestClips)
	if err := e.store.ReplaceClips(ctx, id, []domain.Clip{
		{ID: clipID, JobID: suggest.ID, Start: 12, End: 47.5, Title: "Best", Score: 9, Rank: 1, Model: "m"},
	}); err != nil {
		t.Fatal(err)
	}
	e.store.SaveTechnicalMetadata(ctx, id, []byte(`{"summary":{"durationSeconds":120}}`))
	e.store.SetFaceTrack(ctx, clipID, []byte(`{"coverage":1,"points":[],"width":1280,"height":720}`))
	path := "/assets/" + id + "/clips/" + clipID

	if code := e.send(http.MethodPatch, path, `{"title": "New"}`, nil); code != http.StatusConflict {
		t.Fatalf("edit while the pipeline runs: %d, want 409", code)
	}
	jobs, _ := e.store.ListJobs(ctx, id)
	for _, j := range jobs {
		e.store.FinishJob(ctx, j.ID, nil)
	}
	// An export of the clip as suggested.
	export := domain.Job{ID: domain.NewID(), AssetID: id, Type: jobcontracts.JobTypeExportClip, Status: domain.JobPending, CreatedAt: time.Now(),
		InputJSON: []byte(`{"clip_id":"` + clipID + `","format":"vertical"}`)}
	e.store.CreateJobIfIdle(ctx, export, "")
	e.store.FinishJob(ctx, export.ID, nil)
	e.store.CreateArtifact(ctx, domain.Artifact{ID: domain.NewID(), AssetID: id, JobID: export.ID, Type: domain.ArtifactClip,
		StorageKey:   storage.ClipKey(id, clipID, "vertical"),
		MetadataJSON: []byte(`{"clipId":"` + clipID + `","format":"vertical","width":1080,"height":1920,"sizeBytes":10,"start":12,"end":47.5}`)})

	for _, c := range []struct{ body, why string }{
		{`{}`, "nothing to change"},
		{`{"start": "soon"}`, "not a number"},
		{`{"rank": 1}`, "unknown field"},
		{`{"start": 50}`, "start after the end"},
		{`{"start": -1}`, "before the video"},
		{`{"end": 13}`, "shorter than 3 s"},
		{`{"start": 0, "end": 200}`, "longer than 180 s and the video"},
		{`{"end": 121}`, "after the end of the video"},
		{`{"title": "   "}`, "empty title"},
		{`{"title": "` + strings.Repeat("a", 121) + `"}`, "title too long"},
	} {
		if code := e.send(http.MethodPatch, path, c.body, nil); code != http.StatusBadRequest {
			t.Errorf("%s (%s): %d, want 400", c.body, c.why, code)
		}
	}
	if code := e.send(http.MethodPatch, "/assets/"+id+"/clips/"+domain.NewID(), `{"title": "x"}`, nil); code != http.StatusNotFound {
		t.Fatalf("unknown clip: %d", code)
	}

	// Only the title: the face track stays and nothing is queued.
	e.markQueue()
	var clip struct {
		Title        string
		Start, End   float64
		EditedAt     *time.Time
		FaceCoverage *float64
		Exports      []struct{ Outdated bool }
	}
	if code := e.send(http.MethodPatch, path, `{"title": "  The  hook\n"}`, &clip); code != http.StatusOK {
		t.Fatalf("title edit: %d", code)
	}
	if clip.Title != "The hook" || clip.EditedAt == nil || clip.FaceCoverage == nil || len(e.queued()) != 0 || clip.Exports[0].Outdated {
		t.Fatalf("after the title edit: %+v, enqueued %d", clip, len(e.queued()))
	}

	// New times: the face track is cleared, this clip is tracked again, and the export is outdated.
	if code := e.send(http.MethodPatch, path, `{"start": 10.25, "end": 40}`, &clip); code != http.StatusOK {
		t.Fatalf("times edit: %d", code)
	}
	if clip.Start != 10.25 || clip.End != 40 || clip.FaceCoverage != nil || !clip.Exports[0].Outdated {
		t.Fatalf("after the times edit: %+v", clip)
	}
	if len(e.queued()) != 1 || e.queued()[0].Type != jobcontracts.JobTypeTrackFaces || e.queued()[0].Stream() != jobcontracts.StreamAIJobs {
		t.Fatalf("enqueued = %+v, want one track-faces job", e.queued())
	}
	in, _ := jobcontracts.Decode[jobcontracts.TrackFacesInput](e.queued()[0])
	if in.AssetID != id || in.ClipID != clipID || in.StorageKey != storage.SourceKey(id) {
		t.Fatalf("track-faces input = %+v", in)
	}
	// While it runs, another edit waits.
	if code := e.send(http.MethodPatch, path, `{"title": "Again"}`, nil); code != http.StatusConflict {
		t.Fatalf("edit while tracking: %d, want 409", code)
	}
}

func TestDeleteClipAndAsset(t *testing.T) {
	e := newEnv(t, 0)
	rec := e.upload("to-delete.mp4", fakeMP4(1024))
	var created struct{ AssetID string }
	json.Unmarshal(rec.Body.Bytes(), &created)
	e.cleanupAsset(created.AssetID)
	id := created.AssetID
	ctx := context.Background()

	suggest := e.jobOfType(id, jobcontracts.JobTypeSuggestClips)
	gone, kept := domain.NewID(), domain.NewID()
	e.store.ReplaceClips(ctx, id, []domain.Clip{
		{ID: gone, JobID: suggest.ID, Start: 0, End: 20, Title: "Gone", Score: 6, Rank: 1, Model: "m"},
		{ID: kept, JobID: suggest.ID, Start: 30, End: 50, Title: "Kept", Score: 5, Rank: 2, Model: "m"},
	})
	for _, k := range []string{storage.ClipKey(id, gone, "vertical"), storage.ClipKey(id, kept, "vertical"), storage.ThumbnailKey(id)} {
		if err := e.storage.Upload(ctx, k, strings.NewReader("x"), "video/mp4"); err != nil {
			t.Fatal(err)
		}
	}

	// While the pipeline runs, nothing can be deleted.
	if code := e.send(http.MethodDelete, "/assets/"+id+"/clips/"+gone, "", nil); code != http.StatusConflict {
		t.Fatalf("delete a clip while busy: %d, want 409", code)
	}
	if code := e.send(http.MethodDelete, "/assets/"+id, "", nil); code != http.StatusConflict {
		t.Fatalf("delete the video while busy: %d, want 409", code)
	}
	jobs, _ := e.store.ListJobs(ctx, id)
	for _, j := range jobs {
		e.store.FinishJob(ctx, j.ID, nil)
	}

	// One clip: its row and files go, the other clip stays.
	if code := e.send(http.MethodDelete, "/assets/"+id+"/clips/"+gone, "", nil); code != http.StatusNoContent {
		t.Fatalf("delete a clip: %d", code)
	}
	var list struct{ Clips []struct{ ID string } }
	e.get("/assets/"+id+"/clips", &list)
	if len(list.Clips) != 1 || list.Clips[0].ID != kept {
		t.Fatalf("clips after deleting one = %+v", list.Clips)
	}
	if ok, _ := e.storage.Exists(ctx, storage.ClipKey(id, gone, "vertical")); ok {
		t.Fatal("the deleted clip's file is still stored")
	}
	if ok, _ := e.storage.Exists(ctx, storage.ClipKey(id, kept, "vertical")); !ok {
		t.Fatal("the other clip's file was removed")
	}
	for _, path := range []string{"/assets/" + id + "/clips/" + gone, "/assets/" + id + "/clips/not-a-uuid", "/assets/" + domain.NewID() + "/clips/" + kept} {
		if code := e.send(http.MethodDelete, path, "", nil); code != http.StatusNotFound {
			t.Errorf("DELETE %s: %d, want 404", path, code)
		}
	}

	// The video: everything recorded and stored goes.
	if code := e.send(http.MethodDelete, "/assets/"+id, "", nil); code != http.StatusNoContent {
		t.Fatalf("delete the video: %d", code)
	}
	if code := e.get("/assets/"+id, nil); code != http.StatusNotFound {
		t.Fatalf("GET after deleting: %d, want 404", code)
	}
	for _, k := range []string{storage.SourceKey(id), storage.ThumbnailKey(id), storage.ClipKey(id, kept, "vertical")} {
		if ok, _ := e.storage.Exists(ctx, k); ok {
			t.Errorf("%s is still stored", k)
		}
	}
	if code := e.send(http.MethodDelete, "/assets/"+id, "", nil); code != http.StatusNotFound {
		t.Fatalf("delete twice: %d, want 404", code)
	}
}

// uploadVignette posts a vignette with an optional name field before the file.
func (e *env) uploadVignette(name, filename string, content []byte) *httptest.ResponseRecorder {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	if name != "" {
		mw.WriteField("name", name)
	}
	fw, _ := mw.CreateFormFile("file", filename)
	fw.Write(content)
	mw.Close()
	req := httptest.NewRequest(http.MethodPost, "/vignettes/upload", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	return rec
}

// The vignette library, presets, and an export with a preset (docs/adr/0030).
func TestVignettesAndPresets(t *testing.T) {
	e := newEnv(t, 0)
	ctx := context.Background()

	if rec := e.uploadVignette("", "logo.mov", fakeMP4(64)); rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("a .mov: %d", rec.Code)
	}
	if rec := e.uploadVignette("", "logo.mp4", []byte("not a video at all")); rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("not an MP4: %d", rec.Code)
	}
	var intro, outro struct {
		ID, Name, Filename string
		SizeBytes          int64
	}
	rec := e.uploadVignette("  Logo   opening ", "logo.mp4", fakeMP4(2048))
	json.Unmarshal(rec.Body.Bytes(), &intro)
	if rec.Code != http.StatusCreated || intro.Name != "Logo opening" || intro.Filename != "logo.mp4" || intro.SizeBytes != 2048 {
		t.Fatalf("upload: %d %s", rec.Code, rec.Body)
	}
	rec = e.uploadVignette("", "Thanks for watching.mp4", fakeMP4(1024))
	json.Unmarshal(rec.Body.Bytes(), &outro)
	if rec.Code != http.StatusCreated || outro.Name != "Thanks for watching" {
		t.Fatalf("upload without a name: %d %s", rec.Code, rec.Body)
	}
	for _, v := range []string{intro.ID, outro.ID} {
		id := v
		t.Cleanup(func() {
			e.store.DeleteVignette(ctx, id)
			e.storage.Delete(ctx, storage.VignetteKey(id))
		})
	}
	if ok, _ := e.storage.Exists(ctx, storage.VignetteKey(intro.ID)); !ok {
		t.Fatal("the vignette was not stored")
	}
	rec = httptest.NewRecorder()
	e.handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/vignettes/"+intro.ID+"/file", nil))
	if loc := rec.Header().Get("Location"); rec.Code != http.StatusFound || !strings.Contains(loc, "X-Amz-Signature") || !strings.Contains(loc, "library/vignettes/") {
		t.Fatalf("file: %d %s", rec.Code, loc)
	}

	// Presets.
	name := "Channel " + domain.NewID()[:8]
	for body, want := range map[string]int{
		`{"name": ""}`:                                               http.StatusBadRequest,
		`{"name": "x", "captionStyle": "comic"}`:                     http.StatusBadRequest,
		`{"name": "x", "captionLanguage": "ja"}`:                     http.StatusBadRequest,
		`{"name": "x", "introVerticalId": "` + domain.NewID() + `"}`: http.StatusBadRequest,
		`not json`: http.StatusBadRequest,
	} {
		if code := e.post("/presets", body, nil); code != want {
			t.Errorf("POST /presets %s: %d, want %d", body, code, want)
		}
	}
	var preset struct {
		ID, Name, CaptionStyle, CaptionPosition, CaptionColor, CaptionLanguage string
		Captions                                                               bool
		CaptionCaps                                                            *bool
		IntroVerticalID, IntroHorizontalID, OutroHorizontalID                  *string
	}
	body := `{"name": "` + name + `", "captionStyle": "box", "captionColor": "pink", "captionCaps": true, "captionLanguage": "en", "introVerticalId": "` + intro.ID + `"}`
	if code := e.post("/presets", body, &preset); code != http.StatusCreated || preset.CaptionStyle != "box" || preset.CaptionPosition != "bottom" ||
		!preset.Captions || preset.CaptionCaps == nil || !*preset.CaptionCaps || preset.IntroVerticalID == nil || *preset.IntroVerticalID != intro.ID || preset.IntroHorizontalID != nil {
		t.Fatalf("create: %d %+v", code, preset)
	}
	t.Cleanup(func() { e.store.DeletePreset(ctx, preset.ID) })
	if code := e.post("/presets", `{"name": "`+strings.ToLower(name)+`"}`, nil); code != http.StatusConflict {
		t.Fatalf("the same name in lower case: %d, want 409", code)
	}
	var vignettes struct {
		Vignettes []struct {
			ID     string
			UsedBy []string
		}
	}
	e.get("/vignettes", &vignettes)
	used := map[string][]string{}
	for _, v := range vignettes.Vignettes {
		used[v.ID] = v.UsedBy
	}
	if strings.Join(used[intro.ID], ",") != name || used[outro.ID] == nil || len(used[outro.ID]) != 0 {
		t.Fatalf("usedBy = %v", used)
	}
	if code := e.send(http.MethodDelete, "/vignettes/"+intro.ID, "", nil); code != http.StatusConflict {
		t.Fatalf("delete a vignette in use: %d, want 409", code)
	}

	// An export with the preset: its vignettes and the caption choices the body leaves out.
	asset := e.upload("talk.mp4", fakeMP4(1024))
	var created struct{ AssetID string }
	json.Unmarshal(asset.Body.Bytes(), &created)
	e.cleanupAsset(created.AssetID)
	id := created.AssetID
	clipID := domain.NewID()
	e.store.ReplaceClips(ctx, id, []domain.Clip{{ID: clipID, JobID: e.jobOfType(id, jobcontracts.JobTypeSuggestClips).ID, Start: 0, End: 20, Title: "A", Score: 8, Rank: 1, Model: "m"}})
	jobs, _ := e.store.ListJobs(ctx, id)
	for _, j := range jobs {
		e.store.FinishJob(ctx, j.ID, nil)
	}
	e.store.SaveTranscript(ctx, domain.Transcript{ID: domain.NewID(), AssetID: id, JobID: jobs[0].ID, Language: "en", Text: "hi", Model: "m"})
	exportPath := "/assets/" + id + "/clips/" + clipID + "/exports"
	if code := e.post(exportPath, `{"format": "vertical", "presetId": "`+domain.NewID()+`"}`, nil); code != http.StatusBadRequest {
		t.Fatalf("an unknown preset: %d", code)
	}
	var job struct{ ID string }
	e.markQueue()
	if code := e.post(exportPath, `{"format": "vertical", "presetId": "`+preset.ID+`", "captionColor": "green"}`, &job); code != http.StatusAccepted {
		t.Fatalf("export with the preset: %d", code)
	}
	in, _ := jobcontracts.Decode[jobcontracts.ExportClipInput](e.queued()[0])
	if in.Preset != name || in.Intro == nil || in.Intro.Vertical != storage.VignetteKey(intro.ID) || in.Intro.Horizontal != "" || in.Outro != nil ||
		in.CaptionStyle != "box" || in.CaptionColor != "green" || in.CaptionCaps == nil || !*in.CaptionCaps || in.CaptionPosition != "" ||
		in.CaptionLanguage != "" { // the preset's English is the transcript's own
		t.Fatalf("queued %+v (intro %+v)", in, in.Intro)
	}
	var list struct {
		Clips []struct {
			Exports []struct{ Format, Preset string }
		}
	}
	e.get("/assets/"+id+"/clips", &list)
	if ex := list.Clips[0].Exports; len(ex) != 1 || ex[0].Preset != name {
		t.Fatalf("exports = %+v", ex)
	}
	e.store.FinishJob(ctx, job.ID, nil)

	// Replacing the preset; then the vignette is free to delete.
	var updated struct {
		Name            string
		Captions        bool
		IntroVerticalID *string
		OutroVerticalID *string
	}
	if code := e.send(http.MethodPut, "/presets/"+preset.ID, `{"name": "`+name+` v2", "captions": false, "outroVerticalId": "`+outro.ID+`"}`, &updated); code != 200 ||
		updated.Name != name+" v2" || updated.Captions || updated.IntroVerticalID != nil || updated.OutroVerticalID == nil {
		t.Fatalf("update: %d %+v", code, updated)
	}
	e.markQueue()
	e.post(exportPath, `{"format": "original", "presetId": "`+preset.ID+`"}`, &job)
	in, _ = jobcontracts.Decode[jobcontracts.ExportClipInput](e.queued()[0])
	if in.Captions || in.Intro != nil || in.Outro == nil || in.Outro.Vertical != storage.VignetteKey(outro.ID) {
		t.Fatalf("queued with the new preset: %+v", in)
	}
	e.store.FinishJob(ctx, job.ID, nil)
	if code := e.send(http.MethodDelete, "/vignettes/"+intro.ID, "", nil); code != http.StatusNoContent {
		t.Fatalf("delete a free vignette: %d", code)
	}
	if ok, _ := e.storage.Exists(ctx, storage.VignetteKey(intro.ID)); ok {
		t.Fatal("the vignette file is still stored")
	}
	if code := e.send(http.MethodDelete, "/presets/"+preset.ID, "", nil); code != http.StatusNoContent {
		t.Fatalf("delete the preset: %d", code)
	}
	if code := e.get("/presets/"+preset.ID, nil); code != http.StatusNotFound {
		t.Fatalf("get a deleted preset: %d", code)
	}
}

// encodeImage makes a solid image of a size as PNG or JPEG.
func encodeImage(t *testing.T, w, h int, asJPEG bool) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = 0xff
	}
	var b bytes.Buffer
	var err error
	if asJPEG {
		err = jpeg.Encode(&b, img, nil)
	} else {
		err = png.Encode(&b, img)
	}
	if err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func (e *env) uploadWatermark(name, filename string, content []byte) *httptest.ResponseRecorder {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	if name != "" {
		mw.WriteField("name", name)
	}
	fw, _ := mw.CreateFormFile("file", filename)
	fw.Write(content)
	mw.Close()
	req := httptest.NewRequest(http.MethodPost, "/watermarks/upload", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	return rec
}

// Watermark images, a preset with one, and an export with it (docs/adr/0031).
func TestWatermarksAndPresets(t *testing.T) {
	e := newEnv(t, 0)
	ctx := context.Background()
	for name, tc := range map[string]struct {
		file    string
		content []byte
		want    int
	}{
		"text":      {"logo.png", []byte("hello"), http.StatusUnsupportedMediaType},
		"too small": {"dot.png", encodeImage(t, 4, 4, false), http.StatusBadRequest},
		"too wide":  {"wide.png", encodeImage(t, 4100, 10, false), http.StatusBadRequest},
	} {
		if rec := e.uploadWatermark("", tc.file, tc.content); rec.Code != tc.want {
			t.Errorf("%s: %d %s, want %d", name, rec.Code, rec.Body, tc.want)
		}
	}
	var logo, photo struct {
		ID, Name      string
		Width, Height int
	}
	rec := e.uploadWatermark("Channel logo", "logo.png", encodeImage(t, 120, 60, false))
	json.Unmarshal(rec.Body.Bytes(), &logo)
	if rec.Code != http.StatusCreated || logo.Name != "Channel logo" || logo.Width != 120 || logo.Height != 60 {
		t.Fatalf("upload a PNG: %d %s", rec.Code, rec.Body)
	}
	rec = e.uploadWatermark("", "badge.jpeg", encodeImage(t, 64, 64, true))
	json.Unmarshal(rec.Body.Bytes(), &photo)
	if rec.Code != http.StatusCreated || photo.Name != "badge" {
		t.Fatalf("upload a JPEG: %d %s", rec.Code, rec.Body)
	}
	for _, img := range []struct{ id, ext string }{{logo.ID, ".png"}, {photo.ID, ".jpg"}} {
		img := img
		t.Cleanup(func() {
			e.store.DeleteWatermark(ctx, img.id)
			e.storage.Delete(ctx, storage.WatermarkKey(img.id, img.ext))
		})
	}
	if ok, _ := e.storage.Exists(ctx, storage.WatermarkKey(photo.ID, ".jpg")); !ok {
		t.Fatal("the JPEG was not stored as .jpg")
	}
	rec = httptest.NewRecorder()
	e.handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/watermarks/"+logo.ID+"/file", nil))
	if loc := rec.Header().Get("Location"); rec.Code != http.StatusFound || !strings.Contains(loc, "library/watermarks/") {
		t.Fatalf("file: %d %s", rec.Code, loc)
	}

	name := "Marked " + domain.NewID()[:8]
	for body, want := range map[string]int{
		`{"name": "x", "watermarkId": "` + domain.NewID() + `"}`:                         http.StatusBadRequest,
		`{"name": "x", "watermarkId": "` + logo.ID + `", "watermarkPosition": "center"}`: http.StatusBadRequest,
		`{"name": "x", "watermarkId": "` + logo.ID + `", "watermarkSize": 60}`:           http.StatusBadRequest,
		`{"name": "x", "watermarkId": "` + logo.ID + `", "watermarkOpacity": 0}`:         http.StatusBadRequest,
	} {
		if code := e.post("/presets", body, nil); code != want {
			t.Errorf("POST /presets %s: %d, want %d", body, code, want)
		}
	}
	var preset struct {
		ID, WatermarkPosition           string
		WatermarkID                     *string
		WatermarkSize, WatermarkOpacity int
	}
	if code := e.post("/presets", `{"name": "`+name+`", "watermarkId": "`+logo.ID+`"}`, &preset); code != http.StatusCreated ||
		preset.WatermarkID == nil || *preset.WatermarkID != logo.ID || preset.WatermarkPosition != "top-right" || preset.WatermarkSize != 15 || preset.WatermarkOpacity != 80 {
		t.Fatalf("create with the defaults: %d %+v", code, preset)
	}
	t.Cleanup(func() { e.store.DeletePreset(ctx, preset.ID) })
	if code := e.send(http.MethodPut, "/presets/"+preset.ID, `{"name": "`+name+`", "watermarkId": "`+logo.ID+`", "watermarkPosition": "bottom-left", "watermarkSize": 25, "watermarkOpacity": 60}`, &preset); code != 200 ||
		preset.WatermarkPosition != "bottom-left" || preset.WatermarkSize != 25 || preset.WatermarkOpacity != 60 {
		t.Fatalf("update: %d %+v", code, preset)
	}
	var images struct {
		Watermarks []struct {
			ID     string
			UsedBy []string
		}
	}
	e.get("/watermarks", &images)
	for _, img := range images.Watermarks {
		if img.ID == logo.ID && strings.Join(img.UsedBy, ",") != name {
			t.Fatalf("usedBy = %v", img.UsedBy)
		}
	}
	if code := e.send(http.MethodDelete, "/watermarks/"+logo.ID, "", nil); code != http.StatusConflict {
		t.Fatalf("delete an image in use: %d, want 409", code)
	}

	// An export with the preset lays the image.
	upload := e.upload("talk.mp4", fakeMP4(1024))
	var created struct{ AssetID string }
	json.Unmarshal(upload.Body.Bytes(), &created)
	e.cleanupAsset(created.AssetID)
	id, clipID := created.AssetID, domain.NewID()
	e.store.ReplaceClips(ctx, id, []domain.Clip{{ID: clipID, JobID: e.jobOfType(id, jobcontracts.JobTypeSuggestClips).ID, Start: 0, End: 20, Title: "A", Score: 8, Rank: 1, Model: "m"}})
	jobs, _ := e.store.ListJobs(ctx, id)
	for _, j := range jobs {
		e.store.FinishJob(ctx, j.ID, nil)
	}
	e.markQueue()
	if code := e.post("/assets/"+id+"/clips/"+clipID+"/exports", `{"format": "vertical", "captions": false, "presetId": "`+preset.ID+`"}`, nil); code != http.StatusAccepted {
		t.Fatalf("export: %d", code)
	}
	in, _ := jobcontracts.Decode[jobcontracts.ExportClipInput](e.queued()[0])
	if in.Watermark == nil || in.Watermark.Key != storage.WatermarkKey(logo.ID, ".png") || in.Watermark.Position != "bottom-left" ||
		in.Watermark.Size != 25 || in.Watermark.Opacity != 60 {
		t.Fatalf("queued watermark %+v", in.Watermark)
	}
	if code := e.send(http.MethodDelete, "/watermarks/"+photo.ID, "", nil); code != http.StatusNoContent {
		t.Fatalf("delete a free image: %d", code)
	}
}

// What the language model used, per video and in total (docs/adr/0032).
func TestAIUsage(t *testing.T) {
	e := newEnv(t, 0)
	rec := e.upload("talk.mp4", fakeMP4(1024))
	var created struct{ AssetID string }
	json.Unmarshal(rec.Body.Bytes(), &created)
	e.cleanupAsset(created.AssetID)
	id := created.AssetID
	ctx := context.Background()

	var detail struct {
		AIUsage struct {
			Calls                          int
			PromptTokens, CompletionTokens int64
			CostUSD                        float64
			UnpricedCalls                  int
			ByAction                       []struct {
				Key   string
				Calls int
			}
		}
	}
	e.get("/assets/"+id, &detail)
	if detail.AIUsage.Calls != 0 || detail.AIUsage.ByAction == nil {
		t.Fatalf("before any call: %+v", detail.AIUsage)
	}
	cost := 0.00035
	analyze := e.jobOfType(id, jobcontracts.JobTypeAnalyzeTranscript)
	var ids []string
	for _, c := range []struct {
		jobType string
		cost    *float64
	}{{"analyze-transcript", &cost}, {"suggest-clips", &cost}, {"suggest-clips", nil}} {
		rowID := domain.NewID()
		ids = append(ids, rowID)
		if err := e.store.AddUsage(ctx, rowID, id, analyze.ID, c.jobType, "claude-haiku-5-5", 1000, 500, c.cost, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		for _, rowID := range ids {
			e.db.Exec(context.Background(), `DELETE FROM llm_usage WHERE id = $1`, rowID)
		}
	})
	e.get("/assets/"+id, &detail)
	u := detail.AIUsage
	if u.Calls != 3 || u.PromptTokens != 3000 || u.CompletionTokens != 1500 || math.Abs(u.CostUSD-0.0007) > 1e-9 || u.UnpricedCalls != 1 ||
		len(u.ByAction) != 2 || u.ByAction[1].Key != "suggest-clips" || u.ByAction[1].Calls != 2 {
		t.Fatalf("video usage = %+v", u)
	}

	var sum struct {
		Days  int
		Since *time.Time
		Total struct{ Calls int }
		ByDay []struct {
			Key   string
			Calls int
		}
		ByVideo []struct {
			Key, Label   string
			PromptTokens int64
		}
	}
	if code := e.get("/usage?days=1", &sum); code != 200 || sum.Days != 1 || sum.Since == nil || sum.Total.Calls < 3 || len(sum.ByDay) == 0 {
		t.Fatalf("GET /usage: %d %+v", code, sum)
	}
	found := false
	for _, v := range sum.ByVideo {
		if v.Key == id && v.Label == "talk.mp4" && v.PromptTokens == 3000 {
			found = true
		}
	}
	if !found {
		t.Fatalf("the video is missing from byVideo: %+v", sum.ByVideo)
	}
	if code := e.get("/usage?days=0", &sum); code != 200 || sum.Since != nil {
		t.Fatalf("everything: %d since %v", code, sum.Since)
	}
	if code := e.get("/usage?days=5", nil); code != http.StatusBadRequest {
		t.Fatalf("days=5: %d, want 400", code)
	}

	// Deleting the video keeps its usage in the totals, without the video.
	jobs, _ := e.store.ListJobs(ctx, id)
	for _, j := range jobs {
		e.store.FinishJob(ctx, j.ID, nil)
	}
	if code := e.send(http.MethodDelete, "/assets/"+id, "", nil); code != http.StatusNoContent {
		t.Fatalf("delete: %d", code)
	}
	e.get("/usage?days=1", &sum)
	for _, v := range sum.ByVideo {
		if v.Key == id {
			t.Fatal("a deleted video still listed by its ID")
		}
	}
}
