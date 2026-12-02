package snmp

import "testing"

func TestLocatePicksTheEdgePort(t *testing.T) {
	core := Table{Neighbours: []Neighbour{{Port: "Te1/1", Name: "floor-2-sw"}}}
	floor := Table{Neighbours: []Neighbour{{Port: "Gi1/0/48", Name: "core"}}}
	// The laptop is learned on the core's uplink, the floor switch's uplink
	// and its own port; a busy access-point port carries several MACs.
	core.FDB = append(core.FDB, FDBEntry{MAC: "aa:00:00:00:00:01", VLAN: 20, Port: "Te1/1"}, FDBEntry{MAC: "aa:00:00:00:00:02", VLAN: 20, Port: "Te1/1"})
	floor.FDB = append(floor.FDB, FDBEntry{MAC: "aa:00:00:00:00:02", VLAN: 20, Port: "Gi1/0/48"})
	for i := 0; i < maxEdgeMACs; i++ { // a whole floor behind the core's uplink
		core.FDB = append(core.FDB, FDBEntry{MAC: "bb:00:00:00:00:0" + string(rune('a'+i)), VLAN: 20, Port: "Te1/1"})
		floor.FDB = append(floor.FDB, FDBEntry{MAC: "dd:00:00:00:00:0" + string(rune('a'+i)), VLAN: 10, Port: "Gi1/0/48"}) // servers, beyond the core
	}
	floor.FDB = append(floor.FDB, FDBEntry{MAC: "aa:00:00:00:00:01", VLAN: 20, Port: "Gi1/0/7"}, FDBEntry{MAC: "aa:00:00:00:00:01", VLAN: 20, Port: "Gi1/0/48"})
	for i := 2; i <= 4; i++ {
		floor.FDB = append(floor.FDB, FDBEntry{MAC: "aa:00:00:00:00:0" + string(rune('0'+i)), VLAN: 30, Port: "Gi1/0/20"})
	}
	got := Locate(map[string]Table{"core": core, "floor": floor})
	if l := got["aa:00:00:00:00:01"]; l.SwitchID != "floor" || l.Port != "Gi1/0/7" || l.VLAN != 20 {
		t.Errorf("laptop: %+v", l)
	}
	if l := got["aa:00:00:00:00:03"]; l.Port != "Gi1/0/20" {
		t.Errorf("device behind the access point: %+v", l)
	}
	if l := got["aa:00:00:00:00:02"]; l.Port != "Gi1/0/20" {
		t.Errorf("a MAC seen on an uplink and an edge port belongs on the edge port: %+v", l)
	}
	// A phone with a PC behind it: an LLDP neighbour, but a device port.
	desk := Table{Neighbours: []Neighbour{{Port: "Gi1/0/3", Name: "SEP001122"}},
		FDB: []FDBEntry{{MAC: "cc:00:00:00:00:01", Port: "Gi1/0/3"}, {MAC: "cc:00:00:00:00:02", Port: "Gi1/0/3"}}}
	if l := Locate(map[string]Table{"desk": desk})["cc:00:00:00:00:02"]; l.Port != "Gi1/0/3" {
		t.Errorf("PC behind a phone: %+v", l)
	}
}

func TestSubIDsAndMACs(t *testing.T) {
	if s := subIDs(".1.3.6.1.2.1.17.7.1.2.2.1.2.20.0.17.34.51.68.85", oidQBridgeFDB); len(s) != 7 || s[0] != "20" {
		t.Fatalf("sub-ids: %v", s)
	}
	if m := macFromIDs([]string{"0", "17", "34", "51", "68", "85"}); m != "00:11:22:33:44:55" {
		t.Errorf("mac: %s", m)
	}
	if m := macFromIDs([]string{"1", "0", "94", "0", "0", "1"}); m != "" {
		t.Errorf("multicast must be dropped: %s", m)
	}
}
