package snmp

import "sort"

// Location is the switch port a MAC is plugged into.
type Location struct {
	SwitchID string
	Port     string
	VLAN     int
}

// maxEdgeMACs is the most MACs a port can carry and still count as a device
// port: more means a hub, an access point's or phone's own switch, or an
// uplink LLDP didn't report. A device behind such a port is still placed
// there when no better port has it.
const maxEdgeMACs = 8

// Locate places each MAC on its edge port. Every switch on the path learns a
// MAC, but only on the device's own port does it share the port with few
// others: uplinks carry the MACs of whole floors. A port with an LLDP
// neighbour and more than a few MACs is an uplink and left out (a phone with
// a PC behind it is not); among the rest the port with the fewest MACs wins.
func Locate(tables map[string]Table) map[string]Location {
	count, uplink := portLoads(tables)
	ids := make([]string, 0, len(tables))
	for id := range tables {
		ids = append(ids, id)
	}
	sort.Strings(ids) // the same answer on every read
	best := map[string]Location{}
	bestCount := map[string]int{}
	for _, id := range ids {
		for _, e := range tables[id].FDB {
			k := portKey{id, e.Port}
			if uplink[k] {
				continue
			}
			if old, ok := bestCount[e.MAC]; !ok || count[k] < old {
				best[e.MAC], bestCount[e.MAC] = Location{SwitchID: id, Port: e.Port, VLAN: e.VLAN}, count[k]
			}
		}
	}
	for mac, n := range bestCount {
		if n > maxEdgeMACs*4 { // only seen on what is surely a trunk: say nothing
			delete(best, mac)
		}
	}
	return best
}

type portKey struct{ sw, port string }

// portLoads counts the MACs learned on each port, and marks busy ports with
// an LLDP neighbour as uplinks.
func portLoads(tables map[string]Table) (count map[portKey]int, uplink map[portKey]bool) {
	count, uplink = map[portKey]int{}, map[portKey]bool{}
	for id, t := range tables {
		for _, e := range t.FDB {
			count[portKey{id, e.Port}]++
		}
	}
	for id, t := range tables {
		for _, n := range t.Neighbours {
			if k := (portKey{id, n.Port}); count[k] > maxEdgeMACs {
				uplink[k] = true
			}
		}
	}
	return count, uplink
}
