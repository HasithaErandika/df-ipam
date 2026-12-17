package server

import (
	"testing"
)

// A stored software read comes back whole through the endpoints the screens
// use: the server's own read, the Software page's list and the search.
func TestSoftwareAgainstDatabase(t *testing.T) {
	e := newAPI(t)
	e.exec(`INSERT INTO segments (name, kind, network) VALUES ('SW servers', 'server', '10.248.0.0/24')`)
	var ipID string
	e.row(`INSERT INTO ip_addresses (segment_id, ip, status, ip_type, assigned_name) SELECT id, '10.248.0.5', 'assigned', 'server', 'av01' FROM segments WHERE name = 'SW servers' RETURNING id::text`, &ipID)
	e.exec(`INSERT INTO server_software (ip_address_id, os, source, packages, package_count, ssh_user, facts, changes)
		VALUES ($1::uuid, 'Windows Server 2022', 'windows', '[{"name":"Kaspersky Security 11","version":"11.0.1","publisher":"AO Kaspersky Lab","kind":"program"},{"name":"7-Zip","version":"23.01","kind":"program"}]', 2, 'ops', '{"hostname":"AV01"}', '{}')`, ipID)
	one := e.call("GET", "/ip-addresses/"+ipID+"/software", nil, 200)["data"].(map[string]any)
	pkgs, ok := one["packages"].([]any)
	if !ok || len(pkgs) != 2 {
		t.Fatalf("the server's read should carry its items: %#v", one["packages"])
	}
	if cat := pkgs[0].(map[string]any)["category"]; cat != "Security and antivirus" {
		t.Fatalf("Kaspersky should be security software, got %v", cat)
	}
	list := e.call("GET", "/software/servers?q=av01", nil, 200)
	if total(list) != 1 {
		t.Fatalf("servers: %v", list)
	}
	if hits := e.call("GET", "/software/packages?category=Office+and+productivity", nil, 200); total(hits) != 1 {
		t.Fatalf("7-Zip by category: %v", hits)
	}
	if cats := e.call("GET", "/software/categories?serverId="+ipID, nil, 200)["data"].([]any); len(cats) != 2 {
		t.Fatalf("categories: %v", cats)
	}
	if hits := e.call("GET", "/software/packages?q=kaspersky", nil, 200); total(hits) != 1 {
		t.Fatalf("search: %v", hits)
	}
	// The software and VPN reports render with rows in every format.
	e.exec(`INSERT INTO vpn_sessions (username, user_group, kind, remote_ip, tunnel_ip, started_at, last_seen_at, ended_at, bytes_in, bytes_out)
		VALUES ('nimal', 'VPN-Staff', 'ssl', '203.0.113.9', '10.212.134.200', now() - interval '2 hours', now() - interval '1 hour', now() - interval '1 hour', 1048576, 52428800)`)
	for _, key := range []string{"installed-software", "software-by-server", "software-categories", "vpn-session-history"} {
		for _, format := range []string{"csv", "txt", "xlsx", "pdf"} {
			e.call("GET", "/reports/"+key+"?format="+format, nil, 200)
		}
	}
	// Both lists download as Excel, with their filters.
	for _, path := range []string{"/software/packages/export?category=Office+and+productivity", "/software/servers/export?state=read"} {
		if out := e.call("GET", path, nil, 200); len(out) != 0 {
			t.Fatalf("%s should be a file, not JSON", path)
		}
	}
	// Without a search, every item read is listed, and one server's on its own.
	if all := e.call("GET", "/software/packages?serverId="+ipID, nil, 200); total(all) != 2 {
		t.Fatalf("all items without a search: %v", all)
	}
	// A server never read sorts after the ones read, so a read is never buried.
	e.exec(`INSERT INTO ip_addresses (segment_id, ip, status, ip_type) SELECT id, '10.248.0.4', 'assigned', 'server' FROM segments WHERE name = 'SW servers'`)
	first := e.call("GET", "/software/servers?q=10.248.0.", nil, 200)["data"].([]any)[0].(map[string]any)
	if first["ip"] != "10.248.0.5" {
		t.Fatalf("the read server should come first: %v", first)
	}
}
