-- Installed software read from a server over SSH, when a person asks
-- (Servers > a server > Software). The username and password are typed for
-- each read and never stored. The server's SSH host key fingerprint is kept
-- so a later read refuses a different machine answering at the address.
CREATE TABLE server_software (
  ip_address_id uuid PRIMARY KEY REFERENCES ip_addresses(id) ON DELETE CASCADE,
  os            text NOT NULL DEFAULT '' CHECK (length(os) <= 200),
  source        text NOT NULL DEFAULT '' CHECK (source IN ('', 'dpkg', 'rpm', 'apk', 'windows')),
  packages      jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(packages) = 'array'), -- [{name, version, publisher}]
  package_count integer NOT NULL DEFAULT 0 CHECK (package_count >= 0),
  ssh_user      text NOT NULL DEFAULT '' CHECK (length(ssh_user) <= 64),
  ssh_port      integer NOT NULL DEFAULT 22 CHECK (ssh_port BETWEEN 1 AND 65535),
  ssh_host_key  text NOT NULL DEFAULT '' CHECK (length(ssh_host_key) <= 120),
  read_at       timestamptz NOT NULL DEFAULT now(),
  read_by       uuid REFERENCES users(id)
);

ALTER TABLE server_software ENABLE ROW LEVEL SECURITY;
CREATE POLICY dfipam_app_all ON server_software TO dfipam_app USING (true) WITH CHECK (true);
GRANT SELECT, INSERT, UPDATE, DELETE ON server_software TO dfipam_app;
DO $$
DECLARE r text;
BEGIN
  FOREACH r IN ARRAY ARRAY['anon', 'authenticated'] LOOP
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = r) THEN
      EXECUTE format('REVOKE ALL ON server_software FROM %I', r);
    END IF;
  END LOOP;
END $$;
