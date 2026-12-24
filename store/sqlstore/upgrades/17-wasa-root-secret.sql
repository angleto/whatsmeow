-- v17 (compatible with v8+): Remember the active WASA root secret per bot (multitenant)
--
-- Upstream numbers this file 16, which this fork already uses for
-- 16-security-improvements.sql.
ALTER TABLE whatsmeow_chat_settings ADD COLUMN IF NOT EXISTS wasa_root_secret_id TEXT NOT NULL DEFAULT '';
