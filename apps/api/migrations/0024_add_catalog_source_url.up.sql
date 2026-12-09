-- Where a title came from (docs/adr/0047): the page of a news article read
-- or summarized, for the listening app to link back to. Empty for none.
ALTER TABLE catalog_entries ADD COLUMN source_url TEXT NOT NULL DEFAULT '';
