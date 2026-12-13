-- Listening (docs/adr/0045): videos, sound files and texts all become titles
-- to listen to.
--
-- kind: what the asset is, which decides its pipeline
-- (jobcontracts.Pipelines). Every asset before this was a video.
ALTER TABLE media_assets
    ADD COLUMN kind TEXT NOT NULL DEFAULT 'video' CHECK (kind IN ('video', 'audio', 'text'));

-- How an asset shows in the listening catalog. An asset without an entry is
-- not in the catalog.
CREATE TABLE catalog_entries (
    asset_id    UUID PRIMARY KEY REFERENCES media_assets(id) ON DELETE CASCADE,
    title       TEXT NOT NULL,
    author      TEXT NOT NULL DEFAULT '',
    category    TEXT NOT NULL DEFAULT '',
    format      TEXT NOT NULL CHECK (format IN ('microbook', 'audiobook', 'podcast', 'documentary', 'article')),
    -- Empty: the catalog shows the analysis' summary.
    description TEXT NOT NULL DEFAULT '',
    -- An image's address (http or https); empty for none.
    cover_url   TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_catalog_entries_category ON catalog_entries (category);

-- A text asset's script and its narration. The settings are written with
-- the asset; write-script fills chapters, synthesize-speech fills narration.
--   chapters:  [{"title": "...", "paragraphs": ["...", "..."]}]
--   narration: [{"title": "...", "start": 0.0, "end": 61.2,
--                "paragraphs": [{"start": 2.1, "end": 14.8, "text": "..."}]}]
--              (seconds in the narration; the title is read first)
CREATE TABLE scripts (
    asset_id          UUID PRIMARY KEY REFERENCES media_assets(id) ON DELETE CASCADE,
    mode              TEXT NOT NULL CHECK (mode IN ('summary', 'full')),
    minutes           INTEGER NOT NULL DEFAULT 12 CHECK (minutes BETWEEN 3 AND 30),
    language          TEXT NOT NULL DEFAULT 'pt',
    -- The text-to-speech voice; empty for the worker's default.
    voice             TEXT NOT NULL DEFAULT '',
    chapters          JSONB NOT NULL DEFAULT '[]',
    model             TEXT NOT NULL DEFAULT '',
    script_job_id     UUID REFERENCES processing_jobs(id) ON DELETE SET NULL,
    narration         JSONB NOT NULL DEFAULT '[]',
    -- Who spoke it: "provider/voice".
    narrator          TEXT NOT NULL DEFAULT '',
    narration_seconds DOUBLE PRECISION NOT NULL DEFAULT 0,
    characters        INTEGER NOT NULL DEFAULT 0,
    narration_job_id  UUID REFERENCES processing_jobs(id) ON DELETE SET NULL,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
