package server

import "testing"

// The network map shows each segment with its gateway first and the addresses
// the scanner saw, register and device state alongside, without changing either.
func TestNetworkMapAgainstDatabase(t *testing.T) {
	e := newAPI(t)
	wifi := id(e.call("POST", "/segments", map[string]any{"name": "Wi-Fi", "kind": "dhcp", "network": "192.168.60.0/24",
		"gateway": "192.168.60.1", "dhcpStart": "192.168.60.10", "dhcpEnd": "192.168.60.254"}, 200))
	empty := id(e.call("POST", "/segments", map[string]any{"name": "DMZ", "kind": "server", "network": "172.20.15.0/29"}, 200))
	if _, err := e.tx.Exec(e.ctx, `INSERT INTO sightings (segment_id, ip, mac, source, last_seen) VALUES
		($1, '192.168.60.50', '00:bb:00:00:00:02', 'arp', now()),
		($1, '192.168.60.1', '00:bb:00:00:00:01', 'arp', now()),
		($1, '192.168.60.60', '00:bb:00:00:00:03', 'arp', now() - interval '3 days')`, wifi); err != nil {
		t.Fatal(err)
	}
	segments := map[string]map[string]any{}
	for _, s := range e.call("GET", "/discovery/map", nil, 200)["data"].([]any) {
		seg := s.(map[string]any)
		segments[seg["id"].(string)] = seg
	}
	w := segments[wifi]
	nodes := w["nodes"].([]any)
	if w["total"].(float64) != 2 || len(nodes) != 2 {
		t.Fatalf("now should show the two addresses that answered, got %v", w)
	}
	if gw := nodes[0].(map[string]any); gw["ip"] != "192.168.60.1" || gw["isGateway"] != true {
		t.Errorf("the gateway must come first, got %v", gw)
	}
	if n := segments[empty]["nodes"].([]any); len(n) != 0 {
		t.Errorf("a segment with nothing seen must have no nodes, got %v", n)
	}
	week := e.call("GET", "/discovery/map?seen=7d", nil, 200)["data"].([]any)
	for _, s := range week {
		if seg := s.(map[string]any); seg["id"] == wifi && seg["total"].(float64) != 3 {
			t.Errorf("seven days should include the address that left, got %v", seg["total"])
		}
	}
	e.call("GET", "/discovery/map?seen=forever", nil, 422)
}
