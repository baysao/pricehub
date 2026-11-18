-- 0008 down: drop the consent columns added in 0008_user_consent.up.sql.
ALTER TABLE users DROP COLUMN accepted_tos_at;
ALTER TABLE users DROP COLUMN accepted_tos_version;
