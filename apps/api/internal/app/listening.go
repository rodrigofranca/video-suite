package app

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"ultramedia/media-core/domain"
	"ultramedia/media-core/storage"

	jobcontracts "ultramedia/job-contracts"
)

// Listening (docs/adr/0045): every asset can become a title in the
// listening catalog, and a text becomes one by being narrated.

// MaxTextChars is the longest text accepted, in characters: a long book.
// A summary also has to fit the language model's request
// (LLM_MAX_INPUT_CHARS in the AI worker).
const MaxTextChars = 2_000_000

// ---- Ports ----

// TextWriter creates a text asset with its catalog entry and script
// settings in one transaction (store.CompleteUploadWith).
type TextWriter interface {
	CreateAsset(ctx context.Context, a domain.Asset) error
	CompleteUploadWith(ctx context.Context, src domain.Source, jobs []domain.Job, entry *domain.CatalogEntry, script *domain.Script) error
	DeleteAsset(ctx context.Context, id string) error
}

// CatalogWriter adds titles to the catalog and takes them out.
type CatalogWriter interface {
	SaveCatalogEntry(ctx context.Context, e domain.CatalogEntry) error
	DeleteCatalogEntry(ctx context.Context, assetID string) error
}

// ---- Catalog entry ----

// CatalogRequest is how a title shows in the catalog.
type CatalogRequest struct {
	Title       string `json:"title"`
	Author      string `json:"author"`
	Category    string `json:"category"`
	Format      string `json:"format"`
	Description string `json:"description"`
	CoverURL    string `json:"coverUrl"`
	SourceURL   string `json:"sourceUrl"`
}

// entry checks the request and returns the entry it describes. format
// is used when the request names none.
func (req CatalogRequest) entry(assetID, format string) (domain.CatalogEntry, error) {
	e := domain.CatalogEntry{
		AssetID: assetID, Title: oneLine(req.Title), Author: oneLine(req.Author), Category: oneLine(req.Category),
		Format: strings.TrimSpace(req.Format), Description: strings.TrimSpace(req.Description), CoverURL: strings.TrimSpace(req.CoverURL),
		SourceURL: strings.TrimSpace(req.SourceURL),
	}
	if e.Format == "" {
		e.Format = format
	}
	switch {
	case e.Title == "":
		return e, fail(Invalid, "title is required")
	case utf8.RuneCountInString(e.Title) > domain.MaxCatalogTitle:
		return e, fail(Invalid, fmt.Sprintf("title is longer than %d characters", domain.MaxCatalogTitle))
	case utf8.RuneCountInString(e.Author) > domain.MaxCatalogName || utf8.RuneCountInString(e.Category) > domain.MaxCatalogName:
		return e, fail(Invalid, fmt.Sprintf("author and category have at most %d characters", domain.MaxCatalogName))
	case utf8.RuneCountInString(e.Description) > domain.MaxCatalogDescription:
		return e, fail(Invalid, fmt.Sprintf("description is longer than %d characters", domain.MaxCatalogDescription))
	case !slices.Contains(domain.CatalogFormats, e.Format):
		return e, fail(Invalid, "format must be one of: "+strings.Join(domain.CatalogFormats, ", "))
	case e.CoverURL != "" && !isWebURL(e.CoverURL):
		return e, fail(Invalid, "coverUrl must be an http or https address")
	case e.SourceURL != "" && !isWebURL(e.SourceURL):
		return e, fail(Invalid, "sourceUrl must be an http or https address")
	}
	return e, nil
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func isWebURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" && len(s) <= domain.MaxCoverURL
}

// defaultFormat is a title's format when none is given: a podcast for a
// sound file, a documentary for a video.
func defaultFormat(kind string) string {
	if kind == jobcontracts.KindAudio {
		return domain.FormatPodcast
	}
	return domain.FormatDocumentary
}

// SaveCatalogEntry adds an asset of any kind to the catalog, or changes
// how it shows there. It shows once the asset is ready and its listening
// file exists.
type SaveCatalogEntry struct {
	Assets  Assets
	Catalog CatalogWriter
}

func (uc SaveCatalogEntry) Run(ctx context.Context, assetID string, req CatalogRequest) (domain.CatalogEntry, error) {
	if err := assetExists(ctx, uc.Assets, assetID); err != nil {
		return domain.CatalogEntry{}, err
	}
	asset, err := uc.Assets.GetAsset(ctx, assetID)
	if err != nil {
		return domain.CatalogEntry{}, err
	}
	e, err := req.entry(assetID, defaultFormat(asset.Kind))
	if err != nil {
		return e, err
	}
	return e, uc.Catalog.SaveCatalogEntry(ctx, e)
}

