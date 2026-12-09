package app

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"ultramedia/media-core/domain"
	"ultramedia/media-core/storage"

	jobcontracts "ultramedia/job-contracts"
)

// Listening (docs/adr/0045): sound files, texts and catalog entries.

func (f *fakeWriter) CompleteUploadWith(ctx context.Context, src domain.Source, jobs []domain.Job, entry *domain.CatalogEntry, script *domain.Script) error {
	f.entry, f.script = entry, script
	return f.CompleteUpload(ctx, src, jobs)
}
func (f *fakeWriter) SaveCatalogEntry(_ context.Context, e domain.CatalogEntry) error {
	f.entry = &e
	return nil
}
func (f *fakeWriter) DeleteCatalogEntry(_ context.Context, id string) error {
	if f.entry == nil || f.entry.AssetID != id {
		return domain.ErrNotFound
	}
	f.entry = nil
	return nil
}

func types(jobs []domain.Job) []string {
	var out []string
	for _, j := range jobs {
		out = append(out, j.Type)
	}
	return out
}

func TestUploadASoundFileStartsTheAudioPipeline(t *testing.T) {
	for name, body := range map[string][]byte{
		"episode.mp3": []byte("ID3\x04\x00\x00\x00\x00\x00\x00rest-of-the-file"),
		"episode.MP3": []byte("\xff\xfb\x90\x64\x00\x00\x00\x00\x00\x00\x00\x00frames"),
		"episode.m4a": mp4,
		"episode.wav": []byte("RIFF\x24\x00\x00\x00WAVEfmt "),
	} {
		f, files := newWriter(), newFiles()
		id, err := uploader(f, files).Run(context.Background(), UploadRequest{Filename: name, Body: strings.NewReader(string(body))})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		ext := strings.ToLower(name[strings.LastIndex(name, "."):])
		if f.assets[id].Kind != jobcontracts.KindAudio || f.source.StorageKey != storage.SourceAudioKey(id, ext) {
			t.Fatalf("%s: asset %+v, source %+v", name, f.assets[id], f.source)
		}
		if got := types(f.completed); !slices.Equal(got, jobcontracts.Pipelines[jobcontracts.KindAudio]) {
			t.Fatalf("%s: jobs %v", name, got)
		}
		var pkg jobcontracts.PackageAudioInput
		json.Unmarshal(f.completed[2].InputJSON, &pkg)
		if pkg.InputKey != f.source.StorageKey || pkg.OutputKey != storage.ListenKey(id) || pkg.AudioKey != "" {
			t.Fatalf("%s: package-audio input %+v", name, pkg)
		}
	}
}

func TestUploadRejectsASoundFileThatIsNot(t *testing.T) {
	_, err := uploader(newWriter(), newFiles()).Run(context.Background(),
		UploadRequest{Filename: "episode.mp3", Body: strings.NewReader("<html>not a sound</html>")})
	if kindOf(err) != Unsupported || !strings.Contains(err.Error(), "MP3") {
		t.Fatalf("err = %v", err)
	}
	_, err = uploader(newWriter(), newFiles()).Run(context.Background(), UploadRequest{Filename: "doc.pdf", Body: strings.NewReader("%PDF-1.7 ...")})
	if kindOf(err) != Unsupported {
		t.Fatalf("err = %v", err)
	}
}

func texter(f *fakeWriter, files *fakeFiles) CreateText {
	return CreateText{Writer: f, Files: files, clock: fixedClock()}
}

