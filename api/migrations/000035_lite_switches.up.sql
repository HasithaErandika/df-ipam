-- Switches read over SNMP (System > Switches), read-only: their ARP tables add
-- evidence like the FortiGate's, and their MAC address tables say which switch
-- port each device is on. Credentials are encrypted with SECRET_ENCRYPTION_KEY.
CREATE TABLE switches (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  name           text NOT NULL CHECK (btrim(name) <> '' AND length(name) <= 120),
  address        inet NOT NULL UNIQUE CHECK (family(address) = 4 AND masklen(address) = 32),
  port           integer NOT NULL DEFAULT 161 CHECK (port BETWEEN 1 AND 65535),
  version        text NOT NULL CHECK (version IN ('2c', '3')),
  username       text NOT NULL DEFAULT '' CHECK (length(username) <= 64),      -- SNMPv3
  auth_protocol  text NOT NULL DEFAULT '' CHECK (auth_protocol IN ('', 'SHA', 'SHA256', 'SHA512')),
  priv_protocol  text NOT NULL DEFAULT '' CHECK (priv_protocol IN ('', 'AES', 'AES256')),
  secret         text NOT NULL,                                               -- sealed community or passphrases
  enabled        boolean NOT NULL DEFAULT true,
  last_read_at   timestamptz,
  last_ok_at     timestamptz,
  last_error     text NOT NULL DEFAULT '',
  macs           integer NOT NULL DEFAULT 0,
  arp_entries    integer NOT NULL DEFAULT 0,
  neighbours     jsonb NOT NULL DEFAULT '[]'::jsonb,                          -- LLDP: [{port, name}]
  created_by     uuid REFERENCES users(id),
  updated_by     uuid REFERENCES users(id),
  created_at     timestamptz NOT NULL DEFAULT now(),
  updated_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX switches_created_by_idx ON switches (created_by);
CREATE INDEX switches_updated_by_idx ON switches (updated_by);
CREATE TRIGGER switches_updated BEFORE UPDATE ON switches FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Where each MAC was last found: the switch, its port name and VLAN.
ALTER TABLE sightings ADD COLUMN switch_id uuid REFERENCES switches(id) ON DELETE SET NULL,
  ADD COLUMN switch_port text NOT NULL DEFAULT '',
  ADD COLUMN switch_vlan integer,
  ADD COLUMN switch_seen_at timestamptz;
CREATE INDEX sightings_switch_idx ON sightings (switch_id);

ALTER TABLE switches ENABLE ROW LEVEL SECURITY;
CREATE POLICY dfipam_app_all ON switches TO dfipam_app USING (true) WITH CHECK (true);
GRANT SELECT, INSERT, UPDATE, DELETE ON switches TO dfipam_app;
DO $$
DECLARE r text;
BEGIN
  FOREACH r IN ARRAY ARRAY['anon', 'authenticated'] LOOP
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = r) THEN
      EXECUTE format('REVOKE ALL ON switches FROM %I', r);
    END IF;
  END LOOP;
END $$;

-- Read every 15 minutes when switched on (5 to 1440).
ALTER TABLE settings ADD CONSTRAINT settings_snmp CHECK (
  (key <> 'snmp.enabled' OR jsonb_typeof(value) = 'boolean') AND (key <> 'snmp.interval_minutes' OR jsonb_typeof(value) = 'number'));