// RemoveCatalogEntry takes an asset out of the catalog; the asset stays.
type RemoveCatalogEntry struct {
	Catalog CatalogWriter
}

func (uc RemoveCatalogEntry) Run(ctx context.Context, assetID string) error {
	if !domain.IsID(assetID) {
		return fail(NotFound, "not found")
	}
	err := uc.Catalog.DeleteCatalogEntry(ctx, assetID)
	if isNotFound(err) {
		return fail(NotFound, "the asset is not in the catalog")
	}
	return err
}

// ---- A text ----

// DefaultArticleMinutes is a summary's length when the text came from a
// page: a news article is short, and its summary says what it is about.
const DefaultArticleMinutes = 2

// TextRequest is a text to narrate, and how it shows in the catalog.
type TextRequest struct {
	CatalogRequest
	Text string `json:"text"`
	// URL is an article's address, read in place of Text (docs/adr/0047).
	// What the page says fills the catalog fields the request leaves empty.
	URL string `json:"url"`
	// Mode is jobcontracts.ScriptSummary (the default) or ScriptFull.
	Mode string `json:"mode"`
	// Minutes is a summary's length; 0 for the default.
	Minutes int `json:"minutes"`
	// Language is the text's, as an ISO 639-1 code; empty for Portuguese.
	Language string `json:"language"`
	// Voice is the text-to-speech voice; empty for the AI worker's default.
	Voice string `json:"voice"`
	// Provider is the text-to-speech provider, one of
	// jobcontracts.TTSProviders; empty for the AI worker's default
	// (docs/adr/0048). A provider the worker has no key for fails the
	// narration, saying which setting is missing.
	Provider string `json:"provider"`
	// Gender asks for a female or a male voice (jobcontracts.NarrationGenders)
	// in place of a voice's name; empty for the provider's configured voice.
	Gender string `json:"gender"`
}

var voiceName = regexp.MustCompile(`^[A-Za-z0-9_.:-]{1,100}$`)

// CreateText stores a text and starts its pipeline: write the script,
// narrate it, make the listening file, transcribe and analyze it
// (jobcontracts.Pipelines). The text goes to storage as the asset's source;
// its catalog entry and script settings are saved with the jobs.
type CreateText struct {
	Writer TextWriter
	Files  Files
	// Pages reads an article from its address; nil when the API reads none.
	Pages PageReader
	Log   *slog.Logger
	// SkipAI refuses to narrate a text (AI_ENABLED=false): write-script and
	// speech synthesis both run on the AI worker, so a text cannot be produced
	// without it.
	SkipAI bool
	clock
}

