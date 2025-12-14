CREATE TABLE IF NOT EXISTS api_usage (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  audio_duration_seconds int NOT NULL DEFAULT 0,
  cost_usd decimal(10,6) NOT NULL DEFAULT 0,
  detected_language text,
  created_at timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE users ADD COLUMN IF NOT EXISTS monthly_usage_usd decimal(10,4) NOT NULL DEFAULT 0;
ALTER TABLE users ADD COLUMN IF NOT EXISTS usage_limit_usd decimal(10,4) NOT NULL DEFAULT 1.00;
ALTER TABLE users ADD COLUMN IF NOT EXISTS usage_reset_at timestamptz;

CREATE INDEX IF NOT EXISTS idx_api_usage_user_id ON api_usage(user_id);
CREATE INDEX IF NOT EXISTS idx_api_usage_created_at ON api_usage(created_at);
