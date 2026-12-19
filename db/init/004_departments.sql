-- Government of Tamil Nadu departments and their organisation hierarchy.
-- Department -> org_members (self-referencing tree: Minister -> Secretary -> HOD -> field officers)

CREATE TABLE IF NOT EXISTS departments (
  id SERIAL PRIMARY KEY,
  slug TEXT NOT NULL UNIQUE,
  name TEXT NOT NULL,
  short_name TEXT,
  category TEXT NOT NULL,
  description TEXT,
  headquarters TEXT,
  website TEXT,
  source_url TEXT,
  display_order INTEGER NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS org_members (
  id SERIAL PRIMARY KEY,
  department_id INTEGER NOT NULL REFERENCES departments (id) ON DELETE CASCADE,
  parent_id INTEGER REFERENCES org_members (id) ON DELETE CASCADE,
  name TEXT,              -- incumbent; NULL when the post's office-holder is not published
  designation TEXT NOT NULL,
  level TEXT NOT NULL,    -- Minister | Secretary | HOD | Senior | Officer | Field
  email TEXT,
  phone TEXT,
  office TEXT,
  position INTEGER NOT NULL DEFAULT 0,  -- order among siblings
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_org_members_department ON org_members (department_id);
CREATE INDEX IF NOT EXISTS idx_org_members_parent ON org_members (parent_id);
