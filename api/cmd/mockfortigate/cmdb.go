package main

import (
	"fmt"
	"net/http"
	"net/netip"
)

func dotted(bits int) string {
	m := ^uint32(0) << (32 - bits)
	return fmt.Sprintf("%d.%d.%d.%d", byte(m>>24), byte(m>>16), byte(m>>8), byte(m))
}

// ipmask is FortiOS's "address mask" form; a port with no address is all zeros.
func ipmask(p netip.Prefix) string {
	if !p.IsValid() {
		return "0.0.0.0 0.0.0.0"
	}
	return p.Addr().String() + " " + dotted(p.Bits())
}

func (w *world) ifaceConfigs(*http.Request) any {
	out := []obj{}
	for _, f := range w.ifaces {
		access, ident, up, down := "ping https ssh fabric", "enable", 0, 0
		switch f.Role {
		case "wan":
			access, ident = "ping", "disable"
			up, down = f.Speed*100, f.Speed*500 // kbps, as estimated by the admin
			if f.Name == "wan2" {
				up, down = 100000, 100000
			}
		case "":
			access, ident = "", "disable"
		}
		status := "up"
		if !f.Up {
			status = "down"
		}
		out = append(out, obj{"name": f.Name, "q_origin_key": f.Name, "vdom": "root", "mode": "static", "ip": ipmask(f.Prefix), "allowaccess": access,
			"status": status, "type": f.Type, "role": f.Role, "alias": f.Alias, "description": f.Desc, "vlanid": f.VLAN, "interface": f.Parent,
			"device-identification": ident, "macaddr": f.MAC, "estimated-upstream-bandwidth": up, "estimated-downstream-bandwidth": down})
	}
	return out
}

// dhcpID is the DHCP server's number for an interface, as FortiOS numbers them.
func (w *world) dhcpID(ifname string) int {
	n := 0
	for _, f := range w.ifaces {
		if f.Pool[1] > 0 {
			n++
			if f.Name == ifname {
				return n
			}
		}
	}
	return 0
}

func (w *world) dhcpServers(*http.Request) any {
	out := []obj{}
	for _, f := range w.ifaces {
		if f.Pool[1] == 0 {
			continue
		}
		reserved := []obj{}
		for _, h := range w.hosts {
			if h.Reserved && h.Iface == f.Name {
				reserved = append(reserved, obj{"id": len(reserved) + 1, "q_origin_key": len(reserved) + 1, "type": "mac", "ip": h.IP, "mac": h.MAC, "action": "assign", "description": h.Comment})
			}
		}
		dns := obj{"dns-service": "specify", "dns-server1": "172.20.10.10", "dns-server2": "172.20.10.11"}
		if f.Name == "vlan60" {
			dns = obj{"dns-service": "specify", "dns-server1": "1.1.1.1", "dns-server2": "8.8.8.8"} // guests never reach the domain controllers
		}
		id := w.dhcpID(f.Name)
		s := obj{"id": id, "q_origin_key": id, "status": "enable", "interface": f.Name, "default-gateway": f.Prefix.Addr().String(), "netmask": dotted(f.Prefix.Bits()),
			"lease-time": 86400, "domain": "dialogfinance.local", "ip-range": []obj{{"id": 1, "q_origin_key": 1, "start-ip": w.at(f.Name, f.Pool[0]), "end-ip": w.at(f.Name, f.Pool[1])}},
			"reserved-address": reserved}
		for k, v := range dns {
			s[k] = v
		}
		out = append(out, s)
	}
	return out
}

// addresses are the firewall's address objects: the built-in ones, one per
// interface subnet (FortiOS makes these), the VPN pools, and one per named host.
func (w *world) addresses(*http.Request) any {
	out := []obj{
		{"name": "all", "type": "ipmask", "subnet": "0.0.0.0 0.0.0.0", "comment": ""},
		{"name": "none", "type": "ipmask", "subnet": "0.0.0.0 255.255.255.255", "comment": ""},
		{"name": "SSLVPN_TUNNEL_ADDR1", "type": "iprange", "start-ip": "10.212.134.200", "end-ip": "10.212.134.210", "subnet": "0.0.0.0 0.0.0.0", "comment": ""},
		{"name": "login.microsoftonline.com", "type": "fqdn", "fqdn": "login.microsoftonline.com", "subnet": "0.0.0.0 0.0.0.0", "comment": ""},
	}
	for _, f := range w.ifaces {
		if f.Type == "vlan" {
			out = append(out, obj{"name": f.Name + " address", "type": "interface-subnet", "subnet": ipmask(f.Prefix), "interface": f.Name, "comment": ""})
		}
	}
	for _, h := range w.hosts {
		if h.Object != "" {
			out = append(out, obj{"name": h.Object, "type": "ipmask", "subnet": h.IP + " 255.255.255.255", "associated-interface": h.Iface, "comment": h.Comment})
		}
	}
	for i := range out {
		out[i]["q_origin_key"] = out[i]["name"]
	}
	return out
}
