-- Curation (ADR 0049): what the listening screens need beyond the catalog entry (curation), and
-- what each listener does (progress, rating, saved list), by an anonymous id.
CREATE TABLE title_extras (
    asset_id    UUID PRIMARY KEY REFERENCES media_assets(id) ON DELETE CASCADE,
    year        INTEGER NOT NULL DEFAULT 0,
    genre       TEXT NOT NULL DEFAULT '',
    cover_lines TEXT[] NOT NULL DEFAULT '{}',
    cover_tone  TEXT NOT NULL DEFAULT '',
    featured    BOOLEAN NOT NULL DEFAULT false,
    -- {"uol": {...}, "film": {...}}
    links       JSONB NOT NULL DEFAULT '{}',
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE listener_progress (
    listener   TEXT NOT NULL,
    asset_id   UUID NOT NULL REFERENCES media_assets(id) ON DELETE CASCADE,
    position   DOUBLE PRECISION NOT NULL DEFAULT 0,
    finished   BOOLEAN NOT NULL DEFAULT false,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (listener, asset_id)
);

CREATE TABLE listener_ratings (
    listener   TEXT NOT NULL,
    asset_id   UUID NOT NULL REFERENCES media_assets(id) ON DELETE CASCADE,
    stars      SMALLINT NOT NULL CHECK (stars BETWEEN 1 AND 5),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (listener, asset_id)
);

CREATE TABLE listener_saved (
    listener   TEXT NOT NULL,
    asset_id   UUID NOT NULL REFERENCES media_assets(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (listener, asset_id)
);
