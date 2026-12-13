package httpapi

import (
	"cmp"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"time"

	"ultramedia/api/internal/app"
	"ultramedia/media-core/domain"
	"ultramedia/media-core/store"
)

// Listening (docs/adr/0045): texts to narrate, the catalog entry of any
// asset, and the catalog the listening app reads.

// maxTextBody is the largest POST /texts body: a long book, as JSON.
const maxTextBody = 12 << 20

type listenDTO struct {
	URL             string  `json:"url"`
	DurationSeconds float64 `json:"durationSeconds"`
}

type catalogEntryDTO struct {
	Title       string    `json:"title"`
	Author      string    `json:"author"`
	Category    string    `json:"category"`
	Format      string    `json:"format"`
	Description string    `json:"description"`
	CoverURL    string    `json:"coverUrl"`
	SourceURL   string    `json:"sourceUrl"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func toCatalogEntry(e domain.CatalogEntry) catalogEntryDTO {
	return catalogEntryDTO{Title: e.Title, Author: e.Author, Category: e.Category, Format: e.Format,
		Description: e.Description, CoverURL: e.CoverURL, SourceURL: e.SourceURL, UpdatedAt: e.UpdatedAt}
}

// titleDTO is a title in the catalog.
type titleDTO struct {
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	Format   string `json:"format"`
	Title    string `json:"title"`
	Author   string `json:"author"`
	Category string `json:"category"`
	// Description is the entry's, or else the analysis' summary.
	Description     string    `json:"description"`
	Tags            []string  `json:"tags"`
	CoverURL        *string   `json:"coverUrl"`     // the entry's image, or null
	ThumbnailURL    *string   `json:"thumbnailUrl"` // a video's frame, or null
	SourceURL       *string   `json:"sourceUrl"`    // the page it came from, or null
	AudioURL        string    `json:"audioUrl"`
	DurationSeconds float64   `json:"durationSeconds"`
	Language        string    `json:"language"`
	CreatedAt       time.Time `json:"createdAt"`

	// Curation and listener state (ADR 0049).
	Label          string         `json:"label"` // resumo, audiolivro, conto, podcast...
	Year           int            `json:"year,omitempty"`
	Genre          string         `json:"genre,omitempty"`
	Featured       bool           `json:"featured,omitempty"`
	Cover          *coverDTO      `json:"cover"`
	UOL            *store.UOLLink `json:"uol"`
	Film           *filmDTO       `json:"film"`
	SessionSeconds float64        `json:"sessionSeconds,omitempty"` // the listening plus the film
	Me             *store.Mine    `json:"me,omitempty"`             // with X-Listener
}

type chapterDTO struct {
	Title string  `json:"title"`
	Start float64 `json:"start"`
	End   float64 `json:"end,omitempty"`
}

// passageDTO is a piece of what is said, with when: a paragraph of a
// narration, or a segment of a transcript.
type passageDTO struct {
	Start   float64 `json:"start"`
	End     float64 `json:"end"`
	Text    string  `json:"text"`
	Chapter int     `json:"chapter"` // index in chapters
}

type titleDetailDTO struct {
	titleDTO
	Chapters []chapterDTO `json:"chapters"`
	// Passages are the text to follow while listening, in order.
	Passages []passageDTO `json:"passages"`
	// Narrator is "provider/voice" for a narrated text; empty otherwise.
	Narrator string `json:"narrator"`
	// Sentences are the passages cut into sentences, for the player.
	Sentences    []sentenceDTO `json:"sentences"`
	SubtitlesURL *string       `json:"subtitlesUrl"`
}

func (a *api) toTitle(it store.CatalogItem) titleDTO {
	t := titleDTO{
		ID: it.AssetID, Kind: it.Kind, Format: it.Format, Title: it.Title, Author: it.Author, Category: it.Category,
		Description: cmp.Or(it.Description, it.Summary), Tags: it.Tags, ThumbnailURL: a.publicURL(it.ThumbnailKey),
		AudioURL: a.Storage.PublicURL(it.ListenKey), DurationSeconds: it.DurationSeconds, Language: it.Language,
		CreatedAt: it.CreatedAt,
	}
	if t.Tags == nil {
		t.Tags = []string{}
	}
	if it.CoverURL != "" {
		t.CoverURL = &it.CoverURL
	}
	if it.SourceURL != "" {
		t.SourceURL = &it.SourceURL
	}
	return t
}

// listCatalog handles GET /catalog?category=&format=: the titles that can be
// listened to, newest first, with the categories that have titles.
func (a *api) listCatalog(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	format := q.Get("format")
	if format != "" && !slices.Contains(domain.CatalogFormats, format) {
		writeError(w, http.StatusBadRequest, "unknown format "+format)
		return
	}
	items, err := a.Store.ListCatalog(r.Context(), store.CatalogFilter{Category: q.Get("category"), Format: format})
	if err != nil {
		a.internalError(w, r, err)
		return
	}
	d, err := a.decorator(r)
	if err != nil {
		a.internalError(w, r, err)
		return
	}
	hasFilm := q.Get("hasFilm") == "true"
	categories, err := a.Store.CatalogCategories(r.Context())
	if err != nil {
		a.internalError(w, r, err)
		return
	}
	titles := make([]titleDTO, 0, len(items))
	for _, it := range items {
		t := a.toTitle(it)
		d.decorate(&t)
		if hasFilm && t.Film == nil {
			continue
		}
		titles = append(titles, t)
	}
	type categoryDTO struct {
		Name   string `json:"name"`
		Titles int    `json:"titles"`
	}
	cats := make([]categoryDTO, 0, len(categories))
	for _, c := range categories {
		cats = append(cats, categoryDTO{c.Name, c.Titles})
	}
	writeJSON(w, http.StatusOK, map[string]any{"titles": titles, "categories": cats, "formats": domain.CatalogFormats})
}

// getCatalogTitle handles GET /catalog/{id}: a title with its chapters and
// the text to follow while listening: a narrated text's paragraphs, or the
// transcript's segments.
func (a *api) getCatalogTitle(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !domain.IsID(id) {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	ctx := r.Context()
	items, err := a.Store.ListCatalog(ctx, store.CatalogFilter{AssetID: id})
	if err != nil {
		a.internalError(w, r, err)
		return
	}
	if len(items) == 0 {
		writeError(w, http.StatusNotFound, "not in the catalog, or not ready to listen to yet")
		return
	}
	it := items[0]
	detail := titleDetailDTO{titleDTO: a.toTitle(it), Chapters: []chapterDTO{}, Passages: []passageDTO{}}
	d, err := a.decorator(r)
	if err != nil {
		a.internalError(w, r, err)
		return
	}
	d.decorate(&detail.titleDTO)
	if key, err := a.Store.ArtifactKey(ctx, id, domain.ArtifactSubtitles); err == nil {
		detail.SubtitlesURL = a.publicURL(key)
	}

	script, err := a.Store.GetScript(ctx, id)
	switch {
	case err == nil && len(script.Narration) > 2:
		detail.Narrator = script.Narrator
		var narration []struct {
			Title      string  `json:"title"`
			Start      float64 `json:"start"`
			Paragraphs []struct {
				Start float64 `json:"start"`
				End   float64 `json:"end"`
				Text  string  `json:"text"`
			} `json:"paragraphs"`
		}
		if err := json.Unmarshal(script.Narration, &narration); err != nil {
			a.internalError(w, r, err)
			return
		}
		for i, c := range narration {
			detail.Chapters = append(detail.Chapters, chapterDTO{Title: c.Title, Start: c.Start})
			for _, p := range c.Paragraphs {
				detail.Passages = append(detail.Passages, passageDTO{Start: p.Start, End: p.End, Text: p.Text, Chapter: i})
			}
		}
		// The ends: where the next chapter starts, the last one at the end.
		for i := range detail.Chapters {
			if i+1 < len(detail.Chapters) {
				detail.Chapters[i].End = detail.Chapters[i+1].Start
			} else {
				detail.Chapters[i].End = it.DurationSeconds
			}
		}
		detail.Sentences = sentencesOf(detail.Passages)
		writeJSON(w, http.StatusOK, detail)
		return
	case err != nil && !errors.Is(err, store.ErrNotFound):
		a.internalError(w, r, err)
		return
	}

	// A video or a sound file: the analysis' chapters and the transcript.
	if len(it.Chapters) > 0 {
		json.Unmarshal(it.Chapters, &detail.Chapters)
	}
	for i := range detail.Chapters {
		if i+1 < len(detail.Chapters) {
			detail.Chapters[i].End = detail.Chapters[i+1].Start
		} else {
			detail.Chapters[i].End = it.DurationSeconds
		}
	}
	t, err := a.Store.GetTranscript(ctx, id)
	switch {
	case err == nil:
		var segments []passageDTO
		json.Unmarshal(t.Segments, &segments)
		for _, s := range segments {
			s.Chapter = max(0, chapterAt(detail.Chapters, s.Start))
			detail.Passages = append(detail.Passages, s)
		}
	case !errors.Is(err, store.ErrNotFound):
		a.internalError(w, r, err)
		return
	}
	detail.Sentences = sentencesOf(detail.Passages)
	writeJSON(w, http.StatusOK, detail)
}

// chapterAt returns the index of the chapter playing at second t, -1 before the first.
func chapterAt(chapters []chapterDTO, t float64) int {
	i := -1
	for j, c := range chapters {
		if c.Start <= t+0.001 {
			i = j
		}
	}
	return i
}

// createText handles POST /texts: a text to narrate, as JSON
// (app.TextRequest) → 201 {"assetId", "status"}.
func (a *api) createText(w http.ResponseWriter, r *http.Request) {
	var req app.TextRequest
	body := http.MaxBytesReader(w, r.Body, maxTextBody)
	dec := json.NewDecoder(body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		if isMaxBytes(err) {
			writeError(w, http.StatusRequestEntityTooLarge, "the request is larger than 12 MB")
			return
		}
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	id, err := a.texts.Run(r.Context(), req)
	if err != nil {
		a.useCaseError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"assetId": id, "status": domain.AssetProcessing})
}

// putCatalogEntry handles PUT /assets/{id}/catalog: adds the asset to the
// catalog, or changes its entry.
func (a *api) putCatalogEntry(w http.ResponseWriter, r *http.Request) {
	var req app.CatalogRequest
	dec := json.NewDecoder(io.LimitReader(r.Body, 16<<10))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	e, err := a.catalog.Run(r.Context(), r.PathValue("id"), req)
	if err != nil {
		a.useCaseError(w, r, err)
		return
	}
	e.UpdatedAt = time.Now()
	writeJSON(w, http.StatusOK, toCatalogEntry(e))
}

// deleteCatalogEntry handles DELETE /assets/{id}/catalog.
func (a *api) deleteCatalogEntry(w http.ResponseWriter, r *http.Request) {
	if err := a.catalogRemoves.Run(r.Context(), r.PathValue("id")); err != nil {
		a.useCaseError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// getScript handles GET /assets/{id}/script: a text's settings, script and
// narration; 404 for an asset that is not a text.
func (a *api) getScript(w http.ResponseWriter, r *http.Request) {
	asset, ok := a.loadAsset(w, r)
	if !ok {
		return
	}
	s, err := a.Store.GetScript(r.Context(), asset.ID)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "the asset is not a text")
		return
	}
	if err != nil {
		a.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"mode": s.Mode, "minutes": s.Minutes, "language": s.Language, "voice": s.Voice,
		"provider": s.Provider, "gender": s.Gender,
		"chapters": json.RawMessage(s.Chapters), "model": s.Model,
		"narration": json.RawMessage(s.Narration), "narrator": s.Narrator,
		"narrationSeconds": s.NarrationSeconds, "characters": s.Characters, "updatedAt": s.UpdatedAt,
	})
}

// listenFor returns where to listen to a ready asset, or nil.
func (a *api) listenFor(asset domain.Asset, arts []domain.Artifact) *listenDTO {
	if asset.Status != domain.AssetReady {
		return nil
	}
	for i := len(arts) - 1; i >= 0; i-- {
		if arts[i].Type == domain.ArtifactListen {
			var meta struct {
				DurationSeconds float64 `json:"durationSeconds"`
			}
			json.Unmarshal(arts[i].MetadataJSON, &meta)
			return &listenDTO{URL: a.Storage.PublicURL(arts[i].StorageKey), DurationSeconds: meta.DurationSeconds}
		}
	}
	return nil
}
