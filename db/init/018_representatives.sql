-- Elected representatives (MLA / MP) as platform accounts.
--
-- An admin links a user account to the constituency they represent: an MLA to an
-- assembly constituency, or an MP to a parliamentary constituency. The
-- representative then gets a login-gated workspace scoped to their constituency
-- (issues in their AC, or in the districts of their PC) and can post badged
-- replies ("MLA · {name}" / "MP · {name}"). They cannot change issue status —
-- community peer-verification stays the source of truth.
--
-- Mirrored in Go (RepresentativeStore.EnsureSchema) for existing volumes.

INSERT INTO roles (name) VALUES ('representative') ON CONFLICT (name) DO NOTHING;

CREATE TABLE IF NOT EXISTS representative_assignments (
  id            SERIAL PRIMARY KEY,
  user_id       UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  kind          TEXT NOT NULL CHECK (kind IN ('mla', 'mp')),
  ac_id         INTEGER REFERENCES assembly_constituencies (id) ON DELETE CASCADE,
  pc_id         INTEGER REFERENCES parliamentary_constituencies (id) ON DELETE CASCADE,
  display_label TEXT NOT NULL DEFAULT '',
  active        BOOLEAN NOT NULL DEFAULT TRUE,
  created_by    UUID REFERENCES users (id) ON DELETE SET NULL,
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  revoked_at    TIMESTAMPTZ,
  CONSTRAINT rep_target CHECK ((kind = 'mla' AND ac_id IS NOT NULL) OR (kind = 'mp' AND pc_id IS NOT NULL))
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_rep_assign_unique
  ON representative_assignments (user_id, kind, COALESCE(ac_id, 0), COALESCE(pc_id, 0)) WHERE active;
CREATE INDEX IF NOT EXISTS idx_rep_assign_user ON representative_assignments (user_id) WHERE active;
CREATE INDEX IF NOT EXISTS idx_rep_assign_ac   ON representative_assignments (ac_id) WHERE active;
CREATE INDEX IF NOT EXISTS idx_rep_assign_pc   ON representative_assignments (pc_id) WHERE active;

-- Differentiates the badge on an issue reply: government official vs MLA vs MP.
ALTER TABLE issue_updates ADD COLUMN IF NOT EXISTS official_kind TEXT NOT NULL DEFAULT 'official';
