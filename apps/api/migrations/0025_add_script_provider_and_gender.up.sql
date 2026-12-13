-- The text-to-speech provider and the kind of voice a text asked for
-- (docs/adr/0048). Empty: the AI worker's default provider, and the
-- provider's configured voice.
ALTER TABLE scripts
    ADD COLUMN provider TEXT NOT NULL DEFAULT '',
    ADD COLUMN gender TEXT NOT NULL DEFAULT '';
