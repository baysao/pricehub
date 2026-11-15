DROP TABLE IF EXISTS projects;
DROP TABLE IF EXISTS memberships;
DROP TABLE IF EXISTS workspaces;

-- legacy_role was provisional (0001 comment); the membership join replaces it.
-- Restoring it here would fake history, so the down migration leaves it gone.
