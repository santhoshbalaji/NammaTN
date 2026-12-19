-- Sub-Collectors / Revenue Divisional Officers per revenue division.
-- Best-effort scraped from district NIC site revenue pages via
-- "Sync officials" on the Revenue Jurisdiction page.

CREATE TABLE IF NOT EXISTS division_officers (
  id          SERIAL PRIMARY KEY,
  division_id INTEGER NOT NULL UNIQUE REFERENCES revenue_divisions (id) ON DELETE CASCADE,
  name        TEXT NOT NULL,
  designation TEXT NOT NULL DEFAULT '',
  phone       TEXT,
  email       TEXT,
  source      TEXT,
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
