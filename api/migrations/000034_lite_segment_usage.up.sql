-- Address use per segment per day, so a DHCP pool filling up shows before it
-- runs out. Written after each scan: the day's highest counts are kept. Kept
-- for two years.
CREATE TABLE segment_usage (
  segment_id uuid NOT NULL REFERENCES segments(id) ON DELETE CASCADE,
  day        date NOT NULL,
  registered integer NOT NULL CHECK (registered >= 0),  -- register entries
  seen       integer NOT NULL CHECK (seen >= 0),        -- addresses answering at once, at the day's peak
  pool_size  integer CHECK (pool_size >= 0),            -- NULL without a DHCP pool
  pool_used  integer CHECK (pool_used >= 0),            -- pool addresses answering at once, at the day's peak
  PRIMARY KEY (segment_id, day)
);
CREATE INDEX segment_usage_day_idx ON segment_usage (day);

ALTER TABLE segment_usage ENABLE ROW LEVEL SECURITY;
CREATE POLICY dfipam_app_all ON segment_usage TO dfipam_app USING (true) WITH CHECK (true);
GRANT SELECT, INSERT, UPDATE, DELETE ON segment_usage TO dfipam_app;
DO $$
DECLARE r text;
BEGIN
  FOREACH r IN ARRAY ARRAY['anon', 'authenticated'] LOOP
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = r) THEN
      EXECUTE format('REVOKE ALL ON segment_usage FROM %I', r);
    END IF;
  END LOOP;
END $$;
