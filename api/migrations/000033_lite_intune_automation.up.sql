-- System > Microsoft Intune can act on what Intune and Entra ID say, each switch
-- off until an Admin turns it on: approve pending devices Intune lists with a
-- primary user, keep approved devices' owners and departments in step, and
-- deactivate people whose Entra ID account is disabled.
ALTER TABLE settings ADD CONSTRAINT settings_intune_switches CHECK (
  key NOT IN ('intune.auto_approve', 'intune.sync_owners', 'intune.disable_leavers') OR jsonb_typeof(value) = 'boolean');

-- The department of the device's Intune primary user, from Entra ID.
ALTER TABLE sightings ADD COLUMN intune_department text NOT NULL DEFAULT '';

-- When a successful Intune read last listed the device. A device that was in
-- Intune and missed the latest read has left it.
ALTER TABLE devices ADD COLUMN intune_seen_at timestamptz;

-- An approved device that left Intune, and one Intune says is not compliant
-- or not encrypted.
ALTER TABLE alerts DROP CONSTRAINT alerts_alert_type_check;
ALTER TABLE alerts ADD CONSTRAINT alerts_alert_type_check CHECK (alert_type IN ('unknown_device', 'unregistered_static',
  'register_misuse', 'unknown_server_ip', 'ip_conflict', 'server_down', 'server_mac_changed', 'rejected_device', 'private_mac_device',
  'server_slow', 'device_left_intune', 'noncompliant_device'));