func (uc CreateText) Run(ctx context.Context, req TextRequest) (string, error) {
	if uc.SkipAI {
		return "", fail(Unavailable, "narrating a text needs the AI stack (write-script and speech synthesis); this API is running with AI_ENABLED=false")
	}
	if strings.TrimSpace(req.URL) != "" {
		var err error
		if req, err = uc.fromPage(ctx, req); err != nil {
			return "", err
		}
	}
	text := strings.TrimSpace(strings.ReplaceAll(req.Text, "\r\n", "\n"))
	mode := strings.TrimSpace(req.Mode)
	if mode == "" {
		mode = jobcontracts.ScriptSummary
	}
	minutes := req.Minutes
	if minutes == 0 {
		minutes = jobcontracts.DefaultScriptMinutes
		if req.URL != "" {
			minutes = DefaultArticleMinutes
		}
	}
	language := strings.ToLower(strings.TrimSpace(req.Language))
	if language == "" {
		language = "pt"
	}
	voice := strings.TrimSpace(req.Voice)
	provider := strings.ToLower(strings.TrimSpace(req.Provider))
	gender := strings.ToLower(strings.TrimSpace(req.Gender))
	format := domain.FormatMicrobook
	switch {
	case req.URL != "":
		format = domain.FormatArticle
	case mode == jobcontracts.ScriptFull:
		format = domain.FormatAudiobook
	}
	switch {
	case text == "":
		return "", fail(Invalid, "text is required")
	case !utf8.ValidString(text):
		return "", fail(Invalid, "text must be UTF-8")
	case utf8.RuneCountInString(text) > MaxTextChars:
		return "", fail(TooLarge, fmt.Sprintf("text is longer than %d characters", MaxTextChars))
	case !slices.Contains(jobcontracts.ScriptModes, mode):
		return "", fail(Invalid, "mode must be one of: "+strings.Join(jobcontracts.ScriptModes, ", "))
	case minutes < jobcontracts.MinScriptMinutes || minutes > jobcontracts.MaxScriptMinutes:
		return "", fail(Invalid, fmt.Sprintf("minutes must be between %d and %d", jobcontracts.MinScriptMinutes, jobcontracts.MaxScriptMinutes))
	case !slices.Contains(jobcontracts.CaptionLanguages, language):
		return "", fail(Invalid, "language must be one of: "+strings.Join(jobcontracts.CaptionLanguages, ", "))
	case voice != "" && !voiceName.MatchString(voice):
		return "", fail(Invalid, "voice must be a voice name or ID: letters, digits, '-', '_', '.' and ':'")
	case provider != "" && !slices.Contains(jobcontracts.TTSProviders, provider):
		return "", fail(Invalid, "provider must be one of: "+strings.Join(jobcontracts.TTSProviders, ", "))
	case gender != "" && !slices.Contains(jobcontracts.NarrationGenders, gender):
		return "", fail(Invalid, "gender must be one of: "+strings.Join(jobcontracts.NarrationGenders, ", "))
	}

	asset := domain.Asset{ID: uc.newID(), Kind: jobcontracts.KindText, Status: domain.AssetUploading}
	entry, err := req.CatalogRequest.entry(asset.ID, format)
	if err != nil {
		return "", err
	}
	asset.Filename = CleanFilename(entry.Title + ".txt")
	if err := uc.Writer.CreateAsset(ctx, asset); err != nil {
		return "", err
	}
	key := storage.SourceTextKey(asset.ID)
	sum := sha256.Sum256([]byte(text))
	if err := uc.Files.Upload(ctx, key, strings.NewReader(text), "text/plain; charset=utf-8"); err != nil {
		uc.discard(ctx, asset.ID, key)
		return "", &Error{Kind: Unavailable, Msg: "could not store the text", Err: err}
	}
	src := domain.Source{ID: uc.newID(), AssetID: asset.ID, StorageKey: key, MimeType: "text/plain",
		SizeBytes: int64(len(text)), Checksum: hex.EncodeToString(sum[:])}
	script := domain.Script{AssetID: asset.ID, Mode: mode, Minutes: minutes, Language: language, Voice: voice,
		Provider: provider, Gender: gender}
	jobs, err := pipelineJobs(subject{AssetID: asset.ID, SourceKey: key, Kind: jobcontracts.KindText}, uc.SkipAI, uc.now(), uc.newID)
	if err == nil {
		err = uc.Writer.CompleteUploadWith(ctx, src, jobs, &entry, &script)
	}
	if err != nil {
		uc.discard(ctx, asset.ID, key)
		return "", err
	}
	orDiscard(uc.Log).Info("text added", "asset_id", asset.ID, "characters", utf8.RuneCountInString(text), "mode", mode,
		"url", req.URL, "provider", provider, "gender", gender)
	return asset.ID, nil
}

// fromPage reads the article at req.URL into req.Text, and fills the
// catalog fields the request left empty with what the page says.
func (uc CreateText) fromPage(ctx context.Context, req TextRequest) (TextRequest, error) {
	if strings.TrimSpace(req.Text) != "" {
		return req, fail(Invalid, "send text or url, not both")
	}
	if uc.Pages == nil {
		return req, fail(Unavailable, "this API does not read pages")
	}
	p, err := uc.Pages.Read(ctx, strings.TrimSpace(req.URL))
	if err != nil {
		return req, pageError(err)
	}
	req.Text, req.URL = p.Text, p.URL
	c := &req.CatalogRequest
	c.Title = cmp.Or(oneLine(c.Title), clip(p.Title, domain.MaxCatalogTitle))
	c.Author = cmp.Or(oneLine(c.Author), clip(p.Author, domain.MaxCatalogName))
	c.Category = cmp.Or(oneLine(c.Category), clip(p.Section, domain.MaxCatalogName))
	c.Description = cmp.Or(strings.TrimSpace(c.Description), clip(p.Description, domain.MaxCatalogDescription))
	if c.CoverURL == "" && isWebURL(p.ImageURL) {
		c.CoverURL = p.ImageURL
	}
	if c.SourceURL == "" && isWebURL(p.URL) {
		c.SourceURL = p.URL
	}
	if c.Title == "" {
		return req, fail(Invalid, "the page has no title: send one with the url")
	}
	return req, nil
}

// clip shortens s to at most n characters, at a word when it can.
func clip(s string, n int) string {
	s = oneLine(s)
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)[:n-1]
	if i := strings.LastIndex(string(r), " "); i > len(string(r))/2 {
		return strings.TrimSpace(string(r)[:i]) + "…"
	}
	return string(r) + "…"
}

// discard removes what a failed request left behind.
func (uc CreateText) discard(ctx context.Context, assetID, key string) {
	log := orDiscard(uc.Log)
	removeFile(ctx, uc.Files, log, key)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if err := uc.Writer.DeleteAsset(ctx, assetID); err != nil {
		log.Warn("could not delete asset of a failed text", "asset_id", assetID, "error", err)
	}
}
