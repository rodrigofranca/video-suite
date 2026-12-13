package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// ---- Curation per title and what each listener does (ADR 0049) ----

// UOLLink is where a title continues on UOL.
type UOLLink struct {
	Label string `json:"label"`
	Why   string `json:"why"`
	URL   string `json:"url"`
}

// Film is the film a book became.
type Film struct {
	Title           string  `json:"title"`
	Year            int     `json:"year"`
	Director        string  `json:"director"`
	DurationSeconds float64 `json:"durationSeconds"`
	ImageURL        string  `json:"imageUrl"`
	// PlayURL is where the film plays (a streaming service); PlayAssetID, a video on
	// this platform played in its place (the demo's placeholder).
	PlayURL     string `json:"playUrl"`
	PlayAssetID string `json:"playAssetId"`
}

// Links are a title's bridges out of the audio.
type Links struct {
	UOL  *UOLLink `json:"uol,omitempty"`
	Film *Film    `json:"film,omitempty"`
}

// Extras are what the listening screens show beyond the catalog entry.
type Extras struct {
	AssetID    string   `json:"-"`
	Year       int      `json:"year"`
	Genre      string   `json:"genre"`
	CoverLines []string `json:"coverLines"`
	CoverTone  string   `json:"coverTone"`
	Featured   bool     `json:"featured"`
	Links      Links    `json:"links"`
}

// SaveExtras adds or replaces a title's extras; ErrNotFound for no asset.
func (s *Store) SaveExtras(ctx context.Context, e Extras) error {
	links, err := json.Marshal(e.Links)
	if err != nil {
		return err
	}
	if e.CoverLines == nil {
		e.CoverLines = []string{}
	}
	_, err = s.db.Exec(ctx,
		`INSERT INTO title_extras (asset_id, year, genre, cover_lines, cover_tone, featured, links)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 ON CONFLICT (asset_id) DO UPDATE SET year = EXCLUDED.year, genre = EXCLUDED.genre,
		     cover_lines = EXCLUDED.cover_lines, cover_tone = EXCLUDED.cover_tone, featured = EXCLUDED.featured,
		     links = EXCLUDED.links, updated_at = NOW()`,
		e.AssetID, e.Year, e.Genre, e.CoverLines, e.CoverTone, e.Featured, links)
	if isForeignKey(err) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("save extras: %w", err)
	}
	return nil
}

// AllExtras returns every title's extras, by asset ID.
func (s *Store) AllExtras(ctx context.Context) (map[string]Extras, error) {
	rows, err := s.db.Query(ctx,
		`SELECT asset_id::text, year, genre, cover_lines, cover_tone, featured, links FROM title_extras`)
	if err != nil {
		return nil, err
	}
	out := map[string]Extras{}
	_, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (struct{}, error) {
		var e Extras
		var links []byte
		if err := r.Scan(&e.AssetID, &e.Year, &e.Genre, &e.CoverLines, &e.CoverTone, &e.Featured, &links); err != nil {
			return struct{}{}, err
		}
		json.Unmarshal(links, &e.Links)
		out[e.AssetID] = e
		return struct{}{}, nil
	})
	return out, err
}

// HLSKey returns the HLS playlist of a ready video, or "".
func (s *Store) HLSKey(ctx context.Context, assetID string) (string, error) {
	return s.ArtifactKey(ctx, assetID, "hls")
}

// ArtifactKey is the storage key of an asset's latest artifact of a type, or "".
func (s *Store) ArtifactKey(ctx context.Context, assetID, kind string) (string, error) {
	var key string
	err := s.db.QueryRow(ctx,
		`SELECT storage_key FROM artifacts WHERE asset_id::text = $1 AND type = $2 ORDER BY created_at DESC LIMIT 1`,
		assetID, kind).Scan(&key)
	if err == pgx.ErrNoRows {
		return "", nil
	}
	return key, err
}

