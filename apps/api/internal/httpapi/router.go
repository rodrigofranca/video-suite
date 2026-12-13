// Package httpapi wires the HTTP routes of the API.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"ultramedia/api/internal/app"
	"ultramedia/media-core/domain"
	"ultramedia/media-core/storage"
	"ultramedia/media-core/store"
)

// Pinger reports whether the database is reachable (satisfied by *pgxpool.Pool).
type Pinger interface {
	Ping(ctx context.Context) error
}

// Deps are the services the handlers use.
type Deps struct {
	DB      Pinger
	Store   *store.Store
	Storage *storage.Client
	// MaxUploadBytes limits the size of an uploaded file. Defaults to
	// domain.MaxUploadBytes.
	MaxUploadBytes int64
	// AllowedOrigin is the origin allowed by CORS (e.g. http://localhost:5173),
	// or several separated by commas: the dashboard and the listening app.
	AllowedOrigin string
	// Pages reads news articles for POST /texts with a url; nil for none.
	Pages app.PageReader
	// SkipAI starts the API without the AI stack (AI_ENABLED=false): uploads
	// create only the media steps, POST /texts is refused, and AI jobs cannot
	// be run again by hand, so nothing waits for the ai-worker.
	SkipAI bool
	Log    *slog.Logger
}

type api struct {
	Deps
	// Use cases (docs/adr/0033): the handlers translate HTTP to them.
	uploads       app.UploadVideo
	videoDeletes  app.DeleteVideo
	reruns        app.RerunJob
	clipCreates   app.CreateClip
	clipEdits     app.EditClip
	clipDeletes   app.DeleteClip
	exports       app.ExportClip
	presets       app.SavePreset
	presetDeletes app.DeletePreset
	library       app.Library
	// Listening (docs/adr/0045).
	texts          app.CreateText
	catalog        app.SaveCatalogEntry
	catalogRemoves app.RemoveCatalogEntry
}

// NewRouter returns the API routes.
func NewRouter(deps Deps) http.Handler {
	if deps.MaxUploadBytes <= 0 {
		deps.MaxUploadBytes = domain.MaxUploadBytes
	}
	if deps.Log == nil {
		deps.Log = slog.New(slog.DiscardHandler)
	}
	a := &api{Deps: deps}
	if deps.Store != nil && deps.Storage != nil {
		a.wire()
	}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", a.health)

	mux.HandleFunc("POST /assets/upload", a.upload)
	mux.HandleFunc("GET /assets", a.listAssets)
	mux.HandleFunc("GET /assets/{id}", a.getAsset)
	mux.HandleFunc("DELETE /assets/{id}", a.deleteAsset)
	mux.HandleFunc("GET /assets/{id}/jobs", a.listAssetJobs)
	mux.HandleFunc("GET /assets/{id}/artifacts", a.listArtifacts)
	mux.HandleFunc("GET /assets/{id}/playback", a.playback)
	mux.HandleFunc("GET /assets/{id}/metadata", a.getMetadata)
	mux.HandleFunc("GET /assets/{id}/transcript", a.getTranscript)
	mux.HandleFunc("GET /assets/{id}/analysis", a.getAnalysis)
	mux.HandleFunc("GET /assets/{id}/clips", a.listClips)
	mux.HandleFunc("POST /assets/{id}/clips", a.createClip)
	mux.HandleFunc("PATCH /assets/{id}/clips/{clipId}", a.editClip)
	mux.HandleFunc("DELETE /assets/{id}/clips/{clipId}", a.deleteClip)
	mux.HandleFunc("POST /assets/{id}/clips/{clipId}/exports", a.exportClip)
	mux.HandleFunc("GET /clips/{id}/download", a.downloadClip)
	mux.HandleFunc("POST /assets/{id}/jobs", a.createJob)

	mux.HandleFunc("POST /texts", a.createText)
	mux.HandleFunc("GET /assets/{id}/script", a.getScript)
	mux.HandleFunc("PUT /assets/{id}/catalog", a.putCatalogEntry)
	mux.HandleFunc("DELETE /assets/{id}/catalog", a.deleteCatalogEntry)
	mux.HandleFunc("GET /catalog", a.listCatalog)
	mux.HandleFunc("GET /catalog/{id}", a.getCatalogTitle)
	mux.HandleFunc("GET /home", a.home)
	mux.Handle("/files/", filesProxy(os.Getenv("S3_ENDPOINT")))
	mux.HandleFunc("PUT /assets/{id}/extras", a.putExtras)
	mux.HandleFunc("GET /me", a.getMe)
	mux.HandleFunc("PUT /me/progress/{id}", a.putProgress)
	mux.HandleFunc("PUT /me/ratings/{id}", a.putRating)
	mux.HandleFunc("PUT /me/saved/{id}", a.putSaved)
	mux.HandleFunc("DELETE /me/saved/{id}", a.deleteSaved)

	mux.HandleFunc("POST /vignettes/upload", a.uploadVignette)
	mux.HandleFunc("GET /vignettes", a.listVignettes)
	mux.HandleFunc("GET /vignettes/{id}/file", a.vignetteFile)
	mux.HandleFunc("DELETE /vignettes/{id}", a.deleteVignette)
	mux.HandleFunc("POST /watermarks/upload", a.uploadWatermark)
	mux.HandleFunc("GET /watermarks", a.listWatermarks)
	mux.HandleFunc("GET /watermarks/{id}/file", a.watermarkFile)
	mux.HandleFunc("DELETE /watermarks/{id}", a.deleteWatermark)
	mux.HandleFunc("GET /presets", a.listPresets)
	mux.HandleFunc("POST /presets", a.createPreset)
	mux.HandleFunc("GET /presets/{id}", a.getPreset)
	mux.HandleFunc("PUT /presets/{id}", a.updatePreset)
	mux.HandleFunc("DELETE /presets/{id}", a.deletePreset)

	mux.HandleFunc("GET /search", a.search)
	mux.HandleFunc("GET /usage", a.getUsage)

	mux.HandleFunc("GET /jobs/{id}", a.getJob)
	mux.HandleFunc("GET /jobs/{id}/logs", a.listJobLogs)

	return cors(deps.AllowedOrigin, mux)
}

