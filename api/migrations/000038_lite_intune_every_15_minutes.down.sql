UPDATE settings SET value = '60'::jsonb, updated_at = now()
WHERE key = 'intune.interval_minutes' AND value = '15'::jsonb;
