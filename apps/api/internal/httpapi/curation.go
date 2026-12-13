package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"hash/fnv"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"ultramedia/media-core/domain"
	"ultramedia/media-core/store"
)

// Curation and listeners (ADR 0049). Curation per title
// (PUT /assets/{id}/extras), the home rails (GET /home), and what each
// listener does, by an anonymous id in the X-Listener header (or ?listener=).

type coverDTO struct {
	Lines []string `json:"lines"`
	Tone  string   `json:"tone"` // amarelo, laranja, vermelho, papel, escuro
}

type filmDTO struct {
	Title           string  `json:"title"`
	Year            int     `json:"year"`
	Director        string  `json:"director"`
	DurationSeconds float64 `json:"durationSeconds"`
	ImageURL        string  `json:"imageUrl"`
	// PlayURL is what to play when the summary ends: a streaming service's
	// address or an HLS playlist (.m3u8) on this platform.
	PlayURL string `json:"playUrl"`
}

// sentenceDTO is a sentence with when it is said: the player shows the one
// before, the current one and the next, and highlights its words.
type sentenceDTO struct {
	Start   float64 `json:"start"`
	End     float64 `json:"end"`
	Text    string  `json:"text"`
	Chapter int     `json:"chapter"`
}

type railDTO struct {
	ID       string     `json:"id"`
	Title    string     `json:"title"`
	Subtitle string     `json:"subtitle"`
	Items    []titleDTO `json:"items"`
}

var tones = []string{"amarelo", "laranja", "vermelho", "papel", "escuro"}

var listenerID = regexp.MustCompile(`^[A-Za-z0-9_-]{6,64}$`)

// listener is the anonymous id of who is listening, or "".
func listener(r *http.Request) string {
	id := r.Header.Get("X-Listener")
	if id == "" {
		id = r.URL.Query().Get("listener")
	}
	if !listenerID.MatchString(id) {
		return ""
	}
	return id
}

// label is how a title is called on the screens.
func label(format, genre string) string {
	switch format {
	case domain.FormatMicrobook:
		return "resumo"
	case "audiobook":
		if genre == "conto" {
			return "conto"
		}
		return "audiolivro"
	case "podcast":
		return "podcast"
	case "documentary":
		return "documentário"
	case "article":
		return "artigo"
	}
	return format
}

// autoCover makes a typographic cover from the title when curation set none.
func autoCover(title string) *coverDTO {
	words := strings.Fields(strings.ToUpper(title))
	if len(words) > 4 {
		words = words[:4]
	}
	h := fnv.New32a()
	h.Write([]byte(title))
	return &coverDTO{Lines: words, Tone: tones[h.Sum32()%uint32(len(tones))]}
}

// decorator fills the curation and listener fields of titles, once per request.
type decorator struct {
	a      *api
	ctx    context.Context
	extras map[string]store.Extras
	mine   map[string]*store.Mine
	hls    map[string]string
}

func (a *api) decorator(r *http.Request) (*decorator, error) {
	d := &decorator{a: a, ctx: r.Context(), hls: map[string]string{}}
	var err error
	if d.extras, err = a.Store.AllExtras(d.ctx); err != nil {
		return nil, err
	}
	if who := listener(r); who != "" {
		if d.mine, err = a.Store.MineAll(d.ctx, who); err != nil {
			return nil, err
		}
	}
	return d, nil
}

