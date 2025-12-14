DROP TABLE IF EXISTS api_usage;
ALTER TABLE users DROP COLUMN IF EXISTS monthly_usage_usd;
ALTER TABLE users DROP COLUMN IF EXISTS usage_limit_usd;
ALTER TABLE users DROP COLUMN IF EXISTS usage_reset_at;
