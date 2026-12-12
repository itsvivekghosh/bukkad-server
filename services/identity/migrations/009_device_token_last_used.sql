-- Add last_used_at column to device_tokens for tracking token usage.
ALTER TABLE device_tokens ADD COLUMN IF NOT EXISTS last_used_at TIMESTAMPTZ;
