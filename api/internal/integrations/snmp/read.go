package snmp

import (
	"context"
	"net"
	"strconv"
	"strings"

	"github.com/gosnmp/gosnmp"
)

const (
	oidSysName       = ".1.3.6.1.2.1.1.5.0"
	oidARP           = ".1.3.6.1.2.1.4.22.1.2"       // ipNetToMediaPhysAddress: ifIndex.a.b.c.d -> MAC
	oidQBridgeFDB    = ".1.3.6.1.2.1.17.7.1.2.2.1.2" // dot1qTpFdbPort: vlan.m1…m6 -> bridge port
	oidBridgeFDB     = ".1.3.6.1.2.1.17.4.3.1.2"     // dot1dTpFdbPort: m1…m6 -> bridge port
	oidBasePortIndex = ".1.3.6.1.2.1.17.1.4.1.2"     // dot1dBasePortIfIndex: bridge port -> ifIndex
	oidIfName        = ".1.3.6.1.2.1.31.1.1.1.1"     // ifName: ifIndex -> Gi1/0/1
	oidLLDPRemName   = ".1.0.8802.1.1.2.1.4.1.1.9"   // lldpRemSysName: time.localPort.index -> neighbour
)

// ARPEntry is one IP and MAC from a switch's ARP table (layer 3 switches).
type ARPEntry struct{ IP, MAC string }

// FDBEntry is one MAC learned on a switch port.
type FDBEntry struct {
	MAC  string
	VLAN int
	Port string
}

// Neighbour is a device LLDP found on a port: another switch, an access point
// or a phone. Ports with a neighbour switch are uplinks.
type Neighbour struct {
	Port string `json:"port"`
	Name string `json:"name"`
}

// Table is what one switch said.
type Table struct {
	ARP        []ARPEntry
	FDB        []FDBEntry
	Neighbours []Neighbour
}

// Read walks the switch's tables. A table the switch doesn't have is empty; a
// switch that doesn't answer at all is an error.
func (t Target) Read(ctx context.Context) (Table, error) {
	var out Table
	g, err := t.dial(ctx)
	if err != nil {
		return out, err
	}
	defer g.Conn.Close()
	if _, err := g.Get([]string{oidSysName}); err != nil {
		return out, friendly(err)
	}
	names, ifNames, err := t.portNames(g)
	if err != nil {
		return out, err
	}
	_ = g.BulkWalk(oidARP, func(v gosnmp.SnmpPDU) error {
		sub := subIDs(v.Name, oidARP)
		if mac := macOf(v); len(sub) == 5 && mac != "" {
			out.ARP = append(out.ARP, ARPEntry{IP: strings.Join(sub[1:], "."), MAC: mac})
		}
		return nil
	})
	out.FDB = fdb(g, names)
	_ = g.BulkWalk(oidLLDPRemName, func(v gosnmp.SnmpPDU) error {
		if sub := subIDs(v.Name, oidLLDPRemName); len(sub) == 3 {
			out.Neighbours = append(out.Neighbours, Neighbour{Port: portName(sub[1], names, ifNames), Name: strings.TrimSpace(text(v))})
		}
		return nil
	})
	return out, nil
}

// portNames maps bridge port numbers to interface names, through ifIndex,
// and keeps the interface names by ifIndex too, as LLDP numbers ports either
// way depending on the maker.
func (t Target) portNames(g *gosnmp.GoSNMP) (bridge, ifNames map[string]string, err error) {
	ifNames = map[string]string{}
	if err := g.BulkWalk(oidIfName, func(v gosnmp.SnmpPDU) error {
		if sub := subIDs(v.Name, oidIfName); len(sub) == 1 {
			ifNames[sub[0]] = text(v)
		}
		return nil
	}); err != nil {
		return nil, nil, friendly(err)
	}
	names := map[string]string{}
	_ = g.BulkWalk(oidBasePortIndex, func(v gosnmp.SnmpPDU) error {
		if sub := subIDs(v.Name, oidBasePortIndex); len(sub) == 1 {
			if n := ifNames[gosnmp.ToBigInt(v.Value).String()]; n != "" {
				names[sub[0]] = n
			}
		}
		return nil
	})
	return names, ifNames, nil
}

// fdb reads the VLAN-aware MAC table, or the plain one when the switch has
// no Q-BRIDGE MIB.
func fdb(g *gosnmp.GoSNMP, names map[string]string) []FDBEntry {
	var out []FDBEntry
	add := func(sub []string, vlan int, v gosnmp.SnmpPDU) {
		port := gosnmp.ToBigInt(v.Value).Int64()
		if mac := macFromIDs(sub); mac != "" && port > 0 {
			out = append(out, FDBEntry{MAC: mac, VLAN: vlan, Port: portName(strconv.FormatInt(port, 10), names)})
		}
	}
	_ = g.BulkWalk(oidQBridgeFDB, func(v gosnmp.SnmpPDU) error {
		if sub := subIDs(v.Name, oidQBridgeFDB); len(sub) == 7 {
			vlan, _ := strconv.Atoi(sub[0])
			add(sub[1:], vlan, v)
		}
		return nil
	})
	if len(out) > 0 {
		return out
	}
	_ = g.BulkWalk(oidBridgeFDB, func(v gosnmp.SnmpPDU) error {
		if sub := subIDs(v.Name, oidBridgeFDB); len(sub) == 6 {
			add(sub, 0, v)
		}
		return nil
	})
	return out
}

// portName is the interface name of a bridge port, from the first map that
// has it, or "port N" when the switch doesn't say.
func portName(port string, maps ...map[string]string) string {
	for _, m := range maps {
		if n := m[port]; n != "" {
			return n
		}
	}
	return "port " + port
}

// subIDs is the index after an OID's table prefix.
func subIDs(name, prefix string) []string {
	rest := strings.TrimPrefix(strings.TrimPrefix(name, "."), strings.TrimPrefix(prefix, "."))
	rest = strings.TrimPrefix(rest, ".")
	if rest == "" || rest == name {
		return nil
	}
	return strings.Split(rest, ".")
}

// macOf reads a six-byte MAC value.
func macOf(v gosnmp.SnmpPDU) string {
	b, ok := v.Value.([]byte)
	if !ok || len(b) != 6 {
		return ""
	}
	return usable(net.HardwareAddr(b))
}

// macFromIDs reads a MAC from six decimal sub-identifiers.
func macFromIDs(sub []string) string {
	if len(sub) != 6 {
		return ""
	}
	b := make([]byte, 6)
	for i, s := range sub {
		n, err := strconv.Atoi(s)
		if err != nil || n < 0 || n > 255 {
			return ""
		}
		b[i] = byte(n)
	}
	return usable(net.HardwareAddr(b))
}

// usable drops all-zero, broadcast and multicast addresses.
func usable(hw net.HardwareAddr) string {
	if hw[0]&0x01 != 0 || hw.String() == "00:00:00:00:00:00" {
		return ""
	}
	return hw.String()
}
