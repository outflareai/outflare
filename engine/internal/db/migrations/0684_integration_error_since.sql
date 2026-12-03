-- Failing connections (connector.failing alert): when a connection's
-- current run of failed checks began, so its brand hears once per run and
-- a connection that works again and then fails starts a new one.
ALTER TABLE integrations
    -- When the connection last went from connected to error; null while
    -- it is connected.
    ADD COLUMN error_since timestamptz;

-- Connections already failing count from when they were last checked.
UPDATE integrations SET error_since = COALESCE(last_checked_at, updated_at) WHERE status = 'error';

CREATE INDEX integrations_error_since_idx ON integrations (error_since) WHERE status = 'error';
