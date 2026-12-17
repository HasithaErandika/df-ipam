-- What each software read adds: the system's own facts (host name, kernel,
-- architecture, CPUs, memory, uptime) and what changed since the read before
-- (packages added, removed or with a new version).
ALTER TABLE server_software
  ADD COLUMN facts   jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(facts) = 'object'),
  ADD COLUMN changes jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(changes) = 'object');
CREATE INDEX server_software_read_at_idx ON server_software (read_at);
