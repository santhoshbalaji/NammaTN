-- Reporter-controlled issue visibility.
--
-- A hidden issue (is_public = FALSE) is visible only to the citizen who reported
-- it (in "My reports" + its detail page) and is excluded from every public
-- surface: the issues list, the map, the accountability leaderboard, the official
-- triage queue, and public stats. The reporter can toggle it back to public.
--
-- Mirrored in Go (IssueStore.EnsureSchema) for existing volumes.

ALTER TABLE issues ADD COLUMN IF NOT EXISTS is_public BOOLEAN NOT NULL DEFAULT TRUE;
CREATE INDEX IF NOT EXISTS idx_issues_public ON issues (is_public) WHERE is_public;
