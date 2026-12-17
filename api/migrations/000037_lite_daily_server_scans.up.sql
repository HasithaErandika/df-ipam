-- Server networks are swept once a day by default (was every 10 minutes).
-- Only a value still at the old default changes; anything an Admin chose stays.
UPDATE settings SET value = '1440' WHERE key = 'scan.server_interval_minutes' AND value = '10';

-- "Seen recently" follows the user-network schedule only, so a daily server
-- sweep doesn't stretch it to two days everywhere. Server health comes from
-- the server checks, which keep their own schedule.
CREATE OR REPLACE FUNCTION seen_window() RETURNS interval LANGUAGE sql STABLE AS $$
  SELECT make_interval(mins => GREATEST(10, 2 *
    COALESCE((SELECT (value #>> '{}')::integer FROM settings WHERE key = 'scan.interval_minutes'), 15)))
$$;