// Mine is what one listener did with one title.
type Mine struct {
	AssetID   string    `json:"id"`
	Position  float64   `json:"position"`
	Finished  bool      `json:"finished"`
	Stars     int       `json:"stars"`
	Saved     bool      `json:"saved"`
	SavedAt   time.Time `json:"savedAt,omitzero"`
	UpdatedAt time.Time `json:"updatedAt,omitzero"`
}

// MineAll returns everything a listener did, by asset ID.
func (s *Store) MineAll(ctx context.Context, listener string) (map[string]*Mine, error) {
	out := map[string]*Mine{}
	get := func(id string) *Mine {
		if out[id] == nil {
			out[id] = &Mine{AssetID: id}
		}
		return out[id]
	}
	rows, err := s.db.Query(ctx,
		`SELECT asset_id::text, position, finished, updated_at FROM listener_progress WHERE listener = $1`, listener)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id string
		var pos float64
		var fin bool
		var at time.Time
		if err := rows.Scan(&id, &pos, &fin, &at); err != nil {
			rows.Close()
			return nil, err
		}
		m := get(id)
		m.Position, m.Finished, m.UpdatedAt = pos, fin, at
	}
	rows.Close()
	rows, err = s.db.Query(ctx, `SELECT asset_id::text, stars FROM listener_ratings WHERE listener = $1`, listener)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id string
		var stars int
		if err := rows.Scan(&id, &stars); err != nil {
			rows.Close()
			return nil, err
		}
		get(id).Stars = stars
	}
	rows.Close()
	rows, err = s.db.Query(ctx, `SELECT asset_id::text, created_at FROM listener_saved WHERE listener = $1`, listener)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id string
		var at time.Time
		if err := rows.Scan(&id, &at); err != nil {
			rows.Close()
			return nil, err
		}
		m := get(id)
		m.Saved, m.SavedAt = true, at
	}
	rows.Close()
	return out, rows.Err()
}

// SaveProgress records where a listener is in a title.
func (s *Store) SaveProgress(ctx context.Context, listener, assetID string, position float64, finished bool) error {
	_, err := s.db.Exec(ctx,
		`INSERT INTO listener_progress (listener, asset_id, position, finished) VALUES ($1, $2, $3, $4)
		 ON CONFLICT (listener, asset_id) DO UPDATE SET position = EXCLUDED.position,
		     finished = listener_progress.finished OR EXCLUDED.finished, updated_at = NOW()`,
		listener, assetID, position, finished)
	if isForeignKey(err) {
		return ErrNotFound
	}
	return err
}

// SaveRating records a listener's stars for a title; 0 removes them.
func (s *Store) SaveRating(ctx context.Context, listener, assetID string, stars int) error {
	var err error
	if stars == 0 {
		_, err = s.db.Exec(ctx, `DELETE FROM listener_ratings WHERE listener = $1 AND asset_id = $2`, listener, assetID)
	} else {
		_, err = s.db.Exec(ctx,
			`INSERT INTO listener_ratings (listener, asset_id, stars) VALUES ($1, $2, $3)
			 ON CONFLICT (listener, asset_id) DO UPDATE SET stars = EXCLUDED.stars, updated_at = NOW()`,
			listener, assetID, stars)
	}
	if isForeignKey(err) {
		return ErrNotFound
	}
	return err
}

// SetSaved puts a title in a listener's list, or takes it out.
func (s *Store) SetSaved(ctx context.Context, listener, assetID string, saved bool) error {
	var err error
	if saved {
		_, err = s.db.Exec(ctx,
			`INSERT INTO listener_saved (listener, asset_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, listener, assetID)
	} else {
		_, err = s.db.Exec(ctx, `DELETE FROM listener_saved WHERE listener = $1 AND asset_id = $2`, listener, assetID)
	}
	if isForeignKey(err) {
		return ErrNotFound
	}
	return err
}

// isForeignKey reports a write that names an asset that does not exist.
func isForeignKey(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "23503"
}
