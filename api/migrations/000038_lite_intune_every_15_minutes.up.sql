-- Intune is read as often as user networks are scanned (15 minutes), so new
-- devices are matched, and approved when that is switched on, within a scan.
-- Only the old default moves; an interval an Admin chose stays.
UPDATE settings SET value = '15'::jsonb, updated_at = now()
WHERE key = 'intune.interval_minutes' AND value = '60'::jsonb;
