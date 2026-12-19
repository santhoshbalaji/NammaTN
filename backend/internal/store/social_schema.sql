-- Citizen-posted X accountability. NammaTN never posts to X itself: a citizen
-- presses "Post" in X's own composer (web intent) from their own account, so
-- tagging officials is ordinary user speech, not API automation. NammaTN only
-- (1) suggests the responsible recipients, (2) records the post links citizens
-- paste back (checked through X's public oEmbed endpoint), and (3) shows the
-- public X timeline + escalation stage on the issue page.

-- Projection of verified, active directory agencies into routable
-- department/jurisdiction rows (maintained by syncSocialAgencyHandles).
CREATE TABLE IF NOT EXISTS social_x_handles (
  id BIGSERIAL PRIMARY KEY,
  handle TEXT NOT NULL CHECK (handle ~ '^[A-Za-z0-9_]{1,15}$'),
  label TEXT NOT NULL,
  department_slug TEXT NOT NULL REFERENCES departments(slug),
  district_id INTEGER REFERENCES districts(id),
  local_body_id INTEGER REFERENCES local_bodies(id),
  source_url TEXT NOT NULL,
  verified_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  verified_by UUID REFERENCES users(id) ON DELETE SET NULL,
  active BOOLEAN NOT NULL DEFAULT true,
  -- Retained for directory compatibility; tagging suggestions do not depend on it.
  mentions_allowed BOOLEAN NOT NULL DEFAULT false
);
-- Optional narrowing to specific issue categories ('{}' = all of the department's).
ALTER TABLE social_x_handles ADD COLUMN IF NOT EXISTS category_slugs TEXT[] NOT NULL DEFAULT '{}';
CREATE UNIQUE INDEX IF NOT EXISTS social_x_handle_scope ON social_x_handles
  (lower(handle),department_slug,COALESCE(district_id,0),COALESCE(local_body_id,0));

-- Elected and executive office-holders (CM's office, CM, ministers, MLAs).
-- People change after elections and reshuffles, so these are keyed by the
-- office (kind + AC number / minister name) and carry their own evidence.
CREATE TABLE IF NOT EXISTS x_official_handles (
  id BIGSERIAL PRIMARY KEY,
  kind TEXT NOT NULL CHECK (kind IN ('cm_office','chief_minister','minister','mla')),
  name TEXT NOT NULL,
  ac_number INTEGER,
  party TEXT NOT NULL DEFAULT '',
  handle TEXT NOT NULL DEFAULT '' CHECK (handle='' OR handle ~ '^[A-Za-z0-9_]{1,15}$'),
  status TEXT NOT NULL DEFAULT 'unresolved' CHECK (status IN ('verified','candidate','unresolved')),
  source_urls JSONB NOT NULL DEFAULT '[]'::jsonb,
  evidence TEXT NOT NULL DEFAULT '',
  notes TEXT NOT NULL DEFAULT '',
  active BOOLEAN NOT NULL DEFAULT true,
  seed_hash TEXT NOT NULL DEFAULT '',
  admin_edited BOOLEAN NOT NULL DEFAULT false,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_by UUID REFERENCES users(id) ON DELETE SET NULL,
  CHECK (status='unresolved' OR handle<>''),
  CHECK (status<>'verified' OR (source_urls<>'[]'::jsonb AND evidence<>''))
);
CREATE UNIQUE INDEX IF NOT EXISTS x_official_handles_office ON x_official_handles
  (kind, COALESCE(ac_number,0), lower(name));

-- Posts citizens made on X about an issue (one row per X post).
CREATE TABLE IF NOT EXISTS issue_x_posts (
  id BIGSERIAL PRIMARY KEY,
  issue_id INTEGER NOT NULL REFERENCES issues(id) ON DELETE CASCADE,
  post_id TEXT NOT NULL UNIQUE CHECK (post_id ~ '^[0-9]{1,25}$'),
  stage TEXT NOT NULL CHECK (stage IN ('initial','followup','escalation_minister','escalation_cm','resolution','supporter')),
  author_handle TEXT NOT NULL,
  author_name TEXT NOT NULL DEFAULT '',
  text TEXT NOT NULL DEFAULT '',
  mentions TEXT[] NOT NULL DEFAULT '{}',
  by_reporter BOOLEAN NOT NULL DEFAULT false,
  recorded_by UUID REFERENCES users(id) ON DELETE SET NULL,
  recorded_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  removed_at TIMESTAMPTZ,
  removed_reason TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS issue_x_posts_issue ON issue_x_posts (issue_id, recorded_at);

-- Replies / quote posts by officials (or anyone) answering the issue's posts.
CREATE TABLE IF NOT EXISTS issue_x_responses (
  id BIGSERIAL PRIMARY KEY,
  issue_id INTEGER NOT NULL REFERENCES issues(id) ON DELETE CASCADE,
  post_id TEXT NOT NULL UNIQUE CHECK (post_id ~ '^[0-9]{1,25}$'),
  author_handle TEXT NOT NULL,
  author_name TEXT NOT NULL DEFAULT '',
  text TEXT NOT NULL DEFAULT '',
  official BOOLEAN NOT NULL DEFAULT false,
  official_label TEXT NOT NULL DEFAULT '',
  recorded_by UUID REFERENCES users(id) ON DELETE SET NULL,
  recorded_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  removed_at TIMESTAMPTZ,
  removed_reason TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS issue_x_responses_issue ON issue_x_responses (issue_id, recorded_at);

-- One escalation reminder per issue and stage.
CREATE TABLE IF NOT EXISTS issue_x_reminders (
  issue_id INTEGER NOT NULL REFERENCES issues(id) ON DELETE CASCADE,
  stage TEXT NOT NULL,
  sent_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (issue_id, stage)
);

-- Branded share card (landscape, Open Graph) rendered in the reporter's browser
-- and uploaded to our own media bucket; /i/{id} serves it as og:image.
CREATE TABLE IF NOT EXISTS issue_x_cards (
  issue_id INTEGER PRIMARY KEY REFERENCES issues(id) ON DELETE CASCADE,
  image_url TEXT NOT NULL,
  stage TEXT NOT NULL,
  updated_by UUID REFERENCES users(id) ON DELETE SET NULL,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Citizen feedback on tags, studied by admins to improve the directories.
-- (1) What we suggested vs what the citizen actually tagged, per issue/user/
--     stage: from the composer when they press Post, and from the linked post
--     itself (authoritative, includes edits made inside X's composer).
CREATE TABLE IF NOT EXISTS x_tag_edits (
  id BIGSERIAL PRIMARY KEY,
  issue_id INTEGER NOT NULL REFERENCES issues(id) ON DELETE CASCADE,
  user_id UUID REFERENCES users(id) ON DELETE SET NULL,
  stage TEXT NOT NULL,
  origin TEXT NOT NULL CHECK (origin IN ('composer','post')),
  suggested TEXT[] NOT NULL DEFAULT '{}',
  used TEXT[] NOT NULL DEFAULT '{}',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS x_tag_edits_once ON x_tag_edits (issue_id, COALESCE(user_id,'00000000-0000-0000-0000-000000000000'::uuid), stage, origin);

-- (2) Explicit reports: a missing office's handle, or a suggested tag that is wrong.
CREATE TABLE IF NOT EXISTS x_handle_suggestions (
  id BIGSERIAL PRIMARY KEY,
  issue_id INTEGER REFERENCES issues(id) ON DELETE SET NULL,
  user_id UUID REFERENCES users(id) ON DELETE SET NULL,
  kind TEXT NOT NULL CHECK (kind IN ('missing','wrong')),
  office_role TEXT NOT NULL,
  office_label TEXT NOT NULL,
  handle TEXT NOT NULL DEFAULT '' CHECK (handle='' OR handle ~ '^[A-Za-z0-9_]{1,15}$'),
  current_handle TEXT NOT NULL DEFAULT '',
  source_url TEXT NOT NULL DEFAULT '',
  note TEXT NOT NULL DEFAULT '',
  department_slug TEXT NOT NULL DEFAULT '',
  district_id INTEGER,
  local_body_id INTEGER,
  ac_number INTEGER,
  status TEXT NOT NULL DEFAULT 'new' CHECK (status IN ('new','accepted','rejected')),
  review_note TEXT NOT NULL DEFAULT '',
  reviewed_by UUID REFERENCES users(id) ON DELETE SET NULL,
  reviewed_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS x_handle_suggestions_once ON x_handle_suggestions
  (COALESCE(issue_id,0), COALESCE(user_id,'00000000-0000-0000-0000-000000000000'::uuid), kind, lower(office_label), lower(handle), lower(current_handle));
CREATE INDEX IF NOT EXISTS x_handle_suggestions_status ON x_handle_suggestions (status, created_at DESC);
