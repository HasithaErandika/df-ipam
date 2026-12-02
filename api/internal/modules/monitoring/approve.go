package monitoring

// intuneNowSQL is each device's newest Intune record: its primary user, their
// department as named in Departments, the Intune device name and OS. It is
// shared by automatic approval and the owner sync.
const intuneNowSQL = `SELECT DISTINCT ON (d.id) d.id, d.status, d.name, d.owner, d.department, d.device_type, d.platform, s.intune_device,
		s.intune_user, COALESCE(NULLIF(s.intune_user_name, ''), s.intune_user) AS intune_owner, lower(s.intune_os) AS os,
		COALESCE(dep.name, '') AS intune_department
	FROM devices d JOIN sightings s ON s.mac = d.mac
	LEFT JOIN departments dep ON lower(dep.name) = lower(s.intune_department)
	WHERE s.intune_seen_at IS NOT NULL AND s.intune_user <> ''
	ORDER BY d.id, s.intune_seen_at DESC`

// autoApproveSQL approves pending devices that Microsoft Intune lists with a
// primary user, when an Admin turned on System > Microsoft Intune > "Approve
// Intune devices automatically". The Intune match (by Wi-Fi or Ethernet MAC,
// or by a computer name only one Intune device has) is already on the device's
// sightings. It fills only what is blank: the Intune device name, its primary
// user as owner, their Entra ID department when Departments has it, the
// platform from its OS, and the type (a phone for iOS and Android, otherwise a
// laptop). Rejected devices stay rejected. Each approval is audited as the
// system, in the same statement.
const autoApproveSQL = `WITH matched AS (` + intuneNowSQL + `), guessed AS (
	SELECT m.*,
		CASE WHEN os LIKE 'windows%' THEN 'windows' WHEN os LIKE 'mac%' THEN 'macos' WHEN os LIKE 'ios%' OR os LIKE 'ipados%' THEN 'ios'
			WHEN os LIKE 'android%' THEN 'android' WHEN os LIKE 'linux%' THEN 'linux' ELSE '' END AS platform_guess,
		CASE WHEN os LIKE 'ios%' OR os LIKE 'ipados%' OR os LIKE 'android%' THEN 'phone' ELSE 'laptop' END AS type_guess
	FROM matched m
	WHERE m.status = 'pending' AND EXISTS (SELECT 1 FROM settings WHERE key = 'intune.auto_approve' AND value = 'true'::jsonb)
), approved AS (
	UPDATE devices d SET status = 'approved', decided_by = NULL, decided_at = now(),
		name = CASE WHEN d.name = '' THEN left(g.intune_device, 120) ELSE d.name END,
		owner = CASE WHEN d.owner = '' THEN left(g.intune_owner, 120) ELSE d.owner END,
		department = CASE WHEN d.department = '' THEN g.intune_department ELSE d.department END,
		platform = CASE WHEN d.platform = '' THEN g.platform_guess ELSE d.platform END,
		device_type = CASE WHEN d.device_type = 'other' THEN g.type_guess ELSE d.device_type END
	FROM guessed g WHERE d.id = g.id AND d.status = 'pending'
	RETURNING d.id, d.name, d.owner, d.department, d.device_type, d.platform,
		g.name AS old_name, g.owner AS old_owner, g.department AS old_department, g.device_type AS old_type, g.platform AS old_platform
)
INSERT INTO audit_logs (actor_type, action, object_type, object_id, old_values, new_values)
SELECT 'system', 'approved', 'device', id::text,
	jsonb_build_object('status', 'pending', 'name', old_name, 'owner', old_owner, 'department', old_department, 'deviceType', old_type, 'platform', old_platform),
	jsonb_build_object('status', 'approved', 'name', name, 'owner', owner, 'department', department, 'deviceType', device_type, 'platform', platform,
		'reason', 'Listed in Microsoft Intune with a primary user')
FROM approved`

// syncOwnersSQL keeps approved devices' owners as Intune's primary user, and
// their departments as that person's Entra ID department when Departments has
// it, when an Admin turned on "Keep owners and departments in step". An owner
// recorded as the person's email or display name counts as the same person.
// Each change is audited as the system, in the same statement.
const syncOwnersSQL = `WITH matched AS (` + intuneNowSQL + `), changed AS (
	SELECT m.* FROM matched m
	WHERE m.status = 'approved' AND EXISTS (SELECT 1 FROM settings WHERE key = 'intune.sync_owners' AND value = 'true'::jsonb)
	  AND (lower(m.owner) NOT IN (lower(m.intune_owner), m.intune_user) OR (m.intune_department <> '' AND m.department <> m.intune_department))
), updated AS (
	UPDATE devices d SET
		owner = CASE WHEN lower(d.owner) IN (lower(c.intune_owner), c.intune_user) THEN d.owner ELSE left(c.intune_owner, 120) END,
		department = CASE WHEN c.intune_department <> '' THEN c.intune_department ELSE d.department END
	FROM changed c WHERE d.id = c.id AND d.status = 'approved'
	RETURNING d.id, d.owner, d.department, c.owner AS old_owner, c.department AS old_department
)
INSERT INTO audit_logs (actor_type, action, object_type, object_id, old_values, new_values)
SELECT 'system', 'update', 'device', id::text, jsonb_build_object('owner', old_owner, 'department', old_department),
	jsonb_build_object('owner', owner, 'department', department, 'reason', 'Kept in step with Microsoft Intune and Entra ID')
FROM updated`
