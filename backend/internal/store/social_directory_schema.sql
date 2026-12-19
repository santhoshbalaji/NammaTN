CREATE TABLE IF NOT EXISTS social_x_agencies (
  id BIGSERIAL PRIMARY KEY,
  seed_key TEXT UNIQUE,
  data JSONB NOT NULL CHECK (jsonb_typeof(data)='object'),
  revision INTEGER NOT NULL DEFAULT 1,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_by UUID REFERENCES users(id) ON DELETE SET NULL
);
CREATE TABLE IF NOT EXISTS social_x_agency_history (
  id BIGSERIAL PRIMARY KEY,
  agency_id BIGINT NOT NULL REFERENCES social_x_agencies(id),
  revision INTEGER NOT NULL,
  action TEXT NOT NULL,
  changed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  changed_by UUID REFERENCES users(id) ON DELETE SET NULL,
  snapshot JSONB NOT NULL,
  UNIQUE(agency_id,revision)
);
ALTER TABLE social_x_agencies ADD COLUMN IF NOT EXISTS seed_hash TEXT NOT NULL DEFAULT '';
ALTER TABLE social_x_agencies ADD COLUMN IF NOT EXISTS admin_edited BOOLEAN NOT NULL DEFAULT false;
-- Preserve edits even after the editor's account is deleted (the FK becomes NULL).
UPDATE social_x_agencies a SET admin_edited=true WHERE NOT admin_edited AND
  (updated_by IS NOT NULL OR EXISTS(SELECT 1 FROM social_x_agency_history h
    WHERE h.agency_id=a.id AND h.action IN ('created','updated','archived')));
ALTER TABLE social_x_handles ADD COLUMN IF NOT EXISTS agency_id BIGINT REFERENCES social_x_agencies(id);
CREATE INDEX IF NOT EXISTS social_x_handles_agency ON social_x_handles(agency_id);

-- Preserve any directory entries created before the master page existed.
INSERT INTO social_x_agencies(seed_key,data)
SELECT 'legacy-handle-'||id, jsonb_build_object(
  'name',label,'kind','agency','governmentLevel','state',
  'scope',CASE WHEN local_body_id IS NOT NULL THEN 'local_body' WHEN district_id IS NOT NULL THEN 'district' ELSE 'state' END,
  'departmentSlugs',jsonb_build_array(department_slug),'districtId',COALESCE(district_id,0),
  'localBodyId',COALESCE(local_body_id,0),'officialWebsite',source_url,
  'handle',handle,'verificationStatus','verified','sourceUrls',jsonb_build_array(source_url),
  'evidenceNote','Previously verified by an administrator using the linked source.','verifiedAt',verified_at,'active',active,'mentionsAllowed',mentions_allowed,
  'notes','Migrated from the original handle directory. Review the agency classification and official website.')
FROM social_x_handles WHERE agency_id IS NULL
ON CONFLICT(seed_key) DO NOTHING;
UPDATE social_x_handles h SET agency_id=a.id FROM social_x_agencies a
WHERE h.agency_id IS NULL AND a.seed_key='legacy-handle-'||h.id;
