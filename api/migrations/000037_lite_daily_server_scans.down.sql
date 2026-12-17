CREATE OR REPLACE FUNCTION seen_window() RETURNS interval LANGUAGE sql STABLE AS $$
  SELECT make_interval(mins => GREATEST(10, 2 * GREATEST(
    COALESCE((SELECT (value #>> '{}')::integer FROM settings WHERE key = 'scan.interval_minutes'), 15),
    COALESCE((SELECT (value #>> '{}')::integer FROM settings WHERE key = 'scan.server_interval_minutes'), 10))))
$$;

UPDATE settings SET value = '10' WHERE key = 'scan.server_interval_minutes' AND value = '1440';
