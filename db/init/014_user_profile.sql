-- User profile location fields — links a citizen account to their
-- revenue/electoral jurisdiction so nearby issues can be surfaced to them.
ALTER TABLE users ADD COLUMN IF NOT EXISTS phone      TEXT;
ALTER TABLE users ADD COLUMN IF NOT EXISTS address    TEXT;
ALTER TABLE users ADD COLUMN IF NOT EXISTS district_id              INTEGER REFERENCES districts               (id) ON DELETE SET NULL;
ALTER TABLE users ADD COLUMN IF NOT EXISTS taluk_id                 INTEGER REFERENCES taluks                  (id) ON DELETE SET NULL;
ALTER TABLE users ADD COLUMN IF NOT EXISTS village_id               INTEGER REFERENCES villages                 (id) ON DELETE SET NULL;
ALTER TABLE users ADD COLUMN IF NOT EXISTS assembly_constituency_id INTEGER REFERENCES assembly_constituencies  (id) ON DELETE SET NULL;