func (d *decorator) decorate(t *titleDTO) {
	e, ok := d.extras[t.ID]
	t.Label = label(t.Format, e.Genre)
	t.Cover = autoCover(t.Title)
	if !ok {
		d.me(t)
		return
	}
	t.Year, t.Genre, t.Featured = e.Year, e.Genre, e.Featured
	if len(e.CoverLines) > 0 {
		t.Cover = &coverDTO{Lines: e.CoverLines, Tone: e.CoverTone}
	}
	t.UOL = e.Links.UOL
	if f := e.Links.Film; f != nil {
		film := &filmDTO{Title: f.Title, Year: f.Year, Director: f.Director, DurationSeconds: f.DurationSeconds,
			ImageURL: f.ImageURL, PlayURL: f.PlayURL}
		if f.PlayAssetID != "" {
			key, cached := d.hls[f.PlayAssetID]
			if !cached {
				key, _ = d.a.Store.HLSKey(d.ctx, f.PlayAssetID)
				d.hls[f.PlayAssetID] = key
			}
			if key != "" {
				film.PlayURL = d.a.Storage.PublicURL(key)
			}
		}
		t.Film = film
		if f.DurationSeconds > 0 {
			t.SessionSeconds = t.DurationSeconds + f.DurationSeconds
		}
	}
	d.me(t)
}

func (d *decorator) me(t *titleDTO) {
	if d.mine == nil {
		return
	}
	if m := d.mine[t.ID]; m != nil {
		t.Me = m
	} else {
		t.Me = &store.Mine{AssetID: t.ID}
	}
}

// home handles GET /home: the featured title and the rails of "Ouvir".
func (a *api) home(w http.ResponseWriter, r *http.Request) {
	items, err := a.Store.ListCatalog(r.Context(), store.CatalogFilter{})
	if err != nil {
		a.internalError(w, r, err)
		return
	}
	d, err := a.decorator(r)
	if err != nil {
		a.internalError(w, r, err)
		return
	}
	var books, films, others, going []titleDTO
	var featured *titleDTO
	for _, it := range items {
		t := a.toTitle(it)
		d.decorate(&t)
		switch t.Format {
		case domain.FormatMicrobook, "audiobook":
			books = append(books, t)
			if t.Film != nil {
				films = append(films, t)
			}
		default:
			others = append(others, t)
		}
		if t.Featured && (featured == nil || featured.Film == nil && t.Film != nil) {
			ft := t
			featured = &ft
		}
		if t.Me != nil && t.Me.Position > 0 && !t.Me.Finished {
			going = append(going, t)
		}
	}
	if featured == nil && len(films) > 0 {
		featured = &films[0]
	}
	// Books: the long readings first, then the summaries, then the stories.
	rank := map[string]int{"audiolivro": 0, "resumo": 1, "conto": 2}
	slices.SortStableFunc(books, func(x, y titleDTO) int {
		if c := rank[x.Label] - rank[y.Label]; c != 0 {
			return c
		}
		return strings.Compare(x.Title, y.Title)
	})
	slices.SortStableFunc(going, func(x, y titleDTO) int { return y.Me.UpdatedAt.Compare(x.Me.UpdatedAt) })

	rails := []railDTO{}
	add := func(id, title, sub string, items []titleDTO) {
		if len(items) > 0 {
			rails = append(rails, railDTO{id, title, sub, items})
		}
	}
	add("continuar", "Continue ouvindo", "De onde você parou", going)
	add("ouvir", "Para ouvir", "Resumos de 12 minutos e contos na íntegra", books)
	add("livro-e-filme", "Ouça o livro, veja o filme", "O resumo antes da sessão", films)
	add("podcasts", "Podcasts e documentários do UOL", "Para ouvir", others)
	writeJSON(w, http.StatusOK, map[string]any{"featured": featured, "rails": rails})
}

// putExtras handles PUT /assets/{id}/extras: a title's curation (store.Extras).
func (a *api) putExtras(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !domain.IsID(id) {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	var e store.Extras
	dec := json.NewDecoder(io.LimitReader(r.Body, 64<<10))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&e); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if e.CoverTone != "" && !slices.Contains(tones, e.CoverTone) {
		writeError(w, http.StatusBadRequest, "coverTone must be one of "+strings.Join(tones, ", "))
		return
	}
	if f := e.Links.Film; f != nil && f.PlayAssetID != "" && !domain.IsID(f.PlayAssetID) {
		writeError(w, http.StatusBadRequest, "playAssetId is not an asset id")
		return
	}
	e.AssetID = id
	if err := a.Store.SaveExtras(r.Context(), e); errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "no such asset")
		return
	} else if err != nil {
		a.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, e)
}

