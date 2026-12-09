package store

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"ultramedia/media-core/domain"
)

// ---- Listening catalog (docs/adr/0045) ----

func saveCatalogEntry(ctx context.Context, tx pgx.Tx, e domain.CatalogEntry) error {
	_, err := tx.Exec(ctx,
		`INSERT INTO catalog_entries (asset_id, title, author, category, format, description, cover_url, source_url)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		 ON CONFLICT (asset_id) DO UPDATE SET title = EXCLUDED.title, author = EXCLUDED.author,
		     category = EXCLUDED.category, format = EXCLUDED.format, description = EXCLUDED.description,
		     cover_url = EXCLUDED.cover_url, source_url = EXCLUDED.source_url, updated_at = NOW()`,
		e.AssetID, e.Title, e.Author, e.Category, e.Format, e.Description, e.CoverURL, e.SourceURL)
	if err != nil {
		return fmt.Errorf("save catalog entry: %w", err)
	}
	return nil
}

// SaveCatalogEntry adds an asset to the catalog, or replaces its entry.
func (s *Store) SaveCatalogEntry(ctx context.Context, e domain.CatalogEntry) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error { return saveCatalogEntry(ctx, tx, e) })
}

// DeleteCatalogEntry takes an asset out of the catalog; ErrNotFound when it
// was not in it.
func (s *Store) DeleteCatalogEntry(ctx context.Context, assetID string) error {
	tag, err := s.db.Exec(ctx, `DELETE FROM catalog_entries WHERE asset_id = $1`, assetID)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

const catalogColumns = `asset_id, title, author, category, format, description, cover_url, source_url, created_at, updated_at`

func scanCatalogEntry(row pgx.Row) (domain.CatalogEntry, error) {
	var e domain.CatalogEntry
	err := row.Scan(&e.AssetID, &e.Title, &e.Author, &e.Category, &e.Format, &e.Description, &e.CoverURL, &e.SourceURL, &e.CreatedAt, &e.UpdatedAt)
	return e, notFound(err)
}

func (s *Store) GetCatalogEntry(ctx context.Context, assetID string) (domain.CatalogEntry, error) {
	return scanCatalogEntry(s.db.QueryRow(ctx, `SELECT `+catalogColumns+` FROM catalog_entries WHERE asset_id = $1`, assetID))
}

// CatalogFilter narrows the catalog; empty fields match everything.
type CatalogFilter struct {
	Category string
	Format   string
	AssetID  string // one title only
}

// CatalogItem is a title people can listen to: its entry, with what the
// platform knows about it.
type CatalogItem struct {
	domain.CatalogEntry
	Kind            string
	ListenKey       string  // the listening file
	DurationSeconds float64 // of the listening file; 0 when unknown
	ThumbnailKey    string  // a video's thumbnail; empty for none
	Summary         string  // the analysis' summary; empty until analyzed
	Tags            []string
	Chapters        []byte    // the analysis' chapters, JSON; nil until analyzed
	Language        string    // the transcript's; empty until transcribed
	ListenSince     time.Time // when the listening file was made
}

// ListCatalog returns the titles that can be listened to (the asset is
// ready and its listening file exists), newest first.
func (s *Store) ListCatalog(ctx context.Context, f CatalogFilter) ([]CatalogItem, error) {
	rows, err := s.db.Query(ctx,
		`SELECT c.asset_id, c.title, c.author, c.category, c.format, c.description, c.cover_url, c.source_url, c.created_at, c.updated_at,
		        a.kind, l.storage_key, COALESCE((l.metadata_json->>'durationSeconds')::float8, 0),
		        COALESCE(th.storage_key, ''), COALESCE(an.summary, ''), COALESCE(an.tags, '{}'), an.chapters,
		        COALESCE(t.language, ''), l.created_at
		 FROM catalog_entries c
		 JOIN media_assets a ON a.id = c.asset_id AND a.status = $1
		 JOIN LATERAL (
		     SELECT storage_key, metadata_json, created_at FROM artifacts
		     WHERE asset_id = c.asset_id AND type = $2
		     ORDER BY created_at DESC LIMIT 1
		 ) l ON true
		 LEFT JOIN LATERAL (
		     SELECT storage_key FROM artifacts
		     WHERE asset_id = c.asset_id AND type = $3
		     ORDER BY created_at DESC LIMIT 1
		 ) th ON true
		 LEFT JOIN analyses an ON an.asset_id = c.asset_id
		 LEFT JOIN transcripts t ON t.asset_id = c.asset_id
		 WHERE ($4 = '' OR c.category = $4) AND ($5 = '' OR c.format = $5) AND ($6 = '' OR c.asset_id::text = $6)
		 ORDER BY c.created_at DESC LIMIT 500`,
		domain.AssetReady, domain.ArtifactListen, domain.ArtifactThumbnail, f.Category, f.Format, f.AssetID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (CatalogItem, error) {
		var it CatalogItem
		err := r.Scan(&it.AssetID, &it.Title, &it.Author, &it.Category, &it.Format, &it.Description, &it.CoverURL,
			&it.SourceURL, &it.CreatedAt, &it.UpdatedAt, &it.Kind, &it.ListenKey, &it.DurationSeconds,
			&it.ThumbnailKey, &it.Summary, &it.Tags, &it.Chapters, &it.Language, &it.ListenSince)
		return it, err
	})
}

// CatalogCategory is a category with how many titles it has.
type CatalogCategory struct {
	Name   string
	Titles int
}

// CatalogCategories lists the categories of the titles that can be listened
// to, the largest first.
func (s *Store) CatalogCategories(ctx context.Context) ([]CatalogCategory, error) {
	rows, err := s.db.Query(ctx,
		`SELECT c.category, COUNT(*)
		 FROM catalog_entries c
		 JOIN media_assets a ON a.id = c.asset_id AND a.status = $1
		 WHERE c.category <> '' AND EXISTS (SELECT 1 FROM artifacts WHERE asset_id = c.asset_id AND type = $2)
		 GROUP BY c.category ORDER BY COUNT(*) DESC, c.category`,
		domain.AssetReady, domain.ArtifactListen)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (CatalogCategory, error) {
		var c CatalogCategory
		err := r.Scan(&c.Name, &c.Titles)
		return c, err
	})
}

const scriptColumns = `asset_id, mode, minutes, language, voice, provider, gender, chapters, model, narration, narrator,
	narration_seconds, characters, created_at, updated_at`

// GetScript returns a text asset's script and narration (empty until the
// jobs have run); ErrNotFound for an asset that is not a text.
func (s *Store) GetScript(ctx context.Context, assetID string) (domain.Script, error) {
	var sc domain.Script
	err := s.db.QueryRow(ctx, `SELECT `+scriptColumns+` FROM scripts WHERE asset_id = $1`, assetID).Scan(
		&sc.AssetID, &sc.Mode, &sc.Minutes, &sc.Language, &sc.Voice, &sc.Provider, &sc.Gender, &sc.Chapters, &sc.Model, &sc.Narration,
		&sc.Narrator, &sc.NarrationSeconds, &sc.Characters, &sc.CreatedAt, &sc.UpdatedAt)
	return sc, notFound(err)
}
