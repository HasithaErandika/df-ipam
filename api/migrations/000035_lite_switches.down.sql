ALTER TABLE settings DROP CONSTRAINT settings_snmp;
DELETE FROM settings WHERE key IN ('snmp.enabled', 'snmp.interval_minutes');
ALTER TABLE sightings DROP COLUMN switch_id, DROP COLUMN switch_port, DROP COLUMN switch_vlan, DROP COLUMN switch_seen_at;
DROP TABLE switches;
