-- Add reply_to_id column
ALTER TABLE IF EXISTS messages
ADD COLUMN IF NOT EXISTS reply_to_id UUID;