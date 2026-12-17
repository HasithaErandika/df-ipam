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
	list := e.call("GET", "/software/servers?q=av01", nil, 200)
	if total(list) != 1 {
		t.Fatalf("servers: %v", list)
	}
	if hits := e.call("GET", "/software/packages?q=kaspersky", nil, 200); total(hits) != 1 {
		t.Fatalf("search: %v", hits)
	}
}
