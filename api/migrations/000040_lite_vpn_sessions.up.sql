-- VPN sessions over time (Firewall > VPN): who connected, from which public
-- address, to which tunnel address, when, until when and how much traffic.
-- The FortiGate's VPN lists are read every 2 minutes while its connection and
-- schedule are on. Evidence only; kept for 400 days.
CREATE TABLE vpn_sessions (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  username     text NOT NULL DEFAULT '' CHECK (length(username) <= 200),
  kind         text NOT NULL CHECK (kind IN ('ssl', 'ipsec')),
  tunnel       text NOT NULL DEFAULT '' CHECK (length(tunnel) <= 120),
  remote_ip    inet,                       -- connected from (public address)
  tunnel_ip    inet CHECK (tunnel_ip IS NULL OR family(tunnel_ip) = 4),
  started_at   timestamptz NOT NULL,       -- the firewall's sign-in time when it gives one
  last_seen_at timestamptz NOT NULL,       -- last read that listed it
  ended_at     timestamptz,                -- the last read that listed it, once a read no longer does
  bytes_in     bigint NOT NULL DEFAULT 0 CHECK (bytes_in >= 0),
  bytes_out    bigint NOT NULL DEFAULT 0 CHECK (bytes_out >= 0),
  CHECK (ended_at IS NULL OR ended_at >= started_at)
);
-- One open row per connection.
CREATE UNIQUE INDEX vpn_sessions_open_idx ON vpn_sessions (kind, username, tunnel_ip, remote_ip) NULLS NOT DISTINCT WHERE ended_at IS NULL;
CREATE INDEX vpn_sessions_started_idx ON vpn_sessions (started_at DESC);
CREATE INDEX vpn_sessions_user_idx ON vpn_sessions (lower(username), started_at DESC);
CREATE INDEX vpn_sessions_tunnel_ip_idx ON vpn_sessions (tunnel_ip);

ALTER TABLE vpn_sessions ENABLE ROW LEVEL SECURITY;
CREATE POLICY dfipam_app_all ON vpn_sessions TO dfipam_app USING (true) WITH CHECK (true);
GRANT SELECT, INSERT, UPDATE, DELETE ON vpn_sessions TO dfipam_app;
DO $$
DECLARE r text;
BEGIN
  FOREACH r IN ARRAY ARRAY['anon', 'authenticated'] LOOP
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = r) THEN
      EXECUTE format('REVOKE ALL ON vpn_sessions FROM %I', r);
    END IF;
  END LOOP;
END $$;