func TestCreateTextStoresItAndStartsTheTextPipeline(t *testing.T) {
	f, files := newWriter(), newFiles()
	req := TextRequest{
		CatalogRequest: CatalogRequest{Title: "  O   Alienista ", Author: "Machado de Assis", Category: "Clássicos"},
		Text:           "CAPÍTULO I\r\n\r\nAs crônicas da vila de Itaguaí...",
		Voice:          "pt-BR-Chirp3-HD-Charon",
	}
	id, err := texter(f, files).Run(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	a := f.assets[id]
	if a.Kind != jobcontracts.KindText || a.Filename != "O Alienista.txt" {
		t.Fatalf("asset %+v", a)
	}
	key := storage.SourceTextKey(id)
	if string(files.files[key]) != "CAPÍTULO I\n\nAs crônicas da vila de Itaguaí..." || f.source.StorageKey != key || f.source.MimeType != "text/plain" {
		t.Fatalf("stored %q at %+v", files.files[key], f.source)
	}
	if got := types(f.completed); !slices.Equal(got, jobcontracts.Pipelines[jobcontracts.KindText]) || f.queued[0].Type != jobcontracts.JobTypeWriteScript {
		t.Fatalf("jobs %v", got)
	}
	var pkg jobcontracts.PackageAudioInput
	json.Unmarshal(f.completed[2].InputJSON, &pkg)
	if pkg.InputKey != storage.NarrationKey(id) || pkg.AudioKey != storage.AudioKey(id) {
		t.Fatalf("package-audio input %+v", pkg)
	}
	if f.entry == nil || f.entry.Title != "O Alienista" || f.entry.Format != domain.FormatMicrobook {
		t.Fatalf("entry %+v", f.entry)
	}
	if s := f.script; s == nil || s.Mode != jobcontracts.ScriptSummary || s.Minutes != 12 || s.Language != "pt" || s.Voice != req.Voice {
		t.Fatalf("script %+v", s)
	}

	// Read in full, it is an audiobook unless said otherwise.
	f = newWriter()
	if _, err := texter(f, newFiles()).Run(context.Background(), TextRequest{CatalogRequest: CatalogRequest{Title: "Livro"}, Text: "Texto.", Mode: "full"}); err != nil {
		t.Fatal(err)
	}
	if f.entry.Format != domain.FormatAudiobook || f.script.Mode != jobcontracts.ScriptFull {
		t.Fatalf("entry %+v, script %+v", f.entry, f.script)
	}
}

func TestCreateTextChecksTheRequest(t *testing.T) {
	ok := TextRequest{CatalogRequest: CatalogRequest{Title: "T"}, Text: "x"}
	cases := map[string]func(r *TextRequest){
		"no text":       func(r *TextRequest) { r.Text = "  " },
		"no title":      func(r *TextRequest) { r.Title = "" },
		"mode":          func(r *TextRequest) { r.Mode = "poem" },
		"minutes":       func(r *TextRequest) { r.Minutes = 90 },
		"language":      func(r *TextRequest) { r.Language = "ja" },
		"voice":         func(r *TextRequest) { r.Voice = "a voice; drop table" },
		"format":        func(r *TextRequest) { r.Format = "radio" },
		"cover":         func(r *TextRequest) { r.CoverURL = "javascript:alert(1)" },
		"long category": func(r *TextRequest) { r.Category = strings.Repeat("x", 200) },
	}
	for name, change := range cases {
		req := ok
		change(&req)
		f := newWriter()
		before := len(f.assets)
		_, err := texter(f, newFiles()).Run(context.Background(), req)
		if kindOf(err) != Invalid {
			t.Errorf("%s: err = %v", name, err)
		}
		if len(f.assets) != before {
			t.Errorf("%s: an asset was left", name)
		}
	}
}

func TestCatalogEntry(t *testing.T) {
	f := newWriter()
	id := domain.NewID()
	f.assets[id] = domain.Asset{ID: id, Kind: jobcontracts.KindAudio}
	uc := SaveCatalogEntry{Assets: f, Catalog: f}
	e, err := uc.Run(context.Background(), id, CatalogRequest{Title: "Episódio 1", CoverURL: "https://imagens.uol.com.br/capa.jpg"})
	if err != nil || e.Format != domain.FormatPodcast || f.entry.Title != "Episódio 1" {
		t.Fatalf("entry %+v, %v", e, err)
	}
	if _, err := uc.Run(context.Background(), domain.NewID(), CatalogRequest{Title: "x"}); kindOf(err) != NotFound {
		t.Fatalf("unknown asset: %v", err)
	}
	rm := RemoveCatalogEntry{Catalog: f}
	if err := rm.Run(context.Background(), id); err != nil || f.entry != nil {
		t.Fatalf("remove: %v", err)
	}
	if err := rm.Run(context.Background(), id); kindOf(err) != NotFound {
		t.Fatalf("remove again: %v", err)
	}
}

func TestRerunOnlyTheStepsOfTheKind(t *testing.T) {
	f := newWriter()
	id := domain.NewID()
	f.assets[id] = domain.Asset{ID: id, Kind: jobcontracts.KindText}
	f.sources = map[string]domain.Source{id: {AssetID: id, StorageKey: storage.SourceTextKey(id)}}
	uc := RerunJob{Assets: f, Jobs: f, clock: fixedClock()}
	if _, err := uc.Run(context.Background(), id, jobcontracts.JobTypeTranscodeHLS); kindOf(err) != Invalid {
		t.Fatalf("HLS for a text: %v", err)
	}
	job, err := uc.Run(context.Background(), id, jobcontracts.JobTypeSynthesizeSpeech)
	if err != nil || job.Type != jobcontracts.JobTypeSynthesizeSpeech {
		t.Fatalf("narrate again: %+v, %v", job, err)
	}
	if _, err := uc.Run(context.Background(), id, jobcontracts.JobTypePackageAudio); err != nil {
		t.Fatalf("listening file again: %v", err)
	}
}