// meOr400 is the listener of a /me request, or answers 400.
func meOr400(w http.ResponseWriter, r *http.Request) (string, string, bool) {
	who := listener(r)
	if who == "" {
		writeError(w, http.StatusBadRequest, "send an anonymous listener id (6 to 64 letters, digits, - or _) in the X-Listener header")
		return "", "", false
	}
	id := r.PathValue("id")
	if id != "" && !domain.IsID(id) {
		writeError(w, http.StatusNotFound, "not found")
		return "", "", false
	}
	return who, id, true
}

func (a *api) meResult(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "no such title")
		return
	}
	if err != nil {
		a.internalError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// putProgress handles PUT /me/progress/{id} {"position": s, "finished": bool}.
func (a *api) putProgress(w http.ResponseWriter, r *http.Request) {
	who, id, ok := meOr400(w, r)
	if !ok {
		return
	}
	var req struct {
		Position float64 `json:"position"`
		Finished bool    `json:"finished"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<10)).Decode(&req); err != nil || req.Position < 0 {
		writeError(w, http.StatusBadRequest, `send {"position": seconds, "finished": true|false}`)
		return
	}
	a.meResult(w, r, a.Store.SaveProgress(r.Context(), who, id, req.Position, req.Finished))
}

// putRating handles PUT /me/ratings/{id} {"stars": 1..5, or 0 to remove}.
func (a *api) putRating(w http.ResponseWriter, r *http.Request) {
	who, id, ok := meOr400(w, r)
	if !ok {
		return
	}
	var req struct {
		Stars int `json:"stars"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<10)).Decode(&req); err != nil || req.Stars < 0 || req.Stars > 5 {
		writeError(w, http.StatusBadRequest, `send {"stars": 1 to 5, or 0 to remove}`)
		return
	}
	a.meResult(w, r, a.Store.SaveRating(r.Context(), who, id, req.Stars))
}

// putSaved and deleteSaved handle PUT and DELETE /me/saved/{id}: the list.
func (a *api) putSaved(w http.ResponseWriter, r *http.Request) {
	if who, id, ok := meOr400(w, r); ok {
		a.meResult(w, r, a.Store.SetSaved(r.Context(), who, id, true))
	}
}

func (a *api) deleteSaved(w http.ResponseWriter, r *http.Request) {
	if who, id, ok := meOr400(w, r); ok {
		a.meResult(w, r, a.Store.SetSaved(r.Context(), who, id, false))
	}
}

// getMe handles GET /me: the titles a listener started, saved and rated.
func (a *api) getMe(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := meOr400(w, r); !ok {
		return
	}
	items, err := a.Store.ListCatalog(r.Context(), store.CatalogFilter{})
	if err != nil {
		a.internalError(w, r, err)
		return
	}
	d, err := a.decorator(r)
	if err != nil {
		a.internalError(w, r, err)
		return
	}
	going, finished, saved, rated := []titleDTO{}, []titleDTO{}, []titleDTO{}, []titleDTO{}
	for _, it := range items {
		m := d.mine[it.AssetID]
		if m == nil {
			continue
		}
		t := a.toTitle(it)
		d.decorate(&t)
		switch {
		case m.Finished:
			finished = append(finished, t)
		case m.Position > 0:
			going = append(going, t)
		}
		if m.Saved {
			saved = append(saved, t)
		}
		if m.Stars > 0 {
			rated = append(rated, t)
		}
	}
	byUpdate := func(x, y titleDTO) int { return y.Me.UpdatedAt.Compare(x.Me.UpdatedAt) }
	slices.SortStableFunc(going, byUpdate)
	slices.SortStableFunc(finished, byUpdate)
	slices.SortStableFunc(saved, func(x, y titleDTO) int { return y.Me.SavedAt.Compare(x.Me.SavedAt) })
	writeJSON(w, http.StatusOK, map[string]any{"listening": going, "finished": finished, "saved": saved, "rated": rated})
}

