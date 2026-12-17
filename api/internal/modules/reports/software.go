package reports

import "dfipam/api/internal/auth"

// itemKind is an item's kind, for reads made before kinds were recorded.
const itemKind = `COALESCE(NULLIF(p->>'kind', ''), CASE WHEN w.source = 'windows' THEN 'program' ELSE 'package' END)`

// softwareReports come from the servers' software reads (Software page) and
// the VPN history (Firewall › VPN).
var softwareReports = []Report{
	{Key: "installed-software", Title: "Installed software", ByEnv: true,
		Description: "Every program, package and role on every server read, with its version, category and publisher.",
		Needs:       []string{auth.SoftwareView},
		Columns:     []string{"Server", "IP", "Environment", "Operating system", "Software", "Version", "Category", "Found in", "Publisher", "Read"},
		sql: `SELECT COALESCE(NULLIF(i.assigned_name, ''), host(i.ip)), host(i.ip), COALESCE(e.name, ''), w.os, p->>'name', COALESCE(p->>'version', ''),
			software_category(p->>'name', p->>'publisher', ` + itemKind + `),
			CASE ` + itemKind + ` WHEN 'package' THEN 'Package' WHEN 'program' THEN 'Installed program' WHEN 'snap' THEN 'Snap' WHEN 'flatpak' THEN 'Flatpak'
				WHEN 'manual' THEN 'Installed by hand' WHEN 'role' THEN 'Windows Server role' ELSE '' END,
			COALESCE(p->>'publisher', ''), to_char(w.read_at, 'YYYY-MM-DD HH24:MI')
			FROM server_software w JOIN ip_addresses i ON i.id = w.ip_address_id JOIN segments s ON s.id = i.segment_id
			LEFT JOIN environments e ON e.id = COALESCE(i.environment_id, s.default_environment_id)
			CROSS JOIN LATERAL jsonb_array_elements(w.packages) AS p
			WHERE ($3::text = '' OR e.id::text = $3::text) AND $1::date IS NOT NULL AND $2::date IS NOT NULL
			ORDER BY i.ip, lower(p->>'name'), p->>'version'`},
	{Key: "software-by-server", Title: "Software by server", ByEnv: true,
		Description: "Each server that can be read: when it was last read, by whom and how, how many items it has, and what changed at that read.",
		Needs:       []string{auth.SoftwareView},
		Columns:     []string{"Server", "IP", "Environment", "Network", "Operating system", "Items", "Read", "Read by", "Method", "Added", "Removed", "Updated"},
		sql: `SELECT COALESCE(NULLIF(i.assigned_name, ''), host(i.ip)), host(i.ip), COALESCE(e.name, ''), s.name, COALESCE(w.os, ''),
			COALESCE(w.package_count::text, ''), COALESCE(to_char(w.read_at, 'YYYY-MM-DD HH24:MI'), 'Never read'), COALESCE(NULLIF(u.display_name, ''), u.email, ''),
			CASE w.method WHEN 'ssh' THEN 'SSH' WHEN 'winrm' THEN 'WinRM' WHEN 'winrm-https' THEN 'WinRM over HTTPS' ELSE '' END,
			COALESCE(jsonb_array_length(w.changes->'added'), 0)::text, COALESCE(jsonb_array_length(w.changes->'removed'), 0)::text,
			COALESCE(jsonb_array_length(w.changes->'changed'), 0)::text
			FROM ip_addresses i JOIN segments s ON s.id = i.segment_id LEFT JOIN environments e ON e.id = COALESCE(i.environment_id, s.default_environment_id)
			LEFT JOIN server_software w ON w.ip_address_id = i.id LEFT JOIN users u ON u.id = w.read_by
			WHERE (i.ip_type = 'server' OR s.kind IN ('server', 'cloud')) AND ($3::text = '' OR e.id::text = $3::text)
				AND $1::date IS NOT NULL AND $2::date IS NOT NULL
			ORDER BY w.read_at DESC NULLS LAST, i.ip`},
	{Key: "software-categories", Title: "Software by category", ByEnv: true,
		Description: "How many items of each kind (security, databases, runtimes and so on) are installed, and on how many servers.",
		Needs:       []string{auth.SoftwareView},
		Columns:     []string{"Category", "Items", "Distinct programs", "Servers"},
		sql: `SELECT c.category, count(*)::text, count(DISTINCT lower(c.name))::text, count(DISTINCT c.server)::text
			FROM (SELECT software_category(p->>'name', p->>'publisher', ` + itemKind + `) AS category, p->>'name' AS name, w.ip_address_id AS server
				FROM server_software w JOIN ip_addresses i ON i.id = w.ip_address_id JOIN segments s ON s.id = i.segment_id
				LEFT JOIN environments e ON e.id = COALESCE(i.environment_id, s.default_environment_id)
				CROSS JOIN LATERAL jsonb_array_elements(w.packages) AS p
				WHERE ($3::text = '' OR e.id::text = $3::text) AND $1::date IS NOT NULL AND $2::date IS NOT NULL) c
			GROUP BY c.category ORDER BY count(*) DESC`},
	{Key: "vpn-session-history", Title: "VPN session history", Dated: true,
		Description: "Every VPN session in the date range, as the firewall reported it: username, group, from which public address to which tunnel address, when, how long and how much traffic.",
		Needs:       []string{auth.VPNView},
		Columns:     []string{"Username", "Group", "VPN", "From", "Tunnel address", "Connected", "Disconnected", "Minutes", "Received", "Sent"},
		sql: `SELECT v.username, v.user_group, CASE v.kind WHEN 'ssl' THEN 'SSL VPN' ELSE 'IPsec ' || v.tunnel END, COALESCE(host(v.remote_ip), ''),
			COALESCE(host(v.tunnel_ip), ''), to_char(v.started_at, 'YYYY-MM-DD HH24:MI'),
			CASE WHEN v.ended_at IS NULL AND v.last_seen_at > now() - interval '10 minutes' THEN 'Connected' ELSE to_char(COALESCE(v.ended_at, v.last_seen_at), 'YYYY-MM-DD HH24:MI') END,
			round(extract(epoch FROM COALESCE(v.ended_at, v.last_seen_at) - v.started_at) / 60)::text, pg_size_pretty(v.bytes_in), pg_size_pretty(v.bytes_out)
			FROM vpn_sessions v
			WHERE v.started_at < $2::date + 1 AND COALESCE(v.ended_at, v.last_seen_at) >= $1::date AND $3::text IS NOT NULL
			ORDER BY v.started_at DESC`},
}
