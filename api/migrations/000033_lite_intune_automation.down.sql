DELETE FROM alerts WHERE alert_type IN ('device_left_intune', 'noncompliant_device');
ALTER TABLE alerts DROP CONSTRAINT alerts_alert_type_check;
ALTER TABLE alerts ADD CONSTRAINT alerts_alert_type_check CHECK (alert_type IN ('unknown_device', 'unregistered_static',
  'register_misuse', 'unknown_server_ip', 'ip_conflict', 'server_down', 'server_mac_changed', 'rejected_device', 'private_mac_device',
  'server_slow'));
ALTER TABLE devices DROP COLUMN intune_seen_at;
ALTER TABLE sightings DROP COLUMN intune_department;
ALTER TABLE settings DROP CONSTRAINT settings_intune_switches;
DELETE FROM settings WHERE key IN ('intune.auto_approve', 'intune.sync_owners', 'intune.disable_leavers');