// sentencesOf splits the passages into sentences, sharing each passage's time
// among its sentences by their length.
func sentencesOf(passages []passageDTO) []sentenceDTO {
	out := []sentenceDTO{}
	for _, p := range passages {
		parts := splitSentences(p.Text)
		total := 0
		for _, s := range parts {
			total += utf8.RuneCountInString(s)
		}
		at := p.Start
		for _, s := range parts {
			d := (p.End - p.Start) * float64(utf8.RuneCountInString(s)) / float64(max(1, total))
			out = append(out, sentenceDTO{Start: at, End: at + d, Text: s, Chapter: p.Chapter})
			at += d
		}
	}
	return out
}

// abbreviations end with a period without ending a sentence.
var abbreviations = map[string]bool{"dr": true, "dra": true, "sr": true, "sra": true, "srta": true, "d": true,
	"s": true, "v": true, "exa": true, "exmo": true, "prof": true, "profa": true, "etc": false, "p": true, "pág": true,
	"cap": true, "n": true, "nº": true, "av": true, "st": true, "sto": true, "sta": true}

// splitSentences cuts a text after . ! ? or … (and any closing quote) that a
// space follows, but not after an abbreviation such as "Dr.".
func splitSentences(text string) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	var out []string
	runes := []rune(text)
	start := 0
	for i := 0; i < len(runes); i++ {
		if !strings.ContainsRune(".!?…", runes[i]) {
			continue
		}
		j := i + 1
		for j < len(runes) && strings.ContainsRune(".!?…\"”»)'’", runes[j]) {
			j++
		}
		if j < len(runes) && runes[j] != ' ' && runes[j] != '\n' {
			continue
		}
		// A lowercase word next ("E então… nada?") goes on the same sentence.
		k := j
		for k < len(runes) && unicode.IsSpace(runes[k]) {
			k++
		}
		if k < len(runes) && unicode.IsLower(runes[k]) {
			continue
		}
		if runes[i] == '.' {
			k := i
			for k > start && runes[k-1] != ' ' && runes[k-1] != '(' && runes[k-1] != '—' {
				k--
			}
			if abbreviations[strings.ToLower(string(runes[k:i]))] {
				continue
			}
		}
		if s := strings.TrimSpace(string(runes[start:j])); s != "" {
			out = append(out, s)
		}
		start = j
		i = j - 1
	}
	if s := strings.TrimSpace(string(runes[start:])); s != "" {
		out = append(out, s)
	}
	return out
}

// filesProxy serves the public bucket at /files/<bucket>/<key>, so one tunnel
// to the API is enough for a front on another site: set S3_PUBLIC_URL to
// <the API's public address>/files. It forwards anonymously, GET and HEAD
// only, so the bucket's own policy still decides what is public; Range
// requests (audio and video seeking) pass through.
func filesProxy(endpoint string) http.Handler {
	target, err := url.Parse(endpoint)
	if err != nil || endpoint == "" {
		return http.NotFoundHandler()
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.ModifyResponse = func(resp *http.Response) error {
		// The API's own CORS headers go out; the storage's would duplicate them.
		for k := range resp.Header {
			if strings.HasPrefix(k, "Access-Control-") {
				resp.Header.Del(k)
			}
		}
		return nil
	}
	return http.StripPrefix("/files", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			writeError(w, http.StatusMethodNotAllowed, "GET or HEAD only")
			return
		}
		r.Header.Del("Authorization")
		r.Header.Del("Cookie")
		r.Host = target.Host
		proxy.ServeHTTP(w, r)
	}))
}