// wire builds the use cases on the services: the store and the storage are
// the adapters behind their ports. Jobs reach the queue through the outbox
// (docs/adr/0034), which the store writes and the relay sends.
func (a *api) wire() {
	db, files, log := a.Store, a.Storage, a.Log
	a.uploads = app.UploadVideo{Assets: db, Files: files, Log: log, MaxBytes: a.MaxUploadBytes, SkipAI: a.SkipAI}
	a.videoDeletes = app.DeleteVideo{Assets: db, Writer: db, Files: files, Log: log}
	a.reruns = app.RerunJob{Assets: db, Jobs: db, Log: log, SkipAI: a.SkipAI}
	a.clipCreates = app.CreateClip{Assets: db, Clips: db, Metadata: db, Speech: db, Writer: db, Log: log}
	a.clipEdits = app.EditClip{Assets: db, Clips: db, Metadata: db, Writer: db, Log: log}
	a.clipDeletes = app.DeleteClip{Assets: db, Writer: db, Files: files, Log: log}
	a.exports = app.ExportClip{Assets: db, Clips: db, Speech: db, Brand: db, Jobs: db, Log: log}
	a.presets = app.SavePreset{Brand: db, Writer: db}
	a.presetDeletes = app.DeletePreset{Writer: db}
	a.library = app.Library{Store: db, Files: files, Log: log}
	a.texts = app.CreateText{Writer: db, Files: files, Pages: a.Pages, Log: log, SkipAI: a.SkipAI}
	a.catalog = app.SaveCatalogEntry{Assets: db, Catalog: db}
	a.catalogRemoves = app.RemoveCatalogEntry{Catalog: db}
}

func (a *api) health(w http.ResponseWriter, r *http.Request) {
	if err := a.DB.Ping(r.Context()); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "error", "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// cors lets the dashboard and the listening app, served from other origins,
// call the API. allowed is one origin or several separated by commas.
func cors(allowed string, next http.Handler) http.Handler {
	origins := map[string]bool{}
	for _, o := range strings.Split(allowed, ",") {
		if o = strings.TrimRight(strings.TrimSpace(o), "/"); o != "" {
			origins[o] = true
		}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && (origins[origin] || origins["*"]) {
			h := w.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Add("Vary", "Origin")
			if r.Method == http.MethodOptions {
				h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
				if asked := r.Header.Get("Access-Control-Request-Headers"); asked != "" {
					h.Set("Access-Control-Allow-Headers", asked) // X-Listener, ngrok-skip-browser-warning...
				} else {
					h.Set("Access-Control-Allow-Headers", "Content-Type, X-Listener")
				}
				h.Set("Access-Control-Max-Age", "600")
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// useCaseError answers a use case's error with its HTTP status; anything
// else is an internal error.
func (a *api) useCaseError(w http.ResponseWriter, r *http.Request, err error) {
	var e *app.Error
	if !errors.As(err, &e) {
		a.internalError(w, r, err)
		return
	}
	status := map[app.Kind]int{
		app.Invalid: http.StatusBadRequest, app.NotFound: http.StatusNotFound,
		app.Conflict: http.StatusConflict, app.Unavailable: http.StatusInternalServerError,
		app.TooLarge: http.StatusRequestEntityTooLarge, app.Unsupported: http.StatusUnsupportedMediaType,
	}[e.Kind]
	if status == 0 {
		status = http.StatusInternalServerError
	}
	writeError(w, status, e.Msg)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
